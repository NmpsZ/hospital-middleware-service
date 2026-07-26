package repository

import (
	"context"

	"hospital-middleware-service/internal/domain/entity"
)

type HospitalRepository interface {
	FindByCode(ctx context.Context, code string) (entity.Hospital, error)
}
