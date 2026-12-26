package promotions

import (
	"visual-commerce/app/support"
)

type Coupon struct {
	ID               uint64
	Ulid             string
	Code             string
	Type             string
	Amount           int64
	MinSpend         *int64
	MaxSpend         *int64
	UsageLimit       *uint
	UsageCount       uint
	PerCustomerLimit *uint
	IndividualUse    bool
	ExcludeSaleItems bool
	AllowedEmails    support.JSON
	ExpiresAt        support.Time
	IsActive         bool
	CreatedBy        *uint64
	CreatedAt        support.Time
	UpdatedAt        support.Time
}

func (Coupon) TableName() string { return "coupons" }

type CouponUsage struct {
	ID             uint64
	CouponID       uint64
	OrderID        uint64
	UserID         *uint64
	DiscountAmount int64
	UsedAt         support.Time
}

func (CouponUsage) TableName() string { return "coupon_usages" }

type ProductRestriction struct {
	CouponID   uint64
	ProductID  uint64
	IsExcluded bool
}

func (ProductRestriction) TableName() string { return "coupon_product_restrictions" }

type CategoryRestriction struct {
	CouponID          uint64
	ProductCategoryID uint64
	IsExcluded        bool
}

func (CategoryRestriction) TableName() string { return "coupon_category_restrictions" }
