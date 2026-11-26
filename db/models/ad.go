package models

import (
	"time"

	"gorm.io/gorm"
)

type Ad struct {
	ID         uint           `json:"id" gorm:"primaryKey" `
	Title      string         `json:"title"`
	Content    string         `json:"content"`
	Engagement uint           `json:"engagement"`
	ProductID  uint           `json:"product_id"`
	Product    Product        `json:"product"`
	ImageLink  string         `json:"image_link"`
	ImageID    string         `json:"image_id"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `json:"deleted_at" gorm:"index"`
}
