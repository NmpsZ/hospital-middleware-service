package persistence

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"hospital-middleware-service/internal/domain/entity"
	"hospital-middleware-service/internal/domain/repository"
)

type HospitalRepository struct {
	db *gorm.DB
}

func NewHospitalRepository(db *gorm.DB) HospitalRepository {
	return HospitalRepository{db: db}
}

func (r HospitalRepository) FindByCode(ctx context.Context, code string) (entity.Hospital, error) {
	var hospital entity.Hospital
	result := r.db.WithContext(ctx).Where("code = ?", code).First(&hospital)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return entity.Hospital{}, repository.ErrNotFound
		}
		return entity.Hospital{}, result.Error
	}
	return hospital, nil
}
