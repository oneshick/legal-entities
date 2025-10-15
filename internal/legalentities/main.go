package legalentities

import (
	"github.com/google/uuid"
	"github.com/krisch/crm-backend/domain"
)

type Service struct {
	repo *Repository
}

func NewService(r *Repository) *Service {
	return &Service{repo: r}
}

// ======== Методы для юр. лиц ========.
func (s *Service) Create(entity *domain.LegalEntity) (*domain.LegalEntity, error) {
	return s.repo.Create(entity)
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
	return s.repo.Update(entity)
}

func (s *Service) Delete(id uuid.UUID) error {
	return s.repo.Delete(id)
}

// ======== Методы для банковских счетов ========.
func (s *Service) GetAllBankAccounts(legalEntityID uuid.UUID) ([]domain.BankAccount, error) {
	entity, err := s.repo.GetLegalEntityWithBankAccounts(legalEntityID)
	if err != nil {
		return nil, err
	}
	return entity.BankAccounts, nil
}

func (s *Service) CreateBankAccount(account *domain.BankAccount) (*domain.BankAccount, error) {
	return s.repo.CreateBankAccount(account)
}

func (s *Service) UpdateBankAccount(account *domain.BankAccount) (*domain.BankAccount, error) {
	return s.repo.UpdateBankAccount(account)
}

func (s *Service) GetBankAccountByID(accountID uuid.UUID) (*domain.BankAccount, error) {
	return s.repo.GetBankAccountByID(accountID)
}

func (s *Service) DeleteBankAccount(accountID uuid.UUID) error {
	return s.repo.DeleteBankAccount(accountID)
}
