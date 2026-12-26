package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Prepares an isolated environment for configuration tests.
func setupConfigTest(t *testing.T) {
	t.Helper()

	// Preserve the original global configuration.
	originalConfig := Config
	t.Cleanup(func() {
		Config = originalConfig
	})

	// Prevent tests from loading actual project credentials.
	t.Chdir(t.TempDir())

	// Required environment variables.
	t.Setenv("DB_USER", "test_user")
	t.Setenv("DB_PASSWORD", "test_password")
	t.Setenv("DB_NAME", "test_db")
	t.Setenv("JWT_SECRET", strings.Repeat("a", 32))

	// Remove optional variables to test default values.
	optionalEnv := []string{
		"BROWSER_ORIGIN",
		"APP_PORT",
		"DB_HOST",
		"DB_PORT",
		"JWT_ACCESS_EXPIRY",
		"JWT_REFRESH_EXPIRY",
		"SESSION_ABSOLUTE_EXPIRY",
		"SWAGGER_ENABLED",
		"MIGRATIONS_DIR",
		"DB_SSL_MODE",
	}

	for _, key := range optionalEnv {
		t.Setenv(key, "")

		if err := os.Unsetenv(key); err != nil {
			t.Fatalf("clearing environment variable %s: %v", key, err)
		}
	}
}

// Verify successful configuration loading and default values.
func TestLoadConfig_Success(t *testing.T) {
	setupConfigTest(t)

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("unexpected configuration error: %v", err)
	}

	expected := AppConfig{
		AppPort:               "8080",
		DBUser:                "test_user",
		DBPassword:            "test_password",
		DBHost:                "127.0.0.1",
		DBPort:                "5432",
		DBName:                "test_db",
		JWTSecret:             strings.Repeat("a", 32),
		JWTAccessExpiry:       "15m",
		JWTRefreshExpiry:      "168h",
		SessionAbsoluteExpiry: "720h",
		SwaggerEnabled:        false,
		MigrationsDir:         "internal/migrations",
		DBSSLMode:             "disable",
	}

	if cfg != expected {
		t.Fatal("configuration does not match expected values")
	}

	if Config != cfg {
		t.Fatal("global configuration was not updated")
	}
}

// Verify that missing, empty and whitespace-only values are rejected.
func TestLoadConfig_RequiredVariables(t *testing.T) {
	requiredEnv := []string{
		"DB_USER",
		"DB_PASSWORD",
		"DB_NAME",
		"JWT_SECRET",
	}

	for _, key := range requiredEnv {
		t.Run(key, func(t *testing.T) {
			for _, scenario := range []string{
				"missing", "empty", "whitespace",
			} {
				t.Run(scenario, func(t *testing.T) {
					setupConfigTest(t)

					switch scenario {
					case "missing":
						if err := os.Unsetenv(key); err != nil {
							t.Fatalf("clearing %s: %v", key, err)
						}
					case "empty":
						t.Setenv(key, "")
					case "whitespace":
						t.Setenv(key, "   ")
					}

					_, err := LoadConfig()

					if err == nil ||
						!strings.Contains(err.Error(), key+" must not be empty") {
						t.Fatalf("expected validation error for %s, got %v", key, err)
					}
				})
			}
		})
	}
}

// Verify minimum JWT secret length.
func TestLoadConfig_InvalidJWTSecret(t *testing.T) {
	setupConfigTest(t)

	t.Setenv("JWT_SECRET", strings.Repeat("a", 31))

	_, err := LoadConfig()

	if err == nil ||
		!strings.Contains(err.Error(), "JWT_SECRET must be at least 32 characters") {
		t.Fatalf("expected JWT validation error, got %v", err)
	}
}

// Verify that explicitly configured values override defaults.
func TestLoadConfig_CustomValues(t *testing.T) {
	setupConfigTest(t)

	t.Setenv("APP_PORT", "1711")
	t.Setenv("DB_HOST", "postgres")
	t.Setenv("DB_PORT", "5433")
	t.Setenv("JWT_ACCESS_EXPIRY", "30m")
	t.Setenv("JWT_REFRESH_EXPIRY", "48h")
	t.Setenv("SESSION_ABSOLUTE_EXPIRY", "168h")
	t.Setenv("SWAGGER_ENABLED", "true")
	t.Setenv("MIGRATIONS_DIR", "test/migrations")

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.AppPort != "1711" ||
		cfg.DBHost != "postgres" ||
		cfg.DBPort != "5433" ||
		cfg.JWTAccessExpiry != "30m" ||
		cfg.JWTRefreshExpiry != "48h" ||
		cfg.SessionAbsoluteExpiry != "168h" ||
		!cfg.SwaggerEnabled ||
		cfg.MigrationsDir != "test/migrations" {
		t.Fatal("custom configuration values were not loaded correctly")
	}
}

