package cart

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"time"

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
	CreatedAt        support.Time
	UpdatedAt        support.Time
	Product          *catalogue.Product   `gorm:"foreignKey:ProductID"`
	Variation        *catalogue.Variation `gorm:"foreignKey:VariationID"`
}

func (Item) TableName() string { return "cart_items" }

func query(ctx context.Context) orm.Query { return facades.Orm().WithContext(ctx).Query() }

// ForGuest finds the standard cart of a guest session, creating it on request.
func ForGuest(ctx context.Context, token string, create bool) (*Cart, error) {
	if token == "" {
		return nil, nil
	}

	var cart Cart
	err := query(ctx).Where("session_id", token).Where("type", "standard").FirstOrFail(&cart)
	if err == nil {
		return &cart, nil
	}
	if !errors.Is(err, frameworkerrors.OrmRecordNotFound) {
		return nil, err
	}
	if !create {
		return nil, nil
	}

	cart = Cart{Ulid: support.NewULID(), SessionID: &token, Type: "standard"}

	return &cart, query(ctx).Create(&cart)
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

	configuration := addons.Configuration{}
	if facades.Config().GetBool("commerce.addons.enabled") {
		var err error
		if configuration, err = addons.Validate(ctx, product.ID, input.OptionIDs); err != nil {
			return err
		}
	}

	line := query(ctx).Where("cart_id", cart.ID).Where("product_id", product.ID).
		Where("addon_fingerprint", configuration.Fingerprint())
	if variation != nil {
		line = line.Where("variation_id", variation.ID)
	} else {
		line = line.WhereNull("variation_id")
	}

	var existing []Item
	if err := line.Limit(1).Get(&existing); err != nil {
		return err
	}

	quantity := input.Quantity
	if len(existing) > 0 {
		quantity += existing[0].Quantity
	}
	if !purchasable(&product, variation, quantity) {
		return ErrInsufficientStock
	}

	if len(existing) > 0 {
		_, err := query(ctx).Model(&Item{}).Where("id", existing[0].ID).Update(map[string]any{
			"quantity": quantity, "updated_at": time.Now().UTC(),
		})
		return err
	}

	snapshot, err := facades.App().GetJson().Marshal(configuration)
	if err != nil {
		return err
	}

	item := Item{
		CartID: cart.ID, ProductID: product.ID, Quantity: quantity, AddonConfig: snapshot,
		AddonFingerprint: configuration.Fingerprint(), AddonPriceDelta: configuration.PriceDelta(),
	}
	if variation != nil {
		item.VariationID = &variation.ID
	}

	return query(ctx).Omit("Product", "Variation").Create(&item)
}

func notAvailable(err error, message string) error {
	if errors.Is(err, frameworkerrors.OrmRecordNotFound) {
		return &Error{message}
	}

	return err
}

func purchasable(p *catalogue.Product, v *catalogue.Variation, quantity int64) bool {
	managed, backorders, onHand, reserved := p.ManageStock, p.Backorders, p.StockQuantity, p.ReservedQuantity
	if v != nil {
		managed, backorders, onHand, reserved = v.ManageStock, v.Backorders, v.StockQuantity, v.ReservedQuantity
	}
	if !managed || backorders != "no" {
		return true
	}

	var available int64
	if onHand != nil {
		available = *onHand
	}

	return available-reserved >= quantity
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
