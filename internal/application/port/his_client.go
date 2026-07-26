package port

import (
	"context"

	"hospital-middleware-service/internal/domain/entity"
)

type HISClient interface {
	FetchPatient(ctx context.Context, patientID string) (entity.Patient, error)
	Supports(hospitalCode string) bool
}
