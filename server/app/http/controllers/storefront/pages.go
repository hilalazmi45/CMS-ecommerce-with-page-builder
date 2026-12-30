package storefront

import (
	"context"
	"errors"
	"regexp"

	contractshttp "github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/facades"

	"visual-commerce/app/domain/catalogue"
	"visual-commerce/app/domain/cms"
	"visual-commerce/app/domain/media"
	"visual-commerce/app/domain/pagebuilder"
	"visual-commerce/app/http/inertia"
	"visual-commerce/app/support"
)

const homeProducts = 24

var pageSlug = regexp.MustCompile(`^[a-z0-9-]+$`)

func Home(ctx contractshttp.Context) contractshttp.Response {
	request, appURL := ctx.Request().Origin().Context(), support.AppURL()

	page, err := cms.Home(request)
	if err != nil {
		return inertia.Fail(ctx, err)
	}
	if page == nil {
		page = &cms.Page{}
	}
	about := meta{Title: facades.Config().GetString("app.name"), Description: page.MetaDescription, Canonical: appURL}
	if page.MetaTitle != nil {
		about.Title = *page.MetaTitle
	}

	return inertia.Render(ctx, "Storefront/Home", pagebuilder.FrontPage(), withLinks(request, inertia.Props{
		"schema": inertia.Lazy(func() (any, error) { return pagebuilder.Own(page.BuilderContent) }),
		"products": inertia.Lazy(func() (any, error) {
			products, err := catalogue.Active(request, homeProducts)
			return catalogue.Cards(products, appURL), err
		}),
		"metaTitle":       page.MetaTitle,
		"metaDescription": page.MetaDescription,
		"meta":            about,
	}))
}

func ShowBrand(ctx contractshttp.Context) contractshttp.Response {
	request, appURL := ctx.Request().Origin().Context(), support.AppURL()

	brand, err := catalogue.FindBrandBySlug(request, ctx.Request().Route("brand"))
	if errors.Is(err, support.ErrNotFound) {
		return inertia.NotFound(ctx)
	}
	if err != nil {
		return inertia.Fail(ctx, err)
	}
	page := pagebuilder.Archive("product_brand", brand.ID)

	return inertia.Render(ctx, "Storefront/Brand", page, withLinks(request, inertia.Props{
		"schema": inertia.Lazy(func() (any, error) {
			return pagebuilder.OwnOrArchive(request, brand.BuilderContent, page)
		}),
		"brand": catalogue.BrandPage{Brand: brand, Logo: brand.Logo},
		"products": inertia.Lazy(func() (any, error) {
			products, err := catalogue.ActiveInBrand(request, brand.ID)
			return catalogue.Cards(products, appURL), err
		}),
		"meta": meta{
			Title: brand.Name, Description: brand.Description, Image: fileURL(brand.Logo, appURL),
			Canonical: appURL + "/brand/" + brand.Slug,
		},
	}))
}

func ShowCategory(ctx contractshttp.Context) contractshttp.Response {
	request, appURL := ctx.Request().Origin().Context(), support.AppURL()

	category, err := catalogue.FindCategoryBySlug(request, ctx.Request().Route("category"))
	if errors.Is(err, support.ErrNotFound) {
		return inertia.NotFound(ctx)
	}
	if err != nil {
		return inertia.Fail(ctx, err)
	}
	page := pagebuilder.Archive("product_category", category.ID)

	return inertia.Render(ctx, "Storefront/Category", page, withLinks(request, inertia.Props{
		"schema": inertia.Lazy(func() (any, error) {
			return pagebuilder.OwnOrArchive(request, category.BuilderContent, page)
		}),
		"category": catalogue.CategoryPage{Category: category, Image: category.Image},
		"products": inertia.Lazy(func() (any, error) {
			products, err := catalogue.ActiveInCategory(request, category.ID)
			return catalogue.CategoryCards(products, category.ID, appURL), err
		}),
		"meta": meta{
			Title: category.Name, Description: category.Description, Image: fileURL(category.Image, appURL),
			Canonical: appURL + "/product-category/" + category.Slug,
		},
	}))
}

// ShowPage answers every address of one part that no other route has.
func ShowPage(ctx contractshttp.Context) contractshttp.Response {
	slug := ctx.Request().Route("slug")
	if !pageSlug.MatchString(slug) {
		return inertia.NotFound(ctx)
	}
	page, err := cms.Published(ctx.Request().Origin().Context(), slug)
	if err != nil {
		return inertia.Fail(ctx, err)
	}
	if page == nil {
		return inertia.NotFound(ctx)
	}
	about := meta{Title: page.Title, Description: page.MetaDescription, Canonical: support.AppURL() + "/" + page.Slug}
	if page.MetaTitle != nil {
		about.Title = *page.MetaTitle
	}

	return inertia.Render(ctx, "Storefront/Page", pagebuilder.Singular("cms_page", page.ID), inertia.Props{
		"schema":          inertia.Lazy(func() (any, error) { return pagebuilder.Own(page.BuilderContent) }),
		"title":           page.Title,
		"metaTitle":       page.MetaTitle,
		"metaDescription": page.MetaDescription,
		"meta":            about,
	})
}

func withLinks(ctx context.Context, props inertia.Props) inertia.Props {
	props["categories"] = inertia.Lazy(func() (any, error) { return catalogue.ActiveCategories(ctx) })
	props["brands"] = inertia.Lazy(func() (any, error) { return catalogue.ActiveBrands(ctx) })

	return props
}

func fileURL(file *media.File, appURL string) *string {
	if file == nil {
		return nil
	}
	url := file.URL(appURL)

	return &url
}
