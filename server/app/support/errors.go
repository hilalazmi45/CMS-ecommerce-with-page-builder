package support

import (
	"errors"

	frameworkerrors "github.com/goravel/framework/errors"
)

// ErrNotFound means that no row matches.
var ErrNotFound = errors.New("record not found")

// Found turns the framework's error for a missing row into ErrNotFound.
func Found(err error) error {
	if errors.Is(err, frameworkerrors.OrmRecordNotFound) {
		return ErrNotFound
	}

	return err
}

// FieldError is a refusal to show next to one form field.
type FieldError struct{ Field, Message string }

func (e *FieldError) Error() string             { return e.Message }
func (e *FieldError) Fields() map[string]string { return map[string]string{e.Field: e.Message} }
