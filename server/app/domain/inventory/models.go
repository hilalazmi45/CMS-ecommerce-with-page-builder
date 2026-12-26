package inventory

import (
	"visual-commerce/app/support"
)

type Movement struct {
	ID            uint64
	ProductID     uint64
	VariationID   *uint64
	Type          string
	Quantity      int64
	StockAfter    int64
	ReferenceType *string
	ReferenceID   *uint64
	Note          *string
	CreatedBy     *uint64
	CreatedAt     support.Time
}

func (Movement) TableName() string { return "inventory_movements" }
