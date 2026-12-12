package database

import (
	"database/sql"
	"errors"
	"net/url"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/GowthamMuddusetty/kirana-connect/internal/config"
)

// Creates configuration with dummy database credentials.
func testDBConfig() config.AppConfig {
	return config.AppConfig{
		DBHost:     "localhost",
		DBPort:     "5432",
		DBUser:     "test_user",
		DBPassword: "test_password",
		DBName:     "test_db",
		DBSSLMode:  "disable",
	}
}

// Preserves the original global database client.
func preserveClient(t *testing.T) {
	t.Helper()

	originalClient := client

	t.Cleanup(func() {
		client = originalClient
	})
}

// Verify PostgreSQL connection URL construction.
func TestBuildDSN(t *testing.T) {
	cfg := testDBConfig()

	dsn := buildDSN(cfg)

	parsed, err := url.Parse(dsn)
	if err != nil {
		t.Fatalf("parsing database URL: %v", err)
	}

	password, exists := parsed.User.Password()

	if parsed.Scheme != "postgres" ||
		parsed.Hostname() != cfg.DBHost ||
		parsed.Port() != cfg.DBPort ||
		parsed.User.Username() != cfg.DBUser ||
		!exists ||
		password != cfg.DBPassword ||
		parsed.Path != "/"+cfg.DBName ||
		parsed.Query().Get("sslmode") != cfg.DBSSLMode {
		t.Fatal("database connection URL contains incorrect values")
	}
}

// Verify special characters are safely encoded.
func TestBuildDSN_SpecialCharacters(t *testing.T) {
	cfg := testDBConfig()

	cfg.DBUser = "user@example"
	cfg.DBPassword = "pass@word#123% &+:/?"

	parsed, err := url.Parse(buildDSN(cfg))
	if err != nil {
		t.Fatalf("parsing database URL: %v", err)
	}

	password, exists := parsed.User.Password()

	if parsed.User.Username() != cfg.DBUser {
		t.Error("username was not encoded correctly")
	}

	if !exists || password != cfg.DBPassword {
		t.Error("password was not encoded correctly")
	}
}

// Verify IPv6 database host support.
func TestBuildDSN_IPv6(t *testing.T) {
	cfg := testDBConfig()
	cfg.DBHost = "::1"

	parsed, err := url.Parse(buildDSN(cfg))
	if err != nil {
		t.Fatalf("parsing database URL: %v", err)
	}

	if parsed.Hostname() != "::1" || parsed.Port() != "5432" {
		t.Fatal("IPv6 database address was not constructed correctly")
	}
}

// Verify configured SSL mode is included in the DSN.
func TestBuildDSN_SSLMode(t *testing.T) {
	cfg := testDBConfig()
	cfg.DBSSLMode = "verify-full"

	parsed, err := url.Parse(buildDSN(cfg))
	if err != nil {
		t.Fatalf("parsing database URL: %v", err)
	}

	if parsed.Query().Get("sslmode") != "verify-full" {
		t.Fatal("configured SSL mode was not applied")
	}
}

// Verify successful connection and client initialization.
func TestConnect_Success(t *testing.T) {
	preserveClient(t)

	db, mock, err := sqlmock.New(
		sqlmock.MonitorPingsOption(true),
	)
	if err != nil {
		t.Fatalf("creating mock database: %v", err)
	}

	t.Cleanup(func() {
		mock.ExpectClose()

		if err := db.Close(); err != nil {
			t.Errorf("closing mock database: %v", err)
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet expectations: %v", err)
		}
	})

	mock.ExpectPing()

	cfg := testDBConfig()

	opener := func(driverName, dsn string) (*sql.DB, error) {
		if driverName != "pgx" {
			t.Errorf("unexpected database driver: %s", driverName)
		}

		if dsn != buildDSN(cfg) {
			t.Error("unexpected database connection URL")
		}

		return db, nil
	}

	if err := connect(cfg, opener); err != nil {
		t.Fatalf("unexpected connection error: %v", err)
	}

	if GetClient() != db {
		t.Fatal("global database client was not initialized")
	}

	if db.Stats().MaxOpenConnections != 20 {
		t.Error("incorrect maximum open connections")
	}
}

// Verify database opening errors are preserved.
func TestConnect_OpenFailure(t *testing.T) {
	preserveClient(t)

	previousClient := client
	expectedErr := errors.New("database opening failed")

	opener := func(_, _ string) (*sql.DB, error) {
		return nil, expectedErr
	}

	err := connect(testDBConfig(), opener)

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected database opening error, got %v", err)
	}

	if !strings.Contains(err.Error(), "opening database connection") {
		t.Fatal("database opening error context is missing")
	}

	if client != previousClient {
		t.Fatal("failed connection modified the global client")
	}
}

// Verify connection failure closes the database pool.
func TestConnect_PingFailure(t *testing.T) {
	preserveClient(t)

	previousClient := client

	db, mock, err := sqlmock.New(
		sqlmock.MonitorPingsOption(true),
	)
	if err != nil {
		t.Fatalf("creating mock database: %v", err)
	}

	t.Cleanup(func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet expectations: %v", err)
		}
	})

	expectedErr := errors.New("database unavailable")

	mock.ExpectPing().WillReturnError(expectedErr)
	mock.ExpectClose()

	opener := func(_, _ string) (*sql.DB, error) {
		return db, nil
	}

	err = connect(testDBConfig(), opener)

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected connection error, got %v", err)
	}

	if client != previousClient {
		t.Fatal("failed connection modified the global client")
	}

	if db.Stats().OpenConnections != 0 {
		t.Error("database pool was not closed")
	}
}

// Verify connection and cleanup errors are both preserved.
func TestConnect_PingAndCloseFailure(t *testing.T) {
	preserveClient(t)

	previousClient := client

	db, mock, err := sqlmock.New(
		sqlmock.MonitorPingsOption(true),
	)
	if err != nil {
		t.Fatalf("creating mock database: %v", err)
	}

	t.Cleanup(func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet expectations: %v", err)
		}
	})

	pingErr := errors.New("connection failed")
	closeErr := errors.New("closing database failed")

	mock.ExpectPing().WillReturnError(pingErr)
	mock.ExpectClose().WillReturnError(closeErr)

	opener := func(_, _ string) (*sql.DB, error) {
		return db, nil
	}

	err = connect(testDBConfig(), opener)

	if !errors.Is(err, pingErr) ||
		!errors.Is(err, closeErr) {
		t.Fatalf("expected both errors, got %v", err)
	}

	if client != previousClient {
		t.Fatal("failed connection modified the global client")
	}
}
