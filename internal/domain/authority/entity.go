package authority

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"go-auth-service/internal/domain"
)

const (
	MAX_NAME_LENGTH        = 100
	MAX_DESCRIPTION_LENGTH = 500
)

type Authority struct {
	ID          int64
	Name        string
	Description *string

	CreatedAt int64
	UpdatedAt *int64
}

func NewAuthority(name string, description *string) (Authority, error) {
	validated, err := normalizeAndValidate(name, description)
	if err != nil {
		return Authority{}, err
	}

	return Authority{
		Name:        validated.name,
		Description: validated.description,
	}, nil
}

func (a Authority) Replace(name string, description *string) (Authority, error) {
	return a.withValidated(name, description)
}

func (a Authority) Patch(name, description PatchField) (Authority, error) {
	if name.Set && name.Value == nil {
		return Authority{}, newFieldError("name", "name must not be null")
	}

	nextName := a.Name
	if name.Set {
		nextName = *name.Value
	}

	nextDescription := a.Description
	if description.Set {
		nextDescription = description.Value
	}

	return a.withValidated(nextName, nextDescription)
}

// with returns a copy of the authority with name and description replaced,
// validating the new values first.
func (a Authority) withValidated(name string, description *string) (Authority, error) {
	validated, err := normalizeAndValidate(name, description)
	if err != nil {
		return Authority{}, err
	}

	updated := a
	updated.Name = validated.name
	updated.Description = validated.description

	return updated, nil
}

type validatedAuthority struct {
	name        string
	description *string
}

func normalizeAndValidate(name string, description *string) (validatedAuthority, error) {
	trimmedName := strings.TrimSpace(name)

	if trimmedName == "" {
		return validatedAuthority{}, newFieldError("name", "name is required")
	}

	if err := validateText("name", trimmedName, MAX_NAME_LENGTH); err != nil {
		return validatedAuthority{}, err
	}

	if description == nil {
		return validatedAuthority{name: trimmedName}, nil
	}

	descriptionCopy := *description
	if err := validateText("description", *description, MAX_DESCRIPTION_LENGTH); err != nil {
		return validatedAuthority{}, err
	}

	return validatedAuthority{name: trimmedName, description: &descriptionCopy}, nil
}

func validateText(field, value string, maxRunes int) error {
	if utf8.RuneCountInString(value) > maxRunes {
		return newFieldError(field, fmt.Sprintf("%s must be at most %d characters", field, maxRunes))
	}

	if hasControlCharacters(value) {
		return newFieldError(field, fmt.Sprintf("%s must not contain control characters", field))
	}

	return nil
}

func newFieldError(field, message string) error {
	return domain.NewValidationError(domain.FieldError{Field: field, Message: message})
}

// reports whether s contains C0/C1 control characters,
// including newlines, tabs and the NUL character.
func hasControlCharacters(s string) bool {
	for _, r := range s {
		if r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f) {
			return true
		}
	}

	return false
}
