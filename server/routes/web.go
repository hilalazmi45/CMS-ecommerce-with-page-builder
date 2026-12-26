package routes

import (
	"strconv"

	contractshttp "github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/contracts/route"
	"github.com/goravel/framework/facades"
	"github.com/goravel/framework/http/limit"
	framework "github.com/goravel/framework/http/middleware"

	"visual-commerce/app/http/auth"
	"visual-commerce/app/http/controllers/account"
	"visual-commerce/app/http/controllers/admin"
	"visual-commerce/app/http/controllers/storefront"
	"visual-commerce/app/http/inertia"
	"visual-commerce/app/http/middleware"
	"visual-commerce/app/http/session"
)

func Web() {
	facades.Route().Static("build", facades.App().PublicPath("build"))
	facades.Route().Static("storage", facades.App().PublicPath("storage"))

	facades.Route().Fallback(func(ctx contractshttp.Context) contractshttp.Response {
		ctx.Response().Header("Cache-Control", "no-cache, private")
		return inertia.NotFound(ctx)
	})

	facades.Route().Middleware(session.Start{}, middleware.Web{}).Group(func(r route.Router) {
		r.Get("/product/{product}", storefront.ShowProduct).Name("storefront.product")
		r.Middleware(perMinute("cart.add", 30)).Post("/cart/add", storefront.AddToCart).Name("cart.add")

		r.Middleware(middleware.Guest{}).Group(guestRoutes)
		r.Middleware(middleware.SignedIn{}).Group(accountRoutes)
		r.Prefix("admin").Middleware(middleware.SignedIn{}, middleware.Staff{}).Group(adminRoutes)
	})
}

func guestRoutes(r route.Router) {
	r.Get("/register", account.ShowRegister).Name("register")
	r.Middleware(perMinute("register", 10)).Post("/register", account.Register)
	r.Get("/login", account.ShowLogin).Name("login")
	r.Middleware(perMinute("login", 30)).Post("/login", account.Login)
	r.Get("/forgot-password", account.ShowForgotPassword).Name("password.request")
	r.Middleware(perMinute("password.email", 5)).Post("/forgot-password", account.SendResetLink).Name("password.email")
	r.Get("/reset-password/{token}", account.ShowResetPassword).Name("password.reset")
	r.Middleware(perMinute("password.store", 5)).Post("/reset-password", account.ResetPassword).Name("password.store")
}

func accountRoutes(r route.Router) {
	r.Get("/verify-email", account.ShowVerifyEmail).Name("verification.notice")
	r.Middleware(perMinute("verification.verify", 6)).
		Get("/verify-email/{id}/{hash}", account.VerifyEmail).Name("verification.verify")
	r.Middleware(perMinute("verification.send", 6)).
		Post("/email/verification-notification", account.SendVerification).Name("verification.send")

	r.Get("/confirm-password", account.ShowConfirmPassword).Name("password.confirm")
	r.Middleware(perMinute("password.confirm", 6)).Post("/confirm-password", account.ConfirmPassword)
	r.Middleware(perMinute("password.update", 6)).Put("/password", account.ChangePassword).Name("password.update")
	r.Post("/logout", account.Logout).Name("logout")

	r.Get("/dashboard", account.Dashboard).Name("dashboard")
	r.Get("/profile", account.ShowProfile).Name("profile.edit")
	r.Patch("/profile", account.UpdateProfile).Name("profile.update")
	r.Middleware(perMinute("profile.destroy", 6)).Delete("/profile", account.DeleteProfile).Name("profile.destroy")
}

func adminRoutes(r route.Router) {
	r.Get("", admin.Dashboard).Name("admin.dashboard")

	r.Get("/users", admin.ListUsers).Name("admin.users.index")
	r.Get("/users/create", admin.NewUser).Name("admin.users.create")
	r.Post("/users", admin.CreateUser).Name("admin.users.store")
	r.Get("/users/{user}/edit", admin.EditUser).Name("admin.users.edit")
	r.Put("/users/{user}", admin.UpdateUser).Name("admin.users.update")
	r.Patch("/users/{user}", admin.UpdateUser)
	r.Delete("/users/{user}", admin.DeleteUser).Name("admin.users.destroy")

	r.Get("/roles", admin.ListRoles).Name("admin.roles.index")
	r.Get("/roles/create", admin.NewRole).Name("admin.roles.create")
	r.Post("/roles", admin.CreateRole).Name("admin.roles.store")
	r.Get("/roles/{role}/edit", admin.EditRole).Name("admin.roles.edit")
	r.Put("/roles/{role}", admin.UpdateRole).Name("admin.roles.update")
	r.Patch("/roles/{role}", admin.UpdateRole)
	r.Delete("/roles/{role}", admin.DeleteRole).Name("admin.roles.destroy")
}

// perMinute counts per user, or per address for a guest.
func perMinute(name string, attempts int) contractshttp.Middleware {
	facades.RateLimiter().For(name, func(ctx contractshttp.Context) contractshttp.Limit {
		visitor := "ip:" + ctx.Request().Ip()
		if actor := auth.User(ctx); actor != nil {
			visitor = "user:" + strconv.FormatUint(actor.User.ID, 10)
		}

		return limit.PerMinute(attempts).By(visitor)
	})

	return framework.Throttle(name)
}
