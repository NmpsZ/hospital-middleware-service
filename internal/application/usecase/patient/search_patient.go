package patient

import (
	"context"
	"errors"
	"strings"

	"hospital-middleware-service/internal/application/dto"
	"hospital-middleware-service/internal/application/port"
	"hospital-middleware-service/internal/domain/entity"
	"hospital-middleware-service/internal/domain/repository"
	"hospital-middleware-service/internal/domain/service"
	"hospital-middleware-service/internal/infrastructure/his"
)

var (
	ErrInvalidInput = errors.New("invalid input")
)

type SearchPatientUseCase interface {
	Execute(ctx context.Context, hospital string, req dto.PatientSearchRequest) ([]entity.Patient, error)
}

type searchPatientUseCase struct {
	patientService  service.PatientService
	hospitalService service.HospitalService
	hisClients      []port.HISClient
}

func NewSearchPatientUseCase(patientService service.PatientService, hospitalService service.HospitalService, hisClients ...port.HISClient) SearchPatientUseCase {
	return &searchPatientUseCase{
		patientService:  patientService,
		hospitalService: hospitalService,
		hisClients:      hisClients,
	}
}

func (u *searchPatientUseCase) Execute(ctx context.Context, hospitalCode string, req dto.PatientSearchRequest) ([]entity.Patient, error) {
	trimSearchRequest(&req)
	hospitalCode = strings.ToLower(strings.TrimSpace(hospitalCode))

	if hospitalCode == "" {
		return nil, ErrInvalidInput
	}

	hospital, err := u.hospitalService.GetHospitalByCode(ctx, hospitalCode)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrInvalidInput
		}
		return nil, err
	}

	if req.NationalID != "" {
		_ = u.fetchAndCache(ctx, hospital.ID, hospitalCode, req.NationalID)
	}
	if req.PassportID != "" {
		_ = u.fetchAndCache(ctx, hospital.ID, hospitalCode, req.PassportID)
	}

	// Map DTO back to Domain Object for the repository
	criteria := entity.PatientSearchCriteria{
		HospitalID:  hospital.ID,
		NationalID:  req.NationalID,
		PassportID:  req.PassportID,
		FirstName:   req.FirstName,
		MiddleName:  req.MiddleName,
		LastName:    req.LastName,
		DateOfBirth: req.DateOfBirth,
		PhoneNumber: req.PhoneNumber,
		Email:       req.Email,
	}

	return u.patientService.SearchPatients(ctx, criteria)
}

func (u *searchPatientUseCase) fetchAndCache(ctx context.Context, hospitalID uint, hospitalCode, id string) error {
	var client port.HISClient
	for _, c := range u.hisClients {
		if c.Supports(hospitalCode) {
			client = c
			break
		}
	}

	if client == nil {
		// No HIS client available for this hospital, just return nil (proceed with local search)
		return nil
	}

	patient, err := client.FetchPatient(ctx, id)
	if err != nil {
		if errors.Is(err, his.ErrNotFound) {
			return nil
		}
		return err
	}

	patient.HospitalID = hospitalID
	_, err = u.patientService.UpsertPatient(ctx, patient)
	return err
}

func trimSearchRequest(r *dto.PatientSearchRequest) {
	r.NationalID = strings.TrimSpace(r.NationalID)
	r.PassportID = strings.TrimSpace(r.PassportID)
	r.FirstName = strings.TrimSpace(r.FirstName)
	r.MiddleName = strings.TrimSpace(r.MiddleName)
	r.LastName = strings.TrimSpace(r.LastName)
	r.DateOfBirth = strings.TrimSpace(r.DateOfBirth)
	r.PhoneNumber = strings.TrimSpace(r.PhoneNumber)
	r.Email = strings.TrimSpace(r.Email)
}


