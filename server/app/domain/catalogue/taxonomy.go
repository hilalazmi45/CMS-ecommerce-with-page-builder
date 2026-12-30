package catalogue

import (
	"context"

	"github.com/goravel/framework/contracts/database/orm"
	"github.com/goravel/framework/facades"

	"visual-commerce/app/domain/activity"
	"visual-commerce/app/support"
)

func transaction(ctx context.Context, work func(orm.Query) error) error {
	return facades.Orm().WithContext(ctx).Transaction(work)
}

func AllCategories(ctx context.Context) ([]Category, error) {
	categories := []Category{}
	err := query(ctx).With("Parent").OrderBy("name").OrderBy("id").Get(&categories)

	return categories, err
}

func FindCategory(ctx context.Context, ulid string) (*Category, error) {
	var category Category
	err := query(ctx).Where("ulid", ulid).FirstOrFail(&category)

	return &category, support.Found(err)
}

// SaveCategory creates the category when it is new.
func SaveCategory(ctx context.Context, source activity.Source, category *Category, columns map[string]any) error {
	change := activity.Change{Module: module, Action: "category_created", EntityType: categoryClass}
	if category.ID != 0 {
		change.Action, change.Old = "category_updated", *category
	} else {
		category.Ulid = support.NewULID()
	}

	return transaction(ctx, func(tx orm.Query) error {
		if err := support.SaveRow(tx, "product_categories", category.ID, category.Ulid, columns); err != nil {
			return err
		}
		if err := tx.Where("ulid", category.Ulid).FirstOrFail(category); err != nil {
			return err
		}
		change.EntityID, change.New = category.ID, category

		return activity.Log(tx, source, change)
	})
}

func DeleteCategory(ctx context.Context, source activity.Source, category *Category) error {
	return transaction(ctx, func(tx orm.Query) error {
		if _, err := tx.Where("id", category.ID).Delete(&Category{}); err != nil {
			return err
		}

		return activity.Log(tx, source, activity.Change{
			Module: module, Action: "category_deleted", EntityType: categoryClass, EntityID: category.ID, Old: category,
		})
	})
}

func BrandsByName(ctx context.Context) orm.Query { return query(ctx).OrderBy("name").OrderBy("id") }

func FindBrand(ctx context.Context, ulid string) (*Brand, error) {
	var brand Brand
	err := query(ctx).Where("ulid", ulid).FirstOrFail(&brand)

	return &brand, support.Found(err)
}

// SaveBrand creates the brand when it is new.
func SaveBrand(ctx context.Context, source activity.Source, brand *Brand, columns map[string]any) error {
	change := activity.Change{Module: module, Action: "brand_created", EntityType: brandClass}
	if brand.ID != 0 {
		change.Action, change.Old = "brand_updated", *brand
	} else {
		brand.Ulid = support.NewULID()
	}

	return transaction(ctx, func(tx orm.Query) error {
		if err := support.SaveRow(tx, "product_brands", brand.ID, brand.Ulid, columns); err != nil {
			return err
		}
		if err := tx.Where("ulid", brand.Ulid).FirstOrFail(brand); err != nil {
			return err
		}
		change.EntityID, change.New = brand.ID, brand

		return activity.Log(tx, source, change)
	})
}

func DeleteBrand(ctx context.Context, source activity.Source, brand *Brand) error {
	return transaction(ctx, func(tx orm.Query) error {
		if _, err := tx.Where("id", brand.ID).Delete(&Brand{}); err != nil {
			return err
		}

		return activity.Log(tx, source, activity.Change{
			Module: module, Action: "brand_deleted", EntityType: brandClass, EntityID: brand.ID, Old: brand,
		})
	})
}

type Option struct {
	ID   uint64 `json:"id"`
	Name string `json:"name"`
}

// BrandOptions lists the brands a product can have.
func BrandOptions(ctx context.Context) ([]Option, error) {
	options := []Option{}
	err := query(ctx).Table("product_brands").Select("id", "name").Where("is_active", true).
		OrderBy("name").OrderBy("id").Get(&options)

	return options, err
}

func Attributes(ctx context.Context) ([]Attribute, error) {
	attributes := []Attribute{}
	err := query(ctx).With("Values", func(q orm.Query) orm.Query { return q.OrderBy("sort_order").OrderBy("id") }).
		OrderBy("name").OrderBy("id").Get(&attributes)
	for i := range attributes {
		attributes[i].Values = support.List(attributes[i].Values)
	}

	return attributes, err
}
