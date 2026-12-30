package inertia

import (
	"errors"
	"maps"
	"net/http"
	"slices"
	"strconv"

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

// Refuse gives the reasons for a refusal, and reports any other error.
func Refuse(ctx contractshttp.Context, err error) contractshttp.Response {
	var refusal interface{ Fields() map[string]string }
	if !errors.As(err, &refusal) {
		return Fail(ctx, err)
	}

	if ExpectsJSON(ctx.Request()) {
		return invalid(ctx, refusal.Fields())
	}

	return BackWithErrors(ctx, refusal.Fields())
}

// invalid answers a fetch call in Laravel's shape, with one message per field.
func invalid(ctx contractshttp.Context, messages map[string]string) contractshttp.Response {
	errors := make(map[string][]string, len(messages))
	summary := ""
	for _, field := range slices.Sorted(maps.Keys(messages)) {
		errors[field] = []string{messages[field]}
		if summary == "" {
			summary = messages[field]
		}
	}
	switch more := len(messages) - 1; {
	case more == 1:
		summary += " (and 1 more error)"
	case more > 1:
		summary += " (and " + strconv.Itoa(more) + " more errors)"
	}

	return ctx.Response().Json(http.StatusUnprocessableEntity, map[string]any{"message": summary, "errors": errors})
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
