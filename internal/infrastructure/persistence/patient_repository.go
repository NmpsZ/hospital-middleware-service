package persistence

import (
	"context"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"hospital-middleware-service/internal/domain/entity"
)

type PatientRepository struct {
	db *gorm.DB
}

func NewPatientRepository(db *gorm.DB) PatientRepository {
	return PatientRepository{db: db}
}

func (r PatientRepository) Upsert(ctx context.Context, patient entity.Patient) (entity.Patient, error) {
	result := r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "hospital_id"}, {Name: "patient_hn"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"first_name_th", "middle_name_th", "last_name_th",
			"first_name_en", "middle_name_en", "last_name_en",
			"date_of_birth", "national_id", "passport_id",
			"phone_number", "email", "gender",
		}),
	}).Create(&patient)
	if result.Error != nil {
		return entity.Patient{}, result.Error
	}
	return patient, nil
}

func (r PatientRepository) Search(ctx context.Context, criteria entity.PatientSearchCriteria) ([]entity.Patient, error) {
	query := r.db.WithContext(ctx).Where(&entity.Patient{
		HospitalID:  criteria.HospitalID,
		NationalID:  criteria.NationalID,
		PassportID:  criteria.PassportID,
		DateOfBirth: criteria.DateOfBirth,
		PhoneNumber: criteria.PhoneNumber,
		Email:       criteria.Email,
	})

	if criteria.FirstName != "" {
		like := "%" + strings.ToLower(criteria.FirstName) + "%"
		query = query.Where("(LOWER(first_name_en) LIKE ? OR LOWER(first_name_th) LIKE ?)", like, like)
	}
	if criteria.MiddleName != "" {
		like := "%" + strings.ToLower(criteria.MiddleName) + "%"
		query = query.Where("(LOWER(middle_name_en) LIKE ? OR LOWER(middle_name_th) LIKE ?)", like, like)
	}
	if criteria.LastName != "" {
		like := "%" + strings.ToLower(criteria.LastName) + "%"
		query = query.Where("(LOWER(last_name_en) LIKE ? OR LOWER(last_name_th) LIKE ?)", like, like)
	}

	var patients []entity.Patient
	err := query.Order("patient_hn").Limit(50).Find(&patients).Error
	return patients, err
}
