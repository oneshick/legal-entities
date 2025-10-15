package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/krisch/crm-backend/internal/helpers"
)

type LegalEntity struct {
	UUID         uuid.UUID
	Name         string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    *time.Time
	BankAccounts []BankAccount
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

type BankAccount struct {
	UUID                 uuid.UUID
	LegalEntityID        uuid.UUID
	Bic                  string
	BankName             string
	Address              string
	CorrespondentAccount string
	CurrentAccount       string
	Currency             string
	Comment              string
	CreatedAt            time.Time
	UpdatedAt            time.Time
	DeletedAt            *time.Time
}

func NewBankAccount(bic, bank, address, currency, currentAccount, correspondentAccount string, legalEntityID uuid.UUID) (*BankAccount, error) {
	acc := &BankAccount{
		UUID:                 uuid.New(),
		Bic:                  bic,
		BankName:             bank,
		Address:              address,
		Currency:             currency,
		CurrentAccount:       currentAccount,
		CorrespondentAccount: correspondentAccount,
		LegalEntityID:        legalEntityID,
		CreatedAt:            time.Now(),
		UpdatedAt:            time.Now(),
	}

	errs, ok := helpers.ValidationStruct(acc)
	if !ok {
		return nil, errors.New(helpers.Join(errs, ", "))
	}

	return acc, nil
}
