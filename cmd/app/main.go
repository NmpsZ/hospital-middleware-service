package main

import (
	"log"
	"time"

	"hospital-middleware-service/internal/application/usecase/patient"
	"hospital-middleware-service/internal/application/usecase/staff"
	"hospital-middleware-service/internal/config"
	"hospital-middleware-service/internal/domain/service"
	"hospital-middleware-service/internal/infrastructure/database"
	"hospital-middleware-service/internal/infrastructure/his"
	"hospital-middleware-service/internal/infrastructure/persistence"
	httpapi "hospital-middleware-service/internal/interfaces/http"
	"hospital-middleware-service/internal/utils/auth"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("failed to init database: %v", err)
	}

	tokens := auth.NewTokenManager(cfg.TokenSecret, 24*time.Hour)

	// Repositories
	hospitalRepo := persistence.NewHospitalRepository(db)
	staffRepo := persistence.NewStaffRepository(db)
	patientRepo := persistence.NewPatientRepository(db)

	// Domain Services
	hospitalSvc := service.NewHospitalService(hospitalRepo)
	staffSvc := service.NewStaffService(staffRepo)
	patientSvc := service.NewPatientService(patientRepo)

	// External Adapters
	hospitalAClient := his.NewHospitalAClient(cfg.HospitalABaseURL)

	// UseCases
	createStaffUC := staff.NewCreateStaffUseCase(staffSvc, hospitalSvc)
	loginStaffUC := staff.NewLoginStaffUseCase(staffSvc, hospitalSvc, tokens)
	searchPatientUC := patient.NewSearchPatientUseCase(patientSvc, hospitalSvc, hospitalAClient)

	router := httpapi.NewRouter(
		createStaffUC,
		loginStaffUC,
		searchPatientUC,
		tokens,
	)

	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}

