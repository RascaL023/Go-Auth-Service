package authority_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"go-auth-service/internal/domain"
	domainAuthority "go-auth-service/internal/domain/authority"
	"go-auth-service/internal/infra/database/memory"
)

// TODO: find new pattern for cleaner architecture
type fixture struct {
	repo *memory.AuthorityRepository
	svc  *domainAuthority.Service
	ctx  context.Context
}

func newFixture(t *testing.T) *fixture {
	t.Helper()

	repo, err := memory.NewAuthorityRepository(map[int64]*domainAuthority.Authority{})
	if err != nil {
		t.Fatalf("failed to create memory repository: %v", err)
	}

	return &fixture{
		repo: repo,
		svc:  domainAuthority.NewService(repo),
		ctx:  context.Background(),
	}
}

func stringPtr(value string) *string {
	return &value
}

func patchString(value *string) domainAuthority.PatchField {
	return domainAuthority.PatchField{Value: value, Set: true}
}

func (f *fixture) create(t *testing.T, name string, description *string) domainAuthority.Output {
	t.Helper()

	output, err := f.svc.Create(f.ctx, domainAuthority.CreateInput{
		Name:        name,
		Description: description,
	})
	if err != nil {
		t.Fatalf("Create(%q) returned unexpected error: %v", name, err)
	}

	return output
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

func assertDuplicate(t *testing.T, err error) {
	t.Helper()

	if err == nil {
		t.Fatalf("expected a duplicate error, got nil")
	}

	var domainErr *domain.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("expected *domain.DomainError, got %T: %v", err, err)
	}
	if domainErr.Cause != domain.ErrDuplicate {
		t.Errorf("expected ErrDuplicate, got %v", domainErr.Cause)
	}
}

func assertNotFound(t *testing.T, err error) {
	t.Helper()

	if err == nil {
		t.Fatalf("expected a not-found error, got nil")
	}

	var domainErr *domain.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("expected *domain.DomainError, got %T: %v", err, err)
	}
	if domainErr.Cause != domain.ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", domainErr.Cause)
	}
}

func sameStringPtr(got, want *string) bool {
	if got == nil || want == nil {
		return got == nil && want == nil
	}
	return *got == *want
}

// assertAuthority checks the stored entity and that it was updated.
func (f *fixture) assertAuthority(t *testing.T, id int64, wantName string, wantDescription *string) {
	t.Helper()

	stored, err := f.repo.FindByID(f.ctx, id)
	if err != nil {
		t.Fatalf("FindByID(%d) returned unexpected error: %v", id, err)
	}

	assertStored(t, stored, wantName, wantDescription)

	if stored.UpdatedAt == nil {
		t.Errorf("stored UpdatedAt = nil, want a timestamp")
	}
}

// assertAuthorityNotUpdated checks the stored entity and that it was not updated.
func (f *fixture) assertAuthorityNotUpdated(t *testing.T, id int64, wantName string, wantDescription *string) {
	t.Helper()

	stored, err := f.repo.FindByID(f.ctx, id)
	if err != nil {
		t.Fatalf("FindByID(%d) returned unexpected error: %v", id, err)
	}

	assertStored(t, stored, wantName, wantDescription)

	if stored.UpdatedAt != nil {
		t.Errorf("stored UpdatedAt = %d, want nil", *stored.UpdatedAt)
	}
}

func assertStored(t *testing.T, stored domainAuthority.Authority, wantName string, wantDescription *string) {
	t.Helper()

	if stored.Name != wantName {
		t.Errorf("stored Name = %q, want %q", stored.Name, wantName)
	}
	if !sameStringPtr(stored.Description, wantDescription) {
		t.Errorf("stored Description = %v, want %v", stored.Description, wantDescription)
	}
}

func TestService_Create_Valid(t *testing.T) {
	f := newFixture(t)

	output, err := f.svc.Create(f.ctx, domainAuthority.CreateInput{
		Name:        "  read data  ",
		Description: stringPtr("Engineer"),
	})
	if err != nil {
		t.Fatalf("Create() returned unexpected error: %v", err)
	}

	if output.ID != 1 {
		t.Errorf("ID = %d, want 1", output.ID)
	}
	if output.Name != "read data" {
		t.Errorf("Name = %q, want %q (trimmed)", output.Name, "read data")
	}
	if output.Description == nil || *output.Description != "Engineer" {
		t.Errorf("Description = %v, want %q", output.Description, "Engineer")
	}
	if output.CreatedAt == 0 {
		t.Errorf("CreatedAt = 0, want a timestamp")
	}
	if output.UpdatedAt != nil {
		t.Errorf("UpdatedAt = %d, want nil on create", *output.UpdatedAt)
	}

	f.assertAuthorityNotUpdated(t, output.ID, "read data", stringPtr("Engineer"))
}

