// Package reports computes the figures on the admin dashboard.
package reports

import (
	"context"
	"time"

	"github.com/goravel/framework/contracts/database/orm"
	"github.com/goravel/framework/facades"

	"visual-commerce/app/support"
)

const (
	dashboardDays = 30
	topCount      = 5
)

type Dashboard struct {
	RevenueSeries     []DayRevenue     `json:"revenue_series"`
	TotalRevenue      int64            `json:"total_revenue_30d"`
	TotalOrders       int64            `json:"total_orders_30d"`
	OrdersByStatus    support.Object   `json:"orders_by_status"`
	TopByUnits        []ProductUnits   `json:"top_by_units"`
	TopByRevenue      []ProductRevenue `json:"top_by_revenue"`
	RecentOrders      []RecentOrder    `json:"recent_orders"`
	LowStockCount     int64            `json:"low_stock_count"`
	NewCustomersCount int64            `json:"new_customers_count"`
}

type DayRevenue struct {
	Date    string `json:"date"`
	Revenue int64  `json:"revenue"`
}

type ProductUnits struct {
	ProductID uint64  `json:"product_id"`
	Name      string  `json:"name"`
	Sku       *string `json:"sku"`
	UnitsSold int64   `json:"units_sold"`
}

type ProductRevenue struct {
	ProductID uint64  `json:"product_id"`
	Name      string  `json:"name"`
	Sku       *string `json:"sku"`
	Revenue   int64   `json:"revenue"`
}

type RecentOrder struct {
	Ulid          string `json:"ulid"`
	OrderNumber   string `json:"order_number"`
	Status        string `json:"status"`
	PaymentStatus string `json:"payment_status"`
	Total         int64  `json:"total"`
	Currency      string `json:"currency"`
	CustomerName  string `json:"customer_name"`
	CreatedAt     string `json:"created_at"`
}

func NewDashboard(ctx context.Context) (Dashboard, error) {
	report := Dashboard{}
	query := func() orm.Query { return facades.Orm().WithContext(ctx).Query() }
	now := support.Now()
	year, month, day := now.AddDate(0, 0, -dashboardDays).Date()
	since := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)

	steps := []func() error{
		func() (err error) {
			report.RevenueSeries, err = revenueSeries(query(), now, since)
			return err
		},
		func() error {
			return query().Raw("SELECT COALESCE(SUM(total), 0) FROM orders WHERE deleted_at IS NULL AND payment_status = 'paid' "+
				"AND created_at >= ?", since).Scan(&report.TotalRevenue)
		},
		func() (err error) {
			report.TotalOrders, err = query().Table("orders").WhereNull("deleted_at").Where("created_at >= ?", since).Count()
			return err
		},
		func() (err error) {
			report.OrdersByStatus, err = ordersByStatus(query())
			return err
		},
		func() error { return top(query(), "quantity", "units_sold", since, &report.TopByUnits) },
		func() error { return top(query(), "total", "revenue", since, &report.TopByRevenue) },
		func() (err error) {
			report.RecentOrders, err = recentOrders(query())
			return err
		},
		func() (err error) {
			report.LowStockCount, err = query().Table("products").WhereNull("deleted_at").Where("manage_stock", true).
				WhereNotNull("stock_quantity").Where("stock_quantity <= COALESCE(low_stock_amount, 0)").Count()
			return err
		},
		func() (err error) {
			report.NewCustomersCount, err = query().Table("users").WhereNull("deleted_at").Where("created_at >= ?", since).Count()
			return err
		},
	}
	for _, step := range steps {
		if err := step(); err != nil {
			return report, err
		}
	}

	return report, nil
}

func revenueSeries(query orm.Query, now support.Time, since time.Time) ([]DayRevenue, error) {
	day := "DATE_FORMAT(created_at, '%Y-%m-%d')"
	if facades.Config().GetString("database.default") == "sqlite" {
		day = "strftime('%Y-%m-%d', created_at)"
	}

	var rows []DayRevenue
	err := query.Raw("SELECT "+day+" AS date, SUM(total) AS revenue FROM orders WHERE deleted_at IS NULL "+
		"AND payment_status = 'paid' AND created_at >= ? GROUP BY date", since).Scan(&rows)
	byDay := make(map[string]int64, len(rows))
	for _, row := range rows {
		byDay[row.Date] = row.Revenue
	}

	series := make([]DayRevenue, 0, dashboardDays)
	for ago := dashboardDays - 1; ago >= 0; ago-- {
		date := now.AddDate(0, 0, -ago).Format(time.DateOnly)
		series = append(series, DayRevenue{Date: date, Revenue: byDay[date]})
	}

	return series, err
}

func ordersByStatus(query orm.Query) (support.Object, error) {
	var rows []struct {
		Status string
		Count  int64
	}
	err := query.Raw("SELECT status, COUNT(*) AS count FROM orders WHERE deleted_at IS NULL GROUP BY status").Scan(&rows)

	var counts support.Object
	for _, row := range rows {
		counts = append(counts, support.Pair{Key: row.Status, Value: row.Count})
	}

	return counts, err
}

// top ranks products by the sum of an order item column. Both names come from
// NewDashboard, never from input.
func top[T any](query orm.Query, column, alias string, since time.Time, rows *[]T) error {
	*rows = []T{}

	return query.Raw("SELECT order_items.product_id, products.name, products.sku, SUM(order_items."+column+") AS "+alias+
		" FROM order_items INNER JOIN orders ON orders.id = order_items.order_id "+
		"INNER JOIN products ON products.id = order_items.product_id "+
		"WHERE orders.deleted_at IS NULL AND products.deleted_at IS NULL AND orders.payment_status = 'paid' "+
		"AND orders.created_at >= ? GROUP BY order_items.product_id, products.name, products.sku "+
		"ORDER BY "+alias+" DESC, order_items.product_id LIMIT ?", since, topCount).Scan(rows)
}

func recentOrders(query orm.Query) ([]RecentOrder, error) {
	var rows []struct {
		Ulid, OrderNumber, Status, PaymentStatus, Currency string
		Total                                              int64
		CustomerName                                       *string
		CreatedAt                                          support.Time
	}
	err := query.Raw("SELECT orders.ulid, orders.order_number, orders.status, orders.payment_status, orders.currency, "+
		"orders.total, orders.created_at, users.name AS customer_name FROM orders LEFT JOIN users ON users.id = orders.user_id "+
		"WHERE orders.deleted_at IS NULL ORDER BY orders.created_at DESC, orders.id DESC LIMIT ?", topCount).Scan(&rows)

	recent := make([]RecentOrder, 0, len(rows))
	for _, row := range rows {
		order := RecentOrder{
			Ulid: row.Ulid, OrderNumber: row.OrderNumber, Status: row.Status, PaymentStatus: row.PaymentStatus,
			Total: row.Total, Currency: row.Currency, CustomerName: "Guest", CreatedAt: row.CreatedAt.Format(time.DateTime),
		}
		if row.CustomerName != nil {
			order.CustomerName = *row.CustomerName
		}
		recent = append(recent, order)
	}

	return recent, err
}
