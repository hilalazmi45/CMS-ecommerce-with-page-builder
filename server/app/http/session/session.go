package session

import (
	"net/http"
	"time"

	contractshttp "github.com/goravel/framework/contracts/http"
	contractssession "github.com/goravel/framework/contracts/session"
	"github.com/goravel/framework/facades"
	framework "github.com/goravel/framework/session"
)

const (
	// UserKey holds the ID of the signed-in user.
	UserKey = "user_id"
	// CartKey and ExpressCartKey hold the opaque tokens of a guest's carts.
	CartKey        = "cart_token"
	ExpressCartKey = "express_cart_token"

	xsrfCookie         = "XSRF-TOKEN"
	maxUserAgentLength = 500
)

// Start replaces the framework's middleware, which begins an empty session when
// the database cannot be read and then saves it over the visitor's real one.
type Start struct{}

func (Start) Signature() string { return "session" }

func (Start) Handle(ctx contractshttp.Context) {
	request := ctx.Request()
	id := request.Cookie(facades.Config().GetString("session.cookie"))
	stored := &row{ip: request.Ip(), userAgent: truncate(request.Header("User-Agent"), maxUserAgentLength)}

	session, err := facades.Session().BuildSession(stored, id)
	if err != nil {
		unavailable(ctx, err)
		return
	}
	defer facades.Session().ReleaseSession(session)

	// The framework gives a new ID to a visitor without a well-formed one.
	stored.isNew = session.GetID() != id
	session.Start()
	if stored.readErr != nil {
		unavailable(ctx, stored.readErr)
		return
	}
	request.SetSession(session)

	request.Next()

	if user, ok := session.Get(UserKey).(string); ok {
		stored.userID = &user
	}
	if err := session.Save(); err != nil {
		facades.Log().WithContext(ctx).Error(err)
	}
}

func unavailable(ctx contractshttp.Context, err error) {
	facades.Log().WithContext(ctx).Error(err)
	ctx.Request().Abort(http.StatusServiceUnavailable)
}

// SendCookies sends the session ID and CSRF token. Call it again after either changed.
func SendCookies(ctx contractshttp.Context) {
	session, config := ctx.Request().Session(), facades.Config()

	framework.WriteCookie(ctx, session)
	ctx.Response().Cookie(contractshttp.Cookie{
		Name: xsrfCookie, Value: session.Token(),
		Expires: time.Now().Add(time.Duration(config.GetInt("session.lifetime")) * time.Minute),
		Path:    config.GetString("session.path"), Domain: config.GetString("session.domain"),
		Secure: config.GetBool("session.secure"), SameSite: config.GetString("session.same_site"),
	})
}

// Renew gives the session a new ID and CSRF token and deletes the old row, so an
// ID known from before signing in or out is worthless.
func Renew(ctx contractshttp.Context, session contractssession.Session) error {
	if err := session.Regenerate(true); err != nil {
		return err
	}
	SendCookies(ctx)

	return nil
}

func truncate(text string, length int) string {
	runes := []rune(text)
	if len(runes) <= length {
		return text
	}

	return string(runes[:length])
}
