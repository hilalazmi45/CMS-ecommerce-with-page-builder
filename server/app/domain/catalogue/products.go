package catalogue

import (
	"context"
	"fmt"
	"strings"

	"github.com/goravel/framework/contracts/database/orm"

	"visual-commerce/app/domain/activity"
	"visual-commerce/app/domain/addons"
	"visual-commerce/app/support"
)

const (
	module        = "catalogue"
	productClass  = `App\Domain\Catalogue\Models\Product`
	categoryClass = `App\Domain\Catalogue\Models\ProductCategory`
	brandClass    = `App\Domain\Catalogue\Models\ProductBrand`
)

type ProductFilter struct{ Search, Status, Type, CategoryID string }

// Products is the admin list, newest first.
func Products(ctx context.Context, filter ProductFilter) orm.Query {
	q := query(ctx).With("Brand").With("Categories").OrderByDesc("created_at").OrderByDesc("id")
	if filter.Search != "" {
		text := "%" + filter.Search + "%"
		q = q.Where("(name LIKE ? OR sku LIKE ?)", text, text)
	}
	if filter.Status != "" {
		q = q.Where("status", filter.Status)
	}
	if filter.Type != "" {
		q = q.Where("type", filter.Type)
	}
	if filter.CategoryID != "" {
		q = q.Where(inCategory, filter.CategoryID)
	}

	return q
}

// FindProduct loads a product with all that its form shows, or gives support.ErrNotFound.
func FindProduct(ctx context.Context, ulid string) (*Product, error) {
	var product Product
	err := query(ctx).With("Brand").With("Categories").With("Images", imagesInOrder).With("Images.Media").With("Variations").
		Where("ulid", ulid).FirstOrFail(&product)

	return &product, support.Found(err)
}

// ProductInput is a product form. A nil list was not sent and stays as it is; an
// empty one removes everything.
type ProductInput struct {
	// Columns has only the columns that were sent.
	Columns     map[string]any
	CategoryIDs *[]uint64
	ImageIDs    *[]uint64
	Variations  *[]VariationInput
	AddonGroups *[]addons.GroupInput
}

type VariationInput struct {
	Ulid            string  `form:"ulid"`
	AttributeValues any     `form:"attribute_values"`
	RegularPrice    int64   `form:"regular_price"`
	SalePrice       *int64  `form:"sale_price"`
	Sku             *string `form:"sku"`
	StockQuantity   *int64  `form:"stock_quantity"`
	ManageStock     bool    `form:"manage_stock"`
	IsActive        *bool   `form:"is_active"`
}

// SaveProduct creates the product when it is new, and reloads its row.
func SaveProduct(ctx context.Context, source activity.Source, product *Product, input ProductInput) error {
	change := activity.Change{Module: module, Action: "product_created", EntityType: productClass}
	isNew := product.ID == 0
	if !isNew {
		change.Action, change.Old = "product_updated", NewProductResource(product)
	}

	return transaction(ctx, func(tx orm.Query) error {
		if isNew {
			product.Ulid = support.NewULID()
			input.Columns["created_by"] = source.UserID
		}
		if err := support.SaveRow(tx, "products", product.ID, product.Ulid, input.Columns); err != nil {
			return err
		}
		if err := tx.Where("ulid", product.Ulid).FirstOrFail(product); err != nil {
			return err
		}
		if err := syncProductLists(tx, product, isNew, input); err != nil {
			return err
		}
		change.EntityID, change.New = product.ID, NewProductResource(product)

		return activity.Log(tx, source, change)
	})
}

func syncProductLists(tx orm.Query, product *Product, isNew bool, input ProductInput) error {
	if input.CategoryIDs != nil {
		err := support.SyncLinks(tx, "product_category_product", "product_id", product.ID, "product_category_id", *input.CategoryIDs)
		if err != nil {
			return err
		}
	}
	if input.ImageIDs != nil {
		if err := replaceImages(tx, product.ID, support.Without(*input.ImageIDs, nil)); err != nil {
			return err
		}
	}
	if product.Type == "simple" && !isNew {
		if _, err := tx.Where("product_id", product.ID).Delete(&Variation{}); err != nil {
			return err
		}
	} else if product.Type == "variable" && input.Variations != nil {
		if err := syncVariations(tx, product.ID, *input.Variations); err != nil {
			return err
		}
	}
	if input.AddonGroups != nil {
		return addons.Sync(tx, product.ID, *input.AddonGroups)
	}

	return nil
}

func replaceImages(tx orm.Query, productID uint64, mediaIDs []uint64) error {
	if _, err := tx.Where("product_id", productID).Delete(&ProductImage{}); err != nil {
		return err
	}
	for i, mediaID := range mediaIDs {
		image := ProductImage{ProductID: productID, MediaID: mediaID, SortOrder: uint(i), IsFeatured: i == 0}
		if err := tx.Omit("Media").Create(&image); err != nil {
			return err
		}
	}

	return nil
}

func syncVariations(tx orm.Query, productID uint64, input []VariationInput) error {
	var existing []Variation
	if err := tx.Select("id", "ulid").Where("product_id", productID).Get(&existing); err != nil {
		return err
	}
	ids := make(map[string]uint64, len(existing))
	for _, variation := range existing {
		ids[variation.Ulid] = variation.ID
	}

	kept := map[string]bool{}
	for i, row := range input {
		attributes, err := support.Encode(row.AttributeValues)
		if err != nil {
			return err
		}
		values := map[string]any{
			"attribute_values": attributes, "regular_price": row.RegularPrice, "sale_price": row.SalePrice, "sku": row.Sku,
			"stock_quantity": row.StockQuantity, "manage_stock": row.ManageStock, "is_active": row.IsActive == nil || *row.IsActive,
		}
		id := ids[row.Ulid]
		ulid := row.Ulid
		if id == 0 {
			ulid, values["product_id"] = support.NewULID(), productID
		}
		kept[ulid] = true
		if err := support.SaveRow(tx, "product_variations", id, ulid, values); support.IsDuplicate(err) {
			field := fmt.Sprintf("variations.%d.sku", i)
			return &support.FieldError{Field: field, Message: "The " + field + " has already been taken."}
		} else if err != nil {
			return err
		}
	}

	var gone []any
	for ulid, id := range ids {
		if !kept[ulid] {
			gone = append(gone, id)
		}
	}
	if len(gone) == 0 {
		return nil
	}
	_, err := tx.WhereIn("id", gone).Delete(&Variation{})

	return err
}

func DeleteProduct(ctx context.Context, source activity.Source, product *Product) error {
	return transaction(ctx, func(tx orm.Query) error {
		if _, err := tx.Where("id", product.ID).Delete(&Product{}); err != nil {
			return err
		}

		return activity.Log(tx, source, activity.Change{
			Module: module, Action: "product_deleted", EntityType: productClass, EntityID: product.ID, Old: NewProductResource(product),
		})
	})
}

// TakenField tells which field of the product form a duplicate value is in.
func TakenField(err error) string {
	if strings.Contains(err.Error(), "sku") {
		return "sku"
	}

	return "slug"
}
