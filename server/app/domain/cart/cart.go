package cart

import (
	"context"
	"errors"
	"net/url"
	"strings"

	"github.com/goravel/framework/contracts/database/orm"
	frameworkerrors "github.com/goravel/framework/errors"
	"github.com/goravel/framework/facades"

	"visual-commerce/app/domain/addons"
	"visual-commerce/app/domain/catalogue"
	"visual-commerce/app/domain/pricing"
	"visual-commerce/app/support"
)

var ErrInsufficientStock = errors.New("insufficient stock")

// Error carries a message that is safe to show to the shopper.
type Error struct{ Message string }

func (e *Error) Error() string { return e.Message }

type Cart struct {
	ID         uint64
	Ulid       string
	UserID     *uint64
	SessionID  *string
	Type       string
	CouponCode *string
	ExpiresAt  support.Time
	CreatedAt  support.Time
	UpdatedAt  support.Time
	Items      []Item `gorm:"foreignKey:CartID"`
}

func (Cart) TableName() string { return "carts" }

type Item struct {
	ID               uint64
	CartID           uint64
	ProductID        uint64
	VariationID      *uint64
	Quantity         int64
	AddonConfig      support.JSON
	AddonFingerprint string
	AddonPriceDelta  int64
	Meta             support.JSON
	CreatedAt        support.Time
	UpdatedAt        support.Time
	Product          *catalogue.Product   `gorm:"foreignKey:ProductID"`
	Variation        *catalogue.Variation `gorm:"foreignKey:VariationID"`
}

func (Item) TableName() string { return "cart_items" }

func query(ctx context.Context) orm.Query { return facades.Orm().WithContext(ctx).Query() }

const (
	standard = "standard"
	// express is the single-purchase cart behind Buy Now.
	express = "express"
)

// Owner is the signed-in user, or else the guest who holds the token.
type Owner struct {
	UserID uint64
	Token  string
}

// Find returns the shopper's standard cart, creating it on request.
func Find(ctx context.Context, owner Owner, create bool) (*Cart, error) {
	cart, err := find(query(ctx), standard, owner)
	if cart != nil || err != nil || !create || owner == (Owner{}) {
		return cart, err
	}

	return newCart(query(ctx), owner)
}

func find(tx orm.Query, kind string, owner Owner) (*Cart, error) {
	switch {
	case owner.UserID != 0:
		tx = tx.Where("user_id", owner.UserID)
	case owner.Token != "":
		tx = tx.Where("session_id", owner.Token)
	default:
		return nil, nil
	}

	var carts []Cart
	if err := tx.Where("type", kind).OrderBy("id").Limit(1).Get(&carts); err != nil || len(carts) == 0 {
		return nil, err
	}

	return &carts[0], nil
}

func newCart(tx orm.Query, owner Owner) (*Cart, error) {
	cart := &Cart{Ulid: support.NewULID(), Type: standard}
	if owner.UserID != 0 {
		cart.UserID = &owner.UserID
	} else {
		cart.SessionID = &owner.Token
	}

	return cart, tx.Create(cart)
}

type AddInput struct {
	ProductID   uint64
	VariationID uint64
	Quantity    int64
	OptionIDs   []uint64
}

// Add puts a product in the cart, merging with an identical line.
func Add(ctx context.Context, cart *Cart, input AddInput) error {
	if input.Quantity < 1 {
		return &Error{"Quantity must be at least 1."}
	}

	var product catalogue.Product
	if err := query(ctx).Where("id", input.ProductID).Where("status", "active").FirstOrFail(&product); err != nil {
		return notAvailable(err, "Product is not available for purchase.")
	}

	var variation *catalogue.Variation
	if input.VariationID != 0 {
		variation = &catalogue.Variation{}
		err := query(ctx).Where("id", input.VariationID).Where("product_id", product.ID).
			Where("is_active", true).FirstOrFail(variation)
		if err != nil {
			return notAvailable(err, "Product variation is not available.")
		}
	} else if product.Type == "variable" {
		return &Error{"Please choose a product option first."}
	}
	if !product.HasPrice(variation) {
		return &Error{"Product is not available for purchase."}
	}

	configuration := addons.Configuration{}
	if facades.Config().GetBool("commerce.addons.enabled") {
		var err error
		if configuration, err = addons.Validate(ctx, product.ID, input.OptionIDs); err != nil {
			return err
		}
	}

	var variationID *uint64
	if variation != nil {
		variationID = &variation.ID
	}
	existing, err := sameLine(query(ctx), cart.ID, product.ID, variationID, configuration.Fingerprint())
	if err != nil {
		return err
	}

	quantity := input.Quantity
	if existing != nil {
		quantity += existing.Quantity
	}
	if !purchasable(&product, variation, quantity) {
		return ErrInsufficientStock
	}

	if existing != nil {
		return setQuantity(query(ctx), existing.ID, quantity)
	}

	snapshot, err := facades.App().GetJson().Marshal(configuration)
	if err != nil {
		return err
	}

	item := Item{
		CartID: cart.ID, ProductID: product.ID, VariationID: variationID, Quantity: quantity, AddonConfig: snapshot,
		AddonFingerprint: configuration.Fingerprint(), AddonPriceDelta: configuration.PriceDelta(),
	}

	return query(ctx).Omit("Product", "Variation").Create(&item)
}

// sameLine finds the line that holds exactly this selection.
func sameLine(tx orm.Query, cartID, productID uint64, variationID *uint64, fingerprint string) (*Item, error) {
	tx = tx.Where("cart_id", cartID).Where("product_id", productID).Where("addon_fingerprint", fingerprint)
	if variationID != nil {
		tx = tx.Where("variation_id", *variationID)
	} else {
		tx = tx.WhereNull("variation_id")
	}

	var items []Item
	if err := tx.Limit(1).Get(&items); err != nil || len(items) == 0 {
		return nil, err
	}

	return &items[0], nil
}

