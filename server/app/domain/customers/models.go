package customers

import (
	"visual-commerce/app/support"
)

type Address struct {
	ID        uint64
	Ulid      string
	UserID    uint64
	Type      string
	Label     *string
	FirstName string
	LastName  string
	Company   *string
	Address1  string
	Address2  *string
	City      string
	State     *string
	Postcode  *string
	Country   string
	Phone     *string
	IsDefault bool
	CreatedAt support.Time
	UpdatedAt support.Time
}

func (Address) TableName() string { return "customer_addresses" }

type Wishlist struct {
	ID          uint64
	UserID      uint64
	ProductID   uint64
	VariationID *uint64
	CreatedAt   support.Time
}

func (Wishlist) TableName() string { return "wishlists" }
