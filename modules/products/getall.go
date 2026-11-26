package products

import (
	"context"
	"mini-advertisement-api/pkg/utils"

	"gorm.io/gorm"
)

type getall struct {
	repository *gorm.DB
}

func (g getall) GetAll(ctx context.Context, pagination utils.Pagination) (utils.Pagination, error) {
	products := []Product{}

	if err := g.repository.
		WithContext(ctx).
		Scopes(utils.Paginate(&products, &pagination, g.repository)).
		Find(&products).Error; err != nil {
		return utils.Pagination{}, err
	}

	pagination.Rows = products

	return pagination, nil
}
