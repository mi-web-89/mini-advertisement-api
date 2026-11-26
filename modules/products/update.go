package products

import (
	"context"
	"mini-advertisement-api/db/models"

	"gorm.io/gorm"
)

type update struct {
	repository *gorm.DB
	get
}

func (u update) Update(ctx context.Context, id uint, productReq *ProductRequest) (Product, error) {
	product := models.Product{
		Name: productReq.Name,
	}

	result := u.repository.WithContext(ctx).Where("id = ?", id).Updates(&product)

	if err := result.Error; err != nil {
		return Product{}, err
	}

	record, err := u.get.GetByID(ctx, id)

	if err != nil {
		return Product{}, err
	}

	return record, nil

}
