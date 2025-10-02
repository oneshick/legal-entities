package legalentities

import (
	"github.com/google/uuid"
	"github.com/krisch/crm-backend/domain"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(entity *domain.LegalEntity) (*domain.LegalEntity, error) {
	createdEntity, err := s.repo.Create(entity)
	if err != nil {
		return nil, err
	}
	return createdEntity, nil
}

func (s *Service) GetAll() ([]domain.LegalEntity, error) {
	return s.repo.GetAll()
}

func (s *Service) Update(id uuid.UUID, newName string) (*domain.LegalEntity, error) {
	entity, err := s.repo.GetByUUID(id)
	if err != nil {
		return nil, err
	}

	entity.Name = newName

	updatedEntity, err := s.repo.Update(entity)
	if err != nil {
		return nil, err
	}
	return updatedEntity, nil
}

func (s *Service) Delete(id uuid.UUID) error {
	return s.repo.Delete(id)
}
