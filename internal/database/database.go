package database

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/GowthamMuddusetty/kirana-connect/internal/config"
	"github.com/GowthamMuddusetty/kirana-connect/pkg/logger"
	_ "github.com/go-sql-driver/mysql"
)

var client *sql.DB

func Connect() error {
	cfg := config.Config

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true",
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBName,
	)

	var err error
	client, err = sql.Open("mysql", dsn)
	if err != nil {
		logger.Logger.Errorf("Error opening database: %v", err)
		return err
	}

	client.SetMaxOpenConns(20)
	client.SetMaxIdleConns(10)
	client.SetConnMaxLifetime(time.Hour)

	if err := client.Ping(); err != nil {
		logger.Logger.Errorf("Error connecting to database: %v", err)
		return err
	}

	logger.Logger.Info("Successfully connected to MySQL database")
	return nil
}

func GetClient() *sql.DB {
	return client
}

func SetClient(db *sql.DB) {
	client = db
}
