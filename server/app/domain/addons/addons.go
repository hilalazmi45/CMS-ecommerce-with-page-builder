package addons

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/goravel/framework/contracts/database/orm"
	"github.com/goravel/framework/facades"
	"gorm.io/gorm"

	"visual-commerce/app/support"
)

type Option struct {
	ID                 uint64         `json:"id"`
	Ulid               string         `json:"ulid"`
	AddonGroupID       uint64         `json:"addon_group_id"`
	Label              string         `json:"label"`
	Sku                *string        `json:"sku"`
	PriceDelta         int64          `json:"price_delta"`
	LinkedProductID    *uint64        `json:"linked_product_id"`
	IsDefault          bool           `json:"is_default"`
	ManageAvailability bool           `json:"manage_availability"`
	IsAvailable        bool           `json:"is_available"`
	SortOrder          uint           `json:"sort_order"`
	IsActive           bool           `json:"is_active"`
	CreatedAt          support.Time   `json:"created_at"`
	UpdatedAt          support.Time   `json:"updated_at"`
	DeletedAt          gorm.DeletedAt `json:"deleted_at"`
}

func (Option) TableName() string { return "product_addon_options" }

type Group struct {
	ID            uint64         `json:"id"`
	Ulid          string         `json:"ulid"`
	ProductID     uint64         `json:"product_id"`
	Name          string         `json:"name"`
	Type          string         `json:"type"`
	SelectionMode string         `json:"selection_mode"`
	IsRequired    bool           `json:"is_required"`
	MinSelections *int           `json:"min_selections"`
	MaxSelections *int           `json:"max_selections"`
	SortOrder     uint           `json:"sort_order"`
	IsActive      bool           `json:"is_active"`
	CreatedAt     support.Time   `json:"created_at"`
	UpdatedAt     support.Time   `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `json:"deleted_at"`
	Options       []Option       `gorm:"foreignKey:AddonGroupID" json:"options"`
}

func (Group) TableName() string { return "product_addon_groups" }

// Selection is the snapshot stored on cart and order lines.
type Selection struct {
	GroupID         uint64  `json:"group_id"`
	OptionID        uint64  `json:"option_id"`
	GroupName       string  `json:"group_name"`
	OptionLabel     string  `json:"option_label"`
	OptionSku       *string `json:"option_sku"`
	PriceDelta      int64   `json:"price_delta"`
	LinkedProductID *uint64 `json:"linked_product_id"`
}

type Configuration []Selection

func (c Configuration) PriceDelta() int64 {
	var total int64
	for _, selection := range c {
		total += selection.PriceDelta
	}

	return total
}

// Fingerprint is empty for no selection; the column is NOT NULL so that MySQL
// still deduplicates cart lines.
func (c Configuration) Fingerprint() string {
	if len(c) == 0 {
		return ""
	}

	ids := make([]uint64, 0, len(c))
	for _, selection := range c {
		ids = append(ids, selection.OptionID)
	}
	slices.Sort(ids)

	parts := make([]string, 0, len(ids))
	for _, id := range ids {
		parts = append(parts, strconv.FormatUint(id, 10))
	}
	sum := sha256.Sum256([]byte(strings.Join(parts, ",")))

	return hex.EncodeToString(sum[:])
}

// ValidationError carries a message that is safe to show to the shopper.
type ValidationError struct{ Message string }

func (e *ValidationError) Error() string { return e.Message }

func invalid(format string, args ...any) error {
	return &ValidationError{Message: fmt.Sprintf(format, args...)}
}

// Validate rebuilds a selection from the database; client prices are ignored.
func Validate(ctx context.Context, productID uint64, optionIDs []uint64) (Configuration, error) {
	var groups []Group
	err := facades.Orm().WithContext(ctx).Query().
		With("Options", func(q orm.Query) orm.Query { return q.Where("is_active", true).OrderBy("sort_order") }).
		Where("product_id", productID).Where("is_active", true).OrderBy("sort_order").
		Get(&groups)
	if err != nil {
		return nil, err
	}

	active, err := activeLinkedProducts(ctx, groups)
	if err != nil {
		return nil, err
	}

	return build(groups, optionIDs, active)
}

func activeLinkedProducts(ctx context.Context, groups []Group) (map[uint64]bool, error) {
	var ids []any
	for _, group := range groups {
		for _, option := range group.Options {
			if option.LinkedProductID != nil {
				ids = append(ids, *option.LinkedProductID)
			}
		}
	}

	active := map[uint64]bool{}
	if len(ids) == 0 {
		return active, nil
	}

	var rows []struct{ ID uint64 }
	err := facades.Orm().WithContext(ctx).Query().Table("products").Select("id").
		WhereIn("id", ids).Where("status", "active").WhereNull("deleted_at").Get(&rows)
	for _, row := range rows {
		active[row.ID] = true
	}

	return active, err
}

// sellable is false for a bundle whose linked product is no longer sold.
func (o Option) sellable(activeProducts map[uint64]bool) bool {
	return o.LinkedProductID == nil || activeProducts[*o.LinkedProductID]
}

func build(groups []Group, optionIDs []uint64, activeProducts map[uint64]bool) (Configuration, error) {
	type entry struct {
		group  *Group
		option *Option
	}
	byID := map[uint64]entry{}
	for g := range groups {
		for o := range groups[g].Options {
			byID[groups[g].Options[o].ID] = entry{&groups[g], &groups[g].Options[o]}
		}
	}

	counts := map[uint64]int{}
	seen := map[uint64]bool{}
	configuration := Configuration{}

	for _, id := range optionIDs {
		if seen[id] {
			continue
		}
		seen[id] = true

		found, ok := byID[id]
		if !ok {
			return nil, invalid("Add-on option %d does not exist or is not available for this product.", id)
		}
		group, option := found.group, found.option
		if option.ManageAvailability && !option.IsAvailable {
			return nil, invalid("Add-on option %d is currently unavailable.", id)
		}
		if !option.sellable(activeProducts) {
			return nil, invalid("Add-on option %d is currently unavailable.", id)
		}

		counts[group.ID]++
		configuration = append(configuration, Selection{
			GroupID: group.ID, OptionID: option.ID, GroupName: group.Name, OptionLabel: option.Label,
			OptionSku: option.Sku, PriceDelta: option.PriceDelta, LinkedProductID: option.LinkedProductID,
		})
	}

	for _, group := range groups {
		count := counts[group.ID]
		if group.SelectionMode == "single" && count > 1 {
			return nil, invalid("Only one option may be selected for \"%s\".", group.Name)
		}
		if group.SelectionMode == "multiple" {
			if group.MinSelections != nil && count < *group.MinSelections {
				return nil, invalid("At least %d option(s) must be selected for \"%s\".", *group.MinSelections, group.Name)
			}
			if group.MaxSelections != nil && count > *group.MaxSelections {
				return nil, invalid("At most %d option(s) may be selected for \"%s\".", *group.MaxSelections, group.Name)
			}
		}
		if group.IsRequired && count == 0 {
			return nil, invalid("Please select an option for \"%s\".", group.Name)
		}
	}

	return configuration, nil
}

// AtCurrentPrices re-prices stored selections from the database, so the cart shows
// what checkout charges. Every selection is empty while the add-on engine is off.
func AtCurrentPrices(ctx context.Context, stored []Configuration) ([]Configuration, error) {
	if !facades.Config().GetBool("commerce.addons.enabled") {
		return make([]Configuration, len(stored)), nil
	}

	var ids []any
	for _, configuration := range stored {
		for _, selection := range configuration {
			ids = append(ids, selection.OptionID)
		}
	}
	if len(ids) == 0 {
		return stored, nil
	}

	var options []Option
	if err := facades.Orm().WithContext(ctx).Query().WhereIn("id", ids).Get(&options); err != nil {
		return nil, err
	}

	return reprice(stored, options), nil
}

// reprice keeps the stored price of an option that no longer exists; checkout refuses it.
func reprice(stored []Configuration, options []Option) []Configuration {
	prices := make(map[uint64]int64, len(options))
	for _, option := range options {
		prices[option.ID] = option.PriceDelta
	}

	current := make([]Configuration, len(stored))
	for i, configuration := range stored {
		current[i] = slices.Clone(configuration)
		for j, selection := range configuration {
			if price, ok := prices[selection.OptionID]; ok {
				current[i][j].PriceDelta = price
			}
		}
	}

	return current
}

type OptionResource struct {
	ID         uint64 `json:"id"`
	Label      string `json:"label"`
	PriceDelta int64  `json:"price_delta"`
	IsDefault  bool   `json:"is_default"`
}

type GroupResource struct {
	ID            uint64           `json:"id"`
	Name          string           `json:"name"`
	Type          string           `json:"type"`
	SelectionMode string           `json:"selection_mode"`
	IsRequired    bool             `json:"is_required"`
	MinSelections *int             `json:"min_selections"`
	MaxSelections *int             `json:"max_selections"`
	Options       []OptionResource `json:"options"`
}

// ForProduct lists the add-on groups shown on a product page.
func ForProduct(ctx context.Context, productID uint64) ([]GroupResource, error) {
	resources := []GroupResource{}
	if !facades.Config().GetBool("commerce.addons.enabled") {
		return resources, nil
	}

	var groups []Group
	err := facades.Orm().WithContext(ctx).Query().
		With("Options", func(q orm.Query) orm.Query {
			return q.Where("is_active", true).Where("is_available", true).OrderBy("sort_order")
		}).
		Where("product_id", productID).Where("is_active", true).OrderBy("sort_order").
		Get(&groups)
	if err != nil {
		return resources, err
	}

	active, err := activeLinkedProducts(ctx, groups)
	if err != nil {
		return resources, err
	}

	for _, g := range groups {
		options := make([]OptionResource, 0, len(g.Options))
		for _, o := range g.Options {
			if o.sellable(active) {
				options = append(options, OptionResource{ID: o.ID, Label: o.Label, PriceDelta: o.PriceDelta, IsDefault: o.IsDefault})
			}
		}
		resources = append(resources, GroupResource{
			ID: g.ID, Name: g.Name, Type: g.Type, SelectionMode: g.SelectionMode, IsRequired: g.IsRequired,
			MinSelections: g.MinSelections, MaxSelections: g.MaxSelections, Options: options,
		})
	}

	return resources, nil
}
