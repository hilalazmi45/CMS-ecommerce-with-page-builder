package requests

import (
	"context"
	"fmt"
	"strconv"

	contractsvalidation "github.com/goravel/framework/contracts/validation"
	"github.com/goravel/framework/facades"

	"visual-commerce/app/domain/identity"
	"visual-commerce/app/http/auth"
)

// Rules are the Laravel rules the framework lacks or applies differently.
func Rules() []contractsvalidation.Rule {
	return []contractsvalidation.Rule{currentPassword{}, trueOrFalse{}, noDuplicates{}, row{}}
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

// noDuplicates marks the first repeated item too, unlike distinct. Its list needs a max.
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

// row accepts the id of an existing row of a table. The exists rule lets MySQL
// read "5abc" as 5.
type row struct{}

func (row) Signature() string { return "row" }

func (row) Passes(ctx context.Context, _ contractsvalidation.Data, value any, options ...any) bool {
	id, err := strconv.ParseUint(fmt.Sprint(value), 10, 64)
	if err != nil {
		return false
	}
	found, err := facades.Orm().WithContext(ctx).Query().Table(fmt.Sprint(options[0])).Where("id", id).Exists()

	return err == nil && found
}

func (row) Message(context.Context) string { return "The selected :attribute is invalid." }
