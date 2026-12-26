// Package admin holds the pages behind /admin. The routes let only staff in;
// each action then checks its own permission.
package admin

import (
	"errors"

	contractshttp "github.com/goravel/framework/contracts/http"

	"visual-commerce/app/domain/activity"
	"visual-commerce/app/domain/identity"
	"visual-commerce/app/domain/pagebuilder"
	"visual-commerce/app/domain/reports"
	"visual-commerce/app/http/auth"
	"visual-commerce/app/http/inertia"
)

func render(ctx contractshttp.Context, component string, props inertia.Props) contractshttp.Response {
	return inertia.Render(ctx, component, pagebuilder.Context{}, props)
}

func source(ctx contractshttp.Context) activity.Source {
	return activity.Source{
		UserID: auth.User(ctx).User.ID, IP: ctx.Request().Ip(), UserAgent: ctx.Request().Header("User-Agent"),
	}
}

// refuse also shows the reason at the top of the page, because the admin forms
// have no place for errors about roles and permissions.
func refuse(ctx contractshttp.Context, err error) contractshttp.Response {
	var refusal *identity.FieldError
	if errors.As(err, &refusal) {
		ctx.Request().Session().Flash("error", refusal.Message)
	}

	return inertia.Refuse(ctx, err)
}

func done(ctx contractshttp.Context, path, message string) contractshttp.Response {
	ctx.Request().Session().Flash("success", message)
	return inertia.To(ctx, path)
}

func Dashboard(ctx contractshttp.Context) contractshttp.Response {
	analytics, err := reports.NewDashboard(ctx.Request().Origin().Context())
	if err != nil {
		return inertia.Fail(ctx, err)
	}

	return render(ctx, "Admin/Dashboard", inertia.Props{"analytics": analytics})
}
