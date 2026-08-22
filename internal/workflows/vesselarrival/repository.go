package vesselarrival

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

func (r *sqliteRepository) MarkCompleted(ctx context.Context, id string) error {
	return r.store.MarkCompleted(ctx, "vesselarrival", id)
}
func (r *sqliteRepository) Completed(ctx context.Context, id string) (bool, error) {
	return r.store.Completed(ctx, "vesselarrival", id)
}
