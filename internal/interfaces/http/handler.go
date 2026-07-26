package httpapi

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"hospital-middleware-service/internal/application/dto"
	"hospital-middleware-service/internal/application/usecase/patient"
	"hospital-middleware-service/internal/application/usecase/staff"
	"hospital-middleware-service/internal/domain/repository"
)

type Handler struct {
	createStaff   staff.CreateStaffUseCase
	loginStaff    staff.LoginStaffUseCase
	searchPatient patient.SearchPatientUseCase
}


func (h Handler) createStaffHandler(c *gin.Context) {
	var req dto.CreateStaffRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid json"})
		return
	}
	res, err := h.createStaff.Execute(c.Request.Context(), req)
	if errors.Is(err, staff.ErrInvalidInput) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "username, password, and hospital are required"})
		return
	}
	if errors.Is(err, repository.ErrDuplicate) {
		c.JSON(http.StatusConflict, gin.H{"error": "staff already exists for hospital"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create staff"})
		return
	}
	c.JSON(http.StatusCreated, res)
}

func (h Handler) loginStaffHandler(c *gin.Context) {
	var req dto.LoginStaffRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid json"})
		return
	}
	token, err := h.loginStaff.Execute(c.Request.Context(), req)
	if errors.Is(err, staff.ErrInvalidInput) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "username, password, and hospital are required"})
		return
	}
	if errors.Is(err, staff.ErrInvalidCredentials) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to login"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "login_success", "token_type": "Bearer", "access_token": token})
}

func (h Handler) searchPatientHandler(c *gin.Context) {
	var req dto.PatientSearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid json"})
		return
	}
	hospital := c.GetString(hospitalContextKey)
	patients, err := h.searchPatient.Execute(c.Request.Context(), hospital, req)
	if errors.Is(err, patient.ErrInvalidInput) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid search input or hospital"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to search patient"})
		return
	}
	c.JSON(http.StatusOK, patients)
}
