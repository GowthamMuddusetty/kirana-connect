package migrations

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"database/sql/driver"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/GowthamMuddusetty/kirana-connect/internal/config"
	"github.com/GowthamMuddusetty/kirana-connect/internal/database"
	"github.com/GowthamMuddusetty/kirana-connect/pkg/logger"
)

// Unique advisory lock key shared by all application instances.
const (
	migrationLockID  int64 = 1711001
	migrationTimeout       = 5 * time.Minute
	cleanupTimeout         = 5 * time.Second
)

type Migration struct {
	Version  string
	Path     string
	Checksum string
}

// Allows migration operations to use a dedicated database connection.
// PostgreSQL session-level advisory locks require the same
// connection throughout the migration process.
type MigrationDB interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error)
}

func RunMigrations() error {
	return runMigrations(
		database.GetClient(),
		config.Config.MigrationsDir,
	)
}

// Accepts database and directory dependencies explicitly,
// allowing us to test the runner without global configuration.
func runMigrations(pool *sql.DB, dir string) (runErr error) {
	// Limit the total migration execution time.
	ctx, cancel := context.WithTimeout(
		context.Background(), migrationTimeout,
	)
	defer cancel()

	// Load migration files and calculate checksums.
	// Validate files before acquiring a database connection.
	migrations, err := loadMigrationFiles(dir)
	if err != nil {
		return err
	}

	// Acquire a dedicated connection for the migration process.
	db, err := pool.Conn(ctx)
	if err != nil {
		return fmt.Errorf("acquiring migration connection: %w", err)
	}

	// Return the dedicated connection to the pool.
	// Preserve any connection cleanup error.
	defer func() {
		if err := db.Close(); err != nil &&
			!errors.Is(err, sql.ErrConnDone) {
			runErr = errors.Join(runErr,
				fmt.Errorf("closing migration connection: %w", err))
		}
	}()

	// Acquire an exclusive lock before making any schema changes.
	if err := acquireMigrationLock(ctx, db); err != nil {
		// Discard the connection because its lock state may be uncertain.
		return errors.Join(err, discardMigrationConnection(db))
	}

	// Release the advisory lock before returning
	// the dedicated connection to the connection pool.
	defer func() {
		// Use an independent context so cleanup can still execute
		// even if the migration context has expired.
		cleanupCtx, cancel := context.WithTimeout(
			context.Background(), cleanupTimeout,
		)
		defer cancel()

		if err := releaseMigrationLock(cleanupCtx, db); err != nil {
			runErr = errors.Join(
				runErr,
				err,
				discardMigrationConnection(db),
			)
		}
	}()

	// Initialize the migration tracking table.
	if err := createMigrationTable(ctx, db); err != nil {
		return err
	}

	// Fetch all applied migration versions and checksums
	// using a single database query.
	appliedMigrations, err := getAppliedMigrations(ctx, db)
	if err != nil {
		return err
	}

	// Sort migrations in sequential execution order.
	sort.Slice(migrations, func(i, j int) bool {
		return migrations[i].Version < migrations[j].Version
	})

	// Validate migration history and collect pending migrations.
	pendingMigrations, err := collectPendingMigrations(
		migrations, appliedMigrations,
	)
	if err != nil {
		return err
	}

	// Execute pending migrations only after all validations pass.
	for _, m := range pendingMigrations {
		if err := applyMigration(ctx, db, m); err != nil {
			return err
		}
	}

	return nil
}

func createMigrationTable(ctx context.Context, db MigrationDB) error {
	_, err := db.ExecContext(ctx, `
        CREATE TABLE IF NOT EXISTS schema_migrations (
            version VARCHAR(50) PRIMARY KEY,
            checksum VARCHAR(64) NOT NULL,
            applied_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
        )
    `)

	if err != nil {
		return fmt.Errorf("creating schema_migrations table: %w", err)
	}

	return nil
}

