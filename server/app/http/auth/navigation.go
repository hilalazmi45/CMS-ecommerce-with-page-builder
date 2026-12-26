package auth

import (
	"net/http"
	"net/url"

	contractshttp "github.com/goravel/framework/contracts/http"

	"visual-commerce/app/domain/cart"
	"visual-commerce/app/http/session"
	"visual-commerce/app/support"
)

const intendedKey = "intended_url"

// CartOwner is empty for a guest who has no cart yet.
func CartOwner(ctx contractshttp.Context) cart.Owner {
	if actor := User(ctx); actor != nil {
		return cart.Owner{UserID: actor.User.ID}
	}
	token, _ := ctx.Request().Session().Get(session.CartKey).(string)

	return cart.Owner{Token: token}
}

// PreviousURL is the page of this site the visitor came from, or empty.
func PreviousURL(ctx contractshttp.Context) string {
	referer, err := url.Parse(ctx.Request().Header("Referer"))
	if err != nil || referer.Host != ctx.Request().Origin().Host || (referer.Scheme != "http" && referer.Scheme != "https") {
		return ""
	}

	return referer.String()
}

// KeepIntended remembers where a guest was going, for after signing in.
func KeepIntended(ctx contractshttp.Context) {
	target := PreviousURL(ctx)
	if ctx.Request().Method() == http.MethodGet {
		target = support.AppURL() + ctx.Request().Origin().URL.RequestURI()
	}
	if target != "" {
		ctx.Request().Session().Put(intendedKey, target)
	}
}

func PullIntended(ctx contractshttp.Context) string {
	target, _ := ctx.Request().Session().Pull(intendedKey).(string)
	return target
}
