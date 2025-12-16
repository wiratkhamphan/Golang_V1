package config

import (
	"errors"
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DBUsername   string
	DBPassword   string
	DBHost       string
	DBPort       string
	DBService    string
	DBConnection string
	ServerPort   string
	AppEnv       string
	LogLevel     string
}

var AppConfig *Config

func LoadConfig() error {
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found")
	}

	AppConfig = &Config{
		DBUsername:   getEnv("DB_USERNAME", ""),
		DBPassword:   getEnv("DB_PASSWORD", ""),
		DBHost:       getEnv("DB_HOST", "localhost"),
		DBPort:       getEnv("DB_PORT", "1521"),
		DBService:    getEnv("DB_SERVICE", "XE"),
		DBConnection: getEnv("DB_CONNECTION", "oracle"),
		ServerPort:   getEnv("SERVER_PORT", "3000"),
		AppEnv:       getEnv("APP_ENV", "development"),
		LogLevel:     getEnv("LOG_LEVEL", "info"),
	}

	// Validate required fields
	if AppConfig.DBUsername == "" {
		return errors.New("DB_USERNAME is required")
	}
	if AppConfig.DBPassword == "" {
		return errors.New("DB_PASSWORD is required")
	}

	log.Printf("[INFO] Config loaded - Environment: %s", AppConfig.AppEnv)
	log.Printf("[INFO] Database: %s@%s:%s/%s", AppConfig.DBUsername, AppConfig.DBHost, AppConfig.DBPort, AppConfig.DBService)
	return nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func GetConnectionString() string {
	return "oracle://" + AppConfig.DBUsername + ":" + AppConfig.DBPassword +
		"@" + AppConfig.DBHost + ":" + AppConfig.DBPort + "/" + AppConfig.DBService
}
