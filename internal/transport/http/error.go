package http

import (
	"errors"
)

var (
	ErrBadJSONBody      = errors.New("bad json body")
	ErrBadParam         = errors.New("bad parameter")
	ErrPayloadTooLarge  = errors.New("payload too large")
	ErrUnauthorized     = errors.New("unauthorized")
	ErrForbidden        = errors.New("forbidden")
	ErrMethodNotAllowed = errors.New("method not allowed")
)

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type Error struct {
	Message string
	Cause   error
}

func (e *Error) Error() string {
	return e.Message
}

func (e *Error) Unwrap() error {
	return e.Cause
}

func NewError(cause error, message string) error {
	return &Error{
		Cause:   cause,
		Message: message,
	}
}