func TestService_Create_NilDescription(t *testing.T) {
	f := newFixture(t)

	output, err := f.svc.Create(f.ctx, domainAuthority.CreateInput{Name: "read data"})
	if err != nil {
		t.Fatalf("Create() returned unexpected error: %v", err)
	}

	if output.Description != nil {
		t.Errorf("Description = %q, want nil", *output.Description)
	}
	f.assertAuthorityNotUpdated(t, output.ID, "read data", nil)
}

func TestService_Create_Invalid(t *testing.T) {
	tooLongName := strings.Repeat("a", domainAuthority.MAX_NAME_LENGTH+1)
	tooLongDescription := strings.Repeat("b", domainAuthority.MAX_DESCRIPTION_LENGTH+1)

	tests := []struct {
		description string
		input       domainAuthority.CreateInput
		wantField   string
	}{
		{
			description: "empty name",
			input:       domainAuthority.CreateInput{Name: ""},
			wantField:   "name",
		},
		{
			description: "whitespace-only name",
			input:       domainAuthority.CreateInput{Name: "   "},
			wantField:   "name",
		},
		{
			description: "name with newline",
			input:       domainAuthority.CreateInput{Name: "Guru\nBandung"},
			wantField:   "name",
		},
		{
			description: "name longer than 100 runes",
			input:       domainAuthority.CreateInput{Name: tooLongName},
			wantField:   "name",
		},
		{
			description: "description longer than 500 runes",
			input: domainAuthority.CreateInput{
				Name:        "read data",
				Description: stringPtr(tooLongDescription),
			},
			wantField: "description",
		},
		{
			description: "description with control character",
			input: domainAuthority.CreateInput{
				Name:        "read data",
				Description: stringPtr("Guru\tBandung"),
			},
			wantField: "description",
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			f := newFixture(t)

			_, err := f.svc.Create(f.ctx, tt.input)
			assertValidationError(t, err, tt.wantField)

			// Invalid input must not be persisted: the first ID stays unused.
			_, err = f.repo.FindByID(f.ctx, 1)
			assertNotFound(t, err)
		})
	}
}

func TestService_Create_Duplicate(t *testing.T) {
	t.Run("exact duplicate", func(t *testing.T) {
		f := newFixture(t)
		f.create(t, "read data", nil)

		_, err := f.svc.Create(f.ctx, domainAuthority.CreateInput{Name: "read data"})
		assertDuplicate(t, err)

		if _, err := f.repo.FindByID(f.ctx, 2); err == nil {
			t.Errorf("second authority was persisted despite duplicate error")
		}
	})

	t.Run("duplicate after trimming", func(t *testing.T) {
		f := newFixture(t)
		f.create(t, "read data", nil)

		_, err := f.svc.Create(f.ctx, domainAuthority.CreateInput{Name: "  read data  "})
		assertDuplicate(t, err)

		if _, err := f.repo.FindByID(f.ctx, 2); err == nil {
			t.Errorf("second authority was persisted despite duplicate error")
		}
	})
}

func TestService_Update_Valid(t *testing.T) {
	f := newFixture(t)
	created := f.create(t, "Original", stringPtr("old description"))

	output, err := f.svc.Replace(f.ctx, domainAuthority.ReplaceInput{
		ID:          created.ID,
		Name:        "  Renamed  ",
		Description: stringPtr("new description"),
	})
	if err != nil {
		t.Fatalf("Update() returned unexpected error: %v", err)
	}

	if output.ID != created.ID {
		t.Errorf("ID = %d, want %d", output.ID, created.ID)
	}
	if output.Name != "Renamed" {
		t.Errorf("Name = %q, want %q (trimmed)", output.Name, "Renamed")
	}
	if output.Description == nil || *output.Description != "new description" {
		t.Errorf("Description = %v, want %q", output.Description, "new description")
	}
	if output.CreatedAt != created.CreatedAt {
		t.Errorf("CreatedAt = %d, want %d (unchanged)", output.CreatedAt, created.CreatedAt)
	}
	if output.UpdatedAt == nil {
		t.Errorf("UpdatedAt = nil, want a timestamp on update")
	}

	f.assertAuthority(t, created.ID, "Renamed", stringPtr("new description"))
}

