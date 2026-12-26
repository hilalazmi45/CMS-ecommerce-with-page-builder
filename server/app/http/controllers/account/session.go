// Package account holds signing in, registering, passwords and the profile.
package account

import (
	"fmt"
	"math"
	"net/url"
	"strings"
	"time"
	"unicode"

	contractshttp "github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/http/limit"
	"golang.org/x/text/unicode/norm"

	"visual-commerce/app/domain/identity"
	"visual-commerce/app/domain/pagebuilder"
	"visual-commerce/app/http/auth"
	"visual-commerce/app/http/inertia"
	"visual-commerce/app/http/requests"
)

const maxLoginAttempts = 5

func render(ctx contractshttp.Context, component string, props inertia.Props) contractshttp.Response {
	return inertia.Render(ctx, component, pagebuilder.Context{}, props)
}

func status(ctx contractshttp.Context) any { return ctx.Request().Session().Get("status") }

func ShowLogin(ctx contractshttp.Context) contractshttp.Response {
	return render(ctx, "Auth/Login", inertia.Props{"canResetPassword": true, "status": status(ctx)})
}

func Login(ctx contractshttp.Context) contractshttp.Response {
	input, err := requests.Login(ctx)
	if err != nil {
		return inertia.Refuse(ctx, err)
	}

	// Counting before checking the password leaves no gap for parallel guesses.
	attempts, key := limit.PerMinute(maxLoginAttempts).GetStore(), loginKey(ctx, input.Email)
	_, _, reset, allowed, err := attempts.Take(ctx, key)
	if err != nil {
		return inertia.Fail(ctx, err)
	}
	if !allowed {
		seconds := math.Ceil(time.Until(time.Unix(0, int64(reset))).Seconds())
		return inertia.BackWithErrors(ctx, requests.Failures{
			"email": fmt.Sprintf("Too many login attempts. Please try again in %.0f seconds.", max(seconds, 1)),
		})
	}

	requestContext := ctx.Request().Origin().Context()
	user, err := identity.Authenticate(requestContext, input.Email, input.Password)
	if err != nil {
		return inertia.Fail(ctx, err)
	}
	if user == nil {
		return inertia.BackWithErrors(ctx, requests.Failures{"email": "These credentials do not match our records."})
	}
	if err := attempts.Set(ctx, key, maxLoginAttempts, time.Minute); err != nil {
		return inertia.Fail(ctx, err)
	}

	if user.MustChangePassword {
		token, err := identity.CreateResetToken(requestContext, user)
		if err != nil {
			return inertia.Fail(ctx, err)
		}
		inertia.FlashErrors(ctx, requests.Failures{"password": "Please choose a new password before you continue."})

		return inertia.To(ctx, resetPath(token, user.Email))
	}

	if err := auth.Login(ctx, user, input.Remember); err != nil {
		return inertia.Fail(ctx, err)
	}

	return inertia.Intended(ctx, "/dashboard")
}

func Logout(ctx contractshttp.Context) contractshttp.Response {
	if err := auth.Logout(ctx); err != nil {
		return inertia.Fail(ctx, err)
	}

	return inertia.To(ctx, "/")
}

// loginKey treats "Ádmin" as "admin", because MySQL finds the same account for both.
func loginKey(ctx contractshttp.Context, email string) string {
	plain := strings.Map(func(r rune) rune {
		if r > unicode.MaxASCII {
			return -1
		}
		return r
	}, norm.NFKD.String(strings.ToLower(email)))

	return "login:" + plain + "|" + ctx.Request().Ip()
}

func resetPath(token, email string) string {
	return "/reset-password/" + token + "?" + url.Values{"email": {email}}.Encode()
}
