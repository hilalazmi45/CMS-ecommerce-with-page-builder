package support

import (
	"context"
	"errors"

	"github.com/go-sql-driver/mysql"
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
