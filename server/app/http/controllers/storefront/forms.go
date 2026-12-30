package storefront

import (
	contractshttp "github.com/goravel/framework/contracts/http"

	"visual-commerce/app/domain/forms"
	"visual-commerce/app/http/inertia"
	"visual-commerce/app/http/requests"
)

func SubmitForm(ctx contractshttp.Context) contractshttp.Response {
	input, err := requests.NewFormSubmission(ctx)
	if err != nil {
		return inertia.Refuse(ctx, err)
	}
	// A robot gets the same answer, so that it does not learn about the check.
	if !input.IsRobot {
		if err := forms.Submit(ctx.Request().Origin().Context(), input.Key, input.Fields, ctx.Request().Ip()); err != nil {
			return inertia.Fail(ctx, err)
		}
	}
	ctx.Request().Session().Flash("success", true)

	return inertia.Back(ctx)
}
