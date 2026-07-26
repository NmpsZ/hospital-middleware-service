package entity

import (
	"time"

	"gorm.io/gorm"
)

type Patient struct {
	ID           uint           `json:"-" gorm:"primaryKey"`
	HospitalID   uint           `json:"-" gorm:"not null;uniqueIndex:idx_patient_hospital_hn;index:idx_patient_hospital_national_id;index:idx_patient_hospital_passport_id;index:idx_patient_hospital_name"`
	NationalID   string         `json:"national_id" gorm:"index:idx_patient_hospital_national_id"`
	PassportID   string         `json:"passport_id" gorm:"index:idx_patient_hospital_passport_id"`
	FirstNameTH  string         `json:"first_name_th"`
	MiddleNameTH string         `json:"middle_name_th"`
	LastNameTH   string         `json:"last_name_th"`
	FirstNameEN  string         `json:"first_name_en" gorm:"index:idx_patient_hospital_name"`
	MiddleNameEN string         `json:"middle_name_en"`
	LastNameEN   string         `json:"last_name_en" gorm:"index:idx_patient_hospital_name"`
	DateOfBirth  string         `json:"date_of_birth" gorm:"type:date"`
	PatientHN    string         `json:"patient_hn" gorm:"uniqueIndex:idx_patient_hospital_hn"`
	PhoneNumber  string         `json:"phone_number"`
	Email        string         `json:"email"`
	Gender       string         `json:"gender"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"deleted_at" gorm:"index"`

	Hospital Hospital `json:"-" gorm:"foreignKey:HospitalID"`
}

func (Patient) TableName() string {
	return "patients"
}

// PatientSearchCriteria is a domain object for filtering patients
type PatientSearchCriteria struct {
	HospitalID  uint
	NationalID  string
	PassportID  string
	FirstName   string
	MiddleName  string
	LastName    string
	DateOfBirth string
	PhoneNumber string
	Email       string
}
