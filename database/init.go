package database

import (
	"context"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var dbPool *pgxpool.Pool

func InitDB(connectionString string) error {
	var err error
	maxRetries := 10
	interval := 3 * time.Second

	for i := 0; i < maxRetries; i++ {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)

		dbPool, err = pgxpool.New(ctx, connectionString)
		if err == nil {
			if err = dbPool.Ping(context.Background()); err == nil {
				log.Println("Connected to PostgreSQL database!")
				cancel()
				return nil
			}
		}

		log.Printf("Database connection failed (attempt %d/%d): %v", i+1, maxRetries, err)
		cancel()
		time.Sleep(interval)
	}

	log.Fatalf("Could not connect to database after %d attempts: %v", maxRetries, err)
	return err
}

func CreateUsersTable() {
	ctx := context.Background()

	sql := `
    CREATE TABLE IF NOT EXISTS users (
        id BIGSERIAL PRIMARY KEY,
        username TEXT NOT NULL UNIQUE,
		phone TEXT,
        created_at TIMESTAMP NOT NULL DEFAULT NOW()
    );`

	_, err := dbPool.Exec(ctx, sql)
	if err != nil {
		log.Fatalf("Failed to create users table: %v", err)
	}

	log.Println("Users table is ready (created or already exists)")
}
