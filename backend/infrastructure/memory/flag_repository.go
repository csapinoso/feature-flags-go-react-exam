package memory

import (
	"feature-flags-backend/core/domain"
	"sync"
)

type FlagRepository struct {
	mu    sync.RWMutex
	flags []domain.Flag
}

func NewFlagRepository(seed ...domain.Flag) *FlagRepository {
	return &FlagRepository{flags: append([]domain.Flag{}, seed...)}
}

func (r *FlagRepository) FindAll() ([]domain.Flag, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]domain.Flag, len(r.flags))
	copy(out, r.flags)
	return out, nil
}

func (r *FlagRepository) FindByKey(key string) (domain.Flag, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, f := range r.flags {
		if f.Key() == key {
			return f, nil
		}
	}
	return domain.Flag{}, domain.ErrFlagNotFound
}

func (r *FlagRepository) Save(flag domain.Flag) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, f := range r.flags {
		if f.Key() == flag.Key() {
			return domain.ErrFlagAlreadyExists
		}
	}
	r.flags = append(r.flags, flag)
	return nil
}

func (r *FlagRepository) Update(flag domain.Flag) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, f := range r.flags {
		if f.Key() == flag.Key() {
			r.flags[i] = flag
			return nil
		}
	}
	return domain.ErrFlagNotFound
}
