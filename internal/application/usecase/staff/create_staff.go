package staff

import (
	"context"
	"errors"
	"strings"

	"hospital-middleware-service/internal/application/dto"
	"hospital-middleware-service/internal/domain/entity"
	"hospital-middleware-service/internal/domain/repository"
	"hospital-middleware-service/internal/domain/service"
	"hospital-middleware-service/internal/utils/auth"
)

type CreateStaffUseCase interface {
	Execute(ctx context.Context, req dto.CreateStaffRequest) (dto.StaffResponse, error)
}

type createStaffUseCase struct {
	staffService    service.StaffService
	hospitalService service.HospitalService
}

func NewCreateStaffUseCase(staffService service.StaffService, hospitalService service.HospitalService) CreateStaffUseCase {
	return &createStaffUseCase{
		staffService:    staffService,
		hospitalService: hospitalService,
	}
}

func (u *createStaffUseCase) Execute(ctx context.Context, req dto.CreateStaffRequest) (dto.StaffResponse, error) {
	req.Username = strings.TrimSpace(req.Username)
	req.Hospital = strings.ToLower(strings.TrimSpace(req.Hospital))

	if req.Username == "" || req.Password == "" || req.Hospital == "" {
		return dto.StaffResponse{}, ErrInvalidInput
	}

	hospital, err := u.hospitalService.GetHospitalByCode(ctx, req.Hospital)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return dto.StaffResponse{}, ErrInvalidInput
		}
		return dto.StaffResponse{}, err
	}

	hashedPassword, err := auth.HashPassword(req.Password)
	if err != nil {
		return dto.StaffResponse{}, err
	}

	staff := entity.Staff{
		Username:     req.Username,
		PasswordHash: hashedPassword,
		HospitalID:   hospital.ID,
	}

	created, err := u.staffService.CreateStaff(ctx, staff)
	if err != nil {
		return dto.StaffResponse{}, err
	}

	return dto.StaffResponse{
		ID:       created.ID,
		Username: created.Username,
		Hospital: hospital.Code,
	}, nil
}
