package outbox

import (
	"context"
	"errors"
	"testing"
	"time"
)

type publisherFunc func(context.Context, string, string, string) error

func (f publisherFunc) Publish(ctx context.Context, topic, key, payload string) error {
	return f(ctx, topic, key, payload)
}
func TestWorkerRetriesThenAcknowledges(t *testing.T) {
	now := time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC)
	store, err := Open(t.TempDir()+"/outbox.db", func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := context.Background()
	if err := store.Enqueue(ctx, Message{ID: "m1", Topic: "audit", Key: "job", Payload: "body"}); err != nil {
		t.Fatal(err)
	}
	failed := errors.New("offline")
	worker, _ := NewWorker(store, publisherFunc(func(context.Context, string, string, string) error { return failed }), "worker-a", 10, time.Minute, time.Minute)
	delivered, err := worker.RunOnce(ctx)
	if err != nil || delivered != 0 {
		t.Fatalf("first delivered=%d err=%v", delivered, err)
	}
	now = now.Add(2 * time.Minute)
	worker, _ = NewWorker(store, publisherFunc(func(context.Context, string, string, string) error { return nil }), "worker-b", 10, time.Minute, time.Minute)
	delivered, err = worker.RunOnce(ctx)
	if err != nil || delivered != 1 {
		t.Fatalf("second delivered=%d err=%v", delivered, err)
	}
}
func TestClaimLeasePreventsConcurrentOwner(t *testing.T) {
	now := time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC)
	store, _ := Open(t.TempDir()+"/claim.db", func() time.Time { return now })
	defer store.Close()
	ctx := context.Background()
	_ = store.Enqueue(ctx, Message{ID: "m1", Topic: "events", Key: "one", Payload: "body"})
	first, err := store.Claim(ctx, "first", 1, time.Minute)
	if err != nil || len(first) != 1 {
		t.Fatalf("first=%v err=%v", first, err)
	}
	second, err := store.Claim(ctx, "second", 1, time.Minute)
	if err != nil || len(second) != 0 {
		t.Fatalf("second=%v err=%v", second, err)
	}
	if err = store.Acknowledge(ctx, "m1", "second", first[0].ClaimToken); !errors.Is(err, ErrClaimLost) {
		t.Fatalf("wrong owner ack=%v", err)
	}
	if err = store.Acknowledge(ctx, "m1", "first", first[0].ClaimToken); err != nil {
		t.Fatal(err)
	}
}

func TestExpiredClaimRejectsStaleAcknowledgementFromReusedOwner(t *testing.T) {
	now := time.Date(2026, 8, 22, 9, 0, 0, 0, time.UTC)
	store, err := Open(t.TempDir()+"/claim-token.db", func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := context.Background()
	if err := store.Enqueue(ctx, Message{ID: "m1", Topic: "events", Key: "reuse", Payload: "body"}); err != nil {
		t.Fatal(err)
	}
	first, err := store.Claim(ctx, "stable-worker", 1, time.Minute)
	if err != nil || len(first) != 1 {
		t.Fatalf("first=%+v err=%v", first, err)
	}
	now = now.Add(2 * time.Minute)
	second, err := store.Claim(ctx, "stable-worker", 1, time.Minute)
	if err != nil || len(second) != 1 || second[0].ClaimToken == first[0].ClaimToken {
		t.Fatalf("second=%+v err=%v", second, err)
	}
	if err := store.Acknowledge(ctx, "m1", "stable-worker", first[0].ClaimToken); !errors.Is(err, ErrClaimLost) {
		t.Fatalf("stale acknowledgement=%v", err)
	}
	if err := store.Acknowledge(ctx, "m1", "stable-worker", second[0].ClaimToken); err != nil {
		t.Fatal(err)
	}
}
