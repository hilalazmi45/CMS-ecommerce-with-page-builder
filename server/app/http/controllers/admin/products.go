package admin

import (
	"context"
	"errors"

	contractshttp "github.com/goravel/framework/contracts/http"

	"visual-commerce/app/domain/addons"
	"visual-commerce/app/domain/catalogue"
	"visual-commerce/app/domain/identity"
	"visual-commerce/app/http/auth"
	"visual-commerce/app/http/inertia"
	"visual-commerce/app/http/requests"
	"visual-commerce/app/support"
)

const productsPerPage = 20

func ListProducts(ctx contractshttp.Context) contractshttp.Response {
	if !auth.User(ctx).Can(identity.ProductViewAny) {
		return inertia.Forbidden(ctx)
	}

	request := ctx.Request()
	var products []catalogue.Product
	current, total, err := support.Paginate(ctx, catalogue.Products(request.Origin().Context(), catalogue.ProductFilter{
		Search: query(ctx, "search"), Status: query(ctx, "status"), Type: query(ctx, "type"), CategoryID: query(ctx, "category_id"),
	}), productsPerPage, &products)
	if err != nil {
		return inertia.Fail(ctx, err)
	}

	return render(ctx, "Admin/Products/Index", inertia.Props{
		"products": support.NewPage(ctx, catalogue.ListItems(products), current, productsPerPage, total),
		"filters":  filters(ctx, "search", "status", "type"),
	})
}

func NewProduct(ctx contractshttp.Context) contractshttp.Response {
	if !auth.User(ctx).Can(identity.ProductCreate) {
		return inertia.Forbidden(ctx)
	}

	return productForm(ctx, inertia.Props{})
}

func CreateProduct(ctx contractshttp.Context) contractshttp.Response {
	if !auth.User(ctx).Can(identity.ProductCreate) {
		return inertia.Forbidden(ctx)
	}
	product := &catalogue.Product{}
	if err := saveProduct(ctx, product); err != nil {
		return refuse(ctx, err)
	}

	return done(ctx, "/admin/products/"+product.Ulid+"/edit", "Product created.")
}

func EditProduct(ctx contractshttp.Context) contractshttp.Response {
	product, response := target(ctx, "product", catalogue.FindProduct)
	if response != nil {
		return response
	}
	if !auth.User(ctx).Can(identity.ProductUpdate) {
		return inertia.Forbidden(ctx)
	}
	groups, err := addons.OfProduct(ctx.Request().Origin().Context(), product.ID)
	if err != nil {
		return inertia.Fail(ctx, err)
	}

	return productForm(ctx, inertia.Props{"product": catalogue.NewFormResource(product, groups, support.AppURL())})
}

func UpdateProduct(ctx contractshttp.Context) contractshttp.Response {
	product, response := target(ctx, "product", catalogue.FindProduct)
	if response != nil {
		return response
	}
	if !auth.User(ctx).Can(identity.ProductUpdate) {
		return inertia.Forbidden(ctx)
	}
	if err := saveProduct(ctx, product); err != nil {
		return refuse(ctx, err)
	}

	return doneHere(ctx, "Product updated.")
}

func DeleteProduct(ctx contractshttp.Context) contractshttp.Response {
	product, response := target(ctx, "product", catalogue.FindProduct)
	if response != nil {
		return response
	}
	if !auth.User(ctx).Can(identity.ProductDelete) {
		return inertia.Forbidden(ctx)
	}
	if err := catalogue.DeleteProduct(ctx.Request().Origin().Context(), source(ctx), product); err != nil {
		return inertia.Fail(ctx, err)
	}

	return done(ctx, "/admin/products", "Product deleted.")
}

func saveProduct(ctx contractshttp.Context, product *catalogue.Product) error {
	input, err := requests.Product(ctx, product.ID)
	if err != nil {
		return err
	}
	if err := catalogue.SaveProduct(ctx.Request().Origin().Context(), source(ctx), product, input); err != nil {
		return requests.Taken(err, catalogue.TakenField(err))
	}

	return nil
}

func productForm(ctx contractshttp.Context, props inertia.Props) contractshttp.Response {
	request := ctx.Request().Origin().Context()
	categories, err := catalogue.AllCategories(request)
	if err != nil {
		return inertia.Fail(ctx, err)
	}
	brands, err := catalogue.BrandOptions(request)
	if err != nil {
		return inertia.Fail(ctx, err)
	}
	attributes, err := catalogue.Attributes(request)
	if err != nil {
		return inertia.Fail(ctx, err)
	}
	props["categories"], props["brands"], props["attributes"] = categories, brands, attributes

	return render(ctx, "Admin/Products/Form", props)
}

// target loads the row whose ulid is in the URL; the response is set when there is none.
func target[T any](
	ctx contractshttp.Context, name string, find func(context.Context, string) (*T, error),
) (*T, contractshttp.Response) {
	row, err := find(ctx.Request().Origin().Context(), ctx.Request().Route(name))
	if errors.Is(err, support.ErrNotFound) {
		return nil, inertia.NotFound(ctx)
	}
	if err != nil {
		return nil, inertia.Fail(ctx, err)
	}

	return row, nil
}
