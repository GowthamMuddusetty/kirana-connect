package migrations

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// Creates a mock database and automatically verifies
// database expectations and cleanup after each test.
func setupMockDB(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("creating mock database: %v", err)
	}

	t.Cleanup(func() {
		mock.ExpectClose()

		if err := db.Close(); err != nil {
			t.Errorf("closing mock database: %v", err)
		}

		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet database expectations: %v", err)
		}
	})

	return db, mock
}

// Verify that SHA-256 checksum generation produces
// the expected result for known content.
func TestCalculateChecksum(t *testing.T) {
	content := []byte("hello")

	expected := "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"

	actual := calculateChecksum(content)

	if actual != expected {
		t.Fatalf("expected checksum %s, got %s", expected, actual)
	}
}

// Verify that loading migrations from an empty directory returns an error.
func TestLoadMigrationFiles_EmptyDirectory(t *testing.T) {
	dir := t.TempDir()

	_, err := loadMigrationFiles(dir)

	if err == nil {
		t.Fatal("expected error for empty migration directory")
	}
}

// Verify that duplicate migration versions are rejected.
func TestLoadMigrationFiles_DuplicateVersion(t *testing.T) {
	dir := t.TempDir()

	files := []string{
		"001_create_users.up.sql",
		"001_create_shops.up.sql",
	}

	for _, file := range files {
		err := os.WriteFile(
			filepath.Join(dir, file),
			[]byte("SELECT 1;"),
			0600,
		)
		if err != nil {
			t.Fatalf("creating test migration: %v", err)
		}
	}

	_, err := loadMigrationFiles(dir)

	if err == nil || !strings.Contains(err.Error(), "duplicate migration version") {
		t.Fatalf("expected duplicate migration error, got %v", err)
	}
}

// Verify that empty or whitespace-only migration files are rejected.
func TestLoadMigrationFiles_EmptyFile(t *testing.T) {
	dir := t.TempDir()

	err := os.WriteFile(
		filepath.Join(dir, "001_create_users.up.sql"),
		[]byte(" \n\t"),
		0600,
	)
	if err != nil {
		t.Fatalf("creating test migration: %v", err)
	}

	_, err = loadMigrationFiles(dir)

	if err == nil || !strings.Contains(err.Error(), "is empty") {
		t.Fatalf("expected empty migration error, got %v", err)
	}
}

// Verify that invalid migration version formats are rejected.
func TestLoadMigrationFiles_InvalidVersion(t *testing.T) {
	filenames := []string{
		"abc_create_users.up.sql",
		"01_create_users.up.sql",
		"000_create_users.up.sql",
		"1000_create_users.up.sql",
	}

	for _, filename := range filenames {
		t.Run(filename, func(t *testing.T) {
			dir := t.TempDir()

			err := os.WriteFile(
				filepath.Join(dir, filename),
				[]byte("SELECT 1;"),
				0600,
			)
			if err != nil {
				t.Fatalf("creating test migration: %v", err)
			}

			_, err = loadMigrationFiles(dir)

			if err == nil {
				t.Fatal("expected invalid migration version error")
			}
		})
	}
}

// Verify that valid migration files are loaded correctly
// with their version, path and checksum.
func TestLoadMigrationFiles_Success(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "001_create_users.up.sql")
	content := []byte("SELECT 1;")

	if err := os.WriteFile(path, content, 0600); err != nil {
		t.Fatalf("creating test migration: %v", err)
	}

	migrations, err := loadMigrationFiles(dir)
	if err != nil {
		t.Fatalf("loading migrations: %v", err)
	}

	if len(migrations) != 1 {
		t.Fatalf("expected 1 migration, got %d", len(migrations))
	}

	m := migrations[0]

	if m.Version != "001" {
		t.Errorf("unexpected version: %s", m.Version)
	}

	if m.Path != path {
		t.Errorf("unexpected path: %s", m.Path)
	}

	if m.Checksum != calculateChecksum(content) {
		t.Errorf("unexpected checksum: %s", m.Checksum)
	}
}

