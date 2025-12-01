package migrations

import (
	"database/sql"
	"io/ioutil"
	"log"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/GowthamMuddusetty/grocery_shop/internal/database"
)

type Migration struct {
	Version string
	Path    string
}

func RunMigrations() {
	db := database.GetClient()

	// Ensure schema_migrations table exists
	createMigrationTable(db)

	// Load *.up.sql files
	migrations := loadMigrationFiles()

	// Sort by version
	sort.Slice(migrations, func(i, j int) bool {
		return migrations[i].Version < migrations[j].Version
	})

	// Apply each migration if not applied
	for _, m := range migrations {
		if !isMigrationApplied(db, m.Version) {
			applyMigration(db, m)
		}
	}

	log.Println("All migrations applied successfully")
}

func createMigrationTable(db *sql.DB) {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version VARCHAR(50) PRIMARY KEY,
			applied_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		log.Fatalf("Failed to create schema_migrations: %v", err)
	}
}

func loadMigrationFiles() []Migration {
	files, err := filepath.Glob("internal/migrations/*.up.sql")
	if err != nil {
		log.Fatalf("Error loading migration files: %v", err)
	}

	var migrations []Migration
	for _, file := range files {
		base := filepath.Base(file)
		version := strings.Split(base, "_")[0]
		migrations = append(migrations, Migration{
			Version: version,
			Path:    file,
		})
	}

	return migrations
}

func isMigrationApplied(db *sql.DB, version string) bool {
	var exists bool
	err := db.QueryRow(
		"SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version = ?)",
		version,
	).Scan(&exists)

	if err != nil {
		log.Fatalf("Failed checking migration version: %v", err)
	}

	return exists
}

func applyMigration(db *sql.DB, m Migration) {
	log.Println("Applying migration:", m.Path)

	content, err := ioutil.ReadFile(m.Path)
	if err != nil {
		log.Fatalf("Failed to read file %s: %v", m.Path, err)
	}

	_, execErr := db.Exec(string(content))
	if execErr != nil {
		log.Fatalf("Migration failed (%s): %v", m.Path, execErr)
	}

	// Insert version entry
	_, insertErr := db.Exec(
		"INSERT INTO schema_migrations (version, applied_at) VALUES (?, ?)",
		m.Version,
		time.Now(),
	)
	if insertErr != nil {
		log.Fatalf("Failed to record migration version: %v", insertErr)
	}

	log.Println("Applied migration:", m.Path)
}
