// Package requests validates HTTP input with Laravel's rules and messages.
package requests

import (
	"strings"

	contractshttp "github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/validation"
)

var messages = map[string]string{
	"exists": "The selected :attribute is invalid.",
}

func validate(ctx contractshttp.Context, rules map[string]any, target any) (map[string]string, error) {
	validator, err := ctx.Request().Validate(rules, validation.Messages(messages))
	if err != nil {
		return nil, err
	}

	if validator.Fails() {
		failures := map[string]string{}
		for field, byRule := range validator.Errors().All() {
			for _, message := range byRule {
				// Laravel shows list items ("ids.0") by their raw name.
				if strings.Contains(field, ".") {
					message = strings.Replace(message, strings.ReplaceAll(field, "_", " "), field, 1)
				}
				failures[field] = message
			}
		}

		return failures, nil
	}

	return nil, validator.Bind(target)
}
