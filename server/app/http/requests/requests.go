// Package requests validates HTTP input with Laravel's rules and messages.
package requests

import (
	"maps"
	"reflect"
	"strconv"
	"strings"
	"unicode"

	contractshttp "github.com/goravel/framework/contracts/http"
	contractsvalidation "github.com/goravel/framework/contracts/validation"
	"github.com/goravel/framework/facades"
	"github.com/goravel/framework/validation"

	"visual-commerce/app/support"
)

var messages = map[string]string{
	"exists": "The selected :attribute is invalid.",
}

// Failures is the error for bad input, with one message per field.
type Failures map[string]string

func (f Failures) Error() string             { return "the input is invalid" }
func (f Failures) Fields() map[string]string { return f }

// Taken explains a value that another request saved after it was checked.
func Taken(err error, field string) error {
	if support.IsDuplicate(err) {
		return Failures{field: "The " + field + " has already been taken."}
	}

	return err
}

// validate fills target from the fields that have a rule and no others. A "*"
// in a field stands for every item of a list.
func validate(ctx contractshttp.Context, rules map[string]string, target any) error {
	values := map[string]any{}
	for name, value := range ctx.Request().All() {
		values[name] = value
	}
	known := knownFields(rules)
	known["password_confirmation"] = fields{}
	known.prune(values)
	for name, value := range values {
		values[name] = clean(name, value)
	}

	// Lists come first: items of a refused list stay unchecked, because an item
	// can cost a query.
	failures := Failures{}
	var form contractsvalidation.Validator
	for depth := 0; ; depth++ {
		current, deeper := map[string]any{}, false
		for pattern, rule := range rules {
			switch stars := strings.Count(pattern, "*"); {
			case stars > depth:
				deeper = true
			case stars == depth:
				for _, field := range expand(values, pattern) {
					if !failures.include(field) {
						// Laravel pages show the first message of a field only.
						current[field] = "bail|" + rule
					}
				}
			}
		}

		if len(current) > 0 {
			// Not ctx.Request().Validate: it lets database rules use ctx after the
			// framework has given it to another request.
			validator, err := facades.Validation().Make(ctx.Context(), values, current, validation.Messages(messages))
			if err != nil {
				return err
			}
			if form == nil {
				form = validator
			}
			failures.add(validator, depth > 0)
		}
		if !deeper {
			break
		}
	}
	if len(failures) > 0 {
		return failures
	}

	return form.Bind(target)
}

// include tells whether the field, or a list it is in, was refused.
func (f Failures) include(field string) bool {
	for {
		if _, refused := f[field]; refused {
			return true
		}
		end := strings.LastIndexByte(field, '.')
		if end < 0 {
			return false
		}
		field = field[:end]
	}
}

func (f Failures) add(validator contractsvalidation.Validator, inList bool) {
	if !validator.Fails() {
		return
	}
	for field, byRule := range validator.Errors().All() {
		for _, message := range byRule {
			// Laravel shows list items ("ids.0") by their raw name.
			shown := field
			if !inList {
				shown = words(field)
			}
			f[field] = strings.Replace(message, strings.ReplaceAll(field, "_", " "), shown, 1)
		}
	}
}

// words is how Laravel shows a field: "content.schemaVersion" is "content.schema version".
func words(field string) string {
	var out strings.Builder
	for _, letter := range field {
		if unicode.IsUpper(letter) {
			out.WriteByte(' ')
		}
		out.WriteRune(unicode.ToLower(letter))
	}

	return strings.ReplaceAll(out.String(), "_", " ")
}

// expand names every item that a pattern such as "rows.*.sku" stands for, also
// when the item lacks the last part.
func expand(values any, pattern string) []string {
	before, after, found := strings.Cut(pattern, ".*")
	if !found {
		return []string{pattern}
	}

	for name := range strings.SplitSeq(before, ".") {
		object, _ := values.(map[string]any)
		values = object[name]
	}
	var names []string
	add := func(key string, item any) {
		if after == "" {
			names = append(names, before+"."+key)
			return
		}
		for _, inner := range expand(item, after[1:]) {
			names = append(names, before+"."+key+"."+inner)
		}
	}
	switch list := values.(type) {
	case []any:
		for i, item := range list {
			add(strconv.Itoa(i), item)
		}
	case map[string]any:
		for key, item := range list {
			add(key, item)
		}
	}

	return names
}

// fields is the tree of names that have a rule.
type fields map[string]fields

func knownFields(rules map[string]string) fields {
	known := fields{}
	for pattern := range rules {
		at := known
		for name := range strings.SplitSeq(pattern, ".") {
			if at[name] == nil {
				at[name] = fields{}
			}
			at = at[name]
		}
	}

	return known
}

// prune removes names without a rule. The framework ignores case when it fills
// the target, so a field with another spelling would skip its rule.
func (f fields) prune(values map[string]any) {
	maps.DeleteFunc(values, func(name string, _ any) bool { return f[name] == nil })
	for name, value := range values {
		rows := f[name]["*"]
		if len(rows) == 0 {
			continue
		}
		list, _ := value.([]any)
		for _, row := range list {
			if row, isObject := row.(map[string]any); isObject {
				rows.prune(row)
			}
		}
	}
}

func sent(ctx contractshttp.Context, field string) bool {
	_, ok := ctx.Request().All()[field]
	return ok
}

// columns returns the values of a bound form that the request really sent, by the
// name in their form tag.
func columns(ctx contractshttp.Context, form any) map[string]any {
	input, values := ctx.Request().All(), map[string]any{}
	fields := reflect.ValueOf(form)
	for i := range fields.NumField() {
		name := fields.Type().Field(i).Tag.Get("form")
		if _, isSent := input[name]; isSent {
			values[name] = fields.Field(i).Interface()
		}
	}

	return values
}

// withSlug makes the slug from the name for a new row that has none. An existing
// row keeps the slug it has.
func withSlug(values map[string]any, name string, isNew bool) error {
	if slug, _ := values["slug"].(*string); slug != nil {
		return nil
	}
	delete(values, "slug")
	if !isNew {
		return nil
	}
	slug := support.Slug(name)
	if slug == "" {
		return Failures{"slug": "The slug field is required."}
	}
	values["slug"] = slug

	return nil
}

// clean trims text and turns empty text into null, as Laravel does for every request.
func clean(name string, value any) any {
	switch v := value.(type) {
	case string:
		if name != "password" && name != "password_confirmation" && name != "current_password" {
			v = support.Trim(v)
		}
		if v == "" {
			return nil
		}
		return v
	case []any:
		for i := range v {
			v[i] = clean("", v[i])
		}
	case map[string]any:
		for key := range v {
			v[key] = clean(key, v[key])
		}
	}

	return value
}
