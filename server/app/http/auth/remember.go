package auth

import (
	"context"
	"crypto/subtle"
	"strconv"
	"strings"
	"time"

	contractshttp "github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/facades"

	"visual-commerce/app/domain/identity"
	"visual-commerce/app/support"
)

const (
	rememberCookie  = "remember_web"
	rememberPurpose = "remember"
)

// rememberValue also signs the password hash, so a new password ends every
// remembered sign-in.
func rememberValue(user *identity.User, token string) string {
	claim := strconv.FormatUint(user.ID, 10) + "|" + token
	return claim + "|" + support.Sign(rememberPurpose, claim+"|"+user.Password)
}

func remembered(ctx context.Context, cookie string) (*identity.User, error) {
	parts := strings.Split(cookie, "|")
	if len(parts) != 3 {
		return nil, nil
	}
	id, err := strconv.ParseUint(parts[0], 10, 64)
	if err != nil {
		return nil, nil
	}

	user, err := identity.FindUser(ctx, "id", id)
	if err != nil || user == nil || user.RememberToken == nil || *user.RememberToken == "" {
		return nil, err
	}
	if subtle.ConstantTimeCompare([]byte(cookie), []byte(rememberValue(user, *user.RememberToken))) != 1 {
		return nil, nil
	}

	return user, nil
}

// sendRememberCookie removes the cookie when the value is empty.
func sendRememberCookie(ctx contractshttp.Context, value string) {
	config := facades.Config()
	cookie := contractshttp.Cookie{
		Name: rememberCookie, Value: value,
		Path: config.GetString("session.path"), Domain: config.GetString("session.domain"),
		Secure: config.GetBool("session.secure"), HttpOnly: true, SameSite: config.GetString("session.same_site"),
		Expires: time.Now().Add(time.Duration(config.GetInt("auth.remember_lifetime")) * time.Minute),
	}
	if value == "" {
		cookie.Expires, cookie.MaxAge = time.Time{}, -1
	}
	ctx.Response().Cookie(cookie)
}
