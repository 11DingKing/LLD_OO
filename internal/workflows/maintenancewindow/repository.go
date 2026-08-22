package maintenancewindow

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

func (r *sqliteRepository) Seed(ctx context.Context, id, state string) error {
	return r.store.Seed(ctx, "maintenancewindow", id, state, "ops")
}
func (r *sqliteRepository) State(ctx context.Context, id string) (string, error) {
	item, err := r.store.Get(ctx, "maintenancewindow", id)
	return item.State, err
}
func (r *sqliteRepository) ApplyBatch(ctx context.Context, changes []Change) error {
	mapped := make([]workflowdb.Change, 0, len(changes))
	for _, change := range changes {
		mapped = append(mapped, workflowdb.Change{ID: change.ID, Expected: change.Expected, Next: change.Next})
	}
	return r.store.ApplyBatch(ctx, "maintenancewindow", mapped)
}

func (r *sqliteRepository) ApplyOne(ctx context.Context, change Change) error {
	return r.store.ApplyOne(ctx, "maintenancewindow", workflowdb.Change{ID: change.ID, Expected: change.Expected, Next: change.Next})
}
