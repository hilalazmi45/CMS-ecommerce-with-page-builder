package catalogue

import (
	"strings"

	"gorm.io/gorm"

	"visual-commerce/app/support"
)

type Media struct {
	ID         uint64         `json:"id"`
	Ulid       string         `json:"ulid"`
	Disk       string         `json:"disk"`
	Path       string         `json:"path"`
	FileName   string         `json:"file_name"`
	MimeType   string         `json:"mime_type"`
	Extension  string         `json:"extension"`
	Size       uint64         `json:"size"`
	Width      *uint          `json:"width"`
	Height     *uint          `json:"height"`
	Srcset     support.JSON   `json:"srcset"`
	Alt        *string        `json:"alt"`
	Title      *string        `json:"title"`
	Collection *string        `json:"collection"`
	UploadedBy *uint64        `json:"uploaded_by"`
	CreatedAt  support.Time   `json:"created_at"`
	UpdatedAt  support.Time   `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `json:"deleted_at"`
}

func (Media) TableName() string { return "media" }

// URL returns remote paths unchanged and maps local ones to the public disk.
func (m *Media) URL(appURL string) string {
	if strings.HasPrefix(m.Path, "http://") || strings.HasPrefix(m.Path, "https://") {
		return m.Path
	}

	return strings.TrimRight(appURL, "/") + "/storage/" + strings.TrimLeft(m.Path, "/")
}

type Brand struct {
	ID             uint64       `json:"id"`
	Ulid           string       `json:"ulid"`
	Name           string       `json:"name"`
	Slug           string       `json:"slug"`
	Description    *string      `json:"description"`
	LogoID         *uint64      `json:"logo_id"`
	IsActive       bool         `json:"is_active"`
	BuilderContent support.JSON `json:"builder_content"`
	CreatedAt      support.Time `json:"created_at"`
	UpdatedAt      support.Time `json:"updated_at"`
}

func (Brand) TableName() string { return "product_brands" }

type Category struct {
	ID             uint64       `json:"id"`
	Ulid           string       `json:"ulid"`
	Name           string       `json:"name"`
	Slug           string       `json:"slug"`
	Description    *string      `json:"description"`
	ParentID       *uint64      `json:"parent_id"`
	ImageID        *uint64      `json:"image_id"`
	SortOrder      uint         `json:"sort_order"`
	IsActive       bool         `json:"is_active"`
	BuilderContent support.JSON `json:"builder_content"`
	CreatedAt      support.Time `json:"created_at"`
	UpdatedAt      support.Time `json:"updated_at"`
}

func (Category) TableName() string { return "product_categories" }

type ProductImage struct {
	ID         uint64
	ProductID  uint64
	MediaID    uint64
	SortOrder  uint
	IsFeatured bool
	Media      *Media `gorm:"foreignKey:MediaID"`
}

func (ProductImage) TableName() string { return "product_images" }

type Variation struct {
	ID               uint64       `json:"id"`
	Ulid             string       `json:"ulid"`
	ProductID        uint64       `json:"product_id"`
	Sku              *string      `json:"sku"`
	RegularPrice     int64        `json:"regular_price"`
	SalePrice        *int64       `json:"sale_price"`
	SaleStartsAt     *string      `json:"sale_starts_at"`
	SaleEndsAt       *string      `json:"sale_ends_at"`
	Weight           *string      `json:"weight"`
	Length           *string      `json:"length"`
	Width            *string      `json:"width"`
	Height           *string      `json:"height"`
	ManageStock      bool         `json:"manage_stock"`
	StockQuantity    *int64       `json:"stock_quantity"`
	ReservedQuantity int64        `json:"reserved_quantity"`
	StockStatus      string       `json:"stock_status"`
	Backorders       string       `json:"backorders"`
	AttributeValues  support.JSON `json:"attribute_values"`
	ImageID          *uint64      `json:"image_id"`
	IsActive         bool         `json:"is_active"`
	SortOrder        uint         `json:"sort_order"`
	CreatedAt        support.Time `json:"created_at"`
	UpdatedAt        support.Time `json:"updated_at"`
	Image            *Media       `gorm:"foreignKey:ImageID" json:"image"`
}

func (Variation) TableName() string { return "product_variations" }

func (v *Variation) InStock() bool {
	return !v.ManageStock || (v.StockQuantity != nil && *v.StockQuantity > 0)
}

type Product struct {
	ID               uint64
	Ulid             string
	Name             string
	Slug             string
	Sku              *string
	Type             string
	Status           string
	Description      *string
	ShortDescription *string
	RegularPrice     *int64
	SalePrice        *int64
	SaleStartsAt     *string
	SaleEndsAt       *string
	TaxStatus        string
	TaxClass         string
	Weight           *string
	Length           *string
	Width            *string
	Height           *string
	IsVirtual        bool
	IsDownloadable   bool
	IsFeatured       bool
	Visibility       string
	ManageStock      bool
	StockQuantity    *int64
	ReservedQuantity int64
	StockStatus      string
	Backorders       string
	LowStockAmount   *int64
	SoldIndividually int
	BrandID          *uint64
	CreatedBy        *uint64
	SortOrder        uint
	MetaTitle        *string
	MetaDescription  *string
	OgImageID        *uint64
	CreatedAt        support.Time
	UpdatedAt        support.Time
	DeletedAt        gorm.DeletedAt

	Brand      *Brand         `gorm:"foreignKey:BrandID"`
	Categories []Category     `gorm:"many2many:product_category_product;joinForeignKey:product_id;joinReferences:product_category_id"`
	Images     []ProductImage `gorm:"foreignKey:ProductID"`
	Variations []Variation    `gorm:"foreignKey:ProductID"`
	OgImage    *Media         `gorm:"foreignKey:OgImageID"`
}

func (Product) TableName() string { return "products" }

// IsOnSale matches PHP, which reads sale-window attributes that have no column
// and so never applies the window.
func (p *Product) IsOnSale() bool {
	if p.Type == "variable" {
		for i := range p.Variations {
			if p.Variations[i].SalePrice != nil {
				return true
			}
		}
		return false
	}

	return p.SalePrice != nil
}

// UnitPrice is the price in sen charged for the product or its variation.
func (p *Product) UnitPrice(v *Variation) int64 {
	if v != nil {
		if v.SalePrice != nil {
			return *v.SalePrice
		}
		return v.RegularPrice
	}

	if p.Type != "variable" && p.SalePrice != nil {
		return *p.SalePrice
	}
	if p.RegularPrice != nil {
		return *p.RegularPrice
	}

	return 0
}

type Review struct {
	ID                 uint64
	Ulid               string
	ProductID          uint64
	UserID             *uint64
	AuthorName         string
	Rating             int
	Title              *string
	Body               string
	IsApproved         bool
	IsVerifiedPurchase bool
	CreatedAt          support.Time
	UpdatedAt          support.Time
}

func (Review) TableName() string { return "product_reviews" }

type Attribute struct {
	ID        uint64
	Ulid      string
	Name      string
	Slug      string
	Type      string
	IsGlobal  bool
	SortOrder uint
	CreatedAt support.Time
	UpdatedAt support.Time
}

func (Attribute) TableName() string { return "product_attributes" }

type AttributeValue struct {
	ID          uint64
	AttributeID uint64
	Value       string
	Slug        string
	ColorHex    *string
	SortOrder   uint
}

func (AttributeValue) TableName() string { return "product_attribute_values" }
