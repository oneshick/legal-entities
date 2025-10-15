package legalentities

import (
	"time"

	"github.com/google/uuid"
)

type LegalEntity struct {
	UUID         uuid.UUID     `json:"uuid" gorm:"primaryKey;type:uuid;default:uuid_generate_v4()"`
	Name         string        `json:"name" gorm:"unique;not null"`
	CreatedAt    time.Time     `json:"created_at" gorm:"<-:create;"`
	UpdatedAt    time.Time     `json:"updated_at" gorm:"autoUpdateTime"`
	DeletedAt    *time.Time    `json:"deleted_at"`
	BankAccounts []BankAccount `json:"bank_accounts" gorm:"foreignKey:LegalEntityID;constraint:OnDelete:CASCADE"`
}

type BankAccount struct {
	UUID                 uuid.UUID  `db:"uuid" json:"uuid"`
	LegalEntityID        uuid.UUID  `db:"legal_entity_id" json:"legal_entity_id"`
	Bic                  string     `db:"bic" json:"bic"`
	BankName             string     `db:"bank_name" json:"bank_name"`
	Address              string     `db:"address" json:"address"`
	CorrespondentAccount string     `db:"correspondent_account" json:"correspondent_account"`
	CurrentAccount       string     `db:"current_account" json:"current_account"`
	Currency             string     `db:"currency" json:"currency"`
	Comment              string     `db:"comment" json:"comment"`
	CreatedAt            time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt            time.Time  `db:"updated_at" json:"updated_at"`
	DeletedAt            *time.Time `db:"deleted_at" json:"deleted_at,omitempty"`
}
