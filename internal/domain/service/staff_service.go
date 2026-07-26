package service

import (
	"context"
	"hospital-middleware-service/internal/domain/entity"
	"hospital-middleware-service/internal/domain/repository"
)

type StaffService interface {
	CreateStaff(ctx context.Context, staff entity.Staff) (entity.Staff, error)
	GetStaffByUsernameAndHospital(ctx context.Context, username string, hospitalID uint) (entity.Staff, error)
}

type staffService struct {
	repo repository.StaffRepository
}

func NewStaffService(repo repository.StaffRepository) StaffService {
	return &staffService{repo: repo}
}

func (s *staffService) CreateStaff(ctx context.Context, staff entity.Staff) (entity.Staff, error) {
	return s.repo.Create(ctx, staff)
}

func (s *staffService) GetStaffByUsernameAndHospital(ctx context.Context, username string, hospitalID uint) (entity.Staff, error) {
	return s.repo.FindByUsernameAndHospital(ctx, username, hospitalID)
}
