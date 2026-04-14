package database

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
)

// Connect creates a connection to PostgreSQL database
// This is optional - only needed if you want to run complex queries directly
// Most CRUD operations should go through PostgREST
func Connect(databaseURL string) (*sql.DB, error) {
	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Test the connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Set connection pool settings
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)

	return db, nil
}
