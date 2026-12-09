package ads

import (
	"context"
	"mini-advertisement-api/pkg/logger"

	"gorm.io/gorm"
)

type deleteAd struct {
	repository *gorm.DB
	logger     logger.Logger
	get
}

func (d deleteAd) Delete(ctx context.Context, id uint) error {
	ad, err := d.get.GetByID(ctx, id)

	if err != nil {
		return err
	}

	if err := d.repository.Delete(&ad).Error; err != nil {
		d.logger.Error(
			"failed to delete ad",
			logger.Field{Key: "ad_id", Value: id},
			logger.Field{Key: "error", Value: err},
		)
		return err
	}

	d.logger.Info("ad deleted", logger.Field{Key: "ad_id", Value: id})
	return nil

}
