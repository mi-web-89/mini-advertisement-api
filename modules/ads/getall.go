package ads

import (
	"context"
	"mini-advertisement-api/pkg/logger"
	"mini-advertisement-api/pkg/utils"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type getall struct {
	repository *gorm.DB
	logger     logger.Logger
}

func (g getall) GetAll(ctx context.Context, pagination utils.Pagination) (utils.Pagination, error) {
	ads := []Ad{}

	if err := g.repository.
		WithContext(ctx).
		Scopes(utils.Paginate(&ads, &pagination, g.repository)).Preload(clause.Associations).
		Find(&ads).Error; err != nil {
		g.logger.Error("failed to fetch ads", logger.Field{Key: "error", Value: err})
		return utils.Pagination{}, err
	}

	pagination.Rows = ads

	g.logger.Debug("ads fetched", logger.Field{Key: "count", Value: len(ads)})
	return pagination, nil
}
