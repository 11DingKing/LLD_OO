package archivewriter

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

func (r *sqliteRepository) Acquire(ctx context.Context, resource, holder string) (func(), error) {
	return r.store.AcquireLease(ctx, "archivewriter", resource, holder)
}
func (r *sqliteRepository) LeaseCount(ctx context.Context) (int, error) {
	return r.store.LeaseCount(ctx, "archivewriter")
}
