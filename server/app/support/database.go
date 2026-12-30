package support

import (
	"context"
	"errors"
	"maps"
	"slices"

	"github.com/go-sql-driver/mysql"
	"github.com/goravel/framework/contracts/database/orm"
	"github.com/goravel/framework/facades"
	"github.com/ncruces/go-sqlite3"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const mysqlDuplicateEntry = 1062

// IsDuplicate reports a value that a unique index already holds.
func IsDuplicate(err error) bool {
	var mysqlError *mysql.MySQLError
	if errors.As(err, &mysqlError) {
		return mysqlError.Number == mysqlDuplicateEntry
	}

	return errors.Is(err, sqlite3.CONSTRAINT_UNIQUE) || errors.Is(err, sqlite3.CONSTRAINT_PRIMARYKEY)
}

// HideQueryValues keeps passwords, tokens and customers' data out of the log,
// which otherwise shows every failed or slow query with its values.
func HideQueryValues() {
	query, ok := facades.Orm().Query().(interface{ Instance() *gorm.DB })
	if !ok || query.Instance() == nil {
		return
	}
	config := query.Instance().Config
	if _, hidden := config.Logger.(withoutValues); !hidden {
		config.Logger = withoutValues{config.Logger}
	}
}

type withoutValues struct{ logger.Interface }

func (withoutValues) ParamsFilter(_ context.Context, sql string, _ ...any) (string, []any) {
	return sql, nil
}

func (l withoutValues) LogMode(level logger.LogLevel) logger.Interface {
	return withoutValues{l.Interface.LogMode(level)}
}

// SaveRow writes only the given columns, so that a new row (id 0) gets the
// defaults of the database. The table must not come from input.
func SaveRow(tx orm.Query, table string, id uint64, ulid string, columns map[string]any) error {
	values := maps.Clone(columns)
	values["updated_at"] = Now()
	if id != 0 {
		_, err := tx.Table(table).Where("id", id).Update(values)
		return err
	}
	values["ulid"], values["created_at"] = ulid, values["updated_at"]

	return tx.Table(table).Create(values)
}

// SyncLinks makes ids the complete list of the owner's links. The names must not
// come from input.
func SyncLinks(tx orm.Query, table, owner string, ownerID uint64, related string, ids []uint64) error {
	var current []uint64
	if err := tx.Table(table).Where(owner, ownerID).Pluck(related, &current); err != nil {
		return err
	}

	if removed := Without(current, ids); len(removed) > 0 {
		_, err := tx.Exec("DELETE FROM "+table+" WHERE "+owner+" = ? AND "+related+" IN ?", ownerID, removed)
		if err != nil {
			return err
		}
	}
	for _, id := range Without(ids, current) {
		_, err := tx.Exec("INSERT INTO "+table+" ("+owner+", "+related+") VALUES (?, ?)", ownerID, id)
		if err != nil {
			return err
		}
	}

	return nil
}

// Without returns the ids that are not in excluded, each one once.
func Without(ids, excluded []uint64) []uint64 {
	var rest []uint64
	for _, id := range ids {
		if !slices.Contains(excluded, id) && !slices.Contains(rest, id) {
			rest = append(rest, id)
		}
	}

	return rest
}
