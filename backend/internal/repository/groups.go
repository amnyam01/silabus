package repository

import (
	"context"
	"fmt"

	"backend/internal/model"
	"backend/pkg/sql/generated"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Groups struct {
	pool    *pgxpool.Pool
	queries *sql.Queries
}

func NewGroups(pool *pgxpool.Pool) *Groups {
	return &Groups{pool: pool, queries: sql.New(pool)}
}

func (repository *Groups) FindVisibleGroups(ctx context.Context, userID string) ([]model.Group, error) {
	rows, err := repository.queries.FindVisibleGroups(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("query visible groups: %w", err)
	}

	groups := make([]model.Group, 0, len(rows))
	for _, row := range rows {
		groups = append(groups, model.Group{
			ID:            row.ID,
			Name:          row.Name,
			Qualification: row.Qualification,
			Specialty:     row.Specialty,
		})
	}
	return groups, nil
}

func (repository *Groups) SaveCatalog(ctx context.Context, groups []model.KeycloakGroup) error {
	groupUpdates := make([]sql.UpsertGroupParams, 0, len(groups))
	groupIDs := make([]string, 0, len(groups))
	for _, group := range groups {
		groupUpdates = append(groupUpdates, sql.UpsertGroupParams{
			GroupID:       group.ID,
			Name:          group.Name,
			Qualification: group.Qualification,
			Specialty:     group.Specialty,
			KeycloakPath:  group.Path,
		})
		groupIDs = append(groupIDs, group.ID)
	}

	err := pgx.BeginTxFunc(ctx, repository.pool, pgx.TxOptions{IsoLevel: pgx.Serializable}, func(tx pgx.Tx) error {
		queries := repository.queries.WithTx(tx)
		if len(groupUpdates) > 0 {
			if err := queries.UpsertGroup(ctx, groupUpdates).Close(); err != nil {
				return fmt.Errorf("upsert groups: %w", err)
			}
		}
		if err := queries.ArchiveMissingGroups(ctx, groupIDs); err != nil {
			return fmt.Errorf("archive missing groups: %w", err)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("save group catalog: %w", err)
	}
	return nil
}
