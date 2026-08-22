package outbox

import (
	"context"
	"fmt"
	"time"
)

type Publisher interface {
	Publish(context.Context, string, string, string) error
}
type Worker struct {
	store          *Store
	publisher      Publisher
	owner          string
	batch          int
	lease, backoff time.Duration
}

func NewWorker(store *Store, publisher Publisher, owner string, batch int, lease, backoff time.Duration) (*Worker, error) {
	if store == nil || publisher == nil || owner == "" || batch < 1 || lease <= 0 || backoff < 0 {
		return nil, fmt.Errorf("invalid outbox worker")
	}
	return &Worker{store: store, publisher: publisher, owner: owner, batch: batch, lease: lease, backoff: backoff}, nil
}
func (w *Worker) RunOnce(ctx context.Context) (int, error) {
	messages, err := w.store.Claim(ctx, w.owner, w.batch, w.lease)
	if err != nil {
		return 0, err
	}
	delivered := 0
	for _, message := range messages {
		if err := ctx.Err(); err != nil {
			return delivered, err
		}
		if err := w.publisher.Publish(ctx, message.Topic, message.Key, message.Payload); err != nil {
			if retryErr := w.store.Retry(ctx, message.ID, w.owner, message.ClaimToken, err, w.backoff*time.Duration(message.Attempts)); retryErr != nil {
				return delivered, fmt.Errorf("publish=%v retry=%w", err, retryErr)
			}
			continue
		}
		if err := w.store.Acknowledge(ctx, message.ID, w.owner, message.ClaimToken); err != nil {
			return delivered, err
		}
		delivered++
	}
	return delivered, nil
}
