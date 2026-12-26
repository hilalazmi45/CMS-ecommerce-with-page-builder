// Package requests validates HTTP input with Laravel's rules and messages.
package requests

import (
	"context"
	"maps"
	"strings"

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

// validate fills target from the fields that have a rule and no others.
func validate(ctx contractshttp.Context, rules map[string]string, target any) error {
	withBail := make(map[string]any, len(rules))
	known := map[string]bool{"password_confirmation": true}
	for field, rule := range rules {
		// Laravel pages show the first message of a field only.
		withBail[field] = "bail|" + rule
		name, _, _ := strings.Cut(field, ".")
		known[name] = true
	}

	input := ctx.Request().All()
	for field := range rules {
		list, isItem := strings.CutSuffix(field, ".*")
		if !isItem {
			continue
		}
		validator, err := facades.Validation().Make(ctx.Context(), input, map[string]any{list: rules[list]})
		if err != nil {
			return err
		}
		// Items of a refused list stay unchecked, because every item costs a query.
		if validator.Fails() {
			delete(withBail, field)
		}
	}

	prepare := func(_ context.Context, data contractsvalidation.Data) error {
		values := data.All()
		// The framework ignores case when it fills the target, so a field with
		// another spelling would skip its rule.
		maps.DeleteFunc(values, func(name string, _ any) bool { return !known[name] })
		for name, value := range values {
			values[name] = clean(name, value)
		}

		return nil
	}

	// Not ctx.Request().Validate: it lets database rules use ctx after the
	// framework has given it to another request.
	validator, err := facades.Validation().Make(ctx.Context(), input, withBail,
		validation.Messages(messages), validation.PrepareForValidation(prepare))
	if err != nil {
		return err
	}

	if validator.Fails() {
		failures := Failures{}
		for field, byRule := range validator.Errors().All() {
			for _, message := range byRule {
				// Laravel shows list items ("ids.0") by their raw name.
				if strings.Contains(field, ".") {
					message = strings.Replace(message, strings.ReplaceAll(field, "_", " "), field, 1)
				}
				failures[field] = message
			}
		}

		return failures
	}

	return validator.Bind(target)
}

func sent(ctx contractshttp.Context, field string) bool {
	_, ok := ctx.Request().All()[field]
	return ok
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
