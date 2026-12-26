package forms

import (
	"visual-commerce/app/support"
)

type Submission struct {
	ID        uint64
	Ulid      string
	FormKey   string
	Payload   support.JSON
	IPAddress *string
	CreatedAt support.Time
}

func (Submission) TableName() string { return "form_submissions" }
