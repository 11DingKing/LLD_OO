package berthrelease

import (
	"context"

	"github.com/11DingKing/LLD_OO/internal/storage/workflowdb"
)

type sqliteRepository struct{ store *workflowdb.Store }

func openRepository() (*sqliteRepository, error) {
	store, err := workflowdb.Open(":memory:")
	if err != nil {
		return nil, err
	}
	return &sqliteRepository{store: store}, nil
}
func (r *sqliteRepository) Close() error { return r.store.Close() }

func (r *sqliteRepository) Seed(ctx context.Context, id, owner string) error {
	return r.store.Seed(ctx, "berthrelease", id, "reserved", owner)
}
func (r *sqliteRepository) Get(ctx context.Context, id string) (State, error) {
	item, err := r.store.Get(ctx, "berthrelease", id)
	if err != nil {
		return State{}, err
	}
	return State{Status: item.State, Owner: item.Owner, Version: item.Version, History: item.History}, nil
}
func (r *sqliteRepository) StageConfirmation(ctx context.Context, id string) error {
	return r.store.Transition(ctx, "berthrelease", id, "reserved", "confirmed")
}

func (r *sqliteRepository) Confirm(ctx context.Context, id string) error {
	return r.store.Transition(ctx, "berthrelease", id, "reserved", "confirmed")
}
