package seeders

import (
	_ "embed"
	"encoding/json"

	"github.com/goravel/framework/contracts/database/orm"
	"github.com/goravel/framework/facades"

	"visual-commerce/app/domain/catalogue"
	"visual-commerce/app/domain/cms"
	"visual-commerce/app/domain/media"
	"visual-commerce/app/domain/pagebuilder"
	"visual-commerce/app/support"
)

//go:embed storefront_demo.json
var storefrontDemo []byte

type demoProduct struct {
	Slug             string  `json:"slug"`
	Name             string  `json:"name"`
	Sku              string  `json:"sku"`
	Type             string  `json:"type"`
	Status           string  `json:"status"`
	RegularPrice     int64   `json:"regular_price"`
	SalePrice        *int64  `json:"sale_price"`
	IsFeatured       bool    `json:"is_featured"`
	StockStatus      string  `json:"stock_status"`
	Brand            string  `json:"brand"`
	Category         string  `json:"category"`
	ImageURL         string  `json:"image_url"`
	ShortDescription *string `json:"short_description"`
}

type demoData struct {
	Brands []struct {
		Slug        string `json:"slug"`
		Name        string `json:"name"`
		Description string `json:"description"`
	} `json:"brands"`
	Categories []struct {
		Slug      string `json:"slug"`
		Name      string `json:"name"`
		SortOrder uint   `json:"sort_order"`
	} `json:"categories"`
	Products  []demoProduct `json:"products"`
	Templates []struct {
		Type    string       `json:"type"`
		Name    string       `json:"name"`
		Content support.JSON `json:"content"`
	} `json:"templates"`
	Pages []struct {
		Slug            string       `json:"slug"`
		Title           string       `json:"title"`
		Status          string       `json:"status"`
		Template        string       `json:"template"`
		MetaTitle       string       `json:"meta_title"`
		MetaDescription string       `json:"meta_description"`
		BuilderContent  support.JSON `json:"builder_content"`
	} `json:"pages"`
}

// StorefrontDemo adds the demo shop. Its data is an export of what the Laravel
// seeder writes.
type StorefrontDemo struct{}

func (StorefrontDemo) Signature() string { return "StorefrontDemoSeeder" }

func (StorefrontDemo) Run() error {
	var data demoData
	if err := json.Unmarshal(storefrontDemo, &data); err != nil {
		return err
	}

	return facades.Orm().Transaction(func(tx orm.Query) error {
		for _, brand := range data.Brands {
			if err := upsert(tx, &catalogue.Brand{}, true, "slug", brand.Slug, map[string]any{
				"name": brand.Name, "description": brand.Description, "is_active": true,
			}); err != nil {
				return err
			}
		}
		for _, category := range data.Categories {
			if err := upsert(tx, &catalogue.Category{}, true, "slug", category.Slug, map[string]any{
				"name": category.Name, "sort_order": category.SortOrder, "is_active": true,
			}); err != nil {
				return err
			}
		}
		for _, product := range data.Products {
			if err := seedProduct(tx, product); err != nil {
				return err
			}
		}
		for _, template := range data.Templates {
			of := tx.Where("type", template.Type)
			if err := upsert(of, &pagebuilder.Template{}, true, "name", template.Name, map[string]any{
				"type": template.Type, "content": template.Content, "is_active": true,
			}); err != nil {
				return err
			}
		}
		for _, page := range data.Pages {
			if err := upsert(tx, &cms.Page{}, true, "slug", page.Slug, map[string]any{
				"title": page.Title, "status": page.Status, "template": page.Template,
				"meta_title": page.MetaTitle, "meta_description": page.MetaDescription,
				"builder_content": page.BuilderContent,
			}); err != nil {
				return err
			}
		}

		return nil
	})
}

func seedProduct(tx orm.Query, data demoProduct) error {
	brandID, err := idOf(tx, "product_brands", "slug", data.Brand)
	if err != nil {
		return err
	}
	categoryID, err := idOf(tx, "product_categories", "slug", data.Category)
	if err != nil {
		return err
	}

	if err := upsert(tx, &catalogue.Product{}, true, "slug", data.Slug, map[string]any{
		"name": data.Name, "sku": data.Sku, "type": data.Type, "status": data.Status,
		"regular_price": data.RegularPrice, "sale_price": data.SalePrice, "is_featured": data.IsFeatured,
		"stock_status": data.StockStatus, "brand_id": brandID, "short_description": data.ShortDescription,
	}); err != nil {
		return err
	}
	productID, err := idOf(tx, "products", "slug", data.Slug)
	if err != nil {
		return err
	}

	linked, err := tx.Table("product_category_product").
		Where("product_id", productID).Where("product_category_id", categoryID).Exists()
	if err != nil {
		return err
	}
	if !linked {
		_, err := tx.Exec("INSERT INTO product_category_product (product_id, product_category_id) VALUES (?, ?)", productID, categoryID)
		if err != nil {
			return err
		}
	}

	return seedImage(tx, productID, data)
}

func seedImage(tx orm.Query, productID uint64, data demoProduct) error {
	var images []catalogue.ProductImage
	err := tx.Where("product_id", productID).OrderByDesc("is_featured").Limit(1).Get(&images)
	if err != nil {
		return err
	}
	if len(images) > 0 {
		_, err := tx.Model(&media.File{}).Where("id", images[0].MediaID).
			Update(map[string]any{"disk": "public", "path": data.ImageURL, "alt": data.Name, "title": data.Name})
		return err
	}

	collection := "products"
	file := media.File{
		Ulid: support.NewULID(), Disk: "public", Path: data.ImageURL, FileName: data.Slug + ".jpg",
		MimeType: "image/jpeg", Extension: "jpg", Alt: &data.Name, Title: &data.Name, Collection: &collection,
	}
	if err := tx.Create(&file); err != nil {
		return err
	}

	return tx.Omit("Media").Create(&catalogue.ProductImage{ProductID: productID, MediaID: file.ID, IsFeatured: true})
}

func idOf(tx orm.Query, table, key, value string) (uint64, error) {
	var row struct{ ID uint64 }
	err := tx.Table(table).Select("id").Where(key, value).FirstOrFail(&row)

	return row.ID, err
}
