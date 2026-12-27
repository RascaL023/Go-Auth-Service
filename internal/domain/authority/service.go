package authority

import (
	"context"
	"fmt"
	"go-auth-service/internal/domain"
	"time"
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
	}
}

const EMPTY_PATCH_FIELD_TEXT = "request"

// ============================== READ ==============================

func (s *Service) GetByID(
	ctx context.Context,
	id int64,
) (Output, error) {
	authority, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return Output{}, err
	}

	return toOutput(authority), nil
}

func (s *Service) GetByIDs(
	ctx context.Context,
	ids []int64,
) ([]Output, error) {
	authorities, err := s.repo.FindByIDs(ctx, ids)
	if err != nil {
		return []Output{}, err
	}

	if authorities == nil {
		return nil, nil
	}

	outputs := make([]Output, 0, len(authorities))
	for _, authority := range authorities {
		outputs = append(outputs, toOutput(authority))
	}

	return outputs, nil
}

// ============================== WRITE ==============================

func (s *Service) Create(
	ctx context.Context,
	input CreateInput,
) (Output, error) {
	created, err := NewAuthority(input.Name, input.Description)
	if err != nil {
		return Output{}, err
	}

	if err := s.ensureNameAvailable(ctx, created.Name); err != nil {
		return Output{}, err
	}

	created.CreatedAt = time.Now().Unix()

	saved, err := s.repo.Create(ctx, created)
	if err != nil {
		return Output{}, err
	}

	return toOutput(saved), nil
}

func (s *Service) ReplaceAll(
	ctx context.Context,
	input UpdateInput,
) (Output, error) {
	existing, err := s.repo.FindByID(ctx, input.ID)
	if err != nil {
		return Output{}, err
	}

	updated, err := existing.ReplaceAll(input.Name, input.Description)
	if err != nil {
		return Output{}, err
	}

	return s.persistUpdate(ctx, existing, updated)
}

func (s *Service) ApplyPatch(
	ctx context.Context,
	input PatchInput,
) (Output, error) {
	if !input.Name.Set && !input.Description.Set {
		return Output{}, domain.NewValidationError(
			domain.FieldError{
				Field:   EMPTY_PATCH_FIELD_TEXT,
				Message: "at least one field must be provided",
			},
		)
	}

	existing, err := s.repo.FindByID(ctx, input.ID)
	if err != nil {
		return Output{}, err
	}

	updated, err := existing.ApplyPatch(input.Name, input.Description)
	if err != nil {
		return Output{}, err
	}

	return s.persistUpdate(ctx, existing, updated)
}

func (s *Service) DeleteByID(ctx context.Context, id int64) error {
	return s.repo.DeleteByID(ctx, id)
}

// ========== UTIL ==========

// Single source of update validation so the rules can't drift apart.
func (s *Service) persistUpdate(
	ctx context.Context,
	existing, updated Authority,
) (Output, error) {
	if updated.Name != existing.Name {
		if err := s.ensureNameAvailable(ctx, updated.Name); err != nil {
			return Output{}, err
		}
	}

	updated.UpdatedAt = new(time.Now().Unix())

	saved, err := s.repo.Update(ctx, updated)
	if err != nil {
		return Output{}, err
	}

	return toOutput(saved), nil
}

func (s *Service) ensureNameAvailable(ctx context.Context, name string) error {
	exist, err := s.repo.ExistByName(ctx, name)
	if err != nil {
		return err
	}

	if exist {
		return domain.NewDomainError(
			domain.ErrDuplicate,
			fmt.Sprintf("authority %q already exists", name),
		)
	}

	return nil
}
