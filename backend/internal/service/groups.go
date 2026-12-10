package service

import (
	"context"

	"backend/internal/model"
)

type groupRepository interface {
	FindVisibleGroups(ctx context.Context, userID string) ([]model.Group, error)
}

type Groups struct {
	repository groupRepository
}

func NewGroups(repository groupRepository) *Groups {
	return &Groups{repository: repository}
}

func (groups *Groups) List(ctx context.Context, user model.User) ([]model.Group, error) {
	return groups.repository.FindVisibleGroups(ctx, user.ID)
}

type groupDirectory interface {
	ListGroups(ctx context.Context, rootID string) ([]model.KeycloakGroup, error)
}

type groupCatalogStore interface {
	SaveCatalog(ctx context.Context, groups []model.KeycloakGroup) error
}

type GroupCatalog struct {
	directory groupDirectory
	store     groupCatalogStore
	rootID    string
}

func NewGroupCatalog(directory groupDirectory, store groupCatalogStore, rootID string) *GroupCatalog {
	return &GroupCatalog{directory: directory, store: store, rootID: rootID}
}

func (catalog *GroupCatalog) Sync(ctx context.Context) (int, error) {
	groups, err := catalog.directory.ListGroups(ctx, catalog.rootID)
	if err != nil {
		return 0, err
	}
	if err := catalog.store.SaveCatalog(ctx, groups); err != nil {
		return 0, err
	}
	return len(groups), nil
}
