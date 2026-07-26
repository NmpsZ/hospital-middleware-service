package service

import (
	"context"

	"hospital-middleware-service/internal/domain/entity"
	"hospital-middleware-service/internal/domain/repository"
)

type HospitalService interface {
	GetHospitalByCode(ctx context.Context, code string) (entity.Hospital, error)
}

type hospitalService struct {
	repo repository.HospitalRepository
}

func NewHospitalService(repo repository.HospitalRepository) HospitalService {
	return &hospitalService{repo: repo}
}

func (s *hospitalService) GetHospitalByCode(ctx context.Context, code string) (entity.Hospital, error) {
	return s.repo.FindByCode(ctx, code)
}
