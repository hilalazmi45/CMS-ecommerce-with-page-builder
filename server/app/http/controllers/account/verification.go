package account

import (
	"crypto/sha1" // Laravel's link format; the signature protects it.
	"encoding/hex"
	"net/http"
	"strconv"
	"time"

	contractshttp "github.com/goravel/framework/contracts/http"

	"visual-commerce/app/domain/identity"
	"visual-commerce/app/http/auth"
	"visual-commerce/app/http/inertia"
	"visual-commerce/app/mail"
	"visual-commerce/app/support"
)

const (
	verifyPurpose  = "verify-email"
	verifyLifetime = 60 * time.Minute
)

func ShowVerifyEmail(ctx contractshttp.Context) contractshttp.Response {
	if auth.User(ctx).User.EmailVerifiedAt.Valid {
		return inertia.Intended(ctx, "/dashboard")
	}

	return render(ctx, "Auth/VerifyEmail", inertia.Props{"status": status(ctx)})
}

func SendVerification(ctx contractshttp.Context) contractshttp.Response {
	user := auth.User(ctx).User
	if user.EmailVerifiedAt.Valid {
		return inertia.Intended(ctx, "/dashboard")
	}

	link := verificationLink(&user, time.Now().Add(verifyLifetime))
	if err := mail.VerifyEmail(user.Email, link).Send(ctx.Request().Origin().Context()); err != nil {
		return inertia.Fail(ctx, err)
	}
	ctx.Request().Session().Flash("status", "verification-link-sent")

	return inertia.Back(ctx)
}

func VerifyEmail(ctx contractshttp.Context) contractshttp.Response {
	request, user := ctx.Request(), auth.User(ctx).User

	expires, err := strconv.ParseInt(request.Query("expires"), 10, 64)
	path := request.Origin().URL.Path
	if err != nil || time.Now().Unix() > expires ||
		!support.IsSigned(verifyPurpose, path+"|"+request.Query("expires"), request.Query("signature")) {
		return ctx.Response().String(http.StatusForbidden, "Invalid signature.")
	}
	if path != verificationPath(&user) {
		return inertia.Forbidden(ctx)
	}

	if !user.EmailVerifiedAt.Valid {
		if err := identity.VerifyEmail(request.Origin().Context(), &user); err != nil {
			return inertia.Fail(ctx, err)
		}
	}

	return inertia.Intended(ctx, "/dashboard?verified=1")
}

func verificationLink(user *identity.User, expires time.Time) string {
	path, until := verificationPath(user), strconv.FormatInt(expires.Unix(), 10)
	return support.AppURL() + path + "?expires=" + until + "&signature=" + support.Sign(verifyPurpose, path+"|"+until)
}

func verificationPath(user *identity.User) string {
	hash := sha1.Sum([]byte(user.Email))
	return "/verify-email/" + strconv.FormatUint(user.ID, 10) + "/" + hex.EncodeToString(hash[:])
}
