package account

import (
	contractshttp "github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/facades"

	"visual-commerce/app/domain/identity"
	"visual-commerce/app/http/auth"
	"visual-commerce/app/http/inertia"
	"visual-commerce/app/http/requests"
)

func ShowRegister(ctx contractshttp.Context) contractshttp.Response {
	return render(ctx, "Auth/Register", nil)
}

func Register(ctx contractshttp.Context) contractshttp.Response {
	input, err := requests.Register(ctx)
	if err != nil {
		return inertia.Refuse(ctx, err)
	}

	tx := facades.Orm().WithContext(ctx.Request().Origin().Context()).Query()
	user, err := identity.CreateUser(tx, identity.NewUser{
		Name: input.Name, Email: input.Email, Password: input.Password, IsActive: true,
	})
	if err != nil {
		return inertia.Refuse(ctx, requests.Taken(err, "email"))
	}
	if err := auth.Login(ctx, user, false); err != nil {
		return inertia.Fail(ctx, err)
	}

	return inertia.To(ctx, "/dashboard")
}
