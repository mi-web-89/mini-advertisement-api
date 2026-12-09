package ads

import (
	"context"
	"mini-advertisement-api/pkg/logger"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type get struct {
	repository *gorm.DB
	logger     logger.Logger
}

func (g get) GetByID(ctx context.Context, id uint) (Ad, error) {
	ad := new(Ad)

	if err := g.repository.
		WithContext(ctx).
		Preload(clause.Associations).
		First(ad, "id = ?", id).Error; err != nil {
		g.logger.Error("failed to fetch ad by ID", logger.Field{
			Key:   "Error",
			Value: err,
		})
		return Ad{}, err
	}

	g.logger.Debug("ad fetched", logger.Field{Key: "ad_id", Value: id})
	return *ad, nil
}
