package orders

import (
	"gorm.io/gorm"

	"visual-commerce/app/support"
)

type Order struct {
	ID               uint64
	Ulid             string
	OrderNumber      string
	UserID           *uint64
	Status           string
	PaymentStatus    string
	PaymentMethod    *string
	PaymentReference *string
	Currency         string
	Subtotal         int64
	DiscountTotal    int64
	ShippingTotal    int64
	TaxTotal         int64
	Total            int64
	AmountRefunded   int64
	CouponCode       *string
	ShippingMethod   *string
	CustomerNote     *string
	AdminNote        *string
	IPAddress        *string
	CreatedAt        support.Time
	UpdatedAt        support.Time
	DeletedAt        gorm.DeletedAt
}

func (Order) TableName() string { return "orders" }

type OrderItem struct {
	ID              uint64
	OrderID         uint64
	ProductID       *uint64
	VariationID     *uint64
	Name            string
	Sku             *string
	Quantity        uint
	UnitPrice       int64
	Subtotal        int64
	Discount        int64
	Tax             int64
	Total           int64
	Meta            support.JSON
	AddonConfig     support.JSON
	AddonPriceDelta int64
}

func (OrderItem) TableName() string { return "order_items" }

type OrderAddress struct {
	ID        uint64
	OrderID   uint64
	Type      string
	FirstName string
	LastName  string
	Company   *string
	Address1  string  `gorm:"column:address_1"`
	Address2  *string `gorm:"column:address_2"`
	City      string
	State     *string
	Postcode  *string
	Country   string
	Phone     *string
	Email     *string
}

func (OrderAddress) TableName() string { return "order_addresses" }

type StatusHistory struct {
	ID             uint64
	OrderID        uint64
	FromStatus     *string
	ToStatus       string
	Note           *string
	IsCustomerNote bool
	CreatedBy      *uint64
	CreatedAt      support.Time
}

func (StatusHistory) TableName() string { return "order_status_history" }

type OrderPickup struct {
	ID               uint64
	OrderID          uint64
	PickupLocationID uint64
	CreatedAt        support.Time
}

func (OrderPickup) TableName() string { return "order_pickups" }

type TaxRate struct {
	ID         uint64
	Name       string
	Country    *string
	State      *string
	Postcode   *string
	Rate       string // decimal(5,4)
	IsCompound bool
	Priority   uint
	CreatedAt  support.Time
	UpdatedAt  support.Time
}

func (TaxRate) TableName() string { return "tax_rates" }
