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

func (r *Repository) Create(entity *domain.LegalEntity) (*domain.LegalEntity, error) {
	orm := &LegalEntity{
		UUID: entity.UUID,
		Name: entity.Name,
	}

	if err := r.gorm.DB.Create(orm).Error; err != nil {
		return nil, err
	}

	created := &domain.LegalEntity{
		UUID:      orm.UUID,
		Name:      orm.Name,
		CreatedAt: orm.CreatedAt,
		UpdatedAt: orm.UpdatedAt,
		DeletedAt: orm.DeletedAt,
	}

	return created, nil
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

	entity := &domain.LegalEntity{
		UUID:      dbEntity.UUID,
		Name:      dbEntity.Name,
		CreatedAt: dbEntity.CreatedAt,
		UpdatedAt: dbEntity.UpdatedAt,
		DeletedAt: dbEntity.DeletedAt,
	}

	return entity, nil
}

func (r *Repository) Update(entity *domain.LegalEntity) (*domain.LegalEntity, error) {
	orm := &LegalEntity{
		Name: entity.Name,
	}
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
