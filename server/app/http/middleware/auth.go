package middleware

import (
	"net/http"
	"strings"

	contractshttp "github.com/goravel/framework/contracts/http"

	"visual-commerce/app/http/auth"
	"visual-commerce/app/http/inertia"
)

// SignedIn sends guests to the login page.
type SignedIn struct{}

func (SignedIn) Signature() string { return "auth" }

func (SignedIn) Handle(ctx contractshttp.Context) {
	if auth.User(ctx) != nil {
		ctx.Request().Next()
		return
	}

	if expectsJSON(ctx.Request()) {
		_ = ctx.Response().Json(http.StatusUnauthorized, map[string]string{"message": "Unauthenticated."}).Abort()
		return
	}
	auth.KeepIntended(ctx)
	_ = inertia.To(ctx, "/login").Abort()
}

// Guest keeps signed-in users away from the login and registration pages.
type Guest struct{}

func (Guest) Signature() string { return "guest" }

func (Guest) Handle(ctx contractshttp.Context) {
	if auth.User(ctx) != nil {
		_ = inertia.To(ctx, "/dashboard").Abort()
		return
	}

	ctx.Request().Next()
}

// Staff opens the admin only to users with at least one admin permission.
type Staff struct{}

func (Staff) Signature() string { return "staff" }

func (Staff) Handle(ctx contractshttp.Context) {
	if !auth.User(ctx).IsStaff() {
		_ = inertia.Forbidden(ctx).Abort()
		return
	}

	ctx.Request().Next()
}

func expectsJSON(request contractshttp.ContextRequest) bool {
	accept, _, _ := strings.Cut(request.Header("Accept"), ",")
	accept = strings.TrimSpace(accept)
	anyType := accept == "" || accept == "*/*" || accept == "*"

	return strings.Contains(accept, "/json") || strings.Contains(accept, "+json") ||
		(request.Header("X-Requested-With") == "XMLHttpRequest" && anyType)
}
