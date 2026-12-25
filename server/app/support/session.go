package support

import (
	"time"

	"github.com/goravel/framework/facades"
)

// DatabaseSession stores sessions in Laravel's sessions table.
type DatabaseSession struct{}

func NewDatabaseSession() *DatabaseSession { return &DatabaseSession{} }

func (d *DatabaseSession) Open(string, string) error { return nil }
func (d *DatabaseSession) Close() error              { return nil }

func (d *DatabaseSession) Read(id string) (string, error) {
	var rows []struct{ Payload string }
	oldest := time.Now().Add(-time.Duration(facades.Config().GetInt("session.lifetime")) * time.Minute).Unix()
	err := facades.Orm().Query().Table("sessions").Select("payload").
		Where("id", id).Where("last_activity >= ?", oldest).Limit(1).Get(&rows)
	if err != nil || len(rows) == 0 {
		return "", err
	}

	return rows[0].Payload, nil
}

func (d *DatabaseSession) Write(id, data string) error {
	_, err := facades.Orm().Query().Exec(
		"INSERT INTO sessions (id, payload, last_activity) VALUES (?, ?, ?) "+
			"ON DUPLICATE KEY UPDATE payload = VALUES(payload), last_activity = VALUES(last_activity)",
		id, data, time.Now().Unix(),
	)

	return err
}

func (d *DatabaseSession) Destroy(id string) error {
	_, err := facades.Orm().Query().Exec("DELETE FROM sessions WHERE id = ?", id)
	return err
}

func (d *DatabaseSession) Gc(maxLifetime int) error {
	_, err := facades.Orm().Query().Exec("DELETE FROM sessions WHERE last_activity < ?", time.Now().Unix()-int64(maxLifetime))
	return err
}
