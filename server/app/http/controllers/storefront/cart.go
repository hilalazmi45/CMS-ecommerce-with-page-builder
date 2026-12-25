package storefront

import (
	"errors"

	contractshttp "github.com/goravel/framework/contracts/http"

	"visual-commerce/app/domain/addons"
	"visual-commerce/app/domain/cart"
	"visual-commerce/app/http/inertia"
	"visual-commerce/app/http/requests"
	"visual-commerce/app/support"
)

func AddToCart(ctx contractshttp.Context) contractshttp.Response {
	input, failures, err := requests.AddToCart(ctx)
	if err != nil {
		return inertia.Fail(ctx, err)
	}
	if failures != nil {
		return inertia.BackWithErrors(ctx, failures)
	}

	request := ctx.Request().Origin().Context()
	session := ctx.Request().Session()
	token, _ := session.Get(inertia.SessionCartToken).(string)
	if token == "" {
		token = support.NewULID()
		session.Put(inertia.SessionCartToken, token)
	}

	current, err := cart.ForGuest(request, token, true)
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
