package handlers

import (
	"log"
	"mini-advertisement-api/modules/ads"
	"mini-advertisement-api/pkg/constant"
	"mini-advertisement-api/pkg/dtos"
	"mini-advertisement-api/pkg/fileupload"
	"mini-advertisement-api/pkg/utils"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/cloudinary/cloudinary-go/v2/api/uploader"
	"github.com/gofiber/fiber/v3"
)

type Ads struct {
	ads      ads.Service
	uploader fileupload.Uploader
}

func (a Ads) GetAll(ctx fiber.Ctx) error {
	page, _ := strconv.Atoi(ctx.Query("page"))
	limit, _ := strconv.Atoi(ctx.Query("limit"))
	sort := ctx.Query("sort")
	search := ctx.Query("search")

	pagination := utils.Pagination{
		Page:    page,
		Limit:   limit,
		Sort:    sort,
		Search:  search,
		Keyword: "title",
	}

	adsData, err := a.ads.GetAll(ctx.Context(), pagination)

	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: "fetch ads failed",
		})
	}

	return ctx.Status(http.StatusOK).JSON(dtos.Response[utils.Pagination]{
		Status:  "success",
		Message: "all ads",
		Data:    adsData,
	})
}

func (a Ads) GetInfo(ctx fiber.Ctx) error {
	info, err := a.ads.GetInfo(ctx.Context())
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: "fetch ads info failed",
		})
	}

	return ctx.Status(http.StatusOK).JSON(dtos.Response[ads.AdsInfo]{
		Status:  "success",
		Message: "ads info",
		Data:    info,
	})
}

func (b Ads) GetById(ctx fiber.Ctx) error {
	param := ctx.Params("id")

	id, err := strconv.ParseUint(param, 10, 64)

	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: constant.INVALID_ID_MESSAGE,
		})
	}

	ad, err := b.ads.GetByID(ctx.Context(), uint(id))

	if err != nil {
		return ctx.Status(http.StatusNotFound).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: utils.GetErrorMessage(err),
		})
	}

	return ctx.Status(http.StatusOK).JSON(dtos.Response[ads.Ad]{
		Status:  "success",
		Message: "ad found",
		Data:    ad,
	})
}

func (a Ads) Create(ctx fiber.Ctx) error {
	adReq := ctx.Locals("validatedBody").(*ads.AdRequest)

	file, err := ctx.FormFile("file")

	if err != nil {
		return ctx.Status(http.StatusUnprocessableEntity).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: "file not found",
		})
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))

	isFileValid := utils.ValidateFile(ext)

	if !isFileValid {
		return ctx.Status(http.StatusUnprocessableEntity).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: "invalid file format",
		})
	}

	resp, err := a.uploader.UploadFile(ctx.Context(), file, uploader.UploadParams{})

	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: "upload failed",
		})
	}

	adReq.ImageLink = resp.SecureURL
	adReq.ImageID = resp.PublicID

	ad, err := a.ads.Create(ctx.Context(), adReq)

	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: utils.GetErrorMessage(err),
		})
	}

	return ctx.Status(http.StatusCreated).JSON(dtos.Response[ads.Ad]{
		Status:  "success",
		Message: "ad created",
		Data:    ad,
	})
}

func (a Ads) Update(ctx fiber.Ctx) error {
	param := ctx.Params("id")

	id, err := strconv.ParseUint(param, 10, 64)

	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: constant.INVALID_ID_MESSAGE,
		})
	}

	adRecord, err := a.ads.GetByID(ctx.Context(), uint(id))

	if err != nil {
		return ctx.Status(http.StatusNotFound).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: utils.GetErrorMessage(err),
		})
	}

	adReq := ctx.Locals("validatedBody").(*ads.AdRequest)

	file, err := ctx.FormFile("file")

	if file != nil {
		if err != nil {
			return ctx.Status(http.StatusUnprocessableEntity).JSON(dtos.Response[any]{
				Status:  "failed",
				Message: "file not found",
			})
		}

		ext := strings.ToLower(filepath.Ext(file.Filename))

		if !utils.ValidateFile(ext) {
			return ctx.Status(http.StatusUnprocessableEntity).JSON(dtos.Response[any]{
				Status:  "failed",
				Message: "invalid file format",
			})
		}

		resp, err := a.uploader.UploadFile(ctx.Context(), file, uploader.UploadParams{})

		if err != nil {
			return ctx.Status(http.StatusInternalServerError).JSON(dtos.Response[any]{
				Status:  "failed",
				Message: "upload failed",
			})
		}

		adReq.ImageLink = resp.SecureURL
		adReq.ImageID = resp.PublicID

		if adRecord.ImageID != "" {
			if _, err := a.uploader.DeleteFile(ctx.Context(), adRecord.ImageID, constant.RESOURCE_IMAGE, uploader.UploadParams{}); err != nil {
				return ctx.Status(http.StatusInternalServerError).JSON(dtos.Response[any]{
					Status:  "failed",
					Message: "failed to delete old file",
				})
			}
		}
	} else {
		adReq.ImageLink = adRecord.ImageLink
		adReq.ImageID = adRecord.ImageID
	}

	ad, err := a.ads.Update(ctx.Context(), uint(id), adReq)

	if err != nil {
		return ctx.Status(http.StatusNotFound).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: utils.GetErrorMessage(err),
		})
	}

	return ctx.Status(http.StatusOK).JSON(dtos.Response[ads.Ad]{
		Status:  "success",
		Message: "ad updated",
		Data:    ad,
	})
}

func (a Ads) Delete(ctx fiber.Ctx) error {
	param := ctx.Params("id")

	id, err := strconv.ParseUint(param, 10, 64)

	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: constant.INVALID_ID_MESSAGE,
		})
	}

	ad, err := a.ads.GetByID(ctx, uint(id))

	if err != nil {
		return ctx.Status(http.StatusNotFound).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: utils.GetErrorMessage(err),
		})
	}

	if err := a.ads.Delete(ctx.Context(), uint(id)); err != nil {
		return ctx.Status(http.StatusNotFound).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: utils.GetErrorMessage(err),
		})
	}

	if ad.ImageID != "" {
		if _, err = a.uploader.DeleteFile(ctx.Context(), ad.ImageID, constant.RESOURCE_IMAGE, uploader.UploadParams{}); err != nil {
			log.Printf("failed to delete book image %s: %v", ad.ImageID, err)
		}
	}

	return ctx.Status(http.StatusOK).JSON(dtos.Response[any]{
		Status:  "success",
		Message: "book deleted",
	})
}

func NewAds(ads ads.Service, uploader fileupload.Uploader) Ads {
	adsHandler := Ads{
		ads:      ads,
		uploader: uploader,
	}

	return adsHandler
}
