package database

import (
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

var DB *pgxpool.Pool

func Connect(databaseURL string) error {
	var err error
	DB, err = pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		return fmt.Errorf("unable to connect to database: %v", err)
	}

	if err := DB.Ping(context.Background()); err != nil {
		return fmt.Errorf("unable to ping database: %v", err)
	}

	log.Println("✓ Connected to PostgreSQL")
	return nil
}

func Migrate() error {
	queries := []string{
		// Drop old tables
		`DROP TABLE IF EXISTS todos`,
		`DROP TABLE IF EXISTS users`,
		// Create URLs table with proper indexing
		`CREATE TABLE IF NOT EXISTS urls (
			id SERIAL PRIMARY KEY,
			short_code VARCHAR(10) UNIQUE NOT NULL,
			original_url TEXT NOT NULL,
			clicks INTEGER DEFAULT 0,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE INDEX IF NOT EXISTS idx_urls_short_code ON urls(short_code)`,
	}

	for _, q := range queries {
		if _, err := DB.Exec(context.Background(), q); err != nil {
			return fmt.Errorf("migration error: %v", err)
		}
	}

	log.Println("✓ Database migrations complete")
	return nil
}

func Close() {
	if DB != nil {
		DB.Close()
	}
}
