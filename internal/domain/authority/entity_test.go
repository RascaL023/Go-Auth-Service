package authority

import (
	"strings"
	"testing"

	"go-auth-service/internal/domain"
)

func stringPtr(value string) *string {
	return &value
}

func patchString(value *string) PatchField {
	return PatchField{Value: value, Set: true}
}

func assertValidationError(t *testing.T, err error, wantField string) {
	t.Helper()

	if err == nil {
		t.Fatalf("expected a validation error, got nil")
	}

	fields, ok := domain.ValidationFields(err)
	if !ok {
		t.Fatalf("expected domain.ValidationError, got %T: %v", err, err)
	}
	if len(fields) == 0 {
		t.Fatalf("expected at least one field error, got none")
	}
	if fields[0].Field != wantField {
		t.Errorf("expected field %q, got %q", wantField, fields[0].Field)
	}
	if fields[0].Message == "" {
		t.Errorf("expected a non-empty message for field %q", wantField)
	}
}

func TestNewAuthority_Valid(t *testing.T) {
	name100 := strings.Repeat("a", MAX_NAME_LENGTH)
	name100Multibyte := strings.Repeat("あ", MAX_NAME_LENGTH)
	description500 := strings.Repeat("b", MAX_DESCRIPTION_LENGTH)

	tests := []struct {
		description        string
		name               string
		descriptionInput   *string
		wantName           string
		wantDescriptionNil bool
		wantDescription    string
	}{
		{
			description:        "plain name with nil description",
			name:               "Guru Bandung",
			wantName:           "Guru Bandung",
			wantDescriptionNil: true,
		},
		{
			description:        "leading and trailing whitespace is trimmed",
			name:               "  Guru Bandung  ",
			wantName:           "Guru Bandung",
			wantDescriptionNil: true,
		},
		{
			description:        "internal whitespace is preserved",
			name:               "  Guru   Bandung  ",
			wantName:           "Guru   Bandung",
			wantDescriptionNil: true,
		},
		{
			description:        "exactly 100 runes is valid",
			name:               name100,
			wantName:           name100,
			wantDescriptionNil: true,
		},
		{
			description:        "100 multibyte runes is valid (length counted in runes, not bytes)",
			name:               name100Multibyte,
			wantName:           name100Multibyte,
			wantDescriptionNil: true,
		},
		{
			description:        "nil description stays nil",
			name:               "Guru Bandung",
			descriptionInput:   nil,
			wantName:           "Guru Bandung",
			wantDescriptionNil: true,
		},
		{
			description:      "empty description is allowed",
			name:             "Guru Bandung",
			descriptionInput: stringPtr(""),
			wantName:         "Guru Bandung",
			wantDescription:  "",
		},
		{
			description:      "description up to 500 runes is valid",
			name:             "Guru Bandung",
			descriptionInput: stringPtr(description500),
			wantName:         "Guru Bandung",
			wantDescription:  description500,
		},
		{
			description:      "description is not trimmed",
			name:             "Guru Bandung",
			descriptionInput: stringPtr("  Engineer  "),
			wantName:         "Guru Bandung",
			wantDescription:  "  Engineer  ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			got, err := NewAuthority(tt.name, tt.descriptionInput)
			if err != nil {
				t.Fatalf("NewAuthority() returned unexpected error: %v", err)
			}

			if got.Name != tt.wantName {
				t.Errorf("Name = %q, want %q", got.Name, tt.wantName)
			}

			if tt.wantDescriptionNil {
				if got.Description != nil {
					t.Errorf("Description = %q, want nil", *got.Description)
				}
				return
			}

			if got.Description == nil {
				t.Fatalf("Description = nil, want %q", tt.wantDescription)
			}
			if *got.Description != tt.wantDescription {
				t.Errorf("Description = %q, want %q", *got.Description, tt.wantDescription)
			}
		})
	}
}

