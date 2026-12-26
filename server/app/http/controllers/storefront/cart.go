package storefront

import (
	"errors"

	contractshttp "github.com/goravel/framework/contracts/http"

	"visual-commerce/app/domain/addons"
	"visual-commerce/app/domain/cart"
	"visual-commerce/app/http/auth"
	"visual-commerce/app/http/inertia"
	"visual-commerce/app/http/requests"
	websession "visual-commerce/app/http/session"
	"visual-commerce/app/support"
)

func AddToCart(ctx contractshttp.Context) contractshttp.Response {
	input, err := requests.AddToCart(ctx)
	if err != nil {
		return inertia.Refuse(ctx, err)
	}

	request := ctx.Request().Origin().Context()
	session := ctx.Request().Session()
	owner := auth.CartOwner(ctx)
	if owner == (cart.Owner{}) {
		owner.Token = support.NewULID()
		session.Put(websession.CartKey, owner.Token)
	}

	current, err := cart.Find(request, owner, true)
	if err != nil {
		return inertia.Fail(ctx, err)
	}

	var (
		addonError *addons.ValidationError
		cartError  *cart.Error
	)
	switch err := cart.Add(request, current, input); {
	case err == nil:
		session.Flash("success", "Added to cart.")
	case errors.Is(err, cart.ErrInsufficientStock):
		session.Flash("error", "Sorry, there is not enough stock available.")
	case errors.As(err, &addonError):
		session.Flash("error", addonError.Message)
	case errors.As(err, &cartError):
		session.Flash("error", cartError.Message)
	default:
		return inertia.Fail(ctx, err)
	}

	return inertia.Back(ctx)
}
