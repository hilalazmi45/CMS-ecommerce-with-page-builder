package addons

import (
	"context"

	"github.com/goravel/framework/contracts/database/orm"
	"github.com/goravel/framework/facades"
	"gorm.io/gorm"

	"visual-commerce/app/support"
)

type GroupInput struct {
	Ulid          string        `form:"ulid"`
	Name          string        `form:"name"`
	Type          string        `form:"type"`
	SelectionMode string        `form:"selection_mode"`
	IsRequired    bool          `form:"is_required"`
	MinSelections *int          `form:"min_selections"`
	MaxSelections *int          `form:"max_selections"`
	IsActive      *bool         `form:"is_active"`
	Options       []OptionInput `form:"options"`
}

type OptionInput struct {
	Ulid               string  `form:"ulid"`
	Label              string  `form:"label"`
	Sku                *string `form:"sku"`
	PriceDelta         int64   `form:"price_delta"`
	LinkedProductID    *uint64 `form:"linked_product_id"`
	IsDefault          bool    `form:"is_default"`
	ManageAvailability bool    `form:"manage_availability"`
	IsAvailable        *bool   `form:"is_available"`
	IsActive           *bool   `form:"is_active"`
}

// OfProduct lists every group and option for the product form, also inactive ones.
func OfProduct(ctx context.Context, productID uint64) ([]Group, error) {
	groups := []Group{}
	err := facades.Orm().WithContext(ctx).Query().
		With("Options", func(q orm.Query) orm.Query { return q.OrderBy("sort_order") }).
		Where("product_id", productID).OrderBy("sort_order").Get(&groups)
	for i := range groups {
		groups[i].Options = support.List(groups[i].Options)
	}

	return groups, err
}

// Sync makes input the complete list of the product's groups. Rows keep their id
// through their ulid, because carts and orders point at them; a removed group
// that is sent again comes back.
func Sync(tx orm.Query, productID uint64, input []GroupInput) error {
	var existing []Group
	if err := tx.WithTrashed().Select("id", "ulid", "created_at").Where("product_id", productID).Get(&existing); err != nil {
		return err
	}
	byUlid := make(map[string]Group, len(existing))
	for _, group := range existing {
		byUlid[group.Ulid] = group
	}

	kept := []uint64{0}
	for i, row := range input {
		found := byUlid[row.Ulid]
		group := Group{
			ID: found.ID, Ulid: found.Ulid, ProductID: productID, Name: row.Name, Type: row.Type, SelectionMode: row.SelectionMode,
			IsRequired: row.IsRequired, MinSelections: row.MinSelections, MaxSelections: row.MaxSelections,
			SortOrder: uint(i), IsActive: orTrue(row.IsActive), CreatedAt: found.CreatedAt, DeletedAt: gorm.DeletedAt{},
		}
		if err := put(tx, group.ID, &group.Ulid, &group.CreatedAt, &group.UpdatedAt, &group); err != nil {
			return err
		}
		kept = append(kept, group.ID)
		if err := syncOptions(tx, group.ID, row.Options); err != nil {
			return err
		}
	}
	_, err := tx.Where("product_id", productID).WhereNotIn("id", support.Anys(kept)).Delete(&Group{})

	return err
}

func syncOptions(tx orm.Query, groupID uint64, input []OptionInput) error {
	var existing []Option
	if err := tx.WithTrashed().Select("id", "ulid", "created_at").Where("addon_group_id", groupID).Get(&existing); err != nil {
		return err
	}
	byUlid := make(map[string]Option, len(existing))
	for _, option := range existing {
		byUlid[option.Ulid] = option
	}

	kept := []uint64{0}
	for i, row := range input {
		found := byUlid[row.Ulid]
		option := Option{
			ID: found.ID, Ulid: found.Ulid, AddonGroupID: groupID, Label: row.Label, Sku: row.Sku, PriceDelta: row.PriceDelta,
			LinkedProductID: row.LinkedProductID, IsDefault: row.IsDefault, ManageAvailability: row.ManageAvailability,
			IsAvailable: orTrue(row.IsAvailable), SortOrder: uint(i), IsActive: orTrue(row.IsActive), CreatedAt: found.CreatedAt,
		}
		if err := put(tx, option.ID, &option.Ulid, &option.CreatedAt, &option.UpdatedAt, &option); err != nil {
			return err
		}
		kept = append(kept, option.ID)
	}
	_, err := tx.Where("addon_group_id", groupID).WhereNotIn("id", support.Anys(kept)).Delete(&Option{})

	return err
}

// put writes the complete row, which also brings back a removed one.
func put(tx orm.Query, id uint64, ulid *string, created, updated *support.Time, row any) error {
	*updated = support.Now()
	if id == 0 {
		*ulid, *created = support.NewULID(), *updated
		return tx.Omit("Options").Create(row)
	}

	return tx.WithTrashed().Omit("Options").Save(row)
}

func orTrue(value *bool) bool { return value == nil || *value }
