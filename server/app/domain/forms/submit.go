package forms

import (
	"context"

	"github.com/goravel/framework/facades"

	"visual-commerce/app/support"
)

// Submit keeps what a visitor sent through a form widget.
func Submit(ctx context.Context, formKey string, fields support.JSON, ip string) error {
	return facades.Orm().WithContext(ctx).Query().Create(&Submission{
		Ulid: support.NewULID(), FormKey: formKey, Payload: fields, IPAddress: &ip, CreatedAt: support.Now(),
	})
}
