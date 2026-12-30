package pagebuilder

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
)

const (
	maxDepth        = 20
	maxComponents   = 500
	maxSchemaErrors = 100
)

type schemaCheck struct {
	errors []string
	count  int
}

// CheckSchema returns what is wrong with the shape of builder content. What the
// settings of a widget mean is up to that widget.
func CheckSchema(content map[string]any) []string {
	check := schemaCheck{}
	if !isInteger(content["schemaVersion"]) {
		check.add("schemaVersion must be an integer.")
	}

	components, ok := items(content["components"])
	if !ok {
		check.add("components must be an array.")
		return check.errors
	}
	check.walk(components, 1, "components")
	if check.count > maxComponents {
		check.add("Component count (%d) exceeds the maximum of %d.", check.count, maxComponents)
	}

	return check.errors
}

func (c *schemaCheck) add(format string, values ...any) {
	c.errors = append(c.errors, fmt.Sprintf(format, values...))
}

func (c *schemaCheck) walk(components []item, depth int, path string) {
	if depth > maxDepth {
		c.add("Nesting depth exceeds the maximum of %d at %s.", maxDepth, path)
		return
	}

	for _, item := range components {
		if len(c.errors) >= maxSchemaErrors || c.count > maxComponents {
			return
		}

		at := path + "[" + item.key + "]"
		if _, ok := items(item.value); !ok {
			c.add("%s must be an object.", at)
			continue
		}
		component, _ := item.value.(map[string]any)
		c.count++

		if id, _ := component["id"].(string); id == "" {
			c.add("%s.id must be a non-empty string.", at)
		}
		if kind, _ := component["type"].(string); kind == "" {
			c.add("%s.type must be a non-empty string.", at)
		}
		if !isInteger(component["version"]) {
			c.add("%s.version must be an integer.", at)
		}
		if _, ok := items(component["settings"]); !ok {
			c.add("%s.settings must be an object.", at)
		}
		if _, ok := items(component["styles"]); !ok {
			c.add("%s.styles must be an object.", at)
		}
		if value, sent := component["children"]; sent {
			if children, ok := items(value); ok {
				c.walk(children, depth+1, at+".children")
			} else {
				c.add("%s.children must be an array.", at)
			}
		}
	}
}

type item struct {
	key   string
	value any
}

// items reads a list or an object, which PHP does not tell apart.
func items(value any) ([]item, bool) {
	switch v := value.(type) {
	case []any:
		list := make([]item, 0, len(v))
		for i, value := range v {
			list = append(list, item{strconv.Itoa(i), value})
		}
		return list, true
	case map[string]any:
		list := make([]item, 0, len(v))
		for key, value := range v {
			list = append(list, item{key, value})
		}
		return list, true
	}

	return nil, false
}

func isInteger(value any) bool {
	switch v := value.(type) {
	case float64:
		return v == math.Trunc(v)
	case json.Number:
		_, err := v.Int64()
		return err == nil
	case int:
		return true
	}

	return false
}
