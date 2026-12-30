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
	facades.Route().Middleware(middleware.Uploads{}).Static("storage", facades.Config().GetString("media.root"))

	facades.Route().Fallback(func(ctx contractshttp.Context) contractshttp.Response {
		ctx.Response().Header("Cache-Control", "no-cache, private")
		return inertia.NotFound(ctx)
	})

	facades.Route().Middleware(session.Start{}, middleware.Web{}).Group(func(r route.Router) {
		r.Get("/", storefront.Home).Name("storefront.home")
		r.Get("/product/{product}", storefront.ShowProduct).Name("storefront.product")
		r.Get("/product-category/{category}", storefront.ShowCategory).Name("storefront.category")
		r.Get("/brand/{brand}", storefront.ShowBrand).Name("storefront.brand")
		r.Middleware(perMinute("forms.submit", 5)).Post("/forms/submit", storefront.SubmitForm).Name("storefront.forms.submit")
		r.Middleware(perMinute("cart.add", 30)).Post("/cart/add", storefront.AddToCart).Name("cart.add")

		r.Middleware(middleware.Guest{}).Group(guestRoutes)
		r.Middleware(middleware.SignedIn{}).Group(accountRoutes)
		r.Prefix("admin").Middleware(middleware.SignedIn{}, middleware.Staff{}).Group(adminRoutes)

		// Last, because it takes every address of one part.
		r.Get("/{slug}", storefront.ShowPage).Name("storefront.cms-page")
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

	r.Get("/media", admin.ListMedia).Name("admin.media.index")
	r.Post("/media", admin.UploadMedia).Name("admin.media.store")
	r.Delete("/media/{media}", admin.DeleteMedia).Name("admin.media.destroy")

	r.Get("/products", admin.ListProducts).Name("admin.products.index")
	r.Get("/products/create", admin.NewProduct).Name("admin.products.create")
	r.Post("/products", admin.CreateProduct).Name("admin.products.store")
	r.Get("/products/{product}/edit", admin.EditProduct).Name("admin.products.edit")
	r.Put("/products/{product}", admin.UpdateProduct).Name("admin.products.update")
	r.Patch("/products/{product}", admin.UpdateProduct)
	r.Delete("/products/{product}", admin.DeleteProduct).Name("admin.products.destroy")

	r.Get("/product-categories", admin.ListCategories).Name("admin.product-categories.index")
	r.Post("/product-categories", admin.CreateCategory).Name("admin.product-categories.store")
	r.Put("/product-categories/{product_category}", admin.UpdateCategory).Name("admin.product-categories.update")
	r.Patch("/product-categories/{product_category}", admin.UpdateCategory)
	r.Delete("/product-categories/{product_category}", admin.DeleteCategory).Name("admin.product-categories.destroy")

	r.Get("/product-brands", admin.ListBrands).Name("admin.product-brands.index")
	r.Post("/product-brands", admin.CreateBrand).Name("admin.product-brands.store")
	r.Put("/product-brands/{product_brand}", admin.UpdateBrand).Name("admin.product-brands.update")
	r.Patch("/product-brands/{product_brand}", admin.UpdateBrand)
	r.Delete("/product-brands/{product_brand}", admin.DeleteBrand).Name("admin.product-brands.destroy")

	r.Get("/cms-pages", admin.ListPages).Name("admin.cms-pages.index")
	r.Get("/cms-pages/create", admin.NewPage).Name("admin.cms-pages.create")
	r.Post("/cms-pages", admin.CreatePage).Name("admin.cms-pages.store")
	r.Get("/cms-pages/{page}/edit", admin.EditPage).Name("admin.cms-pages.edit")
	r.Put("/cms-pages/{page}", admin.UpdatePage).Name("admin.cms-pages.update")
	r.Patch("/cms-pages/{page}", admin.UpdatePage)
	r.Delete("/cms-pages/{page}", admin.DeletePage).Name("admin.cms-pages.destroy")
	r.Post("/cms-pages/{page}/content", admin.SavePageContent).Name("admin.cms-pages.save-content")

	r.Get("/theme-templates", admin.ListThemeTemplates).Name("admin.theme-templates.index")
	r.Patch("/theme-templates/{template}/conditions", admin.UpdateConditions).Name("admin.theme-templates.update-conditions")

	r.Get("/builder/templates", admin.ListSavedTemplates).Name("admin.builder.templates.index")
	r.Post("/builder/templates", admin.CreateSavedTemplate).Name("admin.builder.templates.store")
	r.Delete("/builder/templates/{template}", admin.DeleteSavedTemplate).Name("admin.builder.templates.destroy")
	r.Get("/builder/{type}/{ulid}/edit", admin.EditDocument).Name("admin.builder.edit")
	r.Post("/builder/{type}/{ulid}/save", admin.SaveDocument).Name("admin.builder.save")
	r.Get("/builder/{type}/{ulid}/revisions", admin.ListRevisions).Name("admin.builder.revisions")
	r.Post("/builder/{type}/{ulid}/restore", admin.RestoreRevision).Name("admin.builder.restore")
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
