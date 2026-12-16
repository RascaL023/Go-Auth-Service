package domain

import "errors"

var (
	ErrConflict 			= errors.New("conflict")
	ErrNotFound 			= errors.New("not found")
	ErrDuplicate 			= errors.New("duplicate entry")
	ErrInternal 			= errors.New("internal app error")
)

type DomainError struct {
    Message string
    Cause   error
}

func (e *DomainError) Error() string {
    return e.Message
}

func (e *DomainError) Unwrap() error {
    return e.Cause
}

func NewDomainError(cause error, msg string) error {
	return &DomainError{
		Cause: cause,
		Message: msg,
	}
}
