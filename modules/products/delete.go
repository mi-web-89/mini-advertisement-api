package products

import (
	"context"

	"gorm.io/gorm"
)

type deleteproduct struct {
	repository *gorm.DB
	get
}

func (d deleteproduct) Delete(ctx context.Context, id uint) error {
	product, err := d.get.GetByID(ctx, id)

	if err != nil {
		return err
	}

	if err := d.repository.Delete(&product).Error; err != nil {
		return err
	}

	return nil
}