// Verify loading values from .env.local.
func TestLoadConfig_LocalEnvironmentFile(t *testing.T) {
	setupConfigTest(t)

	content := []byte(
		"DB_HOST=localhost\n" +
			"APP_PORT=1711\n",
	)

	if err := os.WriteFile(".env.local", content, 0600); err != nil {
		t.Fatalf("creating environment file: %v", err)
	}

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.DBHost != "localhost" || cfg.AppPort != "1711" {
		t.Fatal("local environment file was not loaded correctly")
	}
}

// Verify existing environment variables take precedence over file values.
func TestLoadConfig_EnvironmentPrecedence(t *testing.T) {
	setupConfigTest(t)

	t.Setenv("DB_HOST", "postgres")

	if err := os.WriteFile(
		".env.local",
		[]byte("DB_HOST=localhost\n"),
		0600,
	); err != nil {
		t.Fatalf("creating environment file: %v", err)
	}

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.DBHost != "postgres" {
		t.Fatal("existing environment variable was overwritten")
	}
}

// Verify malformed environment files return an error.
func TestLoadConfig_InvalidEnvironmentFile(t *testing.T) {
	setupConfigTest(t)

	path := filepath.Join(".env.local")

	if err := os.WriteFile(
		path,
		[]byte("DB_HOST=\"unterminated"),
		0600,
	); err != nil {
		t.Fatalf("creating invalid environment file: %v", err)
	}

	_, err := LoadConfig()

	if err == nil ||
		!strings.Contains(err.Error(), "loading environment file") {
		t.Fatalf("expected environment file error, got %v", err)
	}
}

// Verify failed validation does not overwrite global configuration.
func TestLoadConfig_PreserveGlobalConfig(t *testing.T) {
	setupConfigTest(t)

	Config = AppConfig{
		AppPort: "9999",
	}

	previousConfig := Config

	t.Setenv("DB_USER", "")

	_, err := LoadConfig()

	if err == nil {
		t.Fatal("expected configuration validation error")
	}

	if Config != previousConfig {
		t.Fatal("failed validation modified global configuration")
	}
}

// Verify that all supported PostgreSQL SSL modes are accepted.
func TestLoadConfig_ValidSSLMode(t *testing.T) {
	modes := []string{
		"disable",
		"allow",
		"prefer",
		"require",
		"verify-ca",
		"verify-full",
	}

	for _, mode := range modes {
		t.Run(mode, func(t *testing.T) {
			setupConfigTest(t)

			t.Setenv("DB_SSL_MODE", mode)

			cfg, err := LoadConfig()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if cfg.DBSSLMode != mode {
				t.Errorf("expected SSL mode %s, got %s",
					mode, cfg.DBSSLMode)
			}
		})
	}
}

// Verify that invalid PostgreSQL SSL modes are rejected.
func TestLoadConfig_InvalidSSLMode(t *testing.T) {
	modes := []string{
		"",
		"   ",
		"invalid",
		"DISABLE",
	}

	for _, mode := range modes {
		t.Run(mode, func(t *testing.T) {
			setupConfigTest(t)

			t.Setenv("DB_SSL_MODE", mode)

			_, err := LoadConfig()

			if err == nil ||
				!strings.Contains(err.Error(), "invalid DB_SSL_MODE") {
				t.Fatalf("expected SSL validation error, got %v", err)
			}
		})
	}
}

func TestBrowserSettings(t *testing.T) {
	setupConfigTest(t)
	for _, origin := range []string{"*", "null", "http://shop.example", "https://*.example", "https://shop.example/", "https://a.example,https://b.example", "https://user@api.example", "https://shop.example:99999"} {
		t.Setenv("BROWSER_ORIGIN", origin)
		if _, err := LoadConfig(); err == nil {
			t.Errorf("accepted %q", origin)
		}
	}
	for _, origin := range []string{"http://localhost:5173", "https://shop.example"} {
		t.Setenv("BROWSER_ORIGIN", origin)
		if _, err := LoadConfig(); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("JWT_ACCESS_EXPIRY", "0s")
	if _, err := LoadConfig(); err == nil {
		t.Fatal("accepted invalid access lifetime")
	}
}
