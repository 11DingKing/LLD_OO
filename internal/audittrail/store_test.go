package audittrail

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"
)

func TestAuditFiltersAndOrdering(t *testing.T) {
	now := time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC)
	store, err := Open(t.TempDir()+"/audit.db", func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := context.Background()
	first, err := store.Append(ctx, Event{Actor: "alice", Action: "release", Entity: "berth", EntityID: "b1", Outcome: "success", RequestID: "r1"})
	if err != nil {
		t.Fatal(err)
	}
	now = now.Add(time.Second)
	_, _ = store.Append(ctx, Event{Actor: "bob", Action: "claim", Entity: "incident", EntityID: "i1", Outcome: "rejected", RequestID: "r2"})
	events, err := store.List(ctx, Filter{Entity: "berth", AfterID: first.ID - 1})
	if err != nil || len(events) != 1 || events[0].RequestID != "r1" {
		t.Fatalf("events=%+v err=%v", events, err)
	}
	count, err := store.CountForEntity(ctx, "incident", "i1")
	if err != nil || count != 1 {
		t.Fatalf("count=%d err=%v", count, err)
	}
}
func TestWithAuditRollsBackOperationAndEvent(t *testing.T) {
	store, _ := Open(t.TempDir()+"/tx.db", nil)
	defer store.Close()
	ctx := context.Background()
	_, _ = store.db.Exec(`CREATE TABLE effects(id TEXT PRIMARY KEY)`)
	failure := errors.New("write failed")
	err := store.WithAudit(ctx, Event{Actor: "ops", Action: "change", Entity: "route", EntityID: "r1", RequestID: "req", Outcome: "success"}, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `INSERT INTO effects(id)VALUES('one')`); err != nil {
			return err
		}
		return failure
	})
	if !errors.Is(err, failure) {
		t.Fatalf("error=%v", err)
	}
	var effects int
	_ = store.db.QueryRow(`SELECT COUNT(*) FROM effects`).Scan(&effects)
	events, err := store.CountForEntity(ctx, "route", "r1")
	if err != nil || effects != 0 || events != 0 {
		t.Fatalf("effects=%d events=%d err=%v", effects, events, err)
	}
}
