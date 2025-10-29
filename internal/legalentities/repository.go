package legalentities

import (
	"errors"

	"github.com/google/uuid"
	"github.com/krisch/crm-backend/domain"
	"github.com/krisch/crm-backend/pkg/postgres"
	"gorm.io/gorm"
)

var ErrNotFound = errors.New("legal entity not found")

type Repository struct {
	gorm *postgres.GDB
}

func NewRepository(db *postgres.GDB) *Repository {
	return &Repository{gorm: db}
}

// ========== Методы для юр. лиц ==========

func (r *Repository) Create(entity *domain.LegalEntity) (*domain.LegalEntity, error) {
	orm := &LegalEntity{
		UUID: entity.UUID,
		Name: entity.Name,
	}

	if err := r.gorm.DB.Create(orm).Error; err != nil {
		return nil, err
	}

	return &domain.LegalEntity{
		UUID:      orm.UUID,
		Name:      orm.Name,
		CreatedAt: orm.CreatedAt,
		UpdatedAt: orm.UpdatedAt,
		DeletedAt: orm.DeletedAt,
	}, nil
}

func (r *Repository) GetAll() ([]domain.LegalEntity, error) {
	var ormEntities []LegalEntity
	if err := r.gorm.DB.Find(&ormEntities).Error; err != nil {
		return nil, err
	}

	entities := make([]domain.LegalEntity, 0, len(ormEntities))
	for _, orm := range ormEntities {
		entities = append(entities, domain.LegalEntity{
			UUID:      orm.UUID,
			Name:      orm.Name,
			CreatedAt: orm.CreatedAt,
			UpdatedAt: orm.UpdatedAt,
			DeletedAt: orm.DeletedAt,
		})
	}
	return entities, nil
}

func (r *Repository) GetByUUID(id uuid.UUID) (*domain.LegalEntity, error) {
	var dbEntity LegalEntity
	err := r.gorm.DB.Where("uuid = ?", id).First(&dbEntity).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &domain.LegalEntity{
		UUID:      dbEntity.UUID,
		Name:      dbEntity.Name,
		CreatedAt: dbEntity.CreatedAt,
		UpdatedAt: dbEntity.UpdatedAt,
		DeletedAt: dbEntity.DeletedAt,
	}, nil
}

func (r *Repository) Update(entity *domain.LegalEntity) (*domain.LegalEntity, error) {
	orm := &LegalEntity{Name: entity.Name}
	if err := r.gorm.DB.Model(&LegalEntity{}).Where("uuid = ?", entity.UUID).Updates(orm).Error; err != nil {
		return nil, err
	}

	updatedOrm := &LegalEntity{}
	if err := r.gorm.DB.Where("uuid = ?", entity.UUID).First(updatedOrm).Error; err != nil {
		return nil, err
	}

	return &domain.LegalEntity{
		UUID:      updatedOrm.UUID,
		Name:      updatedOrm.Name,
		CreatedAt: updatedOrm.CreatedAt,
		UpdatedAt: updatedOrm.UpdatedAt,
		DeletedAt: updatedOrm.DeletedAt,
	}, nil
}

func (r *Repository) Delete(id uuid.UUID) error {
	return r.gorm.DB.Delete(&LegalEntity{}, "uuid = ?", id).Error
}

// ========== Методы для банковских счетов ==========

func (r *Repository) GetAllBankAccounts() ([]domain.BankAccount, error) {
	var ormAccounts []BankAccount
	err := r.gorm.DB.Where("deleted_at IS NULL").Find(&ormAccounts).Error
	if err != nil {
		return nil, err
	}

	accounts := make([]domain.BankAccount, len(ormAccounts))
	for i, acc := range ormAccounts {
		accounts[i] = domain.BankAccount{
			UUID:                 acc.UUID,
			LegalEntityID:        acc.LegalEntityID,
			Bic:                  acc.Bic,
			BankName:             acc.BankName,
			Address:              acc.Address,
			CorrespondentAccount: acc.CorrespondentAccount,
			CurrentAccount:       acc.CurrentAccount,
			Currency:             acc.Currency,
			Comment:              acc.Comment,
			CreatedAt:            acc.CreatedAt,
			UpdatedAt:            acc.UpdatedAt,
			DeletedAt:            acc.DeletedAt,
		}
	}
	return accounts, nil
}

