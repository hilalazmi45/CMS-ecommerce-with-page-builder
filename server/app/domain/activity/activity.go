// Package activity writes the audit log of admin actions.
package activity

import (
	"encoding/json"

	"github.com/goravel/framework/contracts/database/orm"

	"visual-commerce/app/support"
)

type Entry struct {
	ID         uint64
	Ulid       string
	UserID     *uint64
	Module     string
	Action     string
	EntityType *string
	EntityID   *uint64
	OldValues  support.JSON
	NewValues  support.JSON
	IPAddress  *string
	UserAgent  *string
	CreatedAt  support.Time
}

func (Entry) TableName() string { return "activity_logs" }

// Source is who did it and from where.
type Source struct {
	UserID        uint64
	IP, UserAgent string
}

// Change describes one action. EntityType keeps the PHP class name, because
// existing rows use it.
type Change struct {
	Module, Action string
	EntityType     string
	EntityID       uint64
	Old, New       any
}

func Log(tx orm.Query, source Source, change Change) error {
	before, err := encode(change.Old)
	if err != nil {
		return err
	}
	after, err := encode(change.New)
	if err != nil {
		return err
	}

	return tx.Create(&Entry{
		Ulid: support.NewULID(), UserID: &source.UserID, Module: change.Module, Action: change.Action,
		EntityType: &change.EntityType, EntityID: &change.EntityID, OldValues: before, NewValues: after,
		IPAddress: &source.IP, UserAgent: &source.UserAgent, CreatedAt: support.Now(),
	})
}

func encode(values any) (support.JSON, error) {
	if values == nil {
		return nil, nil
	}

	return json.Marshal(values)
}
