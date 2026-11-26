package ads

import (
	"context"

	"gorm.io/gorm"
)

type deleteAd struct {
	repository *gorm.DB
	get
}

func (d deleteAd) Delete(ctx context.Context, id uint) error {
	ad, err := d.get.GetByID(ctx, id)

	if err != nil {
		return err
	}

	if err := d.repository.Delete(&ad).Error; err != nil {
		return err
	}

	return nil

}
