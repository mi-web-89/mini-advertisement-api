package ads

import (
	"context"
	"mini-advertisement-api/modules/products"

	"gorm.io/gorm"
)

type getinfo struct {
	repository *gorm.DB
}

func (g getinfo) GetInfo(ctx context.Context) (AdsInfo, error) {
	info := AdsInfo{}
	repository := g.repository.WithContext(ctx)

	var totalAd int64
	if err := repository.Model(&Ad{}).Count(&totalAd).Error; err != nil {
		return AdsInfo{}, err
	}
	info.NumOfAds = uint(totalAd)

	var totalEngagement uint
	if err := repository.Model(&Ad{}).
		Select("COALESCE(SUM(engagement), 0)").
		Scan(&totalEngagement).Error; err != nil {
		return AdsInfo{}, err
	}
	info.TotalEngagment = totalEngagement

	if totalAd > 0 {
		if err := repository.Model(&Ad{}).
			Order("engagement DESC").
			Take(&info.TopAds).Error; err != nil {
			return AdsInfo{}, err
		}

		if err := repository.Model(&Ad{}).
			Order("engagement ASC").
			Take(&info.WorstAds).Error; err != nil {
			return AdsInfo{}, err
		}
	}

	var totalProduct int64
	if err := repository.Model(&products.Product{}).Count(&totalProduct).Error; err != nil {
		return AdsInfo{}, err
	}
	info.NumOfProducts = uint(totalProduct)

	return info, nil
}
