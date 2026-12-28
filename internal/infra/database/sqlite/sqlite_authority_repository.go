package sqlite

import (
	"context"
	"database/sql"
	"go-auth-service/internal/domain"
	entity "go-auth-service/internal/domain/authority"
)

type SqliteAuthorityRepository struct {
	DB *sql.DB
}

func New(db *sql.DB) *SqliteAuthorityRepository {
	return &SqliteAuthorityRepository{
		DB: db,
	}
}

// =============================== READ ===============================

func (s *SqliteAuthorityRepository) FindByID(
	ctx context.Context,
	id int64,
) (entity.Authority, error) {
	// TODO: make implementation

	return entity.Authority{}, domain.NewDomainError(
		domain.ErrInternal,
		"Not implemented yet",
	)
}

func (s *SqliteAuthorityRepository) FindByIDs(
	ctx context.Context,
	ids []int64,
) ([]entity.Authority, error) {
	// TODO: make implementation

	return []entity.Authority{}, domain.NewDomainError(
		domain.ErrInternal,
		"Not implemented yet",
	)
}

func (s *SqliteAuthorityRepository) ExistsByName(
	ctx context.Context,
	authorityName string,
) (bool, error) {

	return false, domain.NewDomainError(
		domain.ErrInternal,
		"Not implemented yet",
	)

}

// =============================== WRITE ===============================

func (s *SqliteAuthorityRepository) Create(
	ctx context.Context,
	authority entity.Authority,
) (entity.Authority, error) {
	// TODO: make implementation sqlite create

	return entity.Authority{}, domain.NewDomainError(
		domain.ErrInternal,
		"Not implemented yet",
	)
}

func (s *SqliteAuthorityRepository) Update(
	ctx context.Context,
	authority entity.Authority,
) (entity.Authority, error) {
	// TODO: make implementation sqlite update

	return entity.Authority{}, domain.NewDomainError(
		domain.ErrInternal,
		"Not implemented yet",
	)
}
func (s *SqliteAuthorityRepository) DeleteByID(
	ctx context.Context,
	id int64,
) error {
	// TODO: make implementation sqlite delete

	return domain.NewDomainError(
		domain.ErrInternal,
		"Not implemented yet",
	)
}

// =============================== UTIL ===============================
