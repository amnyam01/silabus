package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"backend/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Auth struct {
	pool *pgxpool.Pool
}

func NewAuth(pool *pgxpool.Pool) *Auth {
	return &Auth{pool: pool}
}

func (repository *Auth) CreateSession(ctx context.Context, user model.User, tokenHash [32]byte, expiresAt time.Time) error {
	const query = `
		WITH expired_sessions AS (
			DELETE FROM auth_sessions WHERE expires_at <= CURRENT_TIMESTAMP
		),
		signed_in_user AS (
			INSERT INTO users (keycloak_id, full_name, first_name, last_name, email, role, last_seen_at)
			VALUES ($1, $2, $3, $4, $5, $6, CURRENT_TIMESTAMP)
			ON CONFLICT (keycloak_id) DO UPDATE SET
				full_name = COALESCE(EXCLUDED.full_name, users.full_name),
				first_name = COALESCE(EXCLUDED.first_name, users.first_name),
				last_name = COALESCE(EXCLUDED.last_name, users.last_name),
				email = COALESCE(EXCLUDED.email, users.email),
				role = EXCLUDED.role,
				group_id = CASE WHEN EXCLUDED.role = 'student' THEN users.group_id END,
				last_seen_at = CURRENT_TIMESTAMP,
				updated_at = CURRENT_TIMESTAMP
			WHERE users.deleted_at IS NULL
			RETURNING keycloak_id
		)
		INSERT INTO auth_sessions (token_hash, user_id, expires_at)
		SELECT $7, keycloak_id, $8 FROM signed_in_user`

	result, err := repository.pool.Exec(ctx, query, user.ID, user.FullName, user.FirstName, user.LastName,
		user.Email, string(user.Role), tokenHash[:], expiresAt)
	if err != nil {
		return fmt.Errorf("create auth session: %w", err)
	}
	if result.RowsAffected() == 0 {
		return model.ErrUserDisabled
	}
	return nil
}

func (repository *Auth) FindSessionUser(ctx context.Context, tokenHash [32]byte) (model.User, error) {
	const query = `
		SELECT users.keycloak_id::text, users.full_name, users.first_name, users.last_name,
		       users.email, users.role::text, users.group_id::text
		FROM auth_sessions
		JOIN users ON users.keycloak_id = auth_sessions.user_id
		WHERE auth_sessions.token_hash = $1
		  AND auth_sessions.expires_at > CURRENT_TIMESTAMP
		  AND users.deleted_at IS NULL`

	var user model.User
	err := repository.pool.QueryRow(ctx, query, tokenHash[:]).Scan(
		&user.ID, &user.FullName, &user.FirstName, &user.LastName, &user.Email, &user.Role, &user.GroupID)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.User{}, model.ErrSessionNotFound
	}
	if err != nil {
		return model.User{}, fmt.Errorf("find auth session user: %w", err)
	}
	return user, nil
}

func (repository *Auth) DeleteSession(ctx context.Context, tokenHash [32]byte) error {
	const query = `DELETE FROM auth_sessions WHERE token_hash = $1`
	if _, err := repository.pool.Exec(ctx, query, tokenHash[:]); err != nil {
		return fmt.Errorf("delete auth session: %w", err)
	}
	return nil
}
