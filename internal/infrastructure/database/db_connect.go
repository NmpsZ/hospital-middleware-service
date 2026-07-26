package database

import (
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"hospital-middleware-service/internal/config"
	"hospital-middleware-service/internal/domain/entity"
)

func Connect(cfg *config.Config) (*gorm.DB, error) {
	var dsn string

	if cfg.DatabaseURL != "" {
		dsn = cfg.DatabaseURL
	} else {
		dsn = fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
			cfg.DB.Host, cfg.DB.User, cfg.DB.Password, cfg.DB.Name, cfg.DB.Port)
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	log.Println("Database connected successfully!")

	// Migrate tables
	if err := db.AutoMigrate(&entity.Hospital{}, &entity.Staff{}, &entity.Patient{}); err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	// Seed data
	seedData(db)

	return db, nil
}

func seedData(db *gorm.DB) {
	// Insert default Hospital A and B
	hospitalA := entity.Hospital{Name: "Hospital A", Code: "hospital-a", APIBaseURL: "http://localhost:8081"}
	hospitalB := entity.Hospital{Name: "Hospital B", Code: "hospital-b", APIBaseURL: "http://localhost:8082"}
	db.FirstOrCreate(&hospitalA, entity.Hospital{Code: "hospital-a"})
	db.FirstOrCreate(&hospitalB, entity.Hospital{Code: "hospital-b"})

	// Insert dummy patients for Hospital A
	patientsA := []entity.Patient{
		{
			HospitalID:  hospitalA.ID,
			FirstNameTH: "สมชาย",
			LastNameTH:  "ใจดี",
			FirstNameEN: "Somchai",
			LastNameEN:  "Jaidee",
			DateOfBirth: "1985-03-12",
			PatientHN:   "HNA0001",
			NationalID:  "1101700203451",
			PhoneNumber: "0812345678",
			Email:       "somchai@example.com",
			Gender:      "M",
		},
		{
			HospitalID:  hospitalA.ID,
			FirstNameTH: "มาลี",
			LastNameTH:  "สุขใจ",
			FirstNameEN: "Malee",
			LastNameEN:  "Sukjai",
			DateOfBirth: "1990-09-23",
			PatientHN:   "HNA0002",
			PassportID:  "AA1234567",
			PhoneNumber: "0898765432",
			Email:       "malee@example.com",
			Gender:      "F",
		},
		{
			HospitalID:  hospitalA.ID,
			FirstNameTH: "ภัทรพล",
			LastNameTH:  "เจริญกุล",
			FirstNameEN: "Pattarapon",
			LastNameEN:  "Charoenkul",
			DateOfBirth: "1988-06-15",
			PatientHN:   "HNA0003",
			NationalID:  "1101700203453",
			PhoneNumber: "0834567890",
			Email:       "pattarapon.c@example.com",
			Gender:      "M",
		},
		{
			HospitalID:  hospitalA.ID,
			FirstNameTH: "กัญญาณัฐ",
			LastNameTH:  "วิริยะ",
			FirstNameEN: "Kanyanat",
			LastNameEN:  "Wiriya",
			DateOfBirth: "1992-11-20",
			PatientHN:   "HNA0004",
			NationalID:  "1101700203454",
			PhoneNumber: "0845678901",
			Email:       "kanyanat.w@example.com",
			Gender:      "F",
		},
	}

	// Insert dummy patient for Hospital B
	patientsB := []entity.Patient{
		{
			HospitalID:  hospitalB.ID,
			FirstNameTH: "ประสิทธิ์",
			LastNameTH:  "รักสงบ",
			FirstNameEN: "Prasit",
			LastNameEN:  "Raksangob",
			DateOfBirth: "1975-11-05",
			PatientHN:   "HNB0001",
			NationalID:  "1101700203452",
			PhoneNumber: "0823456789",
			Email:       "prasit@example.com",
			Gender:      "M",
		},
		{
			HospitalID:  hospitalB.ID,
			FirstNameTH: "ธนกฤต",
			LastNameTH:  "ตั้งตระกูล",
			FirstNameEN: "Thanakrit",
			LastNameEN:  "Tangtrakul",
			DateOfBirth: "1979-02-28",
			PatientHN:   "HNB0002",
			NationalID:  "1101700203455",
			PhoneNumber: "0856789012",
			Email:       "thanakrit.t@example.com",
			Gender:      "M",
		},
		{
			HospitalID:  hospitalB.ID,
			FirstNameTH: "อรัญญา",
			LastNameTH:  "แสงทอง",
			FirstNameEN: "Aranya",
			LastNameEN:  "Saengthong",
			DateOfBirth: "1984-08-08",
			PatientHN:   "HNB0003",
			NationalID:  "1101700203456",
			PhoneNumber: "0867890123",
			Email:       "aranya.s@example.com",
			Gender:      "F",
		},
		{
			HospitalID:  hospitalB.ID,
			FirstNameTH: "นพดล",
			LastNameTH:  "ศิริวรรณ",
			FirstNameEN: "Noppadon",
			LastNameEN:  "Siriwan",
			DateOfBirth: "1995-12-10",
			PatientHN:   "HNB0004",
			PassportID:  "AB9876543",
			PhoneNumber: "0878901234",
			Email:       "noppadon.s@example.com",
			Gender:      "M",
		},
	}

	for _, p := range patientsA {
		db.FirstOrCreate(&p, entity.Patient{HospitalID: p.HospitalID, PatientHN: p.PatientHN})
	}
	for _, p := range patientsB {
		db.FirstOrCreate(&p, entity.Patient{HospitalID: p.HospitalID, PatientHN: p.PatientHN})
	}

	log.Println("Database migrated and seeded successfully!")
}
