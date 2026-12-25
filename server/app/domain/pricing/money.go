package pricing

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

var (
	ErrCurrencyMismatch = errors.New("cannot operate on mismatched currencies")
	currencyPattern     = regexp.MustCompile(`^[A-Z]{3}$`)
)

// Money is an immutable amount in minor units (sen).
type Money struct {
	Minor    int64
	Currency string
}

func Of(minor int64, currency string) (Money, error) {
	currency = strings.ToUpper(currency)
	if !currencyPattern.MatchString(currency) {
		return Money{}, fmt.Errorf("invalid ISO 4217 currency code: %s", currency)
	}

	return Money{Minor: minor, Currency: currency}, nil
}

func (m Money) Add(other Money) (Money, error) {
	if m.Currency != other.Currency {
		return Money{}, fmt.Errorf("%w: %s vs %s", ErrCurrencyMismatch, m.Currency, other.Currency)
	}

	return Money{Minor: m.Minor + other.Minor, Currency: m.Currency}, nil
}

func (m Money) Subtract(other Money) (Money, error) {
	return m.Add(Money{Minor: -other.Minor, Currency: other.Currency})
}

func (m Money) Multiply(factor int64) Money {
	return Money{Minor: m.Minor * factor, Currency: m.Currency}
}