func TestService_Update_ClearsDescriptionWhenNil(t *testing.T) {
	f := newFixture(t)
	created := f.create(t, "Original", stringPtr("old description"))

	output, err := f.svc.Replace(f.ctx, domainAuthority.ReplaceInput{
		ID:          created.ID,
		Name:        "Renamed",
		Description: nil,
	})
	if err != nil {
		t.Fatalf("Update() returned unexpected error: %v", err)
	}

	if output.Description != nil {
		t.Errorf("Description = %q, want nil after clear", *output.Description)
	}
	f.assertAuthority(t, created.ID, "Renamed", nil)
}

func TestService_Update_Invalid(t *testing.T) {
	tooLongName := strings.Repeat("a", domainAuthority.MAX_NAME_LENGTH+1)
	tooLongDescription := strings.Repeat("b", domainAuthority.MAX_DESCRIPTION_LENGTH+1)

	tests := []struct {
		description string
		input       domainAuthority.ReplaceInput
		wantField   string
	}{
		{
			description: "empty name",
			input: domainAuthority.ReplaceInput{
				ID:   1,
				Name: "",
			},
			wantField: "name",
		},
		{
			description: "whitespace-only name",
			input: domainAuthority.ReplaceInput{
				ID:   1,
				Name: "   ",
			},
			wantField: "name",
		},
		{
			description: "name longer than 100 runes",
			input: domainAuthority.ReplaceInput{
				ID:   1,
				Name: tooLongName,
			},
			wantField: "name",
		},
		{
			description: "name with newline",
			input: domainAuthority.ReplaceInput{
				ID:   1,
				Name: "Orig\ninal",
			},
			wantField: "name",
		},
		{
			description: "description longer than 500 runes",
			input: domainAuthority.ReplaceInput{
				ID:          1,
				Name:        "Renamed",
				Description: stringPtr(tooLongDescription),
			},
			wantField: "description",
		},
		{
			description: "description with control character",
			input: domainAuthority.ReplaceInput{
				ID:          1,
				Name:        "Renamed",
				Description: stringPtr("bad\tvalue"),
			},
			wantField: "description",
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			f := newFixture(t)
			created := f.create(t, "Original", stringPtr("old description"))

			_, err := f.svc.Replace(f.ctx, tt.input)
			assertValidationError(t, err, tt.wantField)

			// The rejected update must not overwrite the stored entity.
			f.assertAuthorityNotUpdated(t, created.ID, "Original", stringPtr("old description"))
		})
	}
}

func TestService_Update_Duplicate(t *testing.T) {
	f := newFixture(t)
	taken := f.create(t, "Taken", nil)
	other := f.create(t, "Other", stringPtr("other description"))

	_, err := f.svc.Replace(f.ctx, domainAuthority.ReplaceInput{
		ID:          other.ID,
		Name:        taken.Name,
		Description: stringPtr("should not be applied"),
	})
	assertDuplicate(t, err)

	f.assertAuthorityNotUpdated(t, other.ID, "Other", stringPtr("other description"))
}

func TestService_Update_NotFound(t *testing.T) {
	f := newFixture(t)

	_, err := f.svc.Replace(f.ctx, domainAuthority.ReplaceInput{
		ID:   999,
		Name: "New name",
	})
	assertNotFound(t, err)
}

