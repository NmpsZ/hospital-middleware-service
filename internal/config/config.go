package config

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port             string
	DatabaseURL      string
	TokenSecret      string
	HospitalABaseURL string
	DB               DatabaseConfig
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
}

// Load returns configuration from environment variables or defaults
func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	dbHost := getEnvOrDefault("DB_HOST")
	dbPort := getEnvOrDefault("DB_PORT")
	dbUser := getEnvOrDefault("DB_USER")
	dbPass := os.Getenv("DB_PASSWORD")
	dbName := getEnvOrDefault("DB_NAME")

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" && dbHost != "" {
		dbURL = fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", dbUser, dbPass, dbHost, dbPort, dbName)
	}

	return &Config{
		Port:             getEnvOrDefault("APP_PORT", "8080"),
		DatabaseURL:      dbURL,
		TokenSecret:      getEnvOrDefault("TOKEN_SECRET", "development-secret"),
		HospitalABaseURL: getEnvOrDefault("HOSPITAL_A_BASE_URL", "https://hospital-a.api.co.th"),
		DB: DatabaseConfig{
			Host:     dbHost,
			Port:     dbPort,
			User:     dbUser,
			Password: dbPass,
			Name:     dbName,
		},
	}
}

// getEnvOrDefault returns the environment variable value or an optional default
func getEnvOrDefault(key string, defaultValue ...string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	if len(defaultValue) > 0 {
		return defaultValue[0]
	}
	return ""
}