func loadMigrationFiles(dir string) ([]Migration, error) {
	// Reject empty migration directory configuration.
	if strings.TrimSpace(dir) == "" {
		return nil, fmt.Errorf("migration directory cannot be empty")
	}

	// Verify that the configured directory exists.
	info, err := os.Stat(dir)
	if err != nil {
		return nil, fmt.Errorf("accessing migration directory %s: %w", dir, err)
	}

	// Ensure the configured path is a directory, not a file.
	if !info.IsDir() {
		return nil, fmt.Errorf("migration path %s is not a directory", dir)
	}

	files, err := filepath.Glob(filepath.Join(dir, "*.up.sql"))
	if err != nil {
		return nil, fmt.Errorf("loading migration files: %w", err)
	}

	if len(files) == 0 {
		return nil, fmt.Errorf("no migration files found")
	}

	seenVersions := make(map[string]bool)
	migrations := make([]Migration, 0, len(files))

	for _, file := range files {
		base := filepath.Base(file)

		version, name, found := strings.Cut(base, "_")

		// Ensure migration filenames follow the expected naming convention.
		if !found || len(version) != 3 || name == ".up.sql" {
			return nil, fmt.Errorf("invalid migration filename: %s", base)
		}

		// Ensure the version contains only numeric characters.
		for _, ch := range version {
			if ch < '0' || ch > '9' {
				return nil, fmt.Errorf("invalid migration version: %s", version)
			}
		}

		if version == "000" {
			return nil, fmt.Errorf("migration version cannot be 000")
		}

		// Prevent duplicate migration versions.
		if seenVersions[version] {
			return nil, fmt.Errorf("duplicate migration version: %s", version)
		}

		seenVersions[version] = true

		// Read the migration file.
		content, err := os.ReadFile(file)
		if err != nil {
			return nil, fmt.Errorf("reading migration %s: %w", file, err)
		}

		// Prevent empty or whitespace-only migrations from being recorded as applied.
		if len(strings.TrimSpace(string(content))) == 0 {
			return nil, fmt.Errorf("migration %s is empty", file)
		}

		migrations = append(migrations, Migration{
			Version:  version,
			Path:     file,
			Checksum: calculateChecksum(content),
		})
	}

	return migrations, nil
}

func applyMigration(ctx context.Context, db MigrationDB, m Migration) (runErr error) {
	logger.Logger.Infof("Applying migration: %s", m.Path)

	content, err := os.ReadFile(m.Path)
	if err != nil {
		return fmt.Errorf("reading migration %s: %w", m.Version, err)
	}

	// Ensure the file has not changed since loading.
	if calculateChecksum(content) != m.Checksum {
		return fmt.Errorf("migration %s checksum mismatch", m.Version)
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("beginning migration %s: %w", m.Version, err)
	}

	// Named return variables are assigned before deferred functions execute.
	// If rollback also fails, errors.Join combines the original error
	// in runErr with the rollback error.
	// The caller receives the final updated value of runErr.
	defer func() {
		if err := tx.Rollback(); err != nil &&
			!errors.Is(err, sql.ErrTxDone) {
			runErr = errors.Join(runErr,
				fmt.Errorf("rolling back migration %s: %w", m.Version, err))
		}
	}()

	// Execute schema changes.
	if _, err := tx.ExecContext(ctx, string(content)); err != nil {
		return fmt.Errorf("executing migration %s: %w", m.Version, err)
	}

	// Record the migration within the same transaction.
	_, err = tx.ExecContext(ctx, `
        INSERT INTO schema_migrations (version, checksum)
        VALUES ($1, $2)
    `, m.Version, m.Checksum)

	if err != nil {
		return fmt.Errorf("recording migration %s: %w", m.Version, err)
	}

	// Commit only after both operations succeed.
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing migration %s: %w", m.Version, err)
	}

	logger.Logger.Infof("Applied migration: %s", m.Path)

	return nil
}

