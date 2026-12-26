package payments

import (
	"visual-commerce/app/support"
)

type Transaction struct {
	ID        uint64
	Ulid      string
	OrderID   uint64
	Gateway   string
	Status    string
	Amount    int64
	Reference *string
	Payload   support.JSON
	CreatedAt support.Time
}

func (Transaction) TableName() string { return "payment_transactions" }
