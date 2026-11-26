package ads

import (
	"context"
	"mini-advertisement-api/db/models"

	"gorm.io/gorm"
)

type update struct {
	repository *gorm.DB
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
		return Ad{}, err
	}

	record, err := u.get.GetByID(ctx, id)

	if err != nil {
		return Ad{}, err
	}

	return record, nil
}
