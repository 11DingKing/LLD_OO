package roadnet

import (
	"context"
	"errors"
	"sync/atomic"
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

type gatedNotifier struct {
	entered chan struct{}
	release chan struct{}
	calls   atomic.Int32
}

func (n *gatedNotifier) Send(context.Context, Alert, Delivery) error {
	n.calls.Add(1)
	n.entered <- struct{}{}
	<-n.release
	return nil
}

type acceptingLampController struct{}

func (acceptingLampController) Apply(context.Context, LampCommand) error { return nil }

func TestDeliverClaimsRecipientBeforeCallingNotifier(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	store, err := Open(t.TempDir()+"/delivery-claim.db", func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	request := PublishRequest{Alert: Alert{ID: "a1", Corridor: "JX", Kind: "closure", Severity: SeverityCritical, Message: "closed", EffectiveAt: now, ExpiresAt: now.Add(time.Hour)}, Deliveries: []Delivery{{Channel: "app", Recipient: "drivers"}}, Lamps: []LampCommand{{LampID: "l1", Pattern: "red"}}}
	if err := store.Publish(context.Background(), request); err != nil {
		t.Fatal(err)
	}
	notifier := &gatedNotifier{entered: make(chan struct{}, 1), release: make(chan struct{})}
	service := NewService(store, notifier, acceptingLampController{})
	done := make(chan error, 1)
	go func() { done <- service.Deliver(context.Background(), "a1", "app", "drivers") }()
	<-notifier.entered
	if err := service.Deliver(context.Background(), "a1", "app", "drivers"); !errors.Is(err, ErrDeliveryMissing) {
		t.Fatalf("second delivery=%v", err)
	}
	close(notifier.release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if calls := notifier.calls.Load(); calls != 1 {
		t.Fatalf("notifier calls=%d", calls)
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
	first, err := store.ClaimDelivery(context.Background(), "a1", "app", "drivers", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.RecordDelivery(context.Background(), "a1", "app", "drivers", first.ClaimToken, failure); err != nil {
		t.Fatal(err)
	}
	second, err := store.ClaimDelivery(context.Background(), "a1", "app", "drivers", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.RecordDelivery(context.Background(), "a1", "app", "drivers", second.ClaimToken, nil); err != nil {
		t.Fatal(err)
	}
	if err := store.Resolve(context.Background(), "a1", 1); err != nil {
		t.Fatal(err)
	}
	if err := store.Resolve(context.Background(), "a1", 1); !errors.Is(err, ErrAlertConflict) {
		t.Fatalf("stale resolve=%v", err)
	}
}
