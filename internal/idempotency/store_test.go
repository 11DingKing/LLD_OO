package idempotency

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestStoreReplaysCompletedRequestAndRejectsDifferentPayload(t *testing.T) {
	now := time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC)
	store, err := Open(t.TempDir()+"/idempotency.db", time.Hour, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := context.Background()
	record, created, err := store.Begin(ctx, "tenant-a", "key-1", []byte("payload"))
	if err != nil || !created || record.Status != "running" {
		t.Fatalf("begin=%+v created=%v err=%v", record, created, err)
	}
	if err := store.Complete(ctx, "tenant-a", "key-1", []byte("payload"), "accepted"); err != nil {
		t.Fatal(err)
	}
	record, created, err = store.Begin(ctx, "tenant-a", "key-1", []byte("payload"))
	if err != nil || created || record.Response != "accepted" {
		t.Fatalf("replay=%+v created=%v err=%v", record, created, err)
	}
	if _, _, err = store.Begin(ctx, "tenant-a", "key-1", []byte("other")); !errors.Is(err, ErrConflict) {
		t.Fatalf("conflict=%v", err)
	}
}
func TestStoreExpiresAndReclaimsKey(t *testing.T) {
	now := time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC)
	store, _ := Open(t.TempDir()+"/expiry.db", time.Minute, func() time.Time { return now })
	defer store.Close()
	ctx := context.Background()
	_, _, _ = store.Begin(ctx, "scope", "key", []byte("first"))
	now = now.Add(2 * time.Minute)
	record, created, err := store.Begin(ctx, "scope", "key", []byte("second"))
	if err != nil || !created || record.RequestHash != Hash([]byte("second")) {
		t.Fatalf("reclaim=%+v created=%v err=%v", record, created, err)
	}
	now = now.Add(2 * time.Minute)
	deleted, err := store.ForgetExpired(ctx)
	if err != nil || deleted != 1 {
		t.Fatalf("deleted=%d err=%v", deleted, err)
	}
}
