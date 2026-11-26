package ads

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type get struct {
	repository *gorm.DB
}

func (g get) GetByID(ctx context.Context, id uint) (Ad, error) {
	ad := new(Ad)

	if err := g.repository.
		WithContext(ctx).
		Preload(clause.Associations).
		First(ad, "id = ?", id).Error; err != nil {
		return Ad{}, err
	}

	return *ad, nil
}
