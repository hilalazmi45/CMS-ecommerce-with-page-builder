package tests

import (
	"net/http"
	"sync"
	"testing"

	"github.com/goravel/framework/facades"

	"visual-commerce/app/domain/cart"
	"visual-commerce/app/domain/catalogue"
	"visual-commerce/app/domain/customers"
	"visual-commerce/app/domain/identity"
	"visual-commerce/app/support"
)

func (c *client) addToCart(product *catalogue.Product, quantity int) *response {
	c.t.Helper()
	return c.post("/cart/add", map[string]any{"product_id": product.ID, "quantity": quantity})
}

func (c *client) cart() (summary struct {
	ItemCount int `json:"item_count"`
	Items     []struct{ Quantity int }
}) {
	c.t.Helper()
	c.get(c.home).prop(c.t, "cart", &summary)

	return summary
}

func TestGuestCartMovesToTheUser(t *testing.T) {
	fresh(t)
	user, shirt, mug := newUser(t), newProduct(t, 5), newProduct(t, 5)

	first := signedIn(t, user)
	first.addToCart(shirt, 2)
	equal(t, "items of the user", first.cart().ItemCount, 2)

	guest := newClient(t)
	guest.addToCart(shirt, 4)
	guest.addToCart(mug, 1)
	equal(t, "items of the guest", guest.cart().ItemCount, 5)

	guest.signIn(user.Email, password)
	guest.home = "/dashboard"
	summary := guest.cart()
	equal(t, "lines", len(summary.Items), 2)
	// 2 + 4 shirts are capped to the 5 in stock.
	equal(t, "items", summary.ItemCount, 6)
	equal(t, "carts", count(t, "carts", "1 = 1"), 1)
	equal(t, "items on the other device", first.cart().ItemCount, 6)

	guest.post("/logout", nil)
	guest.home = "/login"
	equal(t, "items after signing out", guest.cart().ItemCount, 0)
}

func TestGuestCartIsMergedOnce(t *testing.T) {
	fresh(t)
	user, product := newUser(t), newProduct(t, 100)
	guest := newClient(t)
	guest.addToCart(product, 3)

	var wait sync.WaitGroup
	for range 5 {
		copied := newClient(t)
		copied.setCookie(sessionCookie, guest.cookie(sessionCookie))
		copied.setCookie("XSRF-TOKEN", guest.cookie("XSRF-TOKEN"))
		wait.Go(func() { copied.signIn(user.Email, password) })
	}
	wait.Wait()

	c := signedIn(t, user)
	equal(t, "items", c.cart().ItemCount, 3)
}

func TestBuyNowInProgressMovesToTheUser(t *testing.T) {
	fresh(t)
	user, product := newUser(t), newProduct(t, 5)
	token := support.NewULID()
	newExpressCart(t, cart.Cart{UserID: &user.ID}, product)
	newExpressCart(t, cart.Cart{SessionID: &token}, product)

	check(t, cart.ClaimGuestCarts(t.Context(), user.ID, "", token))
	equal(t, "express carts", count(t, "carts", "type = 'express'"), 1)
	equal(t, "express carts of the user", count(t, "carts", "user_id = ? AND session_id IS NULL", user.ID), 1)
}

func newExpressCart(t *testing.T, express cart.Cart, product *catalogue.Product) {
	t.Helper()
	express.Ulid, express.Type = support.NewULID(), "express"
	check(t, facades.Orm().Query().Create(&express))
	check(t, facades.Orm().Query().Omit("Product", "Variation").Create(&cart.Item{CartID: express.ID, ProductID: product.ID, Quantity: 1}))
}

func TestCartMessages(t *testing.T) {
	fresh(t)
	product := newProduct(t, 5)

	tests := []struct {
		name string
		form map[string]any
		want map[string]string
	}{
		{"unknown product", map[string]any{"product_id": 999999, "quantity": 1}, map[string]string{"product_id": "The selected product id is invalid."}},
		{"no quantity", map[string]any{"product_id": product.ID}, map[string]string{"quantity": "The quantity field is required."}},
		{"every duplicate option", map[string]any{"product_id": product.ID, "quantity": 1, "addon_option_ids": []int{7, 7}}, map[string]string{
			"addon_option_ids.0": "The addon_option_ids.0 field has a duplicate value.",
			"addon_option_ids.1": "The addon_option_ids.1 field has a duplicate value.",
		}},
		{"no item is checked in a list that is too long", map[string]any{"product_id": product.ID, "quantity": 1, "addon_option_ids": make([]int, 51)}, map[string]string{
			"addon_option_ids": "The addon option ids field must not have more than 50 items.",
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			c := newClient(t)
			c.post("/cart/add", test.form).redirectsTo(t, "/previous")
			messages := c.errors()
			equal(t, "messages", len(messages), len(test.want))
			for field, want := range test.want {
				equal(t, field, messages[field], want)
			}
		})
	}
}

func TestWishlistIsShared(t *testing.T) {
	fresh(t)
	user, product := newUser(t), newProduct(t, 1)
	newProduct(t, 1)
	check(t, facades.Orm().Query().Create(&customers.Wishlist{UserID: user.ID, ProductID: product.ID, CreatedAt: support.Now()}))

	var wishlist struct {
		Count      int
		ProductIDs []uint64 `json:"product_ids"`
	}
	result := signedIn(t, user).get("/product/" + product.Slug)
	result.hasStatus(t, http.StatusOK)
	result.prop(t, "wishlist", &wishlist)
	equal(t, "count", wishlist.Count, 1)
	equal(t, "product", wishlist.ProductIDs[0], product.ID)

	var auth identity.AuthResource
	result.prop(t, "auth", &auth)
	equal(t, "user", auth.User.Email, user.Email)
}

func TestProductsWithoutAPriceAreNotSold(t *testing.T) {
	fresh(t)
	product := newProduct(t, 5)
	c := newClient(t)
	set := func(regular, sale any) {
		change(t, "products", product.ID, map[string]any{"regular_price": regular, "sale_price": sale})
	}

	set(nil, nil)
	c.addToCart(product, 1).redirectsTo(t, "/previous")
	equal(t, "message", c.flash().Error, "Product is not available for purchase.")
	equal(t, "items without a price", c.cart().ItemCount, 0)

	// A price of zero that somebody typed is a gift, and a sale price is a price.
	for i, prices := range [][2]any{{1000, nil}, {nil, 900}, {0, nil}} {
		set(prices[0], prices[1])
		c.addToCart(product, 1).redirectsTo(t, "/previous")
		equal(t, "items with a price", c.cart().ItemCount, i+1)
	}

	// The price of a variable product is that of the chosen variation.
	set(nil, nil)
	change(t, "products", product.ID, map[string]any{"type": "variable"})
	size := catalogue.Variation{
		Ulid: support.NewULID(), ProductID: product.ID, RegularPrice: 500, StockStatus: "instock", Backorders: "no", IsActive: true,
	}
	check(t, facades.Orm().Query().Omit("Image").Create(&size))
	buyer := newClient(t)
	buyer.post("/cart/add", map[string]any{"product_id": product.ID, "variation_id": size.ID, "quantity": 1})
	equal(t, "variations", buyer.cart().ItemCount, 1)
}
