package ads

import (
	"context"
	"mini-advertisement-api/db/models"
	"mini-advertisement-api/pkg/logger"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type create struct {
	repository *gorm.DB
	logger     logger.Logger
}

func (c create) Create(ctx context.Context, adReq *AdRequest) (Ad, error) {
	ad := models.Ad{
		Title:      adReq.Title,
		Content:    adReq.Content,
		Engagement: adReq.Engagement,
		ImageID:    adReq.ImageID,
		ImageLink:  adReq.ImageLink,
		ProductID:  adReq.ProductID,
	}

	result := c.repository.WithContext(ctx).Create(&ad)
	record := new(Ad)

	if err := result.Error; err != nil {
		c.logger.Error("failed to create ad", logger.Field{Key: "error", Value: err})
		return Ad{}, err
	}

	if err := result.WithContext(ctx).Preload(clause.Associations).
		Last(record).Error; err != nil {
		c.logger.Error(
			"failed to fetch created ad",
			logger.Field{Key: "ad_id", Value: ad.ID},
			logger.Field{Key: "error", Value: err},
		)
		return Ad{}, err
	}

	c.logger.Info("ad created", logger.Field{Key: "ad_id", Value: record.ID})
	return *record, nil
}
