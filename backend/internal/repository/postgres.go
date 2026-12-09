package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
)

func OpenPostgres(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		// The driver can include credentials from the connection string in errors.
		return nil, errors.New("invalid DATABASE_URL")
	}
	return pool, nil
}
