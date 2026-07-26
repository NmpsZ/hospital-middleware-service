package repository

import (
	"context"

	"hospital-middleware-service/internal/domain/entity"
)

type PatientRepository interface {
	Upsert(ctx context.Context, patient entity.Patient) (entity.Patient, error)
	Search(ctx context.Context, criteria entity.PatientSearchCriteria) ([]entity.Patient, error)
}