func (r *Repository) GetLegalEntityWithBankAccounts(id uuid.UUID) (*domain.LegalEntity, error) {
	var ormEntity LegalEntity
	err := r.gorm.DB.Preload("BankAccounts", "deleted_at IS NULL").First(&ormEntity, "uuid = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	entity := &domain.LegalEntity{
		UUID:         ormEntity.UUID,
		Name:         ormEntity.Name,
		CreatedAt:    ormEntity.CreatedAt,
		UpdatedAt:    ormEntity.UpdatedAt,
		DeletedAt:    ormEntity.DeletedAt,
		BankAccounts: make([]domain.BankAccount, len(ormEntity.BankAccounts)),
	}
	for i, acc := range ormEntity.BankAccounts {
		entity.BankAccounts[i] = domain.BankAccount{
			UUID:                 acc.UUID,
			LegalEntityID:        acc.LegalEntityID,
			Bic:                  acc.Bic,
			BankName:             acc.BankName,
			Address:              acc.Address,
			CorrespondentAccount: acc.CorrespondentAccount,
			CurrentAccount:       acc.CurrentAccount,
			Currency:             acc.Currency,
			Comment:              acc.Comment,
			CreatedAt:            acc.CreatedAt,
			UpdatedAt:            acc.UpdatedAt,
			DeletedAt:            acc.DeletedAt,
		}
	}

	return entity, nil
}

func (r *Repository) CreateBankAccount(account *domain.BankAccount) (*domain.BankAccount, error) {
	orm := &BankAccount{
		UUID:                 account.UUID,
		LegalEntityID:        account.LegalEntityID,
		Bic:                  account.Bic,
		BankName:             account.BankName,
		Address:              account.Address,
		CorrespondentAccount: account.CorrespondentAccount,
		CurrentAccount:       account.CurrentAccount,
		Currency:             account.Currency,
		Comment:              account.Comment,
	}

	if err := r.gorm.DB.Create(orm).Error; err != nil {
		return nil, err
	}

	return &domain.BankAccount{
		UUID:                 orm.UUID,
		LegalEntityID:        orm.LegalEntityID,
		Bic:                  orm.Bic,
		BankName:             orm.BankName,
		Address:              orm.Address,
		CorrespondentAccount: orm.CorrespondentAccount,
		CurrentAccount:       orm.CurrentAccount,
		Currency:             orm.Currency,
		Comment:              orm.Comment,
		CreatedAt:            orm.CreatedAt,
		UpdatedAt:            orm.UpdatedAt,
		DeletedAt:            orm.DeletedAt,
	}, nil
}

func (r *Repository) UpdateBankAccount(account *domain.BankAccount) (*domain.BankAccount, error) {
	orm := &BankAccount{
		Bic:                  account.Bic,
		BankName:             account.BankName,
		Address:              account.Address,
		CorrespondentAccount: account.CorrespondentAccount,
		CurrentAccount:       account.CurrentAccount,
		Currency:             account.Currency,
		Comment:              account.Comment,
	}

	if err := r.gorm.DB.Model(&BankAccount{}).Where("uuid = ?", account.UUID).Updates(orm).Error; err != nil {
		return nil, err
	}

	updatedOrm := &BankAccount{}
	if err := r.gorm.DB.Where("uuid = ?", account.UUID).First(updatedOrm).Error; err != nil {
		return nil, err
	}

	return &domain.BankAccount{
		UUID:                 updatedOrm.UUID,
		LegalEntityID:        updatedOrm.LegalEntityID,
		Bic:                  updatedOrm.Bic,
		BankName:             updatedOrm.BankName,
		Address:              updatedOrm.Address,
		CorrespondentAccount: updatedOrm.CorrespondentAccount,
		CurrentAccount:       updatedOrm.CurrentAccount,
		Currency:             updatedOrm.Currency,
		Comment:              updatedOrm.Comment,
		CreatedAt:            updatedOrm.CreatedAt,
		UpdatedAt:            updatedOrm.UpdatedAt,
		DeletedAt:            updatedOrm.DeletedAt,
	}, nil
}

func (r *Repository) DeleteBankAccount(accountID uuid.UUID) error {
	return r.gorm.DB.
		Where("uuid = ?", accountID).Delete(&BankAccount{}).Error
}
