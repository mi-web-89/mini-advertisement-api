package handlers

import (
	"mini-advertisement-api/modules/products"
	"mini-advertisement-api/pkg/constant"
	"mini-advertisement-api/pkg/dtos"
	"mini-advertisement-api/pkg/utils"
	"net/http"
	"strconv"

	"github.com/gofiber/fiber/v3"
)

type Products struct {
	products products.Service
}

func (p Products) GetAll(ctx fiber.Ctx) error {
	page, _ := strconv.Atoi(ctx.Query("page"))
	limit, _ := strconv.Atoi(ctx.Query("limit"))
	sort := ctx.Query("sort")
	search := ctx.Query("search")

	pagination := utils.Pagination{
		Page:    page,
		Limit:   limit,
		Sort:    sort,
		Search:  search,
		Keyword: "name",
	}

	productData, err := p.products.GetAll(ctx.Context(), pagination)

	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: "fetch products failed",
		})
	}

	return ctx.Status(http.StatusOK).JSON(dtos.Response[utils.Pagination]{
		Status:  "success",
		Message: "all products",
		Data:    productData,
	})
}

func (p Products) GetById(ctx fiber.Ctx) error {
	param := ctx.Params("id")

	id, err := strconv.ParseUint(param, 10, 64)

	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: constant.INVALID_ID_MESSAGE,
		})
	}

	product, err := p.products.GetByID(ctx.Context(), uint(id))

	if err != nil {
		return ctx.Status(http.StatusNotFound).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: utils.GetErrorMessage(err),
		})
	}

	return ctx.Status(http.StatusOK).JSON(dtos.Response[products.Product]{
		Status:  "success",
		Message: "product found",
		Data:    product,
	})
}

func (p Products) Create(ctx fiber.Ctx) error {
	productReq := ctx.Locals("validatedBody").(*products.ProductRequest)

	product, err := p.products.Create(ctx.Context(), productReq)

	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: utils.GetErrorMessage(err),
		})
	}

	return ctx.Status(http.StatusCreated).JSON(dtos.Response[any]{
		Status:  "success",
		Message: "product created",
		Data:    product,
	})
}

func (p Products) Update(ctx fiber.Ctx) error {
	param := ctx.Params("id")

	id, err := strconv.ParseUint(param, 10, 64)

	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: constant.INVALID_ID_MESSAGE,
		})
	}

	productReq := ctx.Locals("validatedBody").(*products.ProductRequest)

	product, err := p.products.Update(ctx.Context(), uint(id), productReq)

	if err != nil {
		return ctx.Status(http.StatusNotFound).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: utils.GetErrorMessage(err),
		})
	}

	return ctx.Status(http.StatusOK).JSON(dtos.Response[products.Product]{
		Status:  "success",
		Message: "product updated",
		Data:    product,
	})
}

func (p Products) Delete(ctx fiber.Ctx) error {
	param := ctx.Params("id")

	id, err := strconv.ParseUint(param, 10, 64)

	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: constant.INVALID_ID_MESSAGE,
		})
	}

	err = p.products.Delete(ctx.Context(), uint(id))

	if err != nil {
		return ctx.Status(http.StatusNotFound).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: utils.GetErrorMessage(err),
		})
	}

	return ctx.Status(http.StatusOK).JSON(dtos.Response[any]{
		Status:  "success",
		Message: "category deleted",
	})
}

func NewProducts(products products.Service) Products {
	productsHandler := Products{
		products: products,
	}

	return productsHandler
}
