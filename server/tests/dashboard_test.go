package tests

import (
	"fmt"
	"testing"
	"time"

	"github.com/goravel/framework/facades"

	"visual-commerce/app/domain/catalogue"
	"visual-commerce/app/domain/identity"
	"visual-commerce/app/domain/orders"
	"visual-commerce/app/domain/reports"
	"visual-commerce/app/support"
)

func newOrder(t *testing.T, buyer *identity.User, payment string, total int64, age time.Duration, sold map[*catalogue.Product]uint) *orders.Order {
	t.Helper()
	placed := support.NewTime(time.Now().Add(-age))
	order := &orders.Order{
		Ulid: support.NewULID(), OrderNumber: fmt.Sprintf("T-%05d", made.Add(1)), Status: "completed", PaymentStatus: payment,
		Currency: "MYR", Subtotal: total, Total: total, CreatedAt: placed, UpdatedAt: placed,
	}
	if buyer != nil {
		order.UserID = &buyer.ID
	}
	check(t, facades.Orm().Query().Create(order))
	for product, quantity := range sold {
		check(t, facades.Orm().Query().Create(&orders.OrderItem{
			OrderID: order.ID, ProductID: &product.ID, Name: product.Name, Quantity: quantity, Subtotal: total, Total: total,
		}))
	}

	return order
}

func TestDashboardFigures(t *testing.T) {
	fresh(t)
	const day = 24 * time.Hour
	staff := newUser(t, "administrator")
	buyer := newUser(t)
	cheap, dear, low := newProduct(t, 100), newProduct(t, 100), newProduct(t, 2)
	_, err := facades.Orm().Query().Exec("UPDATE products SET low_stock_amount = 2")
	check(t, err)
	_, err = facades.Orm().Query().Exec("UPDATE users SET created_at = ? WHERE id = ?", support.NewTime(time.Now().Add(-40*day)), staff.ID)
	check(t, err)

	newOrder(t, nil, "paid", 900, 40*day, map[*catalogue.Product]uint{low: 50})
	newOrder(t, buyer, "pending", 9999, 5*time.Second, map[*catalogue.Product]uint{low: 50})
	for range 3 {
		newOrder(t, buyer, "paid", 1000, 4*time.Second, map[*catalogue.Product]uint{cheap: 10})
	}
	newOrder(t, buyer, "paid", 5000, 3*time.Second, map[*catalogue.Product]uint{dear: 1})
	last := newOrder(t, nil, "paid", 200, 0, nil)

	var report struct {
		reports.Dashboard
		OrdersByStatus map[string]int64 `json:"orders_by_status"`
	}
	signedIn(t, staff).get("/admin").prop(t, "analytics", &report)

	equal(t, "revenue", report.TotalRevenue, 8200)
	equal(t, "orders", report.TotalOrders, 6)
	equal(t, "completed orders", report.OrdersByStatus["completed"], 7)
	equal(t, "low stock", report.LowStockCount, 1)
	equal(t, "new customers", report.NewCustomersCount, 1)
	equal(t, "days", len(report.RevenueSeries), 30)
	var charted int64
	for _, day := range report.RevenueSeries {
		charted += day.Revenue
	}
	equal(t, "revenue in the chart", charted, 8200)

	equal(t, "products sold", len(report.TopByUnits), 2)
	equal(t, "most units", report.TopByUnits[0], reports.ProductUnits{ProductID: cheap.ID, Name: cheap.Name, UnitsSold: 30})
	equal(t, "most revenue", report.TopByRevenue[0], reports.ProductRevenue{ProductID: dear.ID, Name: dear.Name, Revenue: 5000})

	equal(t, "recent orders", len(report.RecentOrders), 5)
	equal(t, "newest order", report.RecentOrders[0].Ulid, last.Ulid)
	equal(t, "guest name", report.RecentOrders[0].CustomerName, "Guest")
	equal(t, "buyer name", report.RecentOrders[1].CustomerName, buyer.Name)
}
