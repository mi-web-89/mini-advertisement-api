package ads

import (
	"context"
	"mini-advertisement-api/pkg/utils"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type getall struct {
	repository *gorm.DB
}

func (g getall) GetAll(ctx context.Context, pagination utils.Pagination) (utils.Pagination, error) {
	ads := []Ad{}

	if err := g.repository.
		WithContext(ctx).
		Scopes(utils.Paginate(&ads, &pagination, g.repository)).Preload(clause.Associations).
		Find(&ads).Error; err != nil {
		return utils.Pagination{}, err
	}

	pagination.Rows = ads

	return pagination, nil
}
