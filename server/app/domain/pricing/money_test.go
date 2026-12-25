package pricing

import (
	"errors"
	"testing"
)

func TestMoneyArithmetic(t *testing.T) {
	price, err := Of(479900, "myr")
	if err != nil || price.Currency != "MYR" {
		t.Fatalf("Of() = %+v, %v", price, err)
	}

	addon, _ := Of(9900, "MYR")
	if sum, err := price.Add(addon); err != nil || sum.Minor != 489800 {
		t.Fatalf("Add() = %+v, %v", sum, err)
	}
	if diff, err := price.Subtract(addon); err != nil || diff.Minor != 470000 {
		t.Fatalf("Subtract() = %+v, %v", diff, err)
	}
	if got := price.Multiply(3).Minor; got != 1439700 {
		t.Fatalf("Multiply() = %d", got)
	}
}

func TestMoneyRejectsBadCurrency(t *testing.T) {
	if _, err := Of(1, "RINGGIT"); err == nil {
		t.Fatal("expected an error for an invalid code")
	}

	myr, _ := Of(1, "MYR")
	usd, _ := Of(1, "USD")
	if _, err := myr.Add(usd); !errors.Is(err, ErrCurrencyMismatch) {
		t.Fatalf("Add() error = %v", err)
	}
}
