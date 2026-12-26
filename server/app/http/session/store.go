// Package session keeps visitors' sessions in Laravel's sessions table.
package session

import (
	"time"

	"github.com/goravel/framework/facades"
)

// Store is the session driver registered with the framework, which uses it to
// clean up. Requests go through a row, which also knows who the visitor is.
type Store struct{}

func (Store) Open(string, string) error { return nil }
func (Store) Close() error              { return nil }

func (Store) Read(id string) (string, error) {
	payload, _, err := read(id)
	return payload, err
}

func (Store) Write(id, data string) error { return (&row{}).Write(id, data) }

func (Store) Destroy(id string) error {
	_, err := facades.Orm().Query().Exec("DELETE FROM sessions WHERE id = ?", id)
	return err
}

func (Store) Gc(maxLifetime int) error {
	_, err := facades.Orm().Query().Exec("DELETE FROM sessions WHERE last_activity < ?", time.Now().Unix()-int64(maxLifetime))
	return err
}

func read(id string) (payload string, found bool, err error) {
	var rows []struct{ Payload string }
	oldest := time.Now().Add(-time.Duration(facades.Config().GetInt("session.lifetime")) * time.Minute).Unix()
	err = facades.Orm().Query().Table("sessions").Select("payload").
		Where("id", id).Where("last_activity >= ?", oldest).Limit(1).Get(&rows)
	if err != nil || len(rows) == 0 {
		return "", false, err
	}

	return rows[0].Payload, true, nil
}

// row is the session of one request.
type row struct {
	Store
	// loadedID is the session that was in the table when the request began.
	loadedID string
	// isNew skips a lookup that cannot find anything.
	isNew   bool
	readErr error

	userID        *string
	ip, userAgent string
}

func (r *row) Read(id string) (string, error) {
	if r.isNew {
		return "", nil
	}

	payload, found, err := read(id)
	r.readErr = err
	if found {
		r.loadedID = id
	}

	return payload, err
}

func (r *row) Write(id, data string) error {
	now := time.Now().Unix()

	// A plain UPDATE: another request may have signed this session out meanwhile,
	// and an insert would bring it back.
	if id == r.loadedID {
		_, err := facades.Orm().Query().Exec(
			"UPDATE sessions SET user_id = ?, ip_address = ?, user_agent = ?, payload = ?, last_activity = ? WHERE id = ?",
			r.userID, r.ip, r.userAgent, data, now, id,
		)
		return err
	}

	onDuplicate := "ON DUPLICATE KEY UPDATE user_id = VALUES(user_id), ip_address = VALUES(ip_address), " +
		"user_agent = VALUES(user_agent), payload = VALUES(payload), last_activity = VALUES(last_activity)"
	if facades.Config().GetString("database.default") == "sqlite" {
		onDuplicate = "ON CONFLICT(id) DO UPDATE SET user_id = excluded.user_id, ip_address = excluded.ip_address, " +
			"user_agent = excluded.user_agent, payload = excluded.payload, last_activity = excluded.last_activity"
	}
	_, err := facades.Orm().Query().Exec(
		"INSERT INTO sessions (id, user_id, ip_address, user_agent, payload, last_activity) VALUES (?, ?, ?, ?, ?, ?) "+onDuplicate,
		id, r.userID, r.ip, r.userAgent, data, now,
	)

	return err
}
