package account

import (
	"errors"
	"time"

	contractshttp "github.com/goravel/framework/contracts/http"

	"visual-commerce/app/domain/identity"
	"visual-commerce/app/http/auth"
	"visual-commerce/app/http/inertia"
	"visual-commerce/app/http/requests"
	"visual-commerce/app/mail"
	"visual-commerce/app/support"
)

func ShowForgotPassword(ctx contractshttp.Context) contractshttp.Response {
	return render(ctx, "Auth/ForgotPassword", inertia.Props{"status": status(ctx)})
}

func SendResetLink(ctx contractshttp.Context) contractshttp.Response {
	email, err := requests.ForgotPassword(ctx)
	if err != nil {
		return inertia.Refuse(ctx, err)
	}

	requestContext := ctx.Request().Origin().Context()
	user, token, err := identity.RequestPasswordReset(requestContext, email)
	if err != nil {
		return inertia.Refuse(ctx, onField("email", err))
	}
	if err := mail.ResetPassword(user.Email, support.AppURL()+resetPath(token, user.Email)).Send(requestContext); err != nil {
		return inertia.Fail(ctx, err)
	}
	ctx.Request().Session().Flash("status", "We have emailed your password reset link.")

	return inertia.Back(ctx)
}

func ShowResetPassword(ctx contractshttp.Context) contractshttp.Response {
	var email any
	if value := ctx.Request().Query("email"); value != "" {
		email = value
	}

	return render(ctx, "Auth/ResetPassword", inertia.Props{"email": email, "token": ctx.Request().Route("token")})
}

func ResetPassword(ctx contractshttp.Context) contractshttp.Response {
	input, err := requests.ResetPassword(ctx)
	if err != nil {
		return inertia.Refuse(ctx, err)
	}

	err = identity.ResetPassword(ctx.Request().Origin().Context(), input.Email, input.Token, input.Password)
	if errors.Is(err, identity.ErrSamePassword) {
		return inertia.Refuse(ctx, onField("password", err))
	}
	if err != nil {
		return inertia.Refuse(ctx, onField("email", err))
	}
	ctx.Request().Session().Flash("status", "Your password has been reset.")

	return inertia.To(ctx, "/login")
}

func ShowConfirmPassword(ctx contractshttp.Context) contractshttp.Response {
	return render(ctx, "Auth/ConfirmPassword", nil)
}

func ConfirmPassword(ctx contractshttp.Context) contractshttp.Response {
	if !identity.CheckPassword(ctx.Request().Input("password"), auth.User(ctx).User.Password) {
		return inertia.BackWithErrors(ctx, requests.Failures{"password": "The provided password is incorrect."})
	}
	ctx.Request().Session().Put("password_confirmed_at", time.Now().Unix())

	return inertia.Intended(ctx, "/dashboard")
}

func ChangePassword(ctx contractshttp.Context) contractshttp.Response {
	password, err := requests.ChangePassword(ctx)
	if err != nil {
		return inertia.Refuse(ctx, err)
	}
	if err := identity.ChangeOwnPassword(ctx.Request().Origin().Context(), &auth.User(ctx).User, password); err != nil {
		return inertia.Fail(ctx, err)
	}

	return inertia.Back(ctx)
}

// onField shows a message meant for the visitor next to a form field.
func onField(field string, err error) error {
	var refusal *identity.Error
	if errors.As(err, &refusal) {
		return requests.Failures{field: refusal.Message}
	}

	return err
}
