package ads

import (
	"context"
	"mini-advertisement-api/modules/products"
	"mini-advertisement-api/pkg/logger"

	"gorm.io/gorm"
)

type getinfo struct {
	repository *gorm.DB
	logger     logger.Logger
}

func (g getinfo) GetInfo(ctx context.Context) (AdsInfo, error) {
	info := AdsInfo{}
	repository := g.repository.WithContext(ctx)

	var totalAd int64
	if err := repository.Model(&Ad{}).Count(&totalAd).Error; err != nil {
		g.logger.Error("failed to count ads", logger.Field{Key: "error", Value: err})
		return AdsInfo{}, err
	}
	info.NumOfAds = uint(totalAd)

	var totalEngagement uint
	if err := repository.Model(&Ad{}).
		Select("COALESCE(SUM(engagement), 0)").
		Scan(&totalEngagement).Error; err != nil {
		g.logger.Error("failed to sum ad engagement", logger.Field{Key: "error", Value: err})
		return AdsInfo{}, err
	}
	info.TotalEngagment = totalEngagement

	if totalAd > 0 {
		if err := repository.Model(&Ad{}).
			Order("engagement DESC").
			Take(&info.TopAds).Error; err != nil {
			g.logger.Error("failed to fetch top ad", logger.Field{Key: "error", Value: err})
			return AdsInfo{}, err
		}

		if err := repository.Model(&Ad{}).
			Order("engagement ASC").
			Take(&info.WorstAds).Error; err != nil {
			g.logger.Error("failed to fetch worst ad", logger.Field{Key: "error", Value: err})
			return AdsInfo{}, err
		}
	}

	var totalProduct int64
	if err := repository.Model(&products.Product{}).Count(&totalProduct).Error; err != nil {
		g.logger.Error("failed to count products", logger.Field{Key: "error", Value: err})
		return AdsInfo{}, err
	}
	info.NumOfProducts = uint(totalProduct)

	g.logger.Debug(
		"ads info fetched",
		logger.Field{Key: "num_ads", Value: info.NumOfAds},
		logger.Field{Key: "num_products", Value: info.NumOfProducts},
		logger.Field{Key: "total_engagement", Value: info.TotalEngagment},
	)
	return info, nil
}
