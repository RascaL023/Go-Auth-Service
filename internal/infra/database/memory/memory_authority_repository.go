package memory

import (
	"context"
	"fmt"
	"go-auth-service/internal/domain"
	entity "go-auth-service/internal/domain/authority"
	"sync"
)

type MemoryAuthorityRepository struct {
	db        map[int64]*entity.Authority
	mtx       sync.RWMutex
	nameIndex map[string]*entity.Authority
	lastID    int64
}

func New(db map[int64]*entity.Authority) (*MemoryAuthorityRepository, error) {
	repo := &MemoryAuthorityRepository{
		db:        db,
		nameIndex: make(map[string]*entity.Authority),
		lastID:    1,
	}

	err := repo.build()
	return repo, err
}

// =============================== READ ===============================

func (m *MemoryAuthorityRepository) FindByID(
	ctx context.Context,
	id int64,
) (entity.Authority, error) {
	m.mtx.RLock()
	defer m.mtx.RUnlock()
	data, ok := m.db[id]
	if !ok {
		return entity.Authority{}, domain.NewDomainError(
			domain.ErrNotFound,
			fmt.Sprintf("Cannot found authority with ID: %d", id),
		)
	}

	return deepCopy(data), nil
}

func (m *MemoryAuthorityRepository) FindByIDs(
	ctx context.Context,
	ids []int64,
) ([]entity.Authority, error) {
	var datas []entity.Authority
	m.mtx.RLock()
	defer m.mtx.RUnlock()

	for _, id := range ids {
		data, ok := m.db[id]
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

func (m *MemoryAuthorityRepository) ExistsByName(
	_ context.Context,
	authorityName string,
) (bool, error) {
	m.mtx.RLock()
	defer m.mtx.RUnlock()

	_, exist := m.nameIndex[authorityName]
	return exist, nil
}

// =============================== WRITE ===============================

func (m *MemoryAuthorityRepository) Create(
	ctx context.Context,
	authority entity.Authority,
) (entity.Authority, error) {
	m.mtx.Lock()
	defer m.mtx.Unlock()

	if _, exist := m.nameIndex[authority.Name]; exist {
		return entity.Authority{}, domain.NewDomainError(
			domain.ErrDuplicate,
			fmt.Sprintf("Authority with name %s already exist", authority.Name),
		)
	}

	authority.ID = m.lastID
	m.lastID++

	saved := m.save(authority)
	return saved, nil
}

func (m *MemoryAuthorityRepository) Update(
	ctx context.Context,
	authority entity.Authority,
) (entity.Authority, error) {
	m.mtx.Lock()
	defer m.mtx.Unlock()

	old, exists := m.db[authority.ID]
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
		if _, exists := m.nameIndex[authority.Name]; exists {
			return entity.Authority{}, domain.NewDomainError(
				domain.ErrDuplicate,
				fmt.Sprintf(
					"Authority with name %s already exist",
					authority.Name,
				),
			)
		}

		delete(m.nameIndex, old.Name)
	}

	saved := m.save(authority)
	return saved, nil
}

func (m *MemoryAuthorityRepository) DeleteByID(
	ctx context.Context,
	id int64,
) error {
	m.mtx.Lock()
	defer m.mtx.Unlock()

	if authority, exist := m.db[id]; exist {
		delete(m.db, id)
		delete(m.nameIndex, authority.Name)
		return nil
	}

	return domain.NewDomainError(
		domain.ErrNotFound,
		fmt.Sprintf("Cannot find authority with ID %d", id),
	)
}

// =============================== UTIL ===============================

func (m *MemoryAuthorityRepository) save(data entity.Authority) entity.Authority {
	isolated := deepCopy(&data)
	m.db[data.ID] = &isolated
	m.nameIndex[data.Name] = &isolated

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

func (m *MemoryAuthorityRepository) build() error {
	if m.db == nil {
		m.db = make(map[int64]*entity.Authority, 0)
	}
	if len(m.db) == 0 {
		return nil
	}

	isolatedDb := make(map[int64]*entity.Authority, len(m.db))
	nameIdx := make(map[string]*entity.Authority, len(m.db))
	var maxID int64
	for _, data := range m.db {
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

	m.lastID = maxID + 1
	m.db = isolatedDb
	m.nameIndex = nameIdx

	return nil
}
