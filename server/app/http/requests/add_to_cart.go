package requests

import (
	contractshttp "github.com/goravel/framework/contracts/http"

	"visual-commerce/app/domain/cart"
)

var addToCartRules = map[string]any{
	"product_id":         "bail|required|integer|exists:products,id",
	"quantity":           "bail|required|integer|min:1|max:999",
	"variation_id":       "bail|nullable|integer|exists:product_variations,id",
	"addon_option_ids":   "bail|array|max:50",
	"addon_option_ids.*": "bail|integer|distinct|exists:product_addon_options,id",
}

// AddToCart validates POST /cart/add. The map holds one message per bad field.
func AddToCart(ctx contractshttp.Context) (cart.AddInput, map[string]string, error) {
	var form struct {
		ProductID   uint64   `form:"product_id"`
		VariationID uint64   `form:"variation_id"`
		Quantity    int64    `form:"quantity"`
		OptionIDs   []uint64 `form:"addon_option_ids"`
	}
	failures, err := validate(ctx, addToCartRules, &form)

	return cart.AddInput{
		ProductID: form.ProductID, VariationID: form.VariationID, Quantity: form.Quantity, OptionIDs: form.OptionIDs,
	}, failures, err
}
