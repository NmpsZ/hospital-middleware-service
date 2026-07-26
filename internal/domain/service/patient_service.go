package service

import (
	"context"

	"hospital-middleware-service/internal/domain/entity"
	"hospital-middleware-service/internal/domain/repository"
)

type PatientService interface {
	SearchPatients(ctx context.Context, criteria entity.PatientSearchCriteria) ([]entity.Patient, error)
	UpsertPatient(ctx context.Context, patient entity.Patient) (entity.Patient, error)
}

type patientService struct {
	repo repository.PatientRepository
}

func NewPatientService(repo repository.PatientRepository) PatientService {
	return &patientService{repo: repo}
}

func (s *patientService) SearchPatients(ctx context.Context, criteria entity.PatientSearchCriteria) ([]entity.Patient, error) {
	return s.repo.Search(ctx, criteria)
}

func (s *patientService) UpsertPatient(ctx context.Context, patient entity.Patient) (entity.Patient, error) {
	return s.repo.Upsert(ctx, patient)
}
