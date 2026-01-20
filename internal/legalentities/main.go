package legalentities

import (
	"time"

	"github.com/google/uuid"
	"github.com/krisch/crm-backend/domain"
	"github.com/krisch/crm-backend/internal/kafka"
)

type Service struct {
	repo              *Repository
	legalEntitySender *kafka.LegalEntitySender
	bankAccountSender *kafka.BankAccountSender
}

func NewService(r *Repository, legalEntitySender *kafka.LegalEntitySender, bankAccountSender *kafka.BankAccountSender) *Service {
	return &Service{
		repo:              r,
		legalEntitySender: legalEntitySender,
		bankAccountSender: bankAccountSender,
	}
}

// ======== Методы для юр. лиц ========.
func (s *Service) Create(entity *domain.LegalEntity) (*domain.LegalEntity, error) {
	createdEntity, err := s.repo.Create(entity)
	if err != nil {
		return nil, err
	}

	if s.legalEntitySender != nil {
		message := kafka.CreateMessage{
			ID:        createdEntity.UUID.String(),
			CreatedAt: time.Now(),
		}

		go func() {
			if err := s.legalEntitySender.Send(message); err != nil {
				println("Failed to send Kafka message:", err)
			}
		}()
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
	return s.repo.Update(entity)
}

func (s *Service) Delete(id uuid.UUID) error {
	return s.repo.Delete(id)
}

// ======== Методы для банковских счетов ========.
func (s *Service) GetAllBankAccounts() ([]domain.BankAccount, error) {
	return s.repo.GetAllBankAccounts()
}

func (s *Service) CreateBankAccount(account *domain.BankAccount) (*domain.BankAccount, error) {
	createdAccount, err := s.repo.CreateBankAccount(account)
	if err != nil {
		return nil, err
	}

	if s.bankAccountSender != nil {
		message := kafka.CreateMessage{
			ID:        createdAccount.UUID.String(),
			CreatedAt: time.Now(),
		}

		go func() {
			if err := s.bankAccountSender.Send(message); err != nil {
				println("Failed to send Kafka message:", err)
			}
		}()
	}
	return createdAccount, nil
}

func (s *Service) UpdateBankAccount(account *domain.BankAccount) (*domain.BankAccount, error) {
	return s.repo.UpdateBankAccount(account)
}

func (s *Service) GetBankAccountsByLegalEntityID(legalEntityID uuid.UUID) ([]domain.BankAccount, error) {
	entity, err := s.repo.GetLegalEntityWithBankAccounts(legalEntityID)
	if err != nil {
		return nil, err
	}
	return entity.BankAccounts, nil
}

func (s *Service) DeleteBankAccount(accountID uuid.UUID) error {
	return s.repo.DeleteBankAccount(accountID)
}
