// Package seeders fills a database with the same starting data as the Laravel seeders.
package seeders

import (
	"github.com/goravel/framework/contracts/database/orm"
	"github.com/goravel/framework/contracts/database/seeder"

	"visual-commerce/app/support"
)

func All() []seeder.Seeder {
	return []seeder.Seeder{Permissions{}, Roles{}, SuperAdmin{}, StorefrontDemo{}}
}

// upsert updates the live row that has the key, or creates it. Tables with a
// ulid column need withULID.
func upsert(tx orm.Query, model any, withULID bool, key string, value any, columns map[string]any) error {
	now := support.Now()
	columns["updated_at"] = now

	exists, err := tx.Model(model).Where(key, value).Exists()
	if err != nil {
		return err
	}
	if exists {
		_, err := tx.Model(model).Where(key, value).Update(columns)
		return err
	}

	columns[key], columns["created_at"] = value, now
	if withULID {
		columns["ulid"] = support.NewULID()
	}

	return tx.Model(model).Create(columns)
}
