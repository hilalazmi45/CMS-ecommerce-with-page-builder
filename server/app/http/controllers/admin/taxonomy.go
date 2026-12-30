package admin

import (
	contractshttp "github.com/goravel/framework/contracts/http"

	"visual-commerce/app/domain/catalogue"
	"visual-commerce/app/domain/identity"
	"visual-commerce/app/http/auth"
	"visual-commerce/app/http/inertia"
	"visual-commerce/app/http/requests"
	"visual-commerce/app/support"
)

const brandsPerPage = 20

func ListCategories(ctx contractshttp.Context) contractshttp.Response {
	if !auth.User(ctx).Can(identity.ProductManageCategories) {
		return inertia.Forbidden(ctx)
	}
	categories, err := catalogue.AllCategories(ctx.Request().Origin().Context())
	if err != nil {
		return inertia.Fail(ctx, err)
	}

	return render(ctx, "Admin/ProductCategories/Index", inertia.Props{"categories": catalogue.WithParents(categories)})
}

func CreateCategory(ctx contractshttp.Context) contractshttp.Response {
	if !auth.User(ctx).Can(identity.ProductManageCategories) {
		return inertia.Forbidden(ctx)
	}

	return saveCategory(ctx, &catalogue.Category{}, "Category created.")
}

func UpdateCategory(ctx contractshttp.Context) contractshttp.Response {
	category, response := target(ctx, "product_category", catalogue.FindCategory)
	if response != nil {
		return response
	}
	if !auth.User(ctx).Can(identity.ProductManageCategories) {
		return inertia.Forbidden(ctx)
	}

	return saveCategory(ctx, category, "Category updated.")
}

func saveCategory(ctx contractshttp.Context, category *catalogue.Category, message string) contractshttp.Response {
	values, err := requests.Category(ctx, category.ID)
	if err != nil {
		return refuse(ctx, err)
	}
	if err := catalogue.SaveCategory(ctx.Request().Origin().Context(), source(ctx), category, values); err != nil {
		return refuse(ctx, requests.Taken(err, "slug"))
	}

	return doneHere(ctx, message)
}

func DeleteCategory(ctx contractshttp.Context) contractshttp.Response {
	category, response := target(ctx, "product_category", catalogue.FindCategory)
	if response != nil {
		return response
	}
	if !auth.User(ctx).Can(identity.ProductManageCategories) {
		return inertia.Forbidden(ctx)
	}
	if err := catalogue.DeleteCategory(ctx.Request().Origin().Context(), source(ctx), category); err != nil {
		return inertia.Fail(ctx, err)
	}

	return doneHere(ctx, "Category deleted.")
}

func ListBrands(ctx contractshttp.Context) contractshttp.Response {
	if !auth.User(ctx).Can(identity.ProductManageBrands) {
		return inertia.Forbidden(ctx)
	}
	var brands []catalogue.Brand
	current, total, err := support.Paginate(ctx, catalogue.BrandsByName(ctx.Request().Origin().Context()), brandsPerPage, &brands)
	if err != nil {
		return inertia.Fail(ctx, err)
	}

	return render(ctx, "Admin/ProductBrands/Index", inertia.Props{
		"brands": support.NewPage(ctx, brands, current, brandsPerPage, total),
	})
}

func CreateBrand(ctx contractshttp.Context) contractshttp.Response {
	if !auth.User(ctx).Can(identity.ProductManageBrands) {
		return inertia.Forbidden(ctx)
	}

	return saveBrand(ctx, &catalogue.Brand{}, "Brand created.")
}

func UpdateBrand(ctx contractshttp.Context) contractshttp.Response {
	brand, response := target(ctx, "product_brand", catalogue.FindBrand)
	if response != nil {
		return response
	}
	if !auth.User(ctx).Can(identity.ProductManageBrands) {
		return inertia.Forbidden(ctx)
	}

	return saveBrand(ctx, brand, "Brand updated.")
}

func saveBrand(ctx contractshttp.Context, brand *catalogue.Brand, message string) contractshttp.Response {
	values, err := requests.Brand(ctx, brand.ID)
	if err != nil {
		return refuse(ctx, err)
	}
	if err := catalogue.SaveBrand(ctx.Request().Origin().Context(), source(ctx), brand, values); err != nil {
		return refuse(ctx, requests.Taken(err, "slug"))
	}

	return doneHere(ctx, message)
}

func DeleteBrand(ctx contractshttp.Context) contractshttp.Response {
	brand, response := target(ctx, "product_brand", catalogue.FindBrand)
	if response != nil {
		return response
	}
	if !auth.User(ctx).Can(identity.ProductManageBrands) {
		return inertia.Forbidden(ctx)
	}
	if err := catalogue.DeleteBrand(ctx.Request().Origin().Context(), source(ctx), brand); err != nil {
		return inertia.Fail(ctx, err)
	}

	return doneHere(ctx, "Brand deleted.")
}
