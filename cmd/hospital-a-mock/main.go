package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"hospital-middleware-service/internal/domain/entity"
)

func main() {
	router := gin.Default()
	patients := seedPatients()

	router.GET("/patient/search/:id", func(c *gin.Context) {
		id := c.Param("id")
		for _, patient := range patients {
			if patient.NationalID == id || patient.PassportID == id {
				c.JSON(http.StatusOK, patient)
				return
			}
		}
		c.JSON(http.StatusNotFound, gin.H{"error": "patient not found"})
	})

	if err := router.Run(":8081"); err != nil {
		panic(err)
	}
}

func seedPatients() []entity.Patient {
	return []entity.Patient{
		{
			FirstNameTH:  "\u0e2a\u0e21\u0e0a\u0e32\u0e22",
			LastNameTH:   "\u0e43\u0e08\u0e14\u0e35",
			FirstNameEN:  "Somchai",
			LastNameEN:   "Jaidee",
			DateOfBirth:  "1985-03-12",
			PatientHN:    "HNA0001",
			NationalID:   "1101700203451",
			PassportID:   "",
			PhoneNumber:  "0812345678",
			Email:        "somchai@example.com",
			Gender:       "M",
		},
		{
			FirstNameTH:  "\u0e21\u0e32\u0e25\u0e35",
			LastNameTH:   "\u0e2a\u0e38\u0e02\u0e43\u0e08",
			FirstNameEN:  "Malee",
			LastNameEN:   "Sukjai",
			DateOfBirth:  "1990-09-23",
			PatientHN:    "HNA0002",
			NationalID:   "",
			PassportID:   "AA1234567",
			PhoneNumber:  "0898765432",
			Email:        "malee@example.com",
			Gender:       "F",
		},
	}
}
