package products

import (
	"context"

	"gorm.io/gorm"
)

type get struct {
	repository *gorm.DB
}

func (g get) GetByID(ctx context.Context, id uint) (Product, error) {
	product := new(Product) // pointer

	if err := g.repository.WithContext(ctx).First(product, id).Error; err != nil {
		return Product{}, err
	}

	return *product, nil
}
