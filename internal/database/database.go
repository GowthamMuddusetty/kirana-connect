package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"net/url"
	"time"

	"github.com/GowthamMuddusetty/kirana-connect/internal/config"
	"github.com/GowthamMuddusetty/kirana-connect/pkg/logger"
	_ "github.com/jackc/pgx/v5/stdlib"
)

var client *sql.DB

func Connect() error {
	return connect(config.Config, sql.Open)
}

// Accepts a database opener to support unit testing
// without connecting to an actual PostgreSQL database.
func connect(
	cfg config.AppConfig,
	openDB func(string, string) (*sql.DB, error),
) error {
	dsn := buildDSN(cfg)

	db, err := openDB("pgx", dsn)
	if err != nil {
		return fmt.Errorf("opening database connection: %w", err)
	}

	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(time.Hour)

	// Limit database connection verification time.
	ctx, cancel := context.WithTimeout(
		context.Background(), 10*time.Second,
	)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		connectionErr := fmt.Errorf("connecting to database: %w", err)

		// Close the pool and preserve any cleanup error.
		if closeErr := db.Close(); closeErr != nil {
			return errors.Join(connectionErr,
				fmt.Errorf("closing database pool: %w", closeErr))
		}

		return connectionErr
	}

	// Publish the database pool only after successful verification.
	client = db

	logger.Logger.Info("Successfully connected to PostgreSQL database")
	return nil
}

// Builds a PostgreSQL connection URL with safely encoded credentials.
func buildDSN(cfg config.AppConfig) string {
	dsn := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(cfg.DBUser, cfg.DBPassword),
		Host:   net.JoinHostPort(cfg.DBHost, cfg.DBPort),
		Path:   "/" + cfg.DBName,
	}

	query := dsn.Query()
	query.Set("sslmode", cfg.DBSSLMode)
	dsn.RawQuery = query.Encode()

	return dsn.String()
}

func GetClient() *sql.DB {
	return client
}

func SetClient(db *sql.DB) {
	client = db
}