func TestNewAuthority_Invalid(t *testing.T) {
	tooLongName := strings.Repeat("a", MAX_NAME_LENGTH+1)
	tooLongMultibyteName := strings.Repeat("あ", MAX_NAME_LENGTH+1)
	nameWithPadding := strings.Repeat("a", MAX_NAME_LENGTH+1) + "   "
	tooLongDescription := strings.Repeat("b", MAX_DESCRIPTION_LENGTH+1)

	tests := []struct {
		description      string
		name             string
		descriptionInput *string
		wantField        string
	}{
		{
			description: "empty name",
			name:        "",
			wantField:   "name",
		},
		{
			description: "whitespace-only name",
			name:        "   ",
			wantField:   "name",
		},
		{
			description: "name containing only tabs and newlines",
			name:        "\t\n\r ",
			wantField:   "name",
		},
		{
			description: "name with newline",
			name:        "Guru\nBandung",
			wantField:   "name",
		},
		{
			description: "name with tab",
			name:        "Guru\tBandung",
			wantField:   "name",
		},
		{
			description: "name with NUL character",
			name:        "Guru\x00Bandung",
			wantField:   "name",
		},
		{
			description: "name with DEL character",
			name:        "Guru\x7fBandung",
			wantField:   "name",
		},
		{
			description: "name with C1 control character",
			name:        "Guru\u0085Bandung",
			wantField:   "name",
		},
		{
			description: "name longer than 100 runes",
			name:        tooLongName,
			wantField:   "name",
		},
		{
			description: "101 multibyte runes",
			name:        tooLongMultibyteName,
			wantField:   "name",
		},
		{
			description: "101 runes plus surrounding whitespace still exceeds the limit after trim",
			name:        nameWithPadding,
			wantField:   "name",
		},
		{
			description:      "description longer than 500 runes",
			name:             "Guru Bandung",
			descriptionInput: stringPtr(tooLongDescription),
			wantField:        "description",
		},
		{
			description:      "description with newline",
			name:             "Guru Bandung",
			descriptionInput: stringPtr("Guru\nBandung"),
			wantField:        "description",
		},
		{
			description:      "description with tab",
			name:             "Guru Bandung",
			descriptionInput: stringPtr("Guru\tBandung"),
			wantField:        "description",
		},
		{
			description:      "description with NUL character",
			name:             "Guru Bandung",
			descriptionInput: stringPtr("Guru\x00Bandung"),
			wantField:        "description",
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			_, err := NewAuthority(tt.name, tt.descriptionInput)
			assertValidationError(t, err, tt.wantField)
		})
	}
}

func TestNewAuthority_ReportsFirstInvalidField(t *testing.T) {
	_, err := NewAuthority("   ", stringPtr(strings.Repeat("b", MAX_DESCRIPTION_LENGTH+1)))
	assertValidationError(t, err, "name")
}

func TestAuthority_ReplaceAll(t *testing.T) {
	existing := Authority{
		ID:          7,
		Name:        "Old",
		Description: stringPtr("old description"),
		CreatedAt:   123,
		UpdatedAt:   int64Ptr(456),
	}

	t.Run("replaces name and description and trims the name", func(t *testing.T) {
		got, err := existing.ReplaceAll("  New  ", stringPtr("new description"))
		if err != nil {
			t.Fatalf("ReplaceAll() returned unexpected error: %v", err)
		}

		if got.ID != existing.ID {
			t.Errorf("ID = %d, want %d", got.ID, existing.ID)
		}
		if got.CreatedAt != existing.CreatedAt {
			t.Errorf("CreatedAt = %d, want %d", got.CreatedAt, existing.CreatedAt)
		}
		if got.UpdatedAt == nil || *got.UpdatedAt != 456 {
			t.Errorf("UpdatedAt = %v, want 456", got.UpdatedAt)
		}
		if got.Name != "New" {
			t.Errorf("Name = %q, want %q", got.Name, "New")
		}
		if got.Description == nil || *got.Description != "new description" {
			t.Errorf("Description = %v, want %q", got.Description, "new description")
		}
	})

	t.Run("nil description clears the description", func(t *testing.T) {
		got, err := existing.ReplaceAll("New", nil)
		if err != nil {
			t.Fatalf("ReplaceAll() returned unexpected error: %v", err)
		}

		if got.Name != "New" {
			t.Errorf("Name = %q, want %q", got.Name, "New")
		}
		if got.Description != nil {
			t.Errorf("Description = %q, want nil", *got.Description)
		}
	})

	t.Run("invalid name returns an error and a zero entity", func(t *testing.T) {
		got, err := existing.ReplaceAll("   ", stringPtr("new description"))
		assertValidationError(t, err, "name")
		if got != (Authority{}) {
			t.Errorf("got %+v, want zero Authority on error", got)
		}
	})

	t.Run("invalid description returns an error and a zero entity", func(t *testing.T) {
		got, err := existing.ReplaceAll("New", stringPtr(strings.Repeat("b", MAX_DESCRIPTION_LENGTH+1)))
		assertValidationError(t, err, "description")
		if got != (Authority{}) {
			t.Errorf("got %+v, want zero Authority on error", got)
		}
	})
}

