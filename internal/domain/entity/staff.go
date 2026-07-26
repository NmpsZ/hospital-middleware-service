package entity

import (
	"time"

	"gorm.io/gorm"
)

type Staff struct {
	ID           uint           `json:"id" gorm:"primaryKey"`
	HospitalID   uint           `json:"hospital_id" gorm:"not null;uniqueIndex:idx_staff_username_hospital"`
	Username     string         `json:"username" gorm:"not null;uniqueIndex:idx_staff_username_hospital"`
	PasswordHash string         `json:"-" gorm:"column:password_hash;not null"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"deleted_at" gorm:"index"`

	Hospital Hospital `json:"-" gorm:"foreignKey:HospitalID"`
}

func (Staff) TableName() string {
	return "staff"
}
