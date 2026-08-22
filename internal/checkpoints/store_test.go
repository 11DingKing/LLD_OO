package checkpoints

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
)

func TestCheckpointVersionRestoreAndPrune(t *testing.T) {
	store, err := Open(t.TempDir()+"/checkpoints.db", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := context.Background()
	firstPayload, _ := json.Marshal(map[string]int{"capacity": 10})
	first, err := store.Save(ctx, Snapshot{Namespace: "rail", Key: "plan", Payload: firstPayload}, 0)
	if err != nil || first.Version != 1 {
		t.Fatalf("first=%+v err=%v", first, err)
	}
	secondPayload, _ := json.Marshal(map[string]int{"capacity": 12})
	second, err := store.Save(ctx, Snapshot{Namespace: "rail", Key: "plan", Payload: secondPayload}, 1)
	if err != nil || second.Version != 2 {
		t.Fatalf("second=%+v err=%v", second, err)
	}
	var restored map[string]int
	snapshot, err := store.RestoreJSON(ctx, "rail", "plan", &restored)
	if err != nil || snapshot.Version != 2 || restored["capacity"] != 12 {
		t.Fatalf("snapshot=%+v restored=%v err=%v", snapshot, restored, err)
	}
	deleted, err := store.Prune(ctx, "rail", "plan", 1)
	if err != nil || deleted != 1 {
		t.Fatalf("deleted=%d err=%v", deleted, err)
	}
}
func TestCheckpointRejectsStaleVersionAndCorruption(t *testing.T) {
	store, _ := Open(t.TempDir()+"/conflict.db", nil)
	defer store.Close()
	ctx := context.Background()
	_, _ = store.Save(ctx, Snapshot{Namespace: "road", Key: "route", Payload: []byte("{\"state\":\"ready\"}")}, 0)
	if _, err := store.Save(ctx, Snapshot{Namespace: "road", Key: "route", Payload: []byte("{\"state\":\"active\"}")}, 0); !errors.Is(err, ErrVersionConflict) {
		t.Fatalf("conflict=%v", err)
	}
	_, _ = store.db.Exec(`UPDATE state_checkpoints SET payload='corrupt' WHERE namespace='road' AND checkpoint_key='route'`)
	if _, err := store.Latest(ctx, "road", "route"); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("corrupt=%v", err)
	}
}