func TestAuthority_ApplyPatch(t *testing.T) {
	existing := Authority{
		ID:          3,
		Name:        "Original",
		Description: stringPtr("old description"),
		CreatedAt:   111,
		UpdatedAt:   int64Ptr(222),
	}

	t.Run("absent fields keep current values", func(t *testing.T) {
		got, err := existing.ApplyPatch(PatchField{}, PatchField{})
		if err != nil {
			t.Fatalf("ApplyPatch() returned unexpected error: %v", err)
		}

		if got.Name != "Original" {
			t.Errorf("Name = %q, want %q", got.Name, "Original")
		}
		if got.Description == nil || *got.Description != "old description" {
			t.Errorf("Description = %v, want %q", got.Description, "old description")
		}
		if got.ID != existing.ID || got.CreatedAt != existing.CreatedAt {
			t.Errorf("ID/CreatedAt changed: got %d/%d, want %d/%d", got.ID, got.CreatedAt, existing.ID, existing.CreatedAt)
		}
		if got.UpdatedAt == nil || *got.UpdatedAt != 222 {
			t.Errorf("UpdatedAt = %v, want 222", got.UpdatedAt)
		}
	})

	t.Run("name only updates the name and trims it", func(t *testing.T) {
		got, err := existing.ApplyPatch(patchString(stringPtr("  New  ")), PatchField{})
		if err != nil {
			t.Fatalf("ApplyPatch() returned unexpected error: %v", err)
		}

		if got.Name != "New" {
			t.Errorf("Name = %q, want %q", got.Name, "New")
		}
		if got.Description == nil || *got.Description != "old description" {
			t.Errorf("Description = %v, want %q", got.Description, "old description")
		}
	})

	t.Run("description only updates the description", func(t *testing.T) {
		got, err := existing.ApplyPatch(PatchField{}, patchString(stringPtr("new description")))
		if err != nil {
			t.Fatalf("ApplyPatch() returned unexpected error: %v", err)
		}

		if got.Name != "Original" {
			t.Errorf("Name = %q, want %q", got.Name, "Original")
		}
		if got.Description == nil || *got.Description != "new description" {
			t.Errorf("Description = %v, want %q", got.Description, "new description")
		}
	})

	t.Run("invalid name leaves the receiver untouched and returns a zero entity", func(t *testing.T) {
		got, err := existing.ApplyPatch(patchString(stringPtr("  ")), patchString(stringPtr("new description")))
		assertValidationError(t, err, "name")
		if got != (Authority{}) {
			t.Errorf("got %+v, want zero Authority on error", got)
		}
		if existing.Name != "Original" || existing.Description == nil || *existing.Description != "old description" {
			t.Errorf("receiver was mutated: got %q/%v", existing.Name, existing.Description)
		}
	})

	t.Run("invalid description leaves the receiver untouched", func(t *testing.T) {
		got, err := existing.ApplyPatch(patchString(stringPtr("New")), patchString(stringPtr("Guru\nBandung")))
		assertValidationError(t, err, "description")
		if got != (Authority{}) {
			t.Errorf("got %+v, want zero Authority on error", got)
		}
		if existing.Name != "Original" || existing.Description == nil || *existing.Description != "old description" {
			t.Errorf("receiver was mutated: got %q/%v", existing.Name, existing.Description)
		}
	})

	t.Run("null description clears it", func(t *testing.T) {
		got, err := existing.ApplyPatch(PatchField{}, patchString(nil))
		if err != nil {
			t.Fatalf("ApplyPatch() returned unexpected error: %v", err)
		}

		if got.Name != "Original" {
			t.Errorf("Name = %q, want %q (unchanged)", got.Name, "Original")
		}
		if got.Description != nil {
			t.Errorf("Description = %q, want nil after clear", *got.Description)
		}
		if got.ID != existing.ID || got.CreatedAt != existing.CreatedAt {
			t.Errorf("ID/CreatedAt changed: got %d/%d, want %d/%d", got.ID, got.CreatedAt, existing.ID, existing.CreatedAt)
		}
		if got.UpdatedAt == nil || *got.UpdatedAt != 222 {
			t.Errorf("UpdatedAt = %v, want 222", got.UpdatedAt)
		}
	})

	t.Run("null name is rejected because the name is required", func(t *testing.T) {
		got, err := existing.ApplyPatch(patchString(nil), PatchField{})
		assertValidationError(t, err, "name")
		if got != (Authority{}) {
			t.Errorf("got %+v, want zero Authority on error", got)
		}
		if existing.Name != "Original" || existing.Description == nil || *existing.Description != "old description" {
			t.Errorf("receiver was mutated: got %q/%v", existing.Name, existing.Description)
		}
	})
}

func int64Ptr(value int64) *int64 {
	return &value
}
