package db

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPostgresDB() (*pgxpool.Pool, error) {
	host := defaultEnv("DB_HOST", "localhost")
	port := defaultEnv("DB_PORT", "5432")
	user := defaultEnv("DB_USER", "user")
	pass := defaultEnv("DB_PASSWORD", "pass")
	name := defaultEnv("DB_NAME", "appdb")

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s",
		user, pass, host, port, name,
	)

	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		return nil, err
	}

	err = pool.Ping(context.Background())
	if err != nil {
		return nil, err
	}

	return pool, nil
}

func defaultEnv(k, d string) string {
	v := os.Getenv(k)
	if v == "" {
		return d
	}
	return v
}
