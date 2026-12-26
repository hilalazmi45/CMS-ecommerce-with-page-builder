package shipping

import (
	"gorm.io/gorm"

	"visual-commerce/app/support"
)

type Zone struct {
	ID        uint64
	Name      string
	Regions   support.JSON
	SortOrder uint
	CreatedAt support.Time
	UpdatedAt support.Time
}

func (Zone) TableName() string { return "shipping_zones" }

type ZoneMethod struct {
	ID         uint64
	ZoneID     uint64
	MethodType string
	Title      string
	Cost       int64
	Conditions support.JSON
	IsActive   bool
	SortOrder  uint
	CreatedAt  support.Time
	UpdatedAt  support.Time
}

func (ZoneMethod) TableName() string { return "shipping_zone_methods" }

type PickupLocation struct {
	ID           uint64
	Name         string
	AddressLine1 string  `gorm:"column:address_line_1"`
	AddressLine2 *string `gorm:"column:address_line_2"`
	City         string
	State        *string
	Postcode     *string
	Country      string
	Phone        *string
	Note         *string
	IsActive     bool
	CreatedAt    support.Time
	UpdatedAt    support.Time
	DeletedAt    gorm.DeletedAt
}

func (PickupLocation) TableName() string { return "pickup_locations" }
