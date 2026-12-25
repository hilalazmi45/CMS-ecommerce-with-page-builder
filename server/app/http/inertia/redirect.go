package inertia

import (
	"net/http"
	"net/url"

	contractshttp "github.com/goravel/framework/contracts/http"

	"visual-commerce/app/support"
)

// Back returns to the page the visitor came from, never to another site.
func Back(ctx contractshttp.Context) contractshttp.Response {
	request := ctx.Request()

	target := support.AppURL() + "/"
	if referer, err := url.Parse(request.Header("Referer")); err == nil && referer.Host == request.Origin().Host &&
		(referer.Scheme == "http" || referer.Scheme == "https") {
		target = referer.String()
	}

	// Inertia repeats PUT, PATCH and DELETE on a 302.
	code := http.StatusFound
	switch request.Method() {
	case http.MethodPut, http.MethodPatch, http.MethodDelete:
		code = http.StatusSeeOther
	}

	return ctx.Response().Redirect(code, target)
}

func BackWithErrors(ctx contractshttp.Context, errors map[string]string) contractshttp.Response {
	ctx.Request().Session().Flash(sessionErrors, errors)
	return Back(ctx)
}