func setQuantity(tx orm.Query, itemID uint64, quantity int64) error {
	_, err := tx.Model(&Item{}).Where("id", itemID).Update(map[string]any{
		"quantity": quantity, "updated_at": support.Now(),
	})

	return err
}

func notAvailable(err error, message string) error {
	if errors.Is(err, frameworkerrors.OrmRecordNotFound) {
		return &Error{message}
	}

	return err
}

func purchasable(p *catalogue.Product, v *catalogue.Variation, quantity int64) bool {
	available, limited := stock(p, v)
	return !limited || available >= quantity
}

// stock is what can still be sold; limited is false when any quantity may be.
func stock(p *catalogue.Product, v *catalogue.Variation) (available int64, limited bool) {
	managed, backorders, onHand, reserved := p.ManageStock, p.Backorders, p.StockQuantity, p.ReservedQuantity
	if v != nil {
		managed, backorders, onHand, reserved = v.ManageStock, v.Backorders, v.StockQuantity, v.ReservedQuantity
	}
	if !managed || backorders != "no" {
		return 0, false
	}
	if onHand != nil {
		available = *onHand
	}

	return available - reserved, true
}

type AddonLine struct {
	GroupName   string `json:"group_name"`
	OptionLabel string `json:"option_label"`
	PriceDelta  int64  `json:"price_delta"`
}

type Line struct {
	ID          uint64      `json:"id"`
	ProductID   uint64      `json:"product_id"`
	VariationID *uint64     `json:"variation_id"`
	Name        string      `json:"name"`
	Sku         *string     `json:"sku"`
	Quantity    int64       `json:"quantity"`
	UnitPrice   int64       `json:"unit_price"`
	LineTotal   int64       `json:"line_total"`
	Image       *string     `json:"image"`
	URL         string      `json:"url"`
	Addons      []AddonLine `json:"addons"`
}

type Totals struct {
	Subtotal      int64 `json:"subtotal"`
	DiscountTotal int64 `json:"discount_total"`
	ShippingTotal int64 `json:"shipping_total"`
	TaxTotal      int64 `json:"tax_total"`
	Total         int64 `json:"total"`
}

type Summary struct {
	ID            *string `json:"id"`
	ItemCount     int64   `json:"item_count"`
	Items         []Line  `json:"items"`
	Currency      string  `json:"currency"`
	Totals        Totals  `json:"totals"`
	AppliedCoupon any     `json:"applied_coupon"`
}

var errCouponsNotPorted = errors.New("cart has a coupon, but coupons are not ported to Go yet")

// Summarise prices the cart from the current catalogue.
func Summarise(ctx context.Context, cart *Cart, appURL string) (Summary, error) {
	currency := facades.Config().GetString("commerce.currency")
	summary := Summary{Items: []Line{}, Currency: currency}
	if cart == nil {
		return summary, nil
	}
	summary.ID = &cart.Ulid

	var items []Item
	err := query(ctx).
		With("Product").
		With("Product.Images", func(q orm.Query) orm.Query { return q.OrderBy("sort_order") }).
		With("Product.Images.Media").
		With("Variation").
		Where("cart_id", cart.ID).
		Get(&items)
	if err != nil || len(items) == 0 {
		return summary, err
	}
	if cart.CouponCode != nil {
		return summary, errCouponsNotPorted
	}

	stored := make([]addons.Configuration, len(items))
	for i := range items {
		if err := items[i].AddonConfig.Decode(&stored[i]); err != nil {
			return summary, err
		}
	}
	selections, err := addons.AtCurrentPrices(ctx, stored)
	if err != nil {
		return summary, err
	}

	subtotal, err := pricing.Of(0, currency)
	if err != nil {
		return summary, err
	}

	for i := range items {
		item := &items[i]
		summary.ItemCount += item.Quantity
		if item.Product == nil {
			continue
		}

		unit := pricing.Money{
			Minor:    max(0, item.Product.UnitPrice(item.Variation)+selections[i].PriceDelta()),
			Currency: currency,
		}
		total := unit.Multiply(item.Quantity)
		if subtotal, err = subtotal.Add(total); err != nil {
			return summary, err
		}

		summary.Items = append(summary.Items, lineFor(item, selections[i], unit.Minor, total.Minor, appURL))
	}

	summary.Totals = Totals{Subtotal: subtotal.Minor, Total: subtotal.Minor}

	return summary, nil
}

func lineFor(item *Item, selections addons.Configuration, unit, total int64, appURL string) Line {
	line := Line{
		ID: item.ID, ProductID: item.ProductID, VariationID: item.VariationID,
		Name: item.Product.Name, Sku: item.Product.Sku, Quantity: item.Quantity,
		UnitPrice: unit, LineTotal: total,
		URL:    strings.TrimRight(appURL, "/") + "/product/" + url.PathEscape(item.Product.Slug),
		Addons: make([]AddonLine, 0, len(selections)),
	}
	if item.Variation != nil {
		line.Sku = item.Variation.Sku
	}
	if images := item.Product.Images; len(images) > 0 && images[0].Media != nil {
		image := images[0].Media.URL(appURL)
		line.Image = &image
	}
	for _, s := range selections {
		line.Addons = append(line.Addons, AddonLine{GroupName: s.GroupName, OptionLabel: s.OptionLabel, PriceDelta: s.PriceDelta})
	}

	return line
}
