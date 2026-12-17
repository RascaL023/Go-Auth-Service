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
	if err := s.throwIfNameExist(ctx, input.Name); err != nil {
		return Output{}, err
	}

	authority := Authority{
		Name:        input.Name,
		Description: input.Description,
		CreatedAt:   time.Now().Unix(),
	}

	created, err := s.repo.Create(ctx, authority)
	if err != nil {
		return Output{}, err
	}

	return toOutput(created), nil
}

func (s *Service) Update(
	ctx context.Context,
	input UpdateInput,
) (Output, error) {
	existing, err := s.repo.FindByID(ctx, input.ID)
	if err != nil {
		return Output{}, err
	}

	if existing.Name != input.Name {
		if err := s.throwIfNameExist(ctx, input.Name); err != nil {
			return Output{}, err
		}
	}

	now := time.Now().Unix()
	updated := existing
	updated.Name = input.Name
	updated.Description = input.Description
	updated.UpdatedAt = &now

	saved, err := s.repo.Update(ctx, updated)
	if err != nil {
		return Output{}, err
	}

	return toOutput(saved), nil
}

func (s *Service) DeleteByID(
	ctx context.Context,
	id int64,
) error {
	err := s.repo.DeleteByID(ctx, id)
	if err != nil {
		return err
	}

	return nil
}

// ========== UTIL ==========

func (s *Service) throwIfNameExist(ctx context.Context, name string) error {
	exist, err := s.repo.ExistByName(ctx, name)
	if err != nil {
		return err
	}

	if exist {
		return domain.NewDomainError(
			domain.ErrDuplicate,
			fmt.Sprintf(
				"Authority with name %s already exist, name must be unique",
				name,
			),
		)
	}

	return nil
}
