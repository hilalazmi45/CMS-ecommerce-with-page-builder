package inertia

import (
	"errors"
	"net/http"

	contractshttp "github.com/goravel/framework/contracts/http"

	"visual-commerce/app/http/auth"
	"visual-commerce/app/support"
)

// Back returns to the page the visitor came from, never to another site.
func Back(ctx contractshttp.Context) contractshttp.Response {
	if target := auth.PreviousURL(ctx); target != "" {
		return redirect(ctx, target)
	}

	return To(ctx, "")
}

// To redirects to a path of this site; the home page is "", as in Laravel.
func To(ctx contractshttp.Context, path string) contractshttp.AbortableResponse {
	return redirect(ctx, support.AppURL()+path)
}

// redirect avoids 302 where Inertia would repeat the PUT, PATCH or DELETE.
func redirect(ctx contractshttp.Context, target string) contractshttp.AbortableResponse {
	code := http.StatusFound
	switch ctx.Request().Method() {
	case http.MethodPut, http.MethodPatch, http.MethodDelete:
		code = http.StatusSeeOther
	}

	return ctx.Response().Redirect(code, target)
}

// Refuse goes back with the reasons for a refusal, and reports any other error.
func Refuse(ctx contractshttp.Context, err error) contractshttp.Response {
	var refusal interface{ Fields() map[string]string }
	if !errors.As(err, &refusal) {
		return Fail(ctx, err)
	}

	return BackWithErrors(ctx, refusal.Fields())
}

func BackWithErrors(ctx contractshttp.Context, messages map[string]string) contractshttp.Response {
	FlashErrors(ctx, messages)
	return Back(ctx)
}

func FlashErrors(ctx contractshttp.Context, messages map[string]string) {
	ctx.Request().Session().Flash(sessionErrors, messages)
}

// Intended goes to the page the visitor wanted before signing in.
func Intended(ctx contractshttp.Context, path string) contractshttp.Response {
	if target := auth.PullIntended(ctx); target != "" {
		return redirect(ctx, target)
	}

	return To(ctx, path)
}
