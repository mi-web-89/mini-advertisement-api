package ads

import (
	"context"
	"mini-advertisement-api/pkg/logger"
	"mini-advertisement-api/pkg/utils"

	"gorm.io/gorm"
)

type Service interface {
	GetAll(ctx context.Context, pagination utils.Pagination) (utils.Pagination, error)
	GetInfo(ctx context.Context) (AdsInfo, error)
	GetByID(ctx context.Context, id uint) (Ad, error)
	Create(ctx context.Context, adReq *AdRequest) (Ad, error)
	Update(ctx context.Context, id uint, adReq *AdRequest) (Ad, error)
	Delete(ctx context.Context, id uint) error
}

type service struct {
	getall
	getinfo
	get
	create
	update
	deleteAd
}

var _ Service = (*service)(nil)

func New(repository *gorm.DB, serviceLogger logger.Logger) Service {
	return service{
		getall:   getall{repository: repository, logger: serviceLogger},
		getinfo:  getinfo{repository: repository, logger: serviceLogger},
		get:      get{repository: repository, logger: serviceLogger},
		create:   create{repository: repository, logger: serviceLogger},
		update:   update{repository: repository, logger: serviceLogger, get: get{repository: repository, logger: serviceLogger}},
		deleteAd: deleteAd{repository: repository, get: get{repository: repository, logger: serviceLogger}},
	}
}
