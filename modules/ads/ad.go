package ads

import (
	"mime/multipart"
	"mini-advertisement-api/modules/products"
	"time"

	"gorm.io/gorm"
)

type Ad struct {
	ID         uint             `json:"id" gorm:"primaryKey" `
	Title      string           `json:"tile"`
	Content    string           `json:"content"`
	Engagement uint             `json:"engagement"`
	ProductID  uint             `json:"product_id"`
	Product    products.Product `json:"product"`
	ImageLink  string           `json:"image_link"`
	ImageID    string           `json:"image_id"`
	CreatedAt  time.Time        `json:"created_at"`
	UpdatedAt  time.Time        `json:"updated_at"`
	DeletedAt  gorm.DeletedAt   `json:"deleted_at" gorm:"index"`
}

type AdRequest struct {
	Title      string `form:"title" validate:"required"`
	Content    string `form:"content" validate:"required"`
	Engagement uint   `form:"engagement"`
	ProductID  uint   `form:"product_id" validate:"required"`
	ImageLink  string
	ImageID    string
	File       *multipart.FileHeader
}

type AdsInfo struct {
	NumOfAds       uint `json:"num_of_ads"`
	NumOfProducts  uint `json:"num_of_products"`
	TotalEngagment uint `json:"total_engagement"`
	TopAds         Ad   `json:"top_ads"`
	WorstAds       Ad   `json:"worst_ads"`
}
