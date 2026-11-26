package ads

import (
	"context"
	"mini-advertisement-api/db/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type create struct {
	repository *gorm.DB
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

	result := c.repository.Create(&ad)
	record := new(Ad)

	if err := result.Error; err != nil {
		return Ad{}, err
	}

	if err := result.WithContext(ctx).Preload(clause.Associations).
		Last(record).Error; err != nil {
		return Ad{}, err
	}

	return *record, nil
}
