package tests

import (
	"fmt"
	"sync/atomic"
	"testing"

	"github.com/goravel/framework/facades"

	"visual-commerce/app/domain/catalogue"
	"visual-commerce/app/domain/identity"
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
	number := made.Add(1)
	product := &catalogue.Product{
		Ulid: support.NewULID(), Name: fmt.Sprintf("Product %03d", number), Slug: fmt.Sprintf("product-%03d", number),
		Type: "simple", Status: "active", ManageStock: true, StockQuantity: &stock, Backorders: "no",
	}
	check(t, facades.Orm().Query().Omit("Images", "Variations", "Brand", "Categories").Create(product))

	return product
}
