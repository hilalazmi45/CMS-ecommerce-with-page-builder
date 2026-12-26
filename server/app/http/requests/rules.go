package requests

import (
	"context"
	"fmt"

	contractsvalidation "github.com/goravel/framework/contracts/validation"

	"visual-commerce/app/domain/identity"
	"visual-commerce/app/http/auth"
)

// Rules are the Laravel rules the framework lacks or applies differently.
func Rules() []contractsvalidation.Rule {
	return []contractsvalidation.Rule{currentPassword{}, trueOrFalse{}, noDuplicates{}}
}

type currentPassword struct{}

func (currentPassword) Signature() string { return "current_password" }

func (currentPassword) Passes(ctx context.Context, _ contractsvalidation.Data, value any, _ ...any) bool {
	password, _ := value.(string)
	actor := auth.User(ctx)

	return actor != nil && identity.CheckPassword(password, actor.User.Password)
}

func (currentPassword) Message(context.Context) string { return "The password is incorrect." }

// trueOrFalse refuses "yes" and "on", which the framework's boolean rule accepts.
type trueOrFalse struct{}

func (trueOrFalse) Signature() string { return "true_or_false" }

func (trueOrFalse) Passes(_ context.Context, _ contractsvalidation.Data, value any, _ ...any) bool {
	switch v := value.(type) {
	case bool:
		return true
	case float64:
		return v == 0 || v == 1
	case string:
		return v == "0" || v == "1"
	}

	return false
}

func (trueOrFalse) Message(context.Context) string {
	return "The :attribute field must be true or false."
}

// noDuplicates takes the list's name and marks every repeated item, where the
// framework's distinct rule spares the first.
type noDuplicates struct{}

func (noDuplicates) Signature() string { return "no_duplicates" }

func (noDuplicates) Passes(_ context.Context, data contractsvalidation.Data, value any, options ...any) bool {
	list, _ := data.Get(fmt.Sprint(options[0]))
	items, _ := list.([]any)

	count := 0
	for _, item := range items {
		if fmt.Sprint(item) == fmt.Sprint(value) {
			count++
		}
	}

	return count < 2
}

func (noDuplicates) Message(context.Context) string {
	return "The :attribute field has a duplicate value."
}
