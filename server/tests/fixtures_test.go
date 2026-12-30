package tests

import (
	"encoding/json"
	"fmt"
	"reflect"
	"sync/atomic"
	"testing"

	"github.com/goravel/framework/facades"

	"visual-commerce/app/domain/catalogue"
	"visual-commerce/app/domain/cms"
	"visual-commerce/app/domain/identity"
	"visual-commerce/app/domain/pagebuilder"
	"visual-commerce/app/support"
)

const password = "a good password"

var made atomic.Uint32

// newUser creates an active user who holds the given roles.
func newUser(t *testing.T, roles ...string) *identity.User {
	t.Helper()
	user, err := identity.CreateUser(facades.Orm().Query(), identity.NewUser{
		Name: fmt.Sprintf("User %03d", made.Add(1)), Email: fmt.Sprintf("user%03d@example.test", made.Load()),
		Password: password, IsActive: true,
	})
	check(t, err)

	ids := make([]uint64, 0, len(roles))
	for _, slug := range roles {
		ids = append(ids, roleID(t, slug))
	}
	check(t, identity.SyncRoles(facades.Orm().Query(), user.ID, ids))

	return user
}

func roleID(t *testing.T, slug string) uint64 {
	t.Helper()
	var role identity.Role
	check(t, facades.Orm().Query().Where("slug", slug).FirstOrFail(&role))

	return role.ID
}

// newRole creates a custom role with exactly these permissions.
func newRole(t *testing.T, slug string, level uint, permissions ...string) *identity.Role {
	t.Helper()
	role := &identity.Role{Ulid: support.NewULID(), Name: slug, Slug: slug, Level: level, IsCustomRole: true}
	check(t, facades.Orm().Query().Omit("Permissions").Create(role))
	check(t, identity.SyncPermissions(facades.Orm().Query(), role.ID, permissionIDs(t, permissions...)))

	return role
}

func permissionIDs(t *testing.T, codes ...string) []uint64 {
	t.Helper()
	ids := []uint64{}
	if len(codes) == 0 {
		return ids
	}
	check(t, facades.Orm().Query().Model(&identity.Permission{}).WhereIn("code", support.Anys(codes)).Pluck("id", &ids))
	equal(t, "known permissions", len(ids), len(codes))

	return ids
}

func signedIn(t *testing.T, user *identity.User) *client {
	t.Helper()
	c := newClient(t)
	c.signIn(user.Email, password).redirectsTo(t, "/dashboard")
	c.home = "/dashboard"

	return c
}

func reload(t *testing.T, user *identity.User) *identity.User {
	t.Helper()
	current, err := identity.FindUser(t.Context(), "id", user.ID)
	check(t, err)

	return current
}

func newProduct(t *testing.T, stock int64) *catalogue.Product {
	t.Helper()
	number, price := made.Add(1), int64(1000)
	product := &catalogue.Product{
		Ulid: support.NewULID(), Name: fmt.Sprintf("Product %03d", number), Slug: fmt.Sprintf("product-%03d", number),
		Type: "simple", Status: "active", RegularPrice: &price, ManageStock: true, StockQuantity: &stock, Backorders: "no",
	}
	check(t, facades.Orm().Query().Omit("Images", "Variations", "Brand", "Categories").Create(product))

	return product
}

// content is a page with one text.
func content(text string) support.JSON {
	encoded, _ := json.Marshal(text)
	return support.JSON(`{"schemaVersion":1,"components":[{"id":"one","type":"text","version":1,"settings":{"text":` + string(encoded) +
		`},"styles":{"desktop":{"color":"red"},"tablet":[],"mobile":[]}}]}`)
}

func newCategory(t *testing.T, slug string, own support.JSON) *catalogue.Category {
	t.Helper()
	category := &catalogue.Category{Ulid: support.NewULID(), Name: slug, Slug: slug, IsActive: true, BuilderContent: own}
	check(t, facades.Orm().Query().Omit("Image", "Parent").Create(category))

	return category
}

func newBrand(t *testing.T, slug string, own support.JSON) *catalogue.Brand {
	t.Helper()
	brand := &catalogue.Brand{Ulid: support.NewULID(), Name: slug, Slug: slug, IsActive: true, BuilderContent: own}
	check(t, facades.Orm().Query().Omit("Logo").Create(brand))

	return brand
}

func newCmsPage(t *testing.T, slug, status string, own support.JSON) *cms.Page {
	t.Helper()
	page := &cms.Page{Ulid: support.NewULID(), Title: slug, Slug: slug, Status: status, Template: "default", BuilderContent: own}
	check(t, facades.Orm().Query().Omit("Creator").Create(page))

	return page
}

func newTheme(t *testing.T, kind string, own support.JSON, conditions string) *pagebuilder.Template {
	t.Helper()
	template := &pagebuilder.Template{
		Ulid: support.NewULID(), Name: kind + " " + conditions, Type: kind, Content: own, Conditions: support.JSON(conditions), IsActive: true,
	}
	check(t, facades.Orm().Query().Create(template))

	return template
}

func addToCategory(t *testing.T, product *catalogue.Product, category *catalogue.Category) {
	t.Helper()
	check(t, support.SyncLinks(
		facades.Orm().Query(), "product_category_product", "product_id", product.ID, "product_category_id", []uint64{category.ID},
	))
}

// sameJSON ignores spaces and the order of names, which MySQL changes.
func sameJSON(t *testing.T, what string, got []byte, want string) {
	t.Helper()
	var a, b any
	check(t, json.Unmarshal(got, &a))
	check(t, json.Unmarshal([]byte(want), &b))
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("%s = %s; want %s", what, got, want)
	}
}
