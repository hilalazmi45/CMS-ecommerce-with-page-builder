package support

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"slices"
)

// JSON holds a raw JSON column; nil means SQL NULL.
type JSON json.RawMessage

func (j *JSON) Scan(value any) error {
	switch v := value.(type) {
	case nil:
		*j = nil
	case []byte:
		*j = slices.Clone(v)
	case string:
		*j = JSON(v)
	default:
		return fmt.Errorf("support.JSON: cannot scan %T", value)
	}

	return nil
}

func (j JSON) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}

	return string(j), nil
}

func (j JSON) MarshalJSON() ([]byte, error) {
	if len(j) == 0 {
		return []byte("null"), nil
	}

	return j, nil
}

func (j *JSON) UnmarshalJSON(data []byte) error {
	*j = slices.Clone(data)
	return nil
}

func (j JSON) Decode(target any) error {
	if len(j) == 0 {
		return nil
	}

	return json.Unmarshal(j, target)
}

// List never marshals to null: React maps over these without a nil check.
func List[T any](items []T) []T {
	if items == nil {
		return []T{}
	}

	return items
}
