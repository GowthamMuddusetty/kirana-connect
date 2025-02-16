package database

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

var client *sql.DB

func Connect() error {
	// Database connection parameters
	username := "root"
	password := "root"
	host := "127.0.0.1"
	port := "3306"
	databaseName := "grocery"

	// Create the data source name (DSN)
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s", username, password, host, port, databaseName)

	// Open a connection to the database
	var err error
	client, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("Error opening database: %v", err)
		return err
	}

	// Ping the database to verify the connection
	err = client.Ping()
	if err != nil {
		log.Fatalf("Error connecting to the database: %v", err)
		return err
	}

	fmt.Println("Successfully connected to the database!")
	return nil
}

func GetClinet() *sql.DB {
	return client
}
