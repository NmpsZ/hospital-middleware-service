package httpapi

import (
	"github.com/gin-gonic/gin"

	"hospital-middleware-service/internal/application/usecase/patient"
	"hospital-middleware-service/internal/application/usecase/staff"
	"hospital-middleware-service/internal/utils/auth"
)

func NewRouter(
	createStaff staff.CreateStaffUseCase,
	loginStaff staff.LoginStaffUseCase,
	searchPatient patient.SearchPatientUseCase,
	tokens auth.TokenManager,
) *gin.Engine {
	router := gin.Default()
	h := Handler{
		createStaff:   createStaff,
		loginStaff:    loginStaff,
		searchPatient: searchPatient,
	}


	router.POST("/staff/create", h.createStaffHandler)
	router.POST("/staff/login", h.loginStaffHandler)
	router.POST("/patient/search", AuthMiddleware(tokens), h.searchPatientHandler)

	return router
}
