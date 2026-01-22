package cache

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/krisch/crm-backend/domain"
	"github.com/sirupsen/logrus"
)

func (s *Service) CacheBankAccounts(ctx context.Context, accounts []domain.BankAccount) {
	if s.cacheBankAccountsTTL == 0 {
		logrus.WithField("cache", "bank_account").Debug("cache is disabled")
		return
	}

	key := "cache:bank_accounts"

	entityJSONToStore, err := json.Marshal(&accounts)
	if err != nil {
		logrus.Error("CacheBankAccounts: marshal error", err)
		return
	}

	err = s.repo.rds.SetStr(ctx, key, string(entityJSONToStore), s.cacheBankAccountsTTL)
	if err != nil {
		logrus.Error("CacheBankAccounts: redis error", err)
	}

	logrus.Debugf("cache stored for %vs", s.cacheBankAccountsTTL)
}

func (s *Service) GetBankAccounts(ctx context.Context) ([]domain.BankAccount, error) {
	if s.cacheBankAccountsTTL == 0 {
		return nil, errors.New("cache is disabled")
	}

	key := "cache:bank_accounts"
	entityJSON, err := s.repo.rds.GetStr(ctx, key)

	if err != nil || entityJSON == "" {
		return nil, errors.New("cache miss")
	}

	var accounts []domain.BankAccount
	err = json.Unmarshal([]byte(entityJSON), &accounts)
	if err != nil {
		logrus.Error("[module:cache] GetBankAccounts: unmarshal error", err)
		return nil, err
	}

	logrus.Info("[module:cache] GetBankAccounts: from redis")
	return accounts, nil
}

func (s *Service) ClearBankAccounts(ctx context.Context) {
	logrus.Debug("[module:cache] clearing bank accounts cache")

	err := s.repo.rds.Del(ctx, "cache:bank_accounts")
	if err != nil {
		logrus.Error("[module:cache] ClearBankAccounts: ", err)
		return
	}

	logrus.Debug("[module:cache] bank accounts cache cleared successfully")
}
