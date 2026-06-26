package config

import (
	"os"

	"github.com/GowthamMuddusetty/grocery_shop/pkg/logger"
	"github.com/joho/godotenv"
)

type AppConfig struct {
	AppPort    string
	DBUser     string
	DBPassword string
	DBHost     string
	DBPort     string
	DBName     string
	JWTSecret  string
	JWTExpiry  string
}

var Config AppConfig

// LoadConfig loads env variables from .env or system environment
func LoadConfig() AppConfig {

	// Load .env file if present
	_ = godotenv.Load()

	Config = AppConfig{
		AppPort:    getEnv("APP_PORT", "8080"),
		DBUser:     getEnv("DB_USER", "root"),
		DBPassword: getEnv("DB_PASSWORD", "root"),
		DBHost:     getEnv("DB_HOST", "127.0.0.1"),
		DBPort:     getEnv("DB_PORT", "3306"),
		DBName:     getEnv("DB_NAME", "grocery"),
		JWTSecret:  getEnv("JWT_SECRET", "your-secret-key"),
		JWTExpiry:  getEnv("JWT_EXPIRY", "24h"),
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
