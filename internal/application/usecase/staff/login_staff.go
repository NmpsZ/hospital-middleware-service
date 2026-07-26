package staff

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"hospital-middleware-service/internal/application/dto"
	"hospital-middleware-service/internal/domain/repository"
	"hospital-middleware-service/internal/domain/service"
	"hospital-middleware-service/internal/utils/auth"
)

type LoginStaffUseCase interface {
	Execute(ctx context.Context, req dto.LoginStaffRequest) (string, error)
}

type loginStaffUseCase struct {
	staffService    service.StaffService
	hospitalService service.HospitalService
	tokens          auth.TokenManager
}

func NewLoginStaffUseCase(staffService service.StaffService, hospitalService service.HospitalService, tokens auth.TokenManager) LoginStaffUseCase {
	return &loginStaffUseCase{
		staffService:    staffService,
		hospitalService: hospitalService,
		tokens:          tokens,
	}
}

func (u *loginStaffUseCase) Execute(ctx context.Context, req dto.LoginStaffRequest) (string, error) {
	req.Username = strings.TrimSpace(req.Username)
	req.Hospital = strings.ToLower(strings.TrimSpace(req.Hospital))

	if req.Username == "" || req.Password == "" || req.Hospital == "" {
		return "", ErrInvalidInput
	}

	hospital, err := u.hospitalService.GetHospitalByCode(ctx, req.Hospital)
	if err != nil {
		return "", ErrInvalidCredentials
	}

	staff, err := u.staffService.GetStaffByUsernameAndHospital(ctx, req.Username, hospital.ID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return "", ErrInvalidCredentials
		}
		return "", err
	}

	if !auth.CheckPassword(req.Password, staff.PasswordHash) {
		return "", ErrInvalidCredentials
	}

	return u.tokens.Generate(strconv.Itoa(int(staff.ID)), hospital.Code)
}
