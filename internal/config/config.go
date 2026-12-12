package config

import (
	"fmt"
	"os"
	"strings"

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
	MigrationsDir         string
	DBSSLMode             string
}

var Config AppConfig

// LoadConfig loads configuration from .env.local
// or existing environment variables.
func LoadConfig() (AppConfig, error) {

	// Load local environment variables when the file exists.
	// Docker supplies environment variables directly.
	if err := godotenv.Load(".env.local"); err != nil {
		if !os.IsNotExist(err) {
			return AppConfig{}, fmt.Errorf("loading environment file: %w", err)
		}
	}

	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")
	jwtSecret := os.Getenv("JWT_SECRET")

	// Validate required environment variables.
	requiredEnv := map[string]string{
		"DB_USER":     dbUser,
		"DB_PASSWORD": dbPassword,
		"DB_NAME":     dbName,
		"JWT_SECRET":  jwtSecret,
	}

	for key, value := range requiredEnv {
		if strings.TrimSpace(value) == "" {
			return AppConfig{}, fmt.Errorf("%s must not be empty", key)
		}
	}

	cfg := AppConfig{
		AppPort:               getEnv("APP_PORT", "8080"),
		DBUser:                dbUser,
		DBPassword:            dbPassword,
		DBHost:                getEnv("DB_HOST", "127.0.0.1"),
		DBPort:                getEnv("DB_PORT", "5432"),
		DBName:                dbName,
		JWTSecret:             jwtSecret,
		JWTAccessExpiry:       getEnv("JWT_ACCESS_EXPIRY", "15m"),
		JWTRefreshExpiry:      getEnv("JWT_REFRESH_EXPIRY", "168h"),
		SessionAbsoluteExpiry: getEnv("SESSION_ABSOLUTE_EXPIRY", "720h"),
		SwaggerEnabled:        getEnv("SWAGGER_ENABLED", "false") == "true",
		MigrationsDir:         getEnv("MIGRATIONS_DIR", "internal/migrations"),
		DBSSLMode:             getEnv("DB_SSL_MODE", "disable"),
	}

	if len(cfg.JWTSecret) < 32 {
		return AppConfig{}, fmt.Errorf("JWT_SECRET must be at least 32 characters")
	}

	// Validate PostgreSQL SSL mode.
	switch cfg.DBSSLMode {
	case "disable", "allow", "prefer", "require", "verify-ca", "verify-full":
		// Valid SSL modes.
	default:
		return AppConfig{}, fmt.Errorf("invalid DB_SSL_MODE: %q", cfg.DBSSLMode)
	}

	Config = cfg

	logger.Logger.Info("Config loaded")
	return Config, nil
}

// Helper function for fallback values
func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
