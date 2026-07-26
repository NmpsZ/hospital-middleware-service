package persistence

import (
	"context"
	"errors"
	"strings"

	"gorm.io/gorm"

	"hospital-middleware-service/internal/domain/entity"
	"hospital-middleware-service/internal/domain/repository"
)

type StaffRepository struct {
	db *gorm.DB
}

func NewStaffRepository(db *gorm.DB) StaffRepository {
	return StaffRepository{db: db}
}

func (r StaffRepository) Create(ctx context.Context, staff entity.Staff) (entity.Staff, error) {
	result := r.db.WithContext(ctx).Create(&staff)
	if result.Error != nil {
		if isGormUniqueViolation(result.Error) {
			return entity.Staff{}, repository.ErrDuplicate
		}
		return entity.Staff{}, result.Error
	}
	return staff, nil
}

func (r StaffRepository) FindByUsernameAndHospital(ctx context.Context, username string, hospitalID uint) (entity.Staff, error) {
	var staff entity.Staff
	err := r.db.WithContext(ctx).Where("username = ? AND hospital_id = ?", username, hospitalID).First(&staff).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return entity.Staff{}, repository.ErrNotFound
		}
		return entity.Staff{}, err
	}
	return staff, nil
}

func isGormUniqueViolation(err error) bool {
	return strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "UNIQUE constraint")
}
