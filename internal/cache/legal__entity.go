package cache

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/krisch/crm-backend/domain"
	"github.com/sirupsen/logrus"
)

func (s *Service) CacheLegalEntities(ctx context.Context, entities []domain.LegalEntity) {
	if s.cacheLegalEntitiesTTL == 0 {
		logrus.WithField("cache", "legal_entities").Debug("cache is disabled")
		return
	}

	key := "cache:legal_entities"

	entityJSONToStore, err := json.Marshal(&entities)
	if err != nil {
		logrus.Error("CacheLegalEntities: marshal error", err)
		return
	}

	err = s.repo.rds.SetStr(ctx, key, string(entityJSONToStore), s.cacheLegalEntitiesTTL)
	if err != nil {
		logrus.Error("CacheLegalEntities: redis error", err)
	}

	logrus.Debugf("cache stored for %vs", s.cacheLegalEntitiesTTL)
}

func (s *Service) GetLegalEntities(ctx context.Context) ([]domain.LegalEntity, error) {
	if s.cacheLegalEntitiesTTL == 0 {
		return nil, errors.New("cache is disabled")
	}

	key := "cache:legal_entities"
	entityJSON, err := s.repo.rds.GetStr(ctx, key)

	if err != nil || entityJSON == "" {
		return nil, errors.New("cache miss")
	}

	var entities []domain.LegalEntity
	err = json.Unmarshal([]byte(entityJSON), &entities)
	if err != nil {
		logrus.Error("[module:cache] GetLegalEntities: unmarshal error", err)
		return nil, err
	}

	logrus.Info("[module:cache] GetLegalEntities: from redis")
	return entities, nil
}

func (s *Service) ClearLegalEntities(ctx context.Context) {
	logrus.Debug("[module:cache] clearing legal entities cache")

	err := s.repo.rds.Del(ctx, "cache:legal_entities")
	if err != nil {
		logrus.Error("[module:cache] ClearLegalEntities: ", err)
		return
	}

	logrus.Debug("[module:cache] legal entities cache cleared successfully")
}
