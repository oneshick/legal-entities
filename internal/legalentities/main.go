package legalentities

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/krisch/crm-backend/domain"
	"github.com/krisch/crm-backend/internal/cache"
	"github.com/krisch/crm-backend/internal/kafka"
)

type Service struct {
	cache             *cache.Service
	repo              *Repository
	legalEntitySender *kafka.LegalEntitySender
	bankAccountSender *kafka.BankAccountSender
}

func NewService(r *Repository, cache *cache.Service, legalEntitySender *kafka.LegalEntitySender, bankAccountSender *kafka.BankAccountSender) *Service {
	return &Service{
		repo:              r,
		cache:             cache,
		legalEntitySender: legalEntitySender,
		bankAccountSender: bankAccountSender,
	}
}

// ======== Методы для юр. лиц ========.
func (s *Service) Create(ctx context.Context, entity *domain.LegalEntity) (*domain.LegalEntity, error) {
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

	s.cache.ClearLegalEntities(ctx)

	return createdEntity, nil
}

func (s *Service) GetAll(ctx context.Context) ([]domain.LegalEntity, error) {
	entities, err := s.cache.GetLegalEntities(ctx)
	if err == nil {
		return entities, nil
	}

	entities, err = s.repo.GetAll()
	if err != nil {
		return nil, err
	}

	s.cache.CacheLegalEntities(ctx, entities)
	return entities, nil
}

func (s *Service) Update(ctx context.Context, id uuid.UUID, newName string) (*domain.LegalEntity, error) {
	entity, err := s.repo.GetByUUID(id)
	if err != nil {
		return nil, err
	}
	entity.Name = newName

	updatedEntity, err := s.repo.Update(entity)
	if err != nil {
		return nil, err
	}

	s.cache.ClearLegalEntities(ctx)
	return updatedEntity, nil
}

func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	err := s.repo.Delete(id)
	if err != nil {
		return err
	}

	s.cache.ClearLegalEntities(ctx)

	return nil
}

// ======== Методы для банковских счетов ========.
func (s *Service) GetAllBankAccounts(ctx context.Context) ([]domain.BankAccount, error) {
	accounts, err := s.cache.GetBankAccounts(ctx)
	if err == nil {
		return accounts, nil
	}

	accounts, err = s.repo.GetAllBankAccounts()
	if err != nil {
		return nil, err
	}

	s.cache.CacheBankAccounts(ctx, accounts)
	return accounts, nil
}

func (s *Service) CreateBankAccount(ctx context.Context, account *domain.BankAccount) (*domain.BankAccount, error) {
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
	s.cache.ClearBankAccounts(ctx)
	return createdAccount, nil
}

func (s *Service) UpdateBankAccount(ctx context.Context, account *domain.BankAccount) (*domain.BankAccount, error) {
	updatedAccount, err := s.repo.UpdateBankAccount(account)
	if err != nil {
		return nil, err
	}

	s.cache.ClearBankAccounts(ctx)

	return updatedAccount, nil
}

func (s *Service) GetBankAccountsByLegalEntityID(ctx context.Context, legalEntityID uuid.UUID) ([]domain.BankAccount, error) {
	entity, err := s.repo.GetLegalEntityWithBankAccounts(legalEntityID)
	if err != nil {
		return nil, err
	}
	return entity.BankAccounts, nil
}

func (s *Service) DeleteBankAccount(ctx context.Context, accountID uuid.UUID) error {
	err := s.repo.DeleteBankAccount(accountID)
	if err != nil {
		return err
	}

	s.cache.ClearBankAccounts(ctx)

	return nil
}