func TestCreateMigrationTable(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		db, mock := setupMockDB(t)

		mock.ExpectExec("CREATE TABLE IF NOT EXISTS schema_migrations").
			WillReturnResult(sqlmock.NewResult(0, 0))

		if err := createMigrationTable(context.Background(), db); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("database failure", func(t *testing.T) {
		db, mock := setupMockDB(t)

		expectedErr := errors.New("permission denied")

		mock.ExpectExec("CREATE TABLE IF NOT EXISTS schema_migrations").
			WillReturnError(expectedErr)

		err := createMigrationTable(context.Background(), db)

		if !errors.Is(err, expectedErr) {
			t.Fatalf("expected database error, got %v", err)
		}
	})
}

func TestAcquireMigrationLock(t *testing.T) {
	t.Run("lock acquired", func(t *testing.T) {
		db, mock := setupMockDB(t)

		mock.ExpectQuery("SELECT pg_try_advisory_lock").
			WithArgs(migrationLockID).
			WillReturnRows(
				sqlmock.NewRows([]string{"acquired"}).AddRow(true),
			)

		if err := acquireMigrationLock(context.Background(), db); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("lock unavailable", func(t *testing.T) {
		db, mock := setupMockDB(t)

		mock.ExpectQuery("SELECT pg_try_advisory_lock").
			WithArgs(migrationLockID).
			WillReturnRows(
				sqlmock.NewRows([]string{"acquired"}).AddRow(false),
			)

		if err := acquireMigrationLock(context.Background(), db); err == nil {
			t.Fatal("expected lock acquisition error")
		}
	})

	t.Run("database failure", func(t *testing.T) {
		db, mock := setupMockDB(t)

		expectedErr := errors.New("connection failure")

		mock.ExpectQuery("SELECT pg_try_advisory_lock").
			WithArgs(migrationLockID).
			WillReturnError(expectedErr)

		err := acquireMigrationLock(context.Background(), db)

		if !errors.Is(err, expectedErr) {
			t.Fatalf("expected database error, got %v", err)
		}
	})
}

func TestReleaseMigrationLock(t *testing.T) {
	t.Run("lock released", func(t *testing.T) {
		db, mock := setupMockDB(t)

		mock.ExpectQuery("SELECT pg_advisory_unlock").
			WithArgs(migrationLockID).
			WillReturnRows(
				sqlmock.NewRows([]string{"released"}).AddRow(true),
			)

		if err := releaseMigrationLock(context.Background(), db); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("lock not held", func(t *testing.T) {
		db, mock := setupMockDB(t)

		mock.ExpectQuery("SELECT pg_advisory_unlock").
			WithArgs(migrationLockID).
			WillReturnRows(
				sqlmock.NewRows([]string{"released"}).AddRow(false),
			)

		if err := releaseMigrationLock(context.Background(), db); err == nil {
			t.Fatal("expected lock release error")
		}
	})

	t.Run("database failure", func(t *testing.T) {
		db, mock := setupMockDB(t)

		expectedErr := errors.New("connection failure")

		mock.ExpectQuery("SELECT pg_advisory_unlock").
			WithArgs(migrationLockID).
			WillReturnError(expectedErr)

		err := releaseMigrationLock(context.Background(), db)

		if !errors.Is(err, expectedErr) {
			t.Fatalf("expected database error, got %v", err)
		}
	})
}

// Creates a valid migration file for transaction tests.
func createTestMigration(t *testing.T) Migration {
	t.Helper()

	path := filepath.Join(t.TempDir(), "001_test.up.sql")
	content := []byte("CREATE TABLE test_table (id INT);")

	if err := os.WriteFile(path, content, 0600); err != nil {
		t.Fatalf("creating test migration: %v", err)
	}

	return Migration{
		Version:  "001",
		Path:     path,
		Checksum: calculateChecksum(content),
	}
}

func TestApplyMigration(t *testing.T) {
	t.Run("successful commit", func(t *testing.T) {
		db, mock := setupMockDB(t)
		m := createTestMigration(t)

		mock.ExpectBegin()

		mock.ExpectExec("CREATE TABLE test_table").
			WillReturnResult(sqlmock.NewResult(0, 0))

		mock.ExpectExec("INSERT INTO schema_migrations").
			WithArgs(m.Version, m.Checksum).
			WillReturnResult(sqlmock.NewResult(0, 1))

		mock.ExpectCommit()

		if err := applyMigration(context.Background(), db, m); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("transaction begin failure", func(t *testing.T) {
		db, mock := setupMockDB(t)
		m := createTestMigration(t)

		expectedErr := errors.New("begin failed")

		mock.ExpectBegin().WillReturnError(expectedErr)

		err := applyMigration(context.Background(), db, m)

		if !errors.Is(err, expectedErr) {
			t.Fatalf("expected begin error, got %v", err)
		}
	})

	t.Run("SQL execution failure", func(t *testing.T) {
		db, mock := setupMockDB(t)
		m := createTestMigration(t)

		expectedErr := errors.New("SQL execution failed")

		mock.ExpectBegin()

		mock.ExpectExec("CREATE TABLE test_table").
			WillReturnError(expectedErr)

		mock.ExpectRollback()

		err := applyMigration(context.Background(), db, m)

		if !errors.Is(err, expectedErr) {
			t.Fatalf("expected execution error, got %v", err)
		}
	})

	t.Run("migration record failure", func(t *testing.T) {
		db, mock := setupMockDB(t)
		m := createTestMigration(t)

		expectedErr := errors.New("insert failed")

		mock.ExpectBegin()

		mock.ExpectExec("CREATE TABLE test_table").
			WillReturnResult(sqlmock.NewResult(0, 0))

		mock.ExpectExec("INSERT INTO schema_migrations").
			WithArgs(m.Version, m.Checksum).
			WillReturnError(expectedErr)

		mock.ExpectRollback()

		err := applyMigration(context.Background(), db, m)

		if !errors.Is(err, expectedErr) {
			t.Fatalf("expected insertion error, got %v", err)
		}
	})

	t.Run("rollback failure preserves both errors", func(t *testing.T) {
		db, mock := setupMockDB(t)
		m := createTestMigration(t)

		executionErr := errors.New("SQL execution failed")
		rollbackErr := errors.New("rollback failed")

		mock.ExpectBegin()

		mock.ExpectExec("CREATE TABLE test_table").
			WillReturnError(executionErr)

		mock.ExpectRollback().WillReturnError(rollbackErr)

		err := applyMigration(context.Background(), db, m)

		if !errors.Is(err, executionErr) ||
			!errors.Is(err, rollbackErr) {
			t.Fatalf("expected both errors, got %v", err)
		}
	})

	t.Run("commit failure", func(t *testing.T) {
		db, mock := setupMockDB(t)
		m := createTestMigration(t)

		expectedErr := errors.New("commit failed")

		mock.ExpectBegin()

		mock.ExpectExec("CREATE TABLE test_table").
			WillReturnResult(sqlmock.NewResult(0, 0))

		mock.ExpectExec("INSERT INTO schema_migrations").
			WithArgs(m.Version, m.Checksum).
			WillReturnResult(sqlmock.NewResult(0, 1))

		mock.ExpectCommit().WillReturnError(expectedErr)

		err := applyMigration(context.Background(), db, m)

		if !errors.Is(err, expectedErr) {
			t.Fatalf("expected commit error, got %v", err)
		}
	})

	t.Run("migration file modified", func(t *testing.T) {
		db, _ := setupMockDB(t)
		m := createTestMigration(t)

		if err := os.WriteFile(
			m.Path, []byte("SELECT 2;"), 0600,
		); err != nil {
			t.Fatalf("modifying migration file: %v", err)
		}

		err := applyMigration(context.Background(), db, m)

		if err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
			t.Fatalf("expected checksum mismatch, got %v", err)
		}
	})

	t.Run("migration file deleted", func(t *testing.T) {
		db, _ := setupMockDB(t)
		m := createTestMigration(t)

		if err := os.Remove(m.Path); err != nil {
			t.Fatalf("deleting migration file: %v", err)
		}

		err := applyMigration(context.Background(), db, m)

		if !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("expected missing file error, got %v", err)
		}
	})
}

func TestGetAppliedMigrations(t *testing.T) {
	t.Run("successful loading", func(t *testing.T) {
		db, mock := setupMockDB(t)

		mock.ExpectQuery("SELECT version, checksum FROM schema_migrations").
			WillReturnRows(
				sqlmock.NewRows([]string{"version", "checksum"}).
					AddRow("001", "checksum1").
					AddRow("002", "checksum2"),
			).RowsWillBeClosed()

		applied, err := getAppliedMigrations(context.Background(), db)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(applied) != 2 ||
			applied["001"] != "checksum1" ||
			applied["002"] != "checksum2" {
			t.Fatalf("unexpected applied migrations: %v", applied)
		}
	})

	t.Run("fresh database", func(t *testing.T) {
		db, mock := setupMockDB(t)

		mock.ExpectQuery("SELECT version, checksum FROM schema_migrations").
			WillReturnRows(
				sqlmock.NewRows([]string{"version", "checksum"}),
			).RowsWillBeClosed()

		applied, err := getAppliedMigrations(context.Background(), db)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(applied) != 0 {
			t.Fatalf("expected empty migration history, got %v", applied)
		}
	})

	t.Run("database query failure", func(t *testing.T) {
		db, mock := setupMockDB(t)
		expectedErr := errors.New("database unavailable")

		mock.ExpectQuery("SELECT version, checksum FROM schema_migrations").
			WillReturnError(expectedErr)

		_, err := getAppliedMigrations(context.Background(), db)

		if !errors.Is(err, expectedErr) {
			t.Fatalf("expected database error, got %v", err)
		}
	})

	t.Run("row scan failure", func(t *testing.T) {
		db, mock := setupMockDB(t)

		mock.ExpectQuery("SELECT version, checksum FROM schema_migrations").
			WillReturnRows(
				sqlmock.NewRows([]string{"version", "checksum"}).
					AddRow("001", nil),
			).RowsWillBeClosed()

		_, err := getAppliedMigrations(context.Background(), db)

		if err == nil || !strings.Contains(err.Error(), "scanning migration record") {
			t.Fatalf("expected scan error, got %v", err)
		}
	})

	t.Run("row iteration failure", func(t *testing.T) {
		db, mock := setupMockDB(t)
		expectedErr := errors.New("row iteration failed")

		mock.ExpectQuery("SELECT version, checksum FROM schema_migrations").
			WillReturnRows(
				sqlmock.NewRows([]string{"version", "checksum"}).
					AddRow("001", "checksum1").
					RowError(0, expectedErr),
			).RowsWillBeClosed()

		_, err := getAppliedMigrations(context.Background(), db)

		if !errors.Is(err, expectedErr) {
			t.Fatalf("expected iteration error, got %v", err)
		}
	})

	t.Run("row cleanup failure", func(t *testing.T) {
		db, mock := setupMockDB(t)
		expectedErr := errors.New("closing rows failed")

		mock.ExpectQuery("SELECT version, checksum FROM schema_migrations").
			WillReturnRows(
				sqlmock.NewRows([]string{"version", "checksum"}).
					AddRow("001", nil).
					CloseError(expectedErr),
			)

		_, err := getAppliedMigrations(context.Background(), db)

		if !errors.Is(err, expectedErr) {
			t.Fatalf("expected cleanup error, got %v", err)
		}

		if !strings.Contains(err.Error(), "scanning migration record") {
			t.Fatalf("original scan error was not preserved: %v", err)
		}
	})
}

func TestCollectPendingMigrations(t *testing.T) {
	migrations := []Migration{
		{Version: "001", Checksum: "checksum1"},
		{Version: "002", Checksum: "checksum2"},
		{Version: "003", Checksum: "checksum3"},
	}

	tests := []struct {
		name        string
		migrations  []Migration
		applied     map[string]string
		wantPending []string
		wantErr     string
	}{
		{
			name:        "fresh database",
			migrations:  migrations,
			applied:     map[string]string{},
			wantPending: []string{"001", "002", "003"},
		},
		{
			name:       "partially applied migrations",
			migrations: migrations,
			applied: map[string]string{
				"001": "checksum1",
			},
			wantPending: []string{"002", "003"},
		},
		{
			name:       "all migrations applied",
			migrations: migrations,
			applied: map[string]string{
				"001": "checksum1",
				"002": "checksum2",
				"003": "checksum3",
			},
			wantPending: []string{},
		},
		{
			name:       "checksum mismatch",
			migrations: migrations,
			applied: map[string]string{
				"001": "modified-checksum",
			},
			wantErr: "checksum mismatch",
		},
		{
			name: "missing sequential version",
			migrations: []Migration{
				{Version: "001", Checksum: "checksum1"},
				{Version: "003", Checksum: "checksum3"},
			},
			applied: map[string]string{},
			wantErr: "missing migration version 002",
		},
		{
			name:       "out-of-order migration",
			migrations: migrations,
			applied: map[string]string{
				"001": "checksum1",
				"003": "checksum3",
			},
			wantErr: "out-of-order migration detected: 002",
		},
		{
			name:       "deleted applied migration",
			migrations: migrations,
			applied: map[string]string{
				"001": "checksum1",
				"002": "checksum2",
				"003": "checksum3",
				"004": "checksum4",
			},
			wantErr: "applied migration files are missing",
		},
		{
			name: "invalid starting version",
			migrations: []Migration{
				{Version: "002", Checksum: "checksum2"},
			},
			applied: map[string]string{},
			wantErr: "missing migration version 001",
		},
		{
			name:       "validation fails before pending execution",
			migrations: migrations,
			applied: map[string]string{
				"002": "modified-checksum",
			},
			wantErr: "checksum mismatch",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pending, err := collectPendingMigrations(
				tt.migrations,
				tt.applied,
			)

			if tt.wantErr != "" {
				if err == nil ||
					!strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("expected error %q, got %v",
						tt.wantErr, err)
				}

				if len(pending) != 0 {
					t.Fatalf("validation failure returned pending migrations")
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(pending) != len(tt.wantPending) {
				t.Fatalf("expected %d pending migrations, got %d",
					len(tt.wantPending), len(pending))
			}

			for i, m := range pending {
				if m.Version != tt.wantPending[i] {
					t.Errorf("expected version %s, got %s",
						tt.wantPending[i], m.Version)
				}
			}
		})
	}
}

func TestLoadMigrationFiles_InvalidDirectory(t *testing.T) {
	dir := t.TempDir()
	filePath := filepath.Join(dir, "test.txt")

	if err := os.WriteFile(filePath, []byte("test"), 0600); err != nil {
		t.Fatalf("creating test file: %v", err)
	}

	tests := []struct {
		name    string
		path    string
		wantErr string
	}{
		{
			name:    "empty directory configuration",
			path:    "",
			wantErr: "migration directory cannot be empty",
		},
		{
			name:    "whitespace directory configuration",
			path:    "   ",
			wantErr: "migration directory cannot be empty",
		},
		{
			name:    "nonexistent directory",
			path:    filepath.Join(dir, "missing"),
			wantErr: "accessing migration directory",
		},
		{
			name:    "path is a file",
			path:    filePath,
			wantErr: "is not a directory",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := loadMigrationFiles(tt.path)

			if err == nil ||
				!strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected error %q, got %v",
					tt.wantErr, err)
			}
		})
	}
}

// Simulates successful lock acquisition and migration table creation.
func expectMigrationInitialization(mock sqlmock.Sqlmock) {
	mock.ExpectQuery("SELECT pg_try_advisory_lock").
		WithArgs(migrationLockID).
		WillReturnRows(
			sqlmock.NewRows([]string{"acquired"}).AddRow(true),
		)

	mock.ExpectExec("CREATE TABLE IF NOT EXISTS schema_migrations").
		WillReturnResult(sqlmock.NewResult(0, 0))
}

// Simulates successful advisory lock release.
func expectMigrationLockRelease(mock sqlmock.Sqlmock) {
	mock.ExpectQuery("SELECT pg_advisory_unlock").
		WithArgs(migrationLockID).
		WillReturnRows(
			sqlmock.NewRows([]string{"released"}).AddRow(true),
		)
}

// Simulates successful execution of a migration transaction.
func expectMigrationExecution(mock sqlmock.Sqlmock, m Migration) {
	mock.ExpectBegin()

	mock.ExpectExec("CREATE TABLE test_table").
		WillReturnResult(sqlmock.NewResult(0, 0))

	mock.ExpectExec("INSERT INTO schema_migrations").
		WithArgs(m.Version, m.Checksum).
		WillReturnResult(sqlmock.NewResult(0, 1))

	mock.ExpectCommit()
}

func TestRunMigrations(t *testing.T) {

	t.Run("fresh database", func(t *testing.T) {
		db, mock := setupMockDB(t)
		m := createTestMigration(t)

		expectMigrationInitialization(mock)

		mock.ExpectQuery("SELECT version, checksum FROM schema_migrations").
			WillReturnRows(
				sqlmock.NewRows([]string{"version", "checksum"}),
			)

		expectMigrationExecution(mock, m)
		expectMigrationLockRelease(mock)

		err := runMigrations(db, filepath.Dir(m.Path))

		if err != nil {
			t.Fatalf("unexpected migration error: %v", err)
		}
	})

	t.Run("all migrations already applied", func(t *testing.T) {
		db, mock := setupMockDB(t)
		m := createTestMigration(t)

		expectMigrationInitialization(mock)

		mock.ExpectQuery("SELECT version, checksum FROM schema_migrations").
			WillReturnRows(
				sqlmock.NewRows([]string{"version", "checksum"}).
					AddRow(m.Version, m.Checksum),
			)

		// No migration execution is expected.
		expectMigrationLockRelease(mock)

		err := runMigrations(db, filepath.Dir(m.Path))

		if err != nil {
			t.Fatalf("unexpected migration error: %v", err)
		}
	})

	t.Run("partially applied migrations", func(t *testing.T) {
		db, mock := setupMockDB(t)
		first := createTestMigration(t)

		dir := filepath.Dir(first.Path)

		content := []byte("CREATE TABLE test_table_2 (id INT);")

		second := Migration{
			Version:  "002",
			Path:     filepath.Join(dir, "002_test.up.sql"),
			Checksum: calculateChecksum(content),
		}

		if err := os.WriteFile(second.Path, content, 0600); err != nil {
			t.Fatalf("creating second migration: %v", err)
		}

		expectMigrationInitialization(mock)

		mock.ExpectQuery("SELECT version, checksum FROM schema_migrations").
			WillReturnRows(
				sqlmock.NewRows([]string{"version", "checksum"}).
					AddRow(first.Version, first.Checksum),
			)

		// Only migration 002 should execute.
		mock.ExpectBegin()

		mock.ExpectExec("CREATE TABLE test_table_2").
			WillReturnResult(sqlmock.NewResult(0, 0))

		mock.ExpectExec("INSERT INTO schema_migrations").
			WithArgs(second.Version, second.Checksum).
			WillReturnResult(sqlmock.NewResult(0, 1))

		mock.ExpectCommit()

		expectMigrationLockRelease(mock)

		if err := runMigrations(db, dir); err != nil {
			t.Fatalf("unexpected migration error: %v", err)
		}
	})

	t.Run("invalid migration directory", func(t *testing.T) {
		db, _ := setupMockDB(t)

		// No database operations should occur.
		err := runMigrations(db, "")

		if err == nil ||
			!strings.Contains(err.Error(), "migration directory cannot be empty") {
			t.Fatalf("expected invalid directory error, got %v", err)
		}
	})

	t.Run("migration table creation failure", func(t *testing.T) {
		db, mock := setupMockDB(t)
		m := createTestMigration(t)

		expectedErr := errors.New("permission denied")

		mock.ExpectQuery("SELECT pg_try_advisory_lock").
			WithArgs(migrationLockID).
			WillReturnRows(
				sqlmock.NewRows([]string{"acquired"}).AddRow(true),
			)

		mock.ExpectExec("CREATE TABLE IF NOT EXISTS schema_migrations").
			WillReturnError(expectedErr)

		// Lock must still be released after failure.
		expectMigrationLockRelease(mock)

		err := runMigrations(db, filepath.Dir(m.Path))

		if !errors.Is(err, expectedErr) {
			t.Fatalf("expected table creation error, got %v", err)
		}
	})

	t.Run("migration history query failure", func(t *testing.T) {
		db, mock := setupMockDB(t)
		m := createTestMigration(t)

		expectedErr := errors.New("history query failed")

		expectMigrationInitialization(mock)

		mock.ExpectQuery("SELECT version, checksum FROM schema_migrations").
			WillReturnError(expectedErr)

		expectMigrationLockRelease(mock)

		err := runMigrations(db, filepath.Dir(m.Path))

		if !errors.Is(err, expectedErr) {
			t.Fatalf("expected history query error, got %v", err)
		}
	})

	t.Run("checksum mismatch", func(t *testing.T) {
		db, mock := setupMockDB(t)
		m := createTestMigration(t)

		expectMigrationInitialization(mock)

		mock.ExpectQuery("SELECT version, checksum FROM schema_migrations").
			WillReturnRows(
				sqlmock.NewRows([]string{"version", "checksum"}).
					AddRow(m.Version, "modified-checksum"),
			)

		// No migration transaction should begin.
		expectMigrationLockRelease(mock)

		err := runMigrations(db, filepath.Dir(m.Path))

		if err == nil ||
			!strings.Contains(err.Error(), "checksum mismatch") {
			t.Fatalf("expected checksum mismatch error, got %v", err)
		}
	})

	t.Run("migration execution failure", func(t *testing.T) {
		db, mock := setupMockDB(t)
		m := createTestMigration(t)

		expectedErr := errors.New("migration execution failed")

		expectMigrationInitialization(mock)

		mock.ExpectQuery("SELECT version, checksum FROM schema_migrations").
			WillReturnRows(
				sqlmock.NewRows([]string{"version", "checksum"}),
			)

		mock.ExpectBegin()

		mock.ExpectExec("CREATE TABLE test_table").
			WillReturnError(expectedErr)

		mock.ExpectRollback()

		// Release the lock after rollback.
		expectMigrationLockRelease(mock)

		err := runMigrations(db, filepath.Dir(m.Path))

		if !errors.Is(err, expectedErr) {
			t.Fatalf("expected execution error, got %v", err)
		}
	})
}

func TestRunMigrations_ConnectionDiscard(t *testing.T) {
	t.Run("lock acquisition failure", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("creating mock database: %v", err)
		}

		t.Cleanup(func() {
			if err := db.Close(); err != nil {
				t.Errorf("closing database pool: %v", err)
			}

			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("unmet expectations: %v", err)
			}
		})

		m := createTestMigration(t)
		expectedErr := errors.New("lock acquisition failed")

		mock.ExpectQuery("SELECT pg_try_advisory_lock").
			WithArgs(migrationLockID).
			WillReturnError(expectedErr)

		// The underlying connection must be discarded.
		mock.ExpectClose()

		err = runMigrations(db, filepath.Dir(m.Path))

		if !errors.Is(err, expectedErr) {
			t.Fatalf("expected acquisition error, got %v", err)
		}

		if db.Stats().OpenConnections != 0 {
			t.Error("expected migration connection to be discarded")
		}
	})

	t.Run("lock release failure", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("creating mock database: %v", err)
		}

		t.Cleanup(func() {
			if err := db.Close(); err != nil {
				t.Errorf("closing database pool: %v", err)
			}

			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("unmet expectations: %v", err)
			}
		})

		m := createTestMigration(t)
		expectedErr := errors.New("lock release failed")

		expectMigrationInitialization(mock)

		mock.ExpectQuery("SELECT version, checksum FROM schema_migrations").
			WillReturnRows(
				sqlmock.NewRows([]string{"version", "checksum"}),
			)

		expectMigrationExecution(mock, m)

		mock.ExpectQuery("SELECT pg_advisory_unlock").
			WithArgs(migrationLockID).
			WillReturnError(expectedErr)

		mock.ExpectClose()

		err = runMigrations(db, filepath.Dir(m.Path))

		if !errors.Is(err, expectedErr) {
			t.Fatalf("expected lock release error, got %v", err)
		}

		if db.Stats().OpenConnections != 0 {
			t.Error("expected migration connection to be discarded")
		}
	})

	t.Run("migration and lock release failure", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("creating mock database: %v", err)
		}

		t.Cleanup(func() {
			if err := db.Close(); err != nil {
				t.Errorf("closing database pool: %v", err)
			}

			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("unmet expectations: %v", err)
			}
		})

		m := createTestMigration(t)

		migrationErr := errors.New("migration execution failed")
		releaseErr := errors.New("lock release failed")

		expectMigrationInitialization(mock)

		mock.ExpectQuery("SELECT version, checksum FROM schema_migrations").
			WillReturnRows(
				sqlmock.NewRows([]string{"version", "checksum"}),
			)

		mock.ExpectBegin()

		mock.ExpectExec("CREATE TABLE test_table").
			WillReturnError(migrationErr)

		mock.ExpectRollback()

		mock.ExpectQuery("SELECT pg_advisory_unlock").
			WithArgs(migrationLockID).
			WillReturnError(releaseErr)

		mock.ExpectClose()

		err = runMigrations(db, filepath.Dir(m.Path))

		// Both errors must be preserved.
		if !errors.Is(err, migrationErr) ||
			!errors.Is(err, releaseErr) {
			t.Fatalf("expected both errors, got %v", err)
		}

		if db.Stats().OpenConnections != 0 {
			t.Error("expected migration connection to be discarded")
		}
	})
}
