package catalogue

import "visual-commerce/app/support"

type categoryPivot struct {
	ProductID         uint64 `json:"product_id"`
	ProductCategoryID uint64 `json:"product_category_id"`
}

type CategoryResource struct {
	Category
	Pivot categoryPivot `json:"pivot"`
}

type ImageResource struct {
	ID         uint64  `json:"id"`
	ProductID  uint64  `json:"product_id"`
	MediaID    uint64  `json:"media_id"`
	SortOrder  uint    `json:"sort_order"`
	IsFeatured bool    `json:"is_featured"`
	URL        string  `json:"url"`
	Alt        *string `json:"alt"`
	Media      *Media  `json:"media"`
}

// CardResource is the product shape used in grids: base columns, brand, images.
type CardResource struct {
	ID               uint64          `json:"id"`
	Ulid             string          `json:"ulid"`
	Name             string          `json:"name"`
	Slug             string          `json:"slug"`
	Sku              *string         `json:"sku"`
	Type             string          `json:"type"`
	Status           string          `json:"status"`
	Description      *string         `json:"description"`
	ShortDescription *string         `json:"short_description"`
	RegularPrice     *int64          `json:"regular_price"`
	SalePrice        *int64          `json:"sale_price"`
	SaleStartsAt     *string         `json:"sale_starts_at"`
	SaleEndsAt       *string         `json:"sale_ends_at"`
	TaxStatus        string          `json:"tax_status"`
	TaxClass         string          `json:"tax_class"`
	Weight           *string         `json:"weight"`
	Length           *string         `json:"length"`
	Width            *string         `json:"width"`
	Height           *string         `json:"height"`
	IsVirtual        bool            `json:"is_virtual"`
	IsDownloadable   bool            `json:"is_downloadable"`
	IsFeatured       bool            `json:"is_featured"`
	Visibility       string          `json:"visibility"`
	ManageStock      bool            `json:"manage_stock"`
	StockQuantity    *int64          `json:"stock_quantity"`
	ReservedQuantity int64           `json:"reserved_quantity"`
	StockStatus      string          `json:"stock_status"`
	Backorders       string          `json:"backorders"`
	LowStockAmount   *int64          `json:"low_stock_amount"`
	SoldIndividually int             `json:"sold_individually"`
	BrandID          *uint64         `json:"brand_id"`
	CreatedBy        *uint64         `json:"created_by"`
	SortOrder        uint            `json:"sort_order"`
	MetaTitle        *string         `json:"meta_title"`
	MetaDescription  *string         `json:"meta_description"`
	OgImageID        *uint64         `json:"og_image_id"`
	CreatedAt        support.Time    `json:"created_at"`
	UpdatedAt        support.Time    `json:"updated_at"`
	DeletedAt        *string         `json:"deleted_at"`
	Brand            *Brand          `json:"brand"`
	Images           []ImageResource `json:"images"`
}

// DetailResource adds the relations only the product page loads.
type DetailResource struct {
	CardResource
	Categories []CategoryResource `json:"categories"`
	Variations []Variation        `json:"variations"`
	OgImage    *Media             `json:"og_image"`
}

type VariationResource struct {
	ID              uint64       `json:"id"`
	Sku             string       `json:"sku"`
	RegularPrice    int64        `json:"regular_price"`
	SalePrice       *int64       `json:"sale_price"`
	StockStatus     string       `json:"stock_status"`
	ManageStock     bool         `json:"manage_stock"`
	StockQuantity   *int64       `json:"stock_quantity"`
	AttributeValues support.JSON `json:"attribute_values"`
	ImageURL        *string      `json:"image_url"`
}

type ReviewResource struct {
	ID                 uint64  `json:"id"`
	Ulid               string  `json:"ulid"`
	AuthorName         string  `json:"author_name"`
	Rating             int     `json:"rating"`
	Title              *string `json:"title"`
	Body               string  `json:"body"`
	IsVerifiedPurchase bool    `json:"is_verified_purchase"`
	CreatedAt          *string `json:"created_at"`
}

