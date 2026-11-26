package products

import (
	"context"
	"mini-advertisement-api/pkg/utils"

	"gorm.io/gorm"
)

type Service interface {
	GetAll(ctx context.Context, pagination utils.Pagination) (utils.Pagination, error)
	GetByID(ctx context.Context, id uint) (Product, error)
	Create(ctx context.Context, productReq *ProductRequest) (Product, error)
	Update(ctx context.Context, id uint, productReq *ProductRequest) (Product, error)
	Delete(ctx context.Context, id uint) error
}

type service struct {
	getall
	get
	create
	update
	deleteproduct
}

var _ Service = (*service)(nil)

func New(repository *gorm.DB) Service {
	return service{
		getall:        getall{repository: repository},
		get:           get{repository: repository},
		create:        create{repository: repository},
		update:        update{repository: repository, get: get{repository: repository}},
		deleteproduct: deleteproduct{repository: repository, get: get{repository: repository}},
	}
}
