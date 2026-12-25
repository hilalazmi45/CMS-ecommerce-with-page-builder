package cart

import (
	"testing"

	"visual-commerce/app/domain/catalogue"
)

func ptr[T any](v T) *T { return &v }

func TestPurchasable(t *testing.T) {
	managed := &catalogue.Product{ManageStock: true, Backorders: "no", StockQuantity: ptr(int64(5)), ReservedQuantity: 2}
	backorder := &catalogue.Product{ManageStock: true, Backorders: "yes", StockQuantity: ptr(int64(0))}
	unmanaged := &catalogue.Product{Backorders: "no"}
	unknown := &catalogue.Product{ManageStock: true, Backorders: "no"}
	variation := &catalogue.Variation{ManageStock: true, Backorders: "no", StockQuantity: ptr(int64(1))}

	tests := []struct {
		name      string
		product   *catalogue.Product
		variation *catalogue.Variation
		quantity  int64
		want      bool
	}{
		{"within available stock", managed, nil, 3, true},
		{"reserved stock is not available", managed, nil, 4, false},
		{"backorders allowed", backorder, nil, 50, true},
		{"stock not managed", unmanaged, nil, 50, true},
		{"unknown quantity counts as zero", unknown, nil, 1, false},
		{"variation stock wins over product stock", managed, variation, 2, false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := purchasable(test.product, test.variation, test.quantity); got != test.want {
				t.Fatalf("purchasable() = %v; want %v", got, test.want)
			}
		})
	}
}
