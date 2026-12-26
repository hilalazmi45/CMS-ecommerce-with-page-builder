package routes

import (
	contractshttp "github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/contracts/route"
	"github.com/goravel/framework/facades"
	"github.com/goravel/framework/http/limit"
	framework "github.com/goravel/framework/http/middleware"
	session "github.com/goravel/framework/session/middleware"

	"visual-commerce/app/http/controllers/storefront"
	"visual-commerce/app/http/middleware"
)

func Web() {
	facades.Route().Static("build", facades.App().PublicPath("build"))
	facades.Route().Static("storage", facades.App().PublicPath("storage"))

	facades.Route().Middleware(session.StartSession(), middleware.Web{}).Group(func(r route.Router) {
		r.Get("/product/{product}", storefront.ShowProduct).Name("storefront.product")
		r.Middleware(perMinute("cart.add", 30)).Post("/cart/add", storefront.AddToCart).Name("cart.add")
	})
}

func perMinute(name string, attempts int) contractshttp.Middleware {
	facades.RateLimiter().For(name, func(ctx contractshttp.Context) contractshttp.Limit {
		return limit.PerMinute(attempts).By(ctx.Request().Ip())
	})

	return framework.Throttle(name)
}
