package roadnet

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestPublishIsAtomicAndQueryable(t *testing.T) {
	now := time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC)
	store, err := Open(t.TempDir()+"/road.db", func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	request := PublishRequest{Alert: Alert{ID: "a1", Corridor: "JX", Kind: "fog", Severity: SeverityWarning, Message: "dense fog", EffectiveAt: now, ExpiresAt: now.Add(time.Hour)}, Deliveries: []Delivery{{Channel: "app", Recipient: "drivers"}}, Lamps: []LampCommand{{LampID: "lamp-1", Pattern: "yellow-flash"}}}
	if err := store.Publish(context.Background(), request); err != nil {
		t.Fatal(err)
	}
	alerts, err := store.Active(context.Background(), "JX", now.Add(time.Minute), 10)
	if err != nil || len(alerts) != 1 {
		t.Fatalf("alerts=%v err=%v", alerts, err)
	}
	request.Alert.ID = "a2"
	request.Lamps = append(request.Lamps, LampCommand{})
	if err := store.Publish(context.Background(), request); err == nil {
		t.Fatal("invalid lamp should roll back")
	}
	if _, err := store.Alert(context.Background(), "a2"); !errors.Is(err, ErrAlertNotFound) {
		t.Fatalf("rolled back alert=%v", err)
	}
}

func TestDeliveryFailureRemainsRetryable(t *testing.T) {
	now := time.Now().UTC()
	store, _ := Open(t.TempDir()+"/delivery.db", func() time.Time { return now })
	defer store.Close()
	request := PublishRequest{Alert: Alert{ID: "a1", Corridor: "JX", Kind: "incident", Severity: SeverityCritical, Message: "blocked lane", EffectiveAt: now, ExpiresAt: now.Add(time.Hour)}, Deliveries: []Delivery{{Channel: "app", Recipient: "drivers"}}, Lamps: []LampCommand{{LampID: "l1", Pattern: "red"}}}
	if err := store.Publish(context.Background(), request); err != nil {
		t.Fatal(err)
	}
	failure := errors.New("gateway offline")
	if err := store.RecordDelivery(context.Background(), "a1", "app", "drivers", failure); err != nil {
		t.Fatal(err)
	}
	if err := store.RecordDelivery(context.Background(), "a1", "app", "drivers", nil); err != nil {
		t.Fatal(err)
	}
	if err := store.Resolve(context.Background(), "a1", 1); err != nil {
		t.Fatal(err)
	}
	if err := store.Resolve(context.Background(), "a1", 1); !errors.Is(err, ErrAlertConflict) {
		t.Fatalf("stale resolve=%v", err)
	}
}
