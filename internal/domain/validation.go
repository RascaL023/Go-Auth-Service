package domain

import "errors"

var ErrInvalid = errors.New("invalid input")

// The wire format belongs to the transport layer,
// so this type carries no serialization tags.
type FieldError struct {
	Field   string
	Message string
}

type ValidationError struct {
	Fields []FieldError
}

func (e ValidationError) Error() string {
	return ErrInvalid.Error()
}

func (e ValidationError) Unwrap() error {
	return ErrInvalid
}

func NewValidationError(fields ...FieldError) error {
	return ValidationError{Fields: fields}
}

// ValidationFields extracts the field errors from err when it is a
// ValidationError, reporting false otherwise.
func ValidationFields(err error) ([]FieldError, bool) {
	validationErr, ok := errors.AsType[ValidationError](err)
	if !ok {
		return nil, false
	}

	return validationErr.Fields, true
}
