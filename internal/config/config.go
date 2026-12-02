package config

import (
	"os"

	"github.com/GowthamMuddusetty/kirana-connect/pkg/logger"
	"github.com/joho/godotenv"
)

type AppConfig struct {
	AppPort               string
	DBUser                string
	DBPassword            string
	DBHost                string
	DBPort                string
	DBName                string
	JWTSecret             string
	JWTAccessExpiry       string
	JWTRefreshExpiry      string
	SessionAbsoluteExpiry string
	SwaggerEnabled        bool
}

var Config AppConfig

// LoadConfig loads env variables from .env or system environment
func LoadConfig() AppConfig {

	// Load .env file if present
	_ = godotenv.Load()

	Config = AppConfig{
		AppPort:               getEnv("APP_PORT", "8080"),
		DBUser:                getEnv("DB_USER", "root"),
		DBPassword:            getEnv("DB_PASSWORD", "root"),
		DBHost:                getEnv("DB_HOST", "127.0.0.1"),
		DBPort:                getEnv("DB_PORT", "3306"),
		DBName:                getEnv("DB_NAME", "grocery"),
		JWTSecret:             os.Getenv("JWT_SECRET"),
		JWTAccessExpiry:       getEnv("JWT_ACCESS_EXPIRY", "15m"),
		JWTRefreshExpiry:      getEnv("JWT_REFRESH_EXPIRY", "168h"),
		SessionAbsoluteExpiry: getEnv("SESSION_ABSOLUTE_EXPIRY", "720h"),
		SwaggerEnabled:        getEnv("SWAGGER_ENABLED", "false") == "true",
	}

	if len(Config.JWTSecret) < 32 {
		logger.Logger.Fatal("JWT_SECRET must be at least 32 characters")
	}

	logger.Logger.Info("Config loaded")
	return Config
}

// Helper function for fallback values
func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
