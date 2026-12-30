package requests

import (
	"maps"

	contractshttp "github.com/goravel/framework/contracts/http"

	"visual-commerce/app/domain/addons"
	"visual-commerce/app/domain/catalogue"
)

const (
	optionalSlug = "nullable|string|max:255|"
	// listLimit keeps one form from asking the database thousands of questions.
	listLimit = "array|max:1000"
)

var productListRules = map[string]string{
	"category_ids":                  listLimit,
	"category_ids.*":                "row:product_categories",
	"image_ids":                     listLimit,
	"image_ids.*":                   "row:media",
	"variations":                    listLimit,
	"variations.*.ulid":             "nullable|string",
	"variations.*.attribute_values": "required_with:variations|array",
	"variations.*.regular_price":    "required_with:variations|integer|min:0",
	"variations.*.sale_price":       "nullable|integer|min:0",
	"variations.*.sku":              "nullable|string|max:100",
	"variations.*.stock_quantity":   "nullable|integer",
	"variations.*.manage_stock":     "true_or_false",
	"variations.*.is_active":        "true_or_false",

	"addon_groups":                                 "array|max:30",
	"addon_groups.*.ulid":                          "nullable|string",
	"addon_groups.*.name":                          "required|string|max:191",
	"addon_groups.*.type":                          "required|in:warranty,bundle,extra",
	"addon_groups.*.selection_mode":                "required|in:single,multiple",
	"addon_groups.*.is_required":                   "true_or_false",
	"addon_groups.*.min_selections":                "nullable|integer|min:0",
	"addon_groups.*.max_selections":                "nullable|integer|min:0",
	"addon_groups.*.is_active":                     "true_or_false",
	"addon_groups.*.options":                       "array|max:50",
	"addon_groups.*.options.*.ulid":                "nullable|string",
	"addon_groups.*.options.*.label":               "required|string|max:191",
	"addon_groups.*.options.*.sku":                 "nullable|string|max:100",
	"addon_groups.*.options.*.price_delta":         "required|integer",
	"addon_groups.*.options.*.linked_product_id":   "nullable|row:products",
	"addon_groups.*.options.*.is_default":          "true_or_false",
	"addon_groups.*.options.*.manage_availability": "true_or_false",
	"addon_groups.*.options.*.is_available":        "true_or_false",
	"addon_groups.*.options.*.is_active":           "true_or_false",
}

// Product validates the product form; productID is 0 for a new product.
func Product(ctx contractshttp.Context, productID uint64) (catalogue.ProductInput, error) {
	type row struct {
		Name             string  `form:"name"`
		Slug             *string `form:"slug"`
		Type             string  `form:"type"`
		Status           string  `form:"status"`
		ShortDescription *string `form:"short_description"`
		Description      *string `form:"description"`
		Sku              *string `form:"sku"`
		RegularPrice     *int64  `form:"regular_price"`
		SalePrice        *int64  `form:"sale_price"`
		ManageStock      bool    `form:"manage_stock"`
		StockQuantity    *int64  `form:"stock_quantity"`
		IsFeatured       bool    `form:"is_featured"`
		BrandID          *uint64 `form:"brand_id"`
		MetaTitle        *string `form:"meta_title"`
		MetaDescription  *string `form:"meta_description"`
		OgImageID        *uint64 `form:"og_image_id"`
	}
	var form struct {
		row
		CategoryIDs []uint64                   `form:"category_ids"`
		ImageIDs    []uint64                   `form:"image_ids"`
		Variations  []catalogue.VariationInput `form:"variations"`
		AddonGroups []addons.GroupInput        `form:"addon_groups"`
	}
	rules := map[string]string{
		"name":              nameRule,
		"slug":              optionalSlug + uniqueExcept("products", "slug", productID),
		"type":              "required|in:simple,variable",
		"status":            "required|in:draft,active,archived",
		"short_description": "nullable|string",
		"description":       "nullable|string",
		"sku":               "nullable|string|max:100|" + uniqueExcept("products", "sku", productID),
		"regular_price":     "nullable|integer|min:0",
		"sale_price":        "nullable|integer|min:0",
		"manage_stock":      "true_or_false",
		"stock_quantity":    "nullable|integer",
		"is_featured":       "true_or_false",
		"brand_id":          "nullable|row:product_brands",
		"meta_title":        "nullable|string|max:255",
		"meta_description":  "nullable|string|max:500",
		"og_image_id":       "nullable|row:media",
	}
	maps.Copy(rules, productListRules)
	if err := validate(ctx, rules, &form); err != nil {
		return catalogue.ProductInput{}, err
	}

	input := catalogue.ProductInput{Columns: columns(ctx, form.row)}
	if sent(ctx, "category_ids") {
		input.CategoryIDs = &form.CategoryIDs
	}
	if sent(ctx, "image_ids") {
		input.ImageIDs = &form.ImageIDs
	}
	if sent(ctx, "variations") {
		input.Variations = &form.Variations
	}
	if sent(ctx, "addon_groups") {
		input.AddonGroups = &form.AddonGroups
	}

	return input, withSlug(input.Columns, form.Name, productID == 0)
}

// Category validates the category form; categoryID is 0 for a new category.
func Category(ctx contractshttp.Context, categoryID uint64) (map[string]any, error) {
	var form struct {
		Name      string  `form:"name"`
		Slug      *string `form:"slug"`
		ParentID  *uint64 `form:"parent_id"`
		SortOrder uint    `form:"sort_order"`
		IsActive  bool    `form:"is_active"`
	}
	if err := validate(ctx, map[string]string{
		"name":       nameRule,
		"slug":       optionalSlug + uniqueExcept("product_categories", "slug", categoryID),
		"parent_id":  "nullable|row:product_categories",
		"sort_order": "integer|min:0",
		"is_active":  "true_or_false",
	}, &form); err != nil {
		return nil, err
	}
	values := columns(ctx, form)

	return values, withSlug(values, form.Name, categoryID == 0)
}

// Brand validates the brand form; brandID is 0 for a new brand.
func Brand(ctx contractshttp.Context, brandID uint64) (map[string]any, error) {
	var form struct {
		Name        string  `form:"name"`
		Slug        *string `form:"slug"`
		Description *string `form:"description"`
		IsActive    bool    `form:"is_active"`
	}
	if err := validate(ctx, map[string]string{
		"name":        nameRule,
		"slug":        optionalSlug + uniqueExcept("product_brands", "slug", brandID),
		"description": "nullable|string",
		"is_active":   "true_or_false",
	}, &form); err != nil {
		return nil, err
	}
	values := columns(ctx, form)

	return values, withSlug(values, form.Name, brandID == 0)
}
