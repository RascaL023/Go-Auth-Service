package postgres

import (
	"context"
	"go-auth-service/internal/domain"
	entity "go-auth-service/internal/domain/authority"

	"github.com/jackc/pgx/v5/pgxpool"
)

type AuthorityRepository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *AuthorityRepository {
	return &AuthorityRepository{
		pool: pool,
	}
}

// =============================== READ ===============================

func (r *AuthorityRepository) FindByID(
	ctx context.Context,
	id int64,
) (entity.Authority, error) {
	// TODO: make implementation

	return entity.Authority{}, domain.NewDomainError(
		domain.ErrInternal,
		"Not implemented yet",
	)
}

func (r *AuthorityRepository) FindByIDs(
	ctx context.Context,
	ids []int64,
) ([]entity.Authority, error) {
	// TODO: make implementation

	return []entity.Authority{}, domain.NewDomainError(
		domain.ErrInternal,
		"Not implemented yet",
	)
}

func (r *AuthorityRepository) ExistsByName(
	ctx context.Context,
	authorityName string,
) (bool, error) {

	return false, domain.NewDomainError(
		domain.ErrInternal,
		"Not implemented yet",
	)
}

// =============================== WRITE ===============================

func (r *AuthorityRepository) Create(
	ctx context.Context,
	authority entity.Authority,
) (entity.Authority, error) {
	// TODO: make implementation postgre create

	return entity.Authority{}, domain.NewDomainError(
		domain.ErrInternal,
		"Not implemented yet",
	)
}

func (r *AuthorityRepository) Update(
	ctx context.Context,
	authority entity.Authority,
) (entity.Authority, error) {
	// TODO: make implementation postgre update

	return entity.Authority{}, domain.NewDomainError(
		domain.ErrInternal,
		"Not implemented yet",
	)
}
func (r *AuthorityRepository) DeleteByID(
	ctx context.Context,
	id int64,
) error {
	// TODO: make implementation postgre delete

	return domain.NewDomainError(
		domain.ErrInternal,
		"Not implemented yet",
	)
}

// =============================== UTIL ===============================
