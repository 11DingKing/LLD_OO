package checkpoints

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestHistoryPaginatesAndRestoresAnOlderSnapshot(t *testing.T) {
	now := time.Date(2026, 8, 22, 9, 0, 0, 0, time.UTC)
	store, err := Open(t.TempDir()+"/history.db", func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := context.Background()

	payloads := [][]byte{[]byte(`{"status":"draft"}`), []byte(`{"status":"approved"}`), []byte(`{"status":"active"}`)}
	for index, payload := range payloads {
		now = now.Add(time.Minute)
		if _, err := store.Save(ctx, Snapshot{Namespace: "network", Key: "summer-plan", Payload: payload}, int64(index)); err != nil {
			t.Fatalf("save version %d: %v", index+1, err)
		}
	}

	page, err := store.History(ctx, "network", "summer-plan", 0, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(page) != 2 || page[0].Version != 3 || page[1].Version != 2 {
		t.Fatalf("unexpected first page: %+v", page)
	}
	older, err := store.History(ctx, "network", "summer-plan", page[1].Version, 2)
	if err != nil || len(older) != 1 || older[0].Version != 1 {
		t.Fatalf("unexpected older page: %+v err=%v", older, err)
	}

	now = now.Add(time.Minute)
	restored, err := store.RestoreVersion(ctx, "network", "summer-plan", 1, 3)
	if err != nil {
		t.Fatal(err)
	}
	if restored.Version != 4 || string(restored.Payload) != string(payloads[0]) {
		t.Fatalf("restored snapshot: %+v", restored)
	}
	latest, err := store.Latest(ctx, "network", "summer-plan")
	if err != nil || latest.Version != 4 || string(latest.Payload) != string(payloads[0]) {
		t.Fatalf("latest snapshot: %+v err=%v", latest, err)
	}
}

func TestRestoreRejectsStaleWriterAndCorruptSource(t *testing.T) {
	store, err := Open(t.TempDir()+"/restore.db", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := context.Background()

	if _, err := store.Save(ctx, Snapshot{Namespace: "rail", Key: "timetable", Payload: []byte(`{"slots":8}`)}, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Save(ctx, Snapshot{Namespace: "rail", Key: "timetable", Payload: []byte(`{"slots":9}`)}, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := store.RestoreVersion(ctx, "rail", "timetable", 1, 1); !errors.Is(err, ErrVersionConflict) {
		t.Fatalf("stale restore error = %v", err)
	}

	if _, err := store.db.Exec(`UPDATE state_checkpoints SET payload = 'damaged' WHERE namespace = 'rail' AND checkpoint_key = 'timetable' AND version = 1`); err != nil {
		t.Fatal(err)
	}
	if _, err := store.RestoreVersion(ctx, "rail", "timetable", 1, 2); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("corrupt restore error = %v", err)
	}
	latest, err := store.Latest(ctx, "rail", "timetable")
	if err != nil || latest.Version != 2 {
		t.Fatalf("latest changed after rejected restore: %+v err=%v", latest, err)
	}
}

func TestListKeysSummarizesDurableHistory(t *testing.T) {
	store, err := Open(t.TempDir()+"/keys.db", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := context.Background()

	for _, input := range []struct {
		key      string
		versions int
	}{
		{key: "road-plan", versions: 2},
		{key: "port-plan", versions: 1},
	} {
		for version := 0; version < input.versions; version++ {
			if _, err := store.Save(ctx, Snapshot{Namespace: "dispatch", Key: input.key, Payload: []byte(input.key)}, int64(version)); err != nil {
				t.Fatal(err)
			}
		}
	}

	keys, err := store.ListKeys(ctx, "dispatch", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(keys) != 2 {
		t.Fatalf("keys = %+v", keys)
	}
	counts := make(map[string]int, len(keys))
	for _, key := range keys {
		counts[key.Key] = key.Versions
	}
	if counts["road-plan"] != 2 || counts["port-plan"] != 1 {
		t.Fatalf("summaries = %+v", keys)
	}
	if _, err := store.ListKeys(ctx, "", 10); err == nil {
		t.Fatal("empty namespace should fail")
	}
}
