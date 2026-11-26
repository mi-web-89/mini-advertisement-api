package products

import (
	"context"
	"mini-advertisement-api/db/models"

	"gorm.io/gorm"
)

type create struct {
	repository *gorm.DB
}

func (c create) Create(ctx context.Context, productReq *ProductRequest) (Product, error) {
	product := models.Product{
		Name: productReq.Name,
	}

	result := c.repository.WithContext(ctx).Create(&product)

	if err := result.Error; err != nil {
		return Product{}, err
	}

	record := new(Product)

	if err := result.WithContext(ctx).Last(record).Error; err != nil {
		return Product{}, err
	}

	return *record, nil
}
