// Package auth knows who is signed in to a request.
package auth

import (
	"context"
	"strconv"

	contractshttp "github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/facades"

	"visual-commerce/app/domain/cart"
	"visual-commerce/app/domain/identity"
	"visual-commerce/app/http/session"
)

type actorKey struct{}

// User is nil for a guest.
func User(ctx context.Context) *identity.Actor {
	actor, _ := ctx.Value(actorKey{}).(*identity.Actor)
	return actor
}

// Identify looks up who sent the request. A user who may no longer sign in
// becomes a guest at once, whatever their session or cookie says.
func Identify(ctx contractshttp.Context) error {
	requestContext := ctx.Request().Origin().Context()

	if id, ok := ctx.Request().Session().Get(session.UserKey).(string); ok {
		user, err := identity.FindUser(requestContext, "id", id)
		if err != nil {
			return err
		}
		if user == nil || !user.CanSignIn() {
			return endSession(ctx)
		}

		return setUser(ctx, user)
	}

	cookie := ctx.Request().Cookie(rememberCookie)
	if cookie == "" {
		return nil
	}
	user, err := remembered(requestContext, cookie)
	if err != nil {
		return err
	}
	if user == nil || !user.CanSignIn() {
		sendRememberCookie(ctx, "")
		return nil
	}

	return Login(ctx, user, false)
}

func Login(ctx contractshttp.Context, user *identity.User, remember bool) error {
	current := ctx.Request().Session()
	current.Put(session.UserKey, strconv.FormatUint(user.ID, 10))
	if err := session.Renew(ctx, current); err != nil {
		return err
	}

	requestContext := ctx.Request().Origin().Context()
	if remember {
		token, err := identity.RememberToken(requestContext, user)
		if err != nil {
			return err
		}
		sendRememberCookie(ctx, rememberValue(user, token))
	}

	token, _ := current.Get(session.CartKey).(string)
	expressToken, _ := current.Get(session.ExpressCartKey).(string)
	// Signing in must work even when the cart cannot be carried over.
	if err := cart.ClaimGuestCarts(requestContext, user.ID, token, expressToken); err != nil {
		facades.Log().WithContext(ctx).Error(err)
	}

	return setUser(ctx, user)
}

func Logout(ctx contractshttp.Context) error {
	if actor := User(ctx); actor != nil {
		if err := identity.ForgetRememberToken(ctx.Request().Origin().Context(), &actor.User); err != nil {
			return err
		}
	}

	return endSession(ctx)
}

func endSession(ctx contractshttp.Context) error {
	current := ctx.Request().Session()
	current.Flush()
	if err := session.Renew(ctx, current); err != nil {
		return err
	}
	if ctx.Request().Cookie(rememberCookie) != "" {
		sendRememberCookie(ctx, "")
	}
	ctx.WithValue(actorKey{}, (*identity.Actor)(nil))

	return nil
}

func setUser(ctx contractshttp.Context, user *identity.User) error {
	actor, err := identity.NewActor(ctx.Request().Origin().Context(), user)
	if err != nil {
		return err
	}
	ctx.WithValue(actorKey{}, actor)

	return nil
}
