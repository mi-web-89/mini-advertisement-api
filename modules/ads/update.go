package ads

import (
	"context"
	"mini-advertisement-api/db/models"
	"mini-advertisement-api/pkg/logger"

	"gorm.io/gorm"
)

type update struct {
	repository *gorm.DB
	logger     logger.Logger
	get
}

func (u update) Update(ctx context.Context, id uint, adReq *AdRequest) (Ad, error) {
	ad := models.Ad{
		Title:      adReq.Title,
		Content:    adReq.Content,
		Engagement: adReq.Engagement,
		ImageID:    adReq.ImageID,
		ImageLink:  adReq.ImageLink,
		ProductID:  adReq.ProductID,
	}

	result := u.repository.WithContext(ctx).Where("id = ?", id).Updates(&ad)

	if err := result.Error; err != nil {
		u.logger.Error(
			"failed to update ad",
			logger.Field{Key: "ad_id", Value: id},
			logger.Field{Key: "error", Value: err},
		)
		return Ad{}, err
	}

	record, err := u.get.GetByID(ctx, id)

	if err != nil {
		return Ad{}, err
	}

	u.logger.Info("ad updated", logger.Field{Key: "ad_id", Value: id})
	return record, nil
}
