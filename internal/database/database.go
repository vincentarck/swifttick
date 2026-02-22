package database

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq"

	"github.com/vince/swifttick/internal/config"
)

// Connect establishes a connection to PostgreSQL with proper pooling
// DDIA Ch. 1: Connection pooling is critical for reliability under load
func Connect(cfg *config.Config) (*sql.DB, error) {
	db, err := sql.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Configure connection pool (critical for high concurrency)
	db.SetMaxOpenConns(cfg.DBMaxOpenConns)
	db.SetMaxIdleConns(cfg.DBMaxIdleConns)
	db.SetConnMaxLifetime(cfg.DBConnMaxLife)

	// Verify connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return db, nil
}

// WaitForDatabase attempts to connect with exponential backoff
// This is useful when starting with Docker Compose
func WaitForDatabase(cfg *config.Config, maxAttempts int) (*sql.DB, error) {
	var db *sql.DB
	var err error

	for i := 0; i < maxAttempts; i++ {
		db, err = Connect(cfg)
		if err == nil {
			return db, nil
		}

		backoff := time.Duration(1<<uint(i)) * time.Second
		if backoff > 30*time.Second {
			backoff = 30 * time.Second
		}
		time.Sleep(backoff)
	}

	return nil, fmt.Errorf("failed to connect after %d attempts: %w", maxAttempts, err)
}
