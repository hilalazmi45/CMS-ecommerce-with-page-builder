package account

import (
	contractshttp "github.com/goravel/framework/contracts/http"

	"visual-commerce/app/domain/identity"
	"visual-commerce/app/http/auth"
	"visual-commerce/app/http/inertia"
	"visual-commerce/app/http/requests"
)

func Dashboard(ctx contractshttp.Context) contractshttp.Response {
	return render(ctx, "Dashboard", nil)
}

func ShowProfile(ctx contractshttp.Context) contractshttp.Response {
	return render(ctx, "Profile/Edit", inertia.Props{"mustVerifyEmail": false, "status": status(ctx)})
}

func UpdateProfile(ctx contractshttp.Context) contractshttp.Response {
	user := auth.User(ctx).User
	input, err := requests.Profile(ctx, user.ID)
	if err != nil {
		return inertia.Refuse(ctx, err)
	}
	if err := identity.UpdateProfile(ctx.Request().Origin().Context(), &user, input.Name, input.Email); err != nil {
		return inertia.Refuse(ctx, requests.Taken(err, "email"))
	}

	return inertia.To(ctx, "/profile")
}

func DeleteProfile(ctx contractshttp.Context) contractshttp.Response {
	if err := requests.DeleteAccount(ctx); err != nil {
		return inertia.Refuse(ctx, err)
	}
	if err := identity.DeleteOwnAccount(ctx.Request().Origin().Context(), &auth.User(ctx).User); err != nil {
		return inertia.Refuse(ctx, err)
	}
	if err := auth.Logout(ctx); err != nil {
		return inertia.Fail(ctx, err)
	}

	return inertia.To(ctx, "")
}
