package memory

import (
	"context"
	"fmt"
	"go-auth-service/internal/domain"
	entity "go-auth-service/internal/domain/authority"
	"sync"
)

type AuthorityRepository struct {
	byID   map[int64]*entity.Authority
	byName map[string]*entity.Authority
	mtx    sync.RWMutex
	nextID int64
}

func NewAuthorityRepository(db map[int64]*entity.Authority) (*AuthorityRepository, error) {
	repo := &AuthorityRepository{
		byID:   db,
		byName: make(map[string]*entity.Authority),
		nextID: 1,
	}

	err := repo.initFromSeed()
	return repo, err
}

// =============================== READ ===============================

func (r *AuthorityRepository) FindByID(
	ctx context.Context,
	id int64,
) (entity.Authority, error) {
	r.mtx.RLock()
	defer r.mtx.RUnlock()
	data, ok := r.byID[id]
	if !ok {
		return entity.Authority{}, domain.NewDomainError(
			domain.ErrNotFound,
			fmt.Sprintf("Cannot found authority with ID: %d", id),
		)
	}

	return deepCopy(data), nil
}

func (r *AuthorityRepository) FindByIDs(
	ctx context.Context,
	ids []int64,
) ([]entity.Authority, error) {
	var datas []entity.Authority
	r.mtx.RLock()
	defer r.mtx.RUnlock()

	for _, id := range ids {
		data, ok := r.byID[id]
		if !ok {
			return nil, domain.NewDomainError(
				domain.ErrNotFound,
				fmt.Sprintf("Cannot found authority with ID: %d", id),
			)
		}

		datas = append(datas, deepCopy(data))
	}

	return datas, nil
}

func (r *AuthorityRepository) ExistsByName(
	_ context.Context,
	authorityName string,
) (bool, error) {
	r.mtx.RLock()
	defer r.mtx.RUnlock()

	_, exist := r.byName[authorityName]
	return exist, nil
}

// =============================== WRITE ===============================

func (r *AuthorityRepository) Create(
	ctx context.Context,
	authority entity.Authority,
) (entity.Authority, error) {
	r.mtx.Lock()
	defer r.mtx.Unlock()

	if _, exist := r.byName[authority.Name]; exist {
		return entity.Authority{}, domain.NewDomainError(
			domain.ErrDuplicate,
			fmt.Sprintf("Authority with name %s already exist", authority.Name),
		)
	}

	authority.ID = r.nextID
	r.nextID++

	saved := r.saveLocked(authority)
	return saved, nil
}

func (r *AuthorityRepository) Update(
	ctx context.Context,
	authority entity.Authority,
) (entity.Authority, error) {
	r.mtx.Lock()
	defer r.mtx.Unlock()

	old, exists := r.byID[authority.ID]
	if !exists {
		return entity.Authority{}, domain.NewDomainError(
			domain.ErrNotFound,
			fmt.Sprintf(
				"Authority with ID %d doesn't exist",
				authority.ID,
			),
		)
	}

	if old.Name != authority.Name {
		if _, exists := r.byName[authority.Name]; exists {
			return entity.Authority{}, domain.NewDomainError(
				domain.ErrDuplicate,
				fmt.Sprintf(
					"Authority with name %s already exist",
					authority.Name,
				),
			)
		}

		delete(r.byName, old.Name)
	}

	saved := r.saveLocked(authority)
	return saved, nil
}

func (r *AuthorityRepository) DeleteByID(
	ctx context.Context,
	id int64,
) error {
	r.mtx.Lock()
	defer r.mtx.Unlock()

	if authority, exist := r.byID[id]; exist {
		delete(r.byID, id)
		delete(r.byName, authority.Name)
		return nil
	}

	return domain.NewDomainError(
		domain.ErrNotFound,
		fmt.Sprintf("Cannot find authority with ID %d", id),
	)
}

// =============================== UTIL ===============================

func (r *AuthorityRepository) saveLocked(data entity.Authority) entity.Authority {
	isolated := deepCopy(&data)
	r.byID[data.ID] = &isolated
	r.byName[data.Name] = &isolated

	return deepCopy(&isolated)
}

func deepCopy(authority *entity.Authority) entity.Authority {
	cloned := *authority

	if authority.Description != nil {
		description := *authority.Description
		cloned.Description = &description
	}

	if authority.UpdatedAt != nil {
		updatedAt := *authority.UpdatedAt
		cloned.UpdatedAt = &updatedAt
	}

	return cloned
}

func (r *AuthorityRepository) initFromSeed() error {
	if r.byID == nil {
		r.byID = make(map[int64]*entity.Authority, 0)
	}
	if len(r.byID) == 0 {
		return nil
	}

	isolatedDb := make(map[int64]*entity.Authority, len(r.byID))
	nameIdx := make(map[string]*entity.Authority, len(r.byID))
	var maxID int64
	for _, data := range r.byID {
		if maxID < data.ID {
			maxID = data.ID
		}

		isolated := deepCopy(data)
		isolatedDb[data.ID] = &isolated

		if _, exist := nameIdx[data.Name]; exist {
			return domain.NewDomainError(
				domain.ErrDuplicate,
				"Name is unique, failed to build authorityRepo",
			)
		}

		nameIdx[data.Name] = &isolated
	}

	r.nextID = maxID + 1
	r.byID = isolatedDb
	r.byName = nameIdx

	return nil
}
