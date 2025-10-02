package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/krisch/crm-backend/internal/helpers"
)

type LegalEntity struct {
	UUID      uuid.UUID
	Name      string
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

func NewLegalEntity(name string) *LegalEntity {
	le := &LegalEntity{
		UUID:      uuid.New(),
		Name:      name,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	errs, ok := helpers.ValidationStruct(le)
	if !ok {
		panic(errors.New(helpers.Join(errs, ", ")))
	}

	return le
}
