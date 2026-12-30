package tests

import (
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/goravel/framework/facades"
	"gorm.io/gorm/schema"

	"visual-commerce/app/domain/activity"
	"visual-commerce/app/domain/addons"
	"visual-commerce/app/domain/cart"
	"visual-commerce/app/domain/catalogue"
	"visual-commerce/app/domain/cms"
	"visual-commerce/app/domain/customers"
	"visual-commerce/app/domain/forms"
	"visual-commerce/app/domain/idempotency"
	"visual-commerce/app/domain/identity"
	"visual-commerce/app/domain/inventory"
	"visual-commerce/app/domain/media"
	"visual-commerce/app/domain/orders"
	"visual-commerce/app/domain/pagebuilder"
	"visual-commerce/app/domain/payments"
	"visual-commerce/app/domain/promotions"
	"visual-commerce/app/domain/settings"
	"visual-commerce/app/domain/shipping"
	"visual-commerce/database/seeders"
)

var models = []any{
	activity.Entry{}, addons.Group{}, addons.Option{}, cart.Cart{}, cart.Item{},
	catalogue.Attribute{}, catalogue.AttributeValue{}, catalogue.Brand{}, catalogue.Category{}, media.File{},
	catalogue.Product{}, catalogue.ProductImage{}, catalogue.Review{}, catalogue.Variation{},
	cms.Page{}, cms.PageRevision{}, customers.Address{}, customers.Wishlist{}, forms.Submission{}, idempotency.Record{},
	identity.PasswordResetToken{}, identity.Permission{}, identity.Role{}, identity.User{}, inventory.Movement{},
	orders.Order{}, orders.OrderAddress{}, orders.OrderItem{}, orders.OrderPickup{}, orders.StatusHistory{}, orders.TaxRate{},
	pagebuilder.Revision{}, pagebuilder.SavedTemplate{}, pagebuilder.Template{}, payments.Transaction{},
	promotions.CategoryRestriction{}, promotions.Coupon{}, promotions.CouponUsage{}, promotions.ProductRestriction{},
	settings.Setting{}, shipping.PickupLocation{}, shipping.Zone{}, shipping.ZoneMethod{},
}

// withoutModel lists tables that only link two others or belong to a driver.
var withoutModel = []string{
	"cache", "cache_locks", "failed_jobs", "job_batches", "jobs", "migrations", "permission_role", "role_user", "sessions",
	"product_category_product",
}

func TestModelsMatchTheTables(t *testing.T) {
	var parsed sync.Map
	covered := slices.Clone(withoutModel)

	for _, model := range models {
		table, err := schema.Parse(reflect.New(reflect.TypeOf(model)).Interface(), &parsed, schema.NamingStrategy{})
		check(t, err)
		covered = append(covered, table.Table)

		columns := "SELECT name FROM pragma_table_info(?)"
		if facades.Config().GetString("database.default") == "mysql" {
			columns = "SELECT column_name FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = ?"
		}
		var names []string
		check(t, facades.Orm().Query().Raw(columns, table.Table).Scan(&names))
		for _, name := range names {
			if !slices.Contains(table.DBNames, name) {
				t.Errorf("%s.%s has no field", table.Table, name)
			}
		}
		for _, name := range table.DBNames {
			if !slices.Contains(names, name) {
				t.Errorf("%s has no column %s", table.Table, name)
			}
		}
	}

	tables, err := facades.Schema().GetTables()
	check(t, err)
	for _, table := range tables {
		if !slices.Contains(covered, table.Name) && !strings.HasPrefix(table.Name, "sqlite_") {
			t.Errorf("table %s has no model", table.Name)
		}
	}
}

// Seeding twice must change nothing, and every seeded row must load.
func TestDemoShopLoads(t *testing.T) {
	fresh(t)
	check(t, seeders.StorefrontDemo{}.Run())
	products := count(t, "products", "1 = 1")
	if products == 0 {
		t.Fatal("no products were created")
	}
	check(t, seeders.StorefrontDemo{}.Run())
	equal(t, "products after seeding again", count(t, "products", "1 = 1"), products)

	for _, model := range models {
		rows := reflect.New(reflect.SliceOf(reflect.TypeOf(model)))
		if err := facades.Orm().Query().Get(rows.Interface()); err != nil {
			t.Errorf("%T does not load: %v", model, err)
		}
	}
}
