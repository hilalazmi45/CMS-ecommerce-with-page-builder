package middleware

import (
	"crypto/subtle"
	"net/http"

	contractshttp "github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/facades"

	"visual-commerce/app/http/auth"
	"visual-commerce/app/http/session"
	"visual-commerce/app/support"
)

// Web applies Laravel's "web" rules after the session has started: CSRF check,
// cookies, Inertia version check, who is signed in and no shared caching.
type Web struct{}

func (Web) Signature() string { return "web" }

func (Web) Handle(ctx contractshttp.Context) {
	request, response := ctx.Request(), ctx.Response()

	response.Header("Cache-Control", "no-cache, private")
	response.Header("Vary", "X-Inertia")

	if !isReading(request.Method()) && !fromOwnPage(request) {
		request.Abort(contractshttp.StatusTokenMismatch)
		return
	}

	session.SendCookies(ctx)

	if staleAssets(request) {
		request.Session().Reflash()
		response.Header("X-Inertia-Location", support.AppURL()+request.Origin().URL.RequestURI())
		request.Abort(http.StatusConflict)
		return
	}

	if err := auth.Identify(ctx); err != nil {
		facades.Log().WithContext(ctx).Error(err)
		request.Abort(http.StatusServiceUnavailable)
		return
	}

	request.Next()
}

func isReading(method string) bool {
	return method == http.MethodGet || method == http.MethodHead || method == http.MethodOptions
}

// fromOwnPage accepts what Laravel 13 accepts: a same-origin fetch or the token.
func fromOwnPage(request contractshttp.ContextRequest) bool {
	if request.Header("Sec-Fetch-Site") == "same-origin" {
		return true
	}

	token := request.Header("X-CSRF-TOKEN")
	if token == "" {
		token = request.Header("X-XSRF-TOKEN")
	}
	if token == "" {
		token = request.Input("_token")
	}

	return token != "" && subtle.ConstantTimeCompare([]byte(token), []byte(request.Session().Token())) == 1
}

func staleAssets(request contractshttp.ContextRequest) bool {
	return request.Method() == http.MethodGet && request.Header("X-Inertia") != "" &&
		request.Header("X-Inertia-Version") != facades.Vite().ManifestHash()
}
