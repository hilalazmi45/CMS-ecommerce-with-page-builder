package requests

import (
	contractshttp "github.com/goravel/framework/contracts/http"

	"visual-commerce/app/domain/cart"
)

var addToCartRules = map[string]string{
	"product_id":         "required|integer|exists:products,id",
	"quantity":           "required|integer|min:1|max:999",
	"variation_id":       "nullable|integer|exists:product_variations,id",
	"addon_option_ids":   "array|max:50",
	"addon_option_ids.*": "integer|no_duplicates:addon_option_ids|exists:product_addon_options,id",
}

func AddToCart(ctx contractshttp.Context) (cart.AddInput, error) {
	var form struct {
		ProductID   uint64   `form:"product_id"`
		VariationID uint64   `form:"variation_id"`
		Quantity    int64    `form:"quantity"`
		OptionIDs   []uint64 `form:"addon_option_ids"`
	}
	err := validate(ctx, addToCartRules, &form)

	return cart.AddInput{
		ProductID: form.ProductID, VariationID: form.VariationID, Quantity: form.Quantity, OptionIDs: form.OptionIDs,
	}, err
}