type ReviewSummary struct {
	Average *float64 `json:"average"`
	Count   int64    `json:"count"`
}

// Link is the short category/brand shape used by menus and filters.
type Link struct {
	ID       uint64 `json:"id"`
	Ulid     string `json:"ulid"`
	Name     string `json:"name"`
	Slug     string `json:"slug"`
	IsActive bool   `json:"is_active"`
}

func Card(p *Product, appURL string) CardResource {
	images := make([]ImageResource, 0, len(p.Images))
	for _, image := range p.Images {
		resource := ImageResource{
			ID: image.ID, ProductID: image.ProductID, MediaID: image.MediaID,
			SortOrder: image.SortOrder, IsFeatured: image.IsFeatured, Media: image.Media,
		}
		if image.Media != nil {
			resource.URL = image.Media.URL(appURL)
			resource.Alt = image.Media.Alt
		}
		images = append(images, resource)
	}

	return CardResource{
		ID: p.ID, Ulid: p.Ulid, Name: p.Name, Slug: p.Slug, Sku: p.Sku, Type: p.Type, Status: p.Status,
		Description: p.Description, ShortDescription: p.ShortDescription,
		RegularPrice: p.RegularPrice, SalePrice: p.SalePrice, SaleStartsAt: p.SaleStartsAt, SaleEndsAt: p.SaleEndsAt,
		TaxStatus: p.TaxStatus, TaxClass: p.TaxClass,
		Weight: p.Weight, Length: p.Length, Width: p.Width, Height: p.Height,
		IsVirtual: p.IsVirtual, IsDownloadable: p.IsDownloadable, IsFeatured: p.IsFeatured, Visibility: p.Visibility,
		ManageStock: p.ManageStock, StockQuantity: p.StockQuantity, ReservedQuantity: p.ReservedQuantity,
		StockStatus: p.StockStatus, Backorders: p.Backorders, LowStockAmount: p.LowStockAmount,
		SoldIndividually: p.SoldIndividually, BrandID: p.BrandID, CreatedBy: p.CreatedBy, SortOrder: p.SortOrder,
		MetaTitle: p.MetaTitle, MetaDescription: p.MetaDescription, OgImageID: p.OgImageID,
		CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt, Brand: p.Brand, Images: images,
	}
}

func Cards(products []Product, appURL string) []CardResource {
	cards := make([]CardResource, 0, len(products))
	for i := range products {
		cards = append(cards, Card(&products[i], appURL))
	}

	return cards
}

func Detail(p *Product, appURL string) DetailResource {
	categories := make([]CategoryResource, 0, len(p.Categories))
	for _, category := range p.Categories {
		categories = append(categories, CategoryResource{
			Category: category,
			Pivot:    categoryPivot{ProductID: p.ID, ProductCategoryID: category.ID},
		})
	}

	return DetailResource{
		CardResource: Card(p, appURL),
		Categories:   categories,
		Variations:   support.List(p.Variations),
		OgImage:      p.OgImage,
	}
}

// ActiveVariations is the trimmed variation list the selector uses.
func ActiveVariations(p *Product, appURL string) []VariationResource {
	rows := []VariationResource{}
	for i := range p.Variations {
		v := &p.Variations[i]
		if !v.IsActive {
			continue
		}

		row := VariationResource{
			ID: v.ID, RegularPrice: v.RegularPrice, SalePrice: v.SalePrice, StockStatus: "outofstock",
			ManageStock: v.ManageStock, StockQuantity: v.StockQuantity, AttributeValues: v.AttributeValues,
		}
		if v.Sku != nil {
			row.Sku = *v.Sku
		}
		if v.InStock() {
			row.StockStatus = "instock"
		}
		if len(row.AttributeValues) == 0 {
			row.AttributeValues = support.JSON("[]")
		}
		if v.Image != nil {
			url := v.Image.URL(appURL)
			row.ImageURL = &url
		}
		rows = append(rows, row)
	}

	return rows
}
