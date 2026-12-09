package service

import (
	"context"
	"errors"
	"time"
)

const databaseCheckTimeout = 3 * time.Second

var ErrDatabaseUnavailable = errors.New("database unavailable")

type databasePinger interface {
	Ping(ctx context.Context) error
}

type Health struct {
	database databasePinger
}

func NewHealth(database databasePinger) *Health {
	return &Health{database: database}
}

func (health *Health) Check(ctx context.Context) error {
	checkContext, cancel := context.WithTimeout(ctx, databaseCheckTimeout)
	defer cancel()

	if err := health.database.Ping(checkContext); err != nil {
		return ErrDatabaseUnavailable
	}
	return nil
}
