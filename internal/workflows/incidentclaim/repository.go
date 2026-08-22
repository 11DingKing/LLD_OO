package incidentclaim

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

func (r *sqliteRepository) Claim(ctx context.Context, id, owner string) error {
	return r.store.Claim(ctx, "incidentclaim", id, owner)
}
func (r *sqliteRepository) Owner(ctx context.Context, id string) (string, error) {
	return r.store.Owner(ctx, "incidentclaim", id)
}

func (r *sqliteRepository) SetOwner(ctx context.Context, id, owner string) error {
	return r.store.SetOwner(ctx, "incidentclaim", id, owner)
}
