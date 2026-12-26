// Package migrations continues the schema after the last Laravel migration.
package migrations

import (
	"errors"
	"strings"

	contractsschema "github.com/goravel/framework/contracts/database/schema"
	"github.com/goravel/framework/facades"

	"visual-commerce/database/schema"
)

func All() []contractsschema.Migration {
	return []contractsschema.Migration{
		&LaravelSchema{},
	}
}

const lastLaravelMigration = "2026_07_03_120000_add_type_to_carts_table"

// LaravelSchema builds an empty database. One that Laravel migrated is left as it is.
type LaravelSchema struct{}

func (LaravelSchema) Signature() string { return "2026_12_26_000000_laravel_schema" }

func (LaravelSchema) Up() error {
	orm := facades.Schema().Orm()
	built, err := orm.Query().Table("migrations").Where("migration", lastLaravelMigration).Exists()
	if err != nil || built {
		return err
	}

	statements := schema.MySQL
	if facades.Config().GetString("database.default") == "sqlite" {
		statements = schema.SQLite
	}

	for statement := range strings.SplitSeq(statements, ";\n") {
		if strings.TrimSpace(statement) == "" {
			continue
		}
		if err := facades.Schema().Sql(statement); err != nil {
			return err
		}
	}

	return nil
}

func (LaravelSchema) Down() error {
	return errors.New("rolling this back would delete every table and all data")
}
