package storefront

import (
	"errors"
	"net/http"

	contractshttp "github.com/goravel/framework/contracts/http"

	"visual-commerce/app/domain/addons"
	"visual-commerce/app/domain/catalogue"
	"visual-commerce/app/domain/pagebuilder"
	"visual-commerce/app/http/inertia"
	"visual-commerce/app/support"
)

var emptySchema = support.JSON(`{"schemaVersion":1,"components":[]}`)

func ShowProduct(ctx contractshttp.Context) contractshttp.Response {
	request := ctx.Request().Origin().Context()
	appURL := support.AppURL()

	product, err := catalogue.FindBySlug(request, ctx.Request().Route("product"))
	if errors.Is(err, catalogue.ErrNotFound) {
		return ctx.Response().String(http.StatusNotFound, "Not Found")
	}
	if err != nil {
		return inertia.Fail(ctx, err)
	}

	page := pagebuilder.Singular("product", product.ID)

	return inertia.Render(ctx, "Storefront/Product", page, inertia.Props{
		"schema": inertia.Lazy(func() (any, error) {
			for _, templateType := range []string{"product", "single"} {
				content, err := pagebuilder.MatchedContent(request, templateType, page)
				if err != nil || content != nil {
					return content, err
				}
			}
			return emptySchema, nil
		}),
		"product":    catalogue.Detail(product, appURL),
		"variations": catalogue.ActiveVariations(product, appURL),
		"products": inertia.Lazy(func() (any, error) {
			featured, err := catalogue.Featured(request, 8)
			return catalogue.Cards(featured, appURL), err
		}),
		"categories":    inertia.Lazy(func() (any, error) { return catalogue.ActiveCategories(request) }),
		"brands":        inertia.Lazy(func() (any, error) { return catalogue.ActiveBrands(request) }),
		"reviews":       inertia.Lazy(func() (any, error) { return catalogue.ApprovedReviews(request, product.ID, 20) }),
		"reviewSummary": inertia.Lazy(func() (any, error) { return catalogue.SummariseReviews(request, product.ID) }),
		"addonGroups":   inertia.Lazy(func() (any, error) { return addons.ForProduct(request, product.ID) }),
		"meta":          productMeta(product, appURL),
	})
}

type meta struct {
	Title       string  `json:"title"`
	Description *string `json:"description"`
	Image       *string `json:"image"`
	Canonical   string  `json:"canonical"`
}

func productMeta(p *catalogue.Product, appURL string) meta {
	m := meta{Title: p.Name, Description: p.MetaDescription, Canonical: appURL + "/product/" + p.Slug}
	if p.MetaTitle != nil {
		m.Title = *p.MetaTitle
	}
	if m.Description == nil {
		m.Description = p.ShortDescription
	}

	image := p.OgImage
	if image == nil && len(p.Images) > 0 {
		image = p.Images[0].Media
	}
	if image != nil {
		url := image.URL(appURL)
		m.Image = &url
	}

	return m
}
