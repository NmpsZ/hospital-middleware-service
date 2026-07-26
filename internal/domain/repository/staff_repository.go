package repository

import (
	"context"
	"errors"

	"hospital-middleware-service/internal/domain/entity"
)

var (
	ErrNotFound  = errors.New("not found")
	ErrDuplicate = errors.New("duplicate")
)

type StaffRepository interface {
	Create(ctx context.Context, staff entity.Staff) (entity.Staff, error)
	FindByUsernameAndHospital(ctx context.Context, username string, hospitalID uint) (entity.Staff, error)
}
