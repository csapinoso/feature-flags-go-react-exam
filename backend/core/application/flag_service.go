package application

import "feature-flags-backend/core/domain"

type FlagService struct {
	repo domain.FlagRepository
}

func NewFlagService(repo domain.FlagRepository) *FlagService {
	return &FlagService{repo: repo}
}

func (s *FlagService) ListFlags() ([]domain.Flag, error) {
	return s.repo.FindAll()
}

func (s *FlagService) GetFlag(key string) (domain.Flag, error) {
	return s.repo.FindByKey(key)
}

func (s *FlagService) CreateFlag(key string, enabled bool) (domain.Flag, error) {
	flag, err := domain.NewFlag(key, enabled)
	if err != nil {
		return domain.Flag{}, err
	}
	if err := s.repo.Save(flag); err != nil {
		return domain.Flag{}, err
	}
	return flag, nil
}

func (s *FlagService) ToggleFlag(key string, enabled bool) (domain.Flag, error) {
	flag, err := s.repo.FindByKey(key)
	if err != nil {
		return domain.Flag{}, err
	}

	if enabled {
		flag.Enable()
	} else {
		flag.Disable()
	}

	if err := s.repo.Update(flag); err != nil {
		return domain.Flag{}, err
	}
	return flag, nil
}