func TestService_Patch_Valid(t *testing.T) {
	f := newFixture(t)
	created := f.create(t, "Original", stringPtr("old description"))

	t.Run("name only keeps the description", func(t *testing.T) {
		output, err := f.svc.Patch(f.ctx, domainAuthority.PatchInput{
			ID:          created.ID,
			Name:        patchString(stringPtr("  Renamed  ")),
			Description: domainAuthority.PatchField{},
		})
		if err != nil {
			t.Fatalf("Patch() returned unexpected error: %v", err)
		}

		if output.Name != "Renamed" {
			t.Errorf("Name = %q, want %q (trimmed)", output.Name, "Renamed")
		}
		if output.Description == nil || *output.Description != "old description" {
			t.Errorf("Description = %v, want %q", output.Description, "old description")
		}
		if output.UpdatedAt == nil {
			t.Errorf("UpdatedAt = nil, want a timestamp on patch")
		}
		f.assertAuthority(t, created.ID, "Renamed", stringPtr("old description"))
	})

	t.Run("description only keeps the name", func(t *testing.T) {
		output, err := f.svc.Patch(f.ctx, domainAuthority.PatchInput{
			ID:          created.ID,
			Name:        domainAuthority.PatchField{},
			Description: patchString(stringPtr("new description")),
		})
		if err != nil {
			t.Fatalf("Patch() returned unexpected error: %v", err)
		}

		if output.Name != "Renamed" {
			t.Errorf("Name = %q, want %q (unchanged)", output.Name, "Renamed")
		}
		if output.Description == nil || *output.Description != "new description" {
			t.Errorf("Description = %v, want %q", output.Description, "new description")
		}
		f.assertAuthority(t, created.ID, "Renamed", stringPtr("new description"))
	})

	t.Run("null description clears it", func(t *testing.T) {
		output, err := f.svc.Patch(f.ctx, domainAuthority.PatchInput{
			ID:          created.ID,
			Name:        domainAuthority.PatchField{},
			Description: patchString(nil),
		})
		if err != nil {
			t.Fatalf("Patch() returned unexpected error: %v", err)
		}

		if output.Description != nil {
			t.Errorf("Description = %q, want nil after clear", *output.Description)
		}
		f.assertAuthority(t, created.ID, "Renamed", nil)
	})

	t.Run("both fields at once", func(t *testing.T) {
		output, err := f.svc.Patch(f.ctx, domainAuthority.PatchInput{
			ID:          created.ID,
			Name:        patchString(stringPtr("Final")),
			Description: patchString(stringPtr("final description")),
		})
		if err != nil {
			t.Fatalf("Patch() returned unexpected error: %v", err)
		}

		if output.Name != "Final" || output.Description == nil || *output.Description != "final description" {
			t.Errorf("got %q/%v, want %q/%q", output.Name, output.Description, "Final", "final description")
		}
		f.assertAuthority(t, created.ID, "Final", stringPtr("final description"))
	})

	t.Run("empty patch is rejected", func(t *testing.T) {
		_, err := f.svc.Patch(f.ctx, domainAuthority.PatchInput{ID: created.ID})
		assertValidationError(t, err, domainAuthority.EMPTY_PATCH_FIELD_TEXT)
		f.assertAuthority(t, created.ID, "Final", stringPtr("final description"))
	})
}

func TestService_Patch_Invalid(t *testing.T) {
	tooLongName := strings.Repeat("a", domainAuthority.MAX_NAME_LENGTH+1)
	tooLongDescription := strings.Repeat("b", domainAuthority.MAX_DESCRIPTION_LENGTH+1)

	tests := []struct {
		description string
		input       domainAuthority.PatchInput
		wantField   string
	}{
		{
			description: "whitespace-only name",
			input: domainAuthority.PatchInput{
				ID:          1,
				Name:        patchString(stringPtr("   ")),
				Description: patchString(stringPtr("should not be applied")),
			},
			wantField: "name",
		},
		{
			description: "name longer than 100 runes",
			input: domainAuthority.PatchInput{
				ID:   1,
				Name: patchString(stringPtr(tooLongName)),
			},
			wantField: "name",
		},
		{
			description: "description longer than 500 runes",
			input: domainAuthority.PatchInput{
				ID:          1,
				Description: patchString(stringPtr(tooLongDescription)),
			},
			wantField: "description",
		},
		{
			description: "description with control character",
			input: domainAuthority.PatchInput{
				ID:          1,
				Description: patchString(stringPtr("bad\nvalue")),
			},
			wantField: "description",
		},
		{
			description: "null name is rejected because the name is required",
			input: domainAuthority.PatchInput{
				ID:   1,
				Name: patchString(nil),
			},
			wantField: "name",
		},
		{
			description: "null name and null description are rejected",
			input: domainAuthority.PatchInput{
				ID:          1,
				Name:        patchString(nil),
				Description: patchString(nil),
			},
			wantField: "name",
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			f := newFixture(t)
			created := f.create(t, "Original", stringPtr("old description"))

			_, err := f.svc.Patch(f.ctx, tt.input)
			assertValidationError(t, err, tt.wantField)

			f.assertAuthorityNotUpdated(t, created.ID, "Original", stringPtr("old description"))
		})
	}
}

func TestService_Patch_Duplicate(t *testing.T) {
	f := newFixture(t)
	taken := f.create(t, "Taken", nil)
	other := f.create(t, "Other", stringPtr("other description"))

	_, err := f.svc.Patch(f.ctx, domainAuthority.PatchInput{
		ID:          other.ID,
		Name:        patchString(stringPtr(taken.Name)),
		Description: domainAuthority.PatchField{},
	})
	assertDuplicate(t, err)

	f.assertAuthorityNotUpdated(t, other.ID, "Other", stringPtr("other description"))
}

func TestService_Patch_NotFound(t *testing.T) {
	f := newFixture(t)

	_, err := f.svc.Patch(f.ctx, domainAuthority.PatchInput{
		ID:   999,
		Name: patchString(stringPtr("New name")),
	})
	assertNotFound(t, err)
}
