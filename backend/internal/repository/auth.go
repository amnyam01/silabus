package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"backend/internal/model"
	"backend/pkg/sql/generated"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Auth struct {
	queries          *sql.Queries
	syncStudentGroup bool
}

func NewAuth(pool *pgxpool.Pool, syncStudentGroup bool) *Auth {
	return &Auth{queries: sql.New(pool), syncStudentGroup: syncStudentGroup}
}

func (repository *Auth) CreateSession(ctx context.Context, user model.User, groupPaths []string, tokenHash [32]byte, expiresAt time.Time) error {
	rowsAffected, err := repository.queries.CreateSession(ctx, sql.CreateSessionParams{
		UserID:     user.ID,
		FullName:   user.FullName,
		FirstName:  user.FirstName,
		LastName:   user.LastName,
		Email:      user.Email,
		Role:       sql.UserRole(user.Role),
		TokenHash:  tokenHash[:],
		ExpiresAt:  pgtype.Timestamptz{Time: expiresAt, Valid: true},
		GroupPaths: groupPaths,
		SyncGroups: repository.syncStudentGroup,
	})
	if err != nil {
		return fmt.Errorf("create auth session: %w", err)
	}
	if rowsAffected == 0 {
		return model.ErrUserDisabled
	}
	return nil
}

func (repository *Auth) FindSessionUser(ctx context.Context, tokenHash [32]byte) (model.User, error) {
	row, err := repository.queries.FindSessionUser(ctx, tokenHash[:])
	if errors.Is(err, pgx.ErrNoRows) {
		return model.User{}, model.ErrSessionNotFound
	}
	if err != nil {
		return model.User{}, fmt.Errorf("find auth session user: %w", err)
	}
	user := model.User{
		ID:        row.UserID,
		FullName:  row.FullName,
		FirstName: row.FirstName,
		LastName:  row.LastName,
		Email:     row.Email,
		Role:      model.Role(row.Role),
	}
	if row.GroupID.Valid {
		groupID := row.GroupID.String()
		user.GroupID = &groupID
	}
	return user, nil
}

func (repository *Auth) DeleteSession(ctx context.Context, tokenHash [32]byte) error {
	if err := repository.queries.DeleteSession(ctx, tokenHash[:]); err != nil {
		return fmt.Errorf("delete auth session: %w", err)
	}
	return nil
}
