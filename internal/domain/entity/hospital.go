package entity

import (
	"time"

	"gorm.io/gorm"
)

type Hospital struct {
	ID         uint           `json:"id" gorm:"primaryKey"`
	Name       string         `json:"name" gorm:"not null"`
	Code       string         `json:"code" gorm:"uniqueIndex;not null"`
	APIBaseURL string         `json:"api_base_url"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `json:"deleted_at" gorm:"index"`
}

func (Hospital) TableName() string {
	return "hospitals"
}
