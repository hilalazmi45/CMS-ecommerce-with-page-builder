package support

import (
	"database/sql/driver"
	"fmt"
	"time"
)

// Time marshals like Eloquent: UTC with six fractional digits, or null.
type Time struct {
	time.Time
	Valid bool
}

func NewTime(t time.Time) Time { return Time{Time: t.UTC(), Valid: true} }

func Now() Time { return NewTime(time.Now()) }

func (t *Time) Scan(value any) error {
	if value == nil {
		*t = Time{}
		return nil
	}

	parsed, ok := value.(time.Time)
	if !ok {
		return fmt.Errorf("support.Time: cannot scan %T", value)
	}

	*t = NewTime(parsed)

	return nil
}

func (t Time) Value() (driver.Value, error) {
	if !t.Valid {
		return nil, nil
	}

	// Laravel stores whole seconds; MySQL would round up instead.
	return t.Truncate(time.Second), nil
}

func (t Time) MarshalJSON() ([]byte, error) {
	if !t.Valid {
		return []byte("null"), nil
	}

	return []byte(`"` + t.UTC().Format("2006-01-02T15:04:05.000000Z") + `"`), nil
}
