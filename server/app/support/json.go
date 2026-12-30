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

// Encode writes a decoded request value as PHP stores it: without any {}, which
// is [] in PHP.
func Encode(value any) (JSON, error) {
	return json.Marshal(withoutEmptyObjects(value))
}

func withoutEmptyObjects(value any) any {
	switch v := value.(type) {
	case map[string]any:
		if len(v) == 0 {
			return []any{}
		}
		for name := range v {
			v[name] = withoutEmptyObjects(v[name])
		}
	case []any:
		for i := range v {
			v[i] = withoutEmptyObjects(v[i])
		}
	}

	return value
}

type Pair struct {
	Key   string
	Value any
}

// Object is a JSON object that keeps its key order, as a PHP array does. An
// empty one is [], which is what PHP sends.
type Object []Pair

func (o Object) MarshalJSON() ([]byte, error) {
	if len(o) == 0 {
		return []byte("[]"), nil
	}

	out := []byte{'{'}
	for i, pair := range o {
		key, err := json.Marshal(pair.Key)
		if err != nil {
			return nil, err
		}
		value, err := json.Marshal(pair.Value)
		if err != nil {
			return nil, err
		}
		if i > 0 {
			out = append(out, ',')
		}
		out = append(append(append(out, key...), ':'), value...)
	}

	return append(out, '}'), nil
}

// Anys converts ids for the query builder's WhereIn.
func Anys[T any](items []T) []any {
	anys := make([]any, 0, len(items))
	for _, item := range items {
		anys = append(anys, item)
	}

	return anys
}