// Generates a SHA-256 checksum of the migration file content.
// Helps detect changes to previously applied migrations.
func calculateChecksum(content []byte) string {
	hash := sha256.Sum256(content)
	return hex.EncodeToString(hash[:])
}

// Attempts to acquire an exclusive migration lock.
// Prevents multiple application instances from running migrations simultaneously.
func acquireMigrationLock(ctx context.Context, db MigrationDB) error {
	var acquired bool

	err := db.QueryRowContext(ctx,
		"SELECT pg_try_advisory_lock($1)",
		migrationLockID,
	).Scan(&acquired)

	if err != nil {
		return fmt.Errorf("acquiring migration lock: %w", err)
	}

	if !acquired {
		return fmt.Errorf("migration lock is held by another instance")
	}

	return nil
}

// Releases the migration lock using the same database connection
// that acquired it.
func releaseMigrationLock(ctx context.Context, db MigrationDB) error {
	var released bool

	err := db.QueryRowContext(ctx,
		"SELECT pg_advisory_unlock($1)",
		migrationLockID,
	).Scan(&released)

	if err != nil {
		return fmt.Errorf("releasing migration lock: %w", err)
	}

	if !released {
		return fmt.Errorf("migration lock is not held by this connection")
	}

	return nil
}

// Discards a connection whose advisory lock state is uncertain.
func discardMigrationConnection(db *sql.Conn) error {
	err := db.Raw(func(_ any) error {
		return driver.ErrBadConn
	})

	// These errors are expected when discarding a connection.
	if errors.Is(err, driver.ErrBadConn) ||
		errors.Is(err, sql.ErrConnDone) {
		return nil
	}

	if err != nil {
		return fmt.Errorf("discarding migration connection: %w", err)
	}

	return nil
}

// Fetches all applied migration versions and checksums in one query.
func getAppliedMigrations(
	ctx context.Context, db MigrationDB,
) (applied map[string]string, runErr error) {
	rows, err := db.QueryContext(ctx,
		"SELECT version, checksum FROM schema_migrations",
	)
	if err != nil {
		return nil, fmt.Errorf("loading applied migrations: %w", err)
	}

	defer func() {
		if err := rows.Close(); err != nil {
			runErr = errors.Join(runErr,
				fmt.Errorf("closing migration rows: %w", err))
		}
	}()

	applied = make(map[string]string)

	for rows.Next() {
		var version, checksum string

		if err := rows.Scan(&version, &checksum); err != nil {
			return nil, fmt.Errorf("scanning migration record: %w", err)
		}

		applied[version] = checksum
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating migration records: %w", err)
	}

	return applied, nil
}

// Validates migration order, stored checksums and missing files.
// Returns pending migrations only after all validations succeed.
func collectPendingMigrations(
	migrations []Migration,
	appliedMigrations map[string]string,
) ([]Migration, error) {
	pending := make([]Migration, 0)
	validatedCount := 0

	for i, m := range migrations {
		expectedVersion := fmt.Sprintf("%03d", i+1)

		// Prevent skipped migration versions.
		if m.Version != expectedVersion {
			return nil, fmt.Errorf(
				"missing migration version %s: found %s instead",
				expectedVersion, m.Version,
			)
		}

		checksum, applied := appliedMigrations[m.Version]

		if !applied {
			pending = append(pending, m)
			continue
		}

		// Detect modified migration files.
		if checksum != m.Checksum {
			return nil, fmt.Errorf(
				"migration %s checksum mismatch", m.Version,
			)
		}

		// Prevent out-of-order migration execution.
		if len(pending) > 0 {
			return nil, fmt.Errorf(
				"out-of-order migration detected: %s",
				pending[0].Version,
			)
		}

		validatedCount++
	}

	// Detect previously applied migrations with missing files.
	if validatedCount != len(appliedMigrations) {
		return nil, fmt.Errorf("applied migration files are missing")
	}

	return pending, nil
}
