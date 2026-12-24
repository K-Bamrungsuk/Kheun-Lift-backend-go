package db

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// NewPool opens the connection pool and pings the database within 10 seconds.
func NewPool(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, errors.New("invalid database configuration; check DATABASE_URL")
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, errors.New("database connection failed; check credentials, SSL settings, and network")
	}
	log.Println("Database connected")
	return pool, nil
}
