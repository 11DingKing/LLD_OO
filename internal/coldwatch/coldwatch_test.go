package coldwatch

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func TestExcursionBlocksCustodyUntilRecoveryIsDisposed(t *testing.T) {
	now := time.Date(2026, 8, 22, 9, 0, 0, 0, time.UTC)
	store, err := Open(filepath.Join(t.TempDir(), "cold.db"), func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := context.Background()
	register := RegisterRequest{Shipment: Shipment{ID: "s-1", ContainerID: "c-9", Custodian: "rail-terminal", MinTemperature: 2, MaxTemperature: 8}, Actor: "operator-a"}
	if err := store.Register(ctx, register); err != nil {
		t.Fatal(err)
	}
	reading := Reading{ID: "r-1", ShipmentID: "s-1", SensorID: "probe-1", Temperature: 12, ObservedAt: now, Signature: "valid"}
	excursion, err := store.RecordReading(ctx, reading)
	if err != nil || excursion.Status != "open" {
		t.Fatalf("excursion=%+v err=%v", excursion, err)
	}
	pending, err := store.PendingExcursions(ctx, "rail-terminal", 10)
	if err != nil || len(pending) != 1 || pending[0].ShipmentID != "s-1" {
		t.Fatalf("pending=%+v err=%v", pending, err)
	}
	transfer := TransferRequest{ShipmentID: "s-1", FromCustodian: "rail-terminal", ToCustodian: "truck-44", Actor: "operator-a", Reason: "last mile", ExpectedVersion: 2, EffectiveAt: now}
	if err := store.Transfer(ctx, transfer); !errors.Is(err, ErrExcursionOpen) {
		t.Fatalf("transfer during excursion=%v", err)
	}
	reading.ID = "r-2"
	reading.Temperature = 5
	reading.ObservedAt = now.Add(time.Minute)
	excursion, err = store.RecordReading(ctx, reading)
	if err != nil || excursion.Status != "recovered" {
		t.Fatalf("recovered=%+v err=%v", excursion, err)
	}
	if err := store.Transfer(ctx, transfer); !errors.Is(err, ErrExcursionOpen) {
		t.Fatalf("undisposed transfer=%v", err)
	}
	if err := store.DisposeExcursion(ctx, "s-1", "quality released", "qa-1"); err != nil {
		t.Fatal(err)
	}
	pending, err = store.PendingExcursions(ctx, "rail-terminal", 10)
	if err != nil || len(pending) != 0 {
		t.Fatalf("disposed pending=%+v err=%v", pending, err)
	}
	transfer.ExpectedVersion = 3
	if err := store.Transfer(ctx, transfer); err != nil {
		t.Fatal(err)
	}
	shipment, _ := store.Shipment(ctx, "s-1")
	if shipment.Custodian != "truck-44" || shipment.Version != 4 {
		t.Fatalf("shipment=%+v", shipment)
	}
}

func TestRejectedReadingDoesNotAdvancePersistentState(t *testing.T) {
	now := time.Date(2026, 8, 22, 10, 0, 0, 0, time.UTC)
	path := filepath.Join(t.TempDir(), "restart.db")
	store, err := Open(path, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	request := RegisterRequest{Shipment: Shipment{ID: "s", ContainerID: "container", Custodian: "dock", MinTemperature: -2, MaxTemperature: 4}, Actor: "dock-a"}
	if err := store.Register(ctx, request); err != nil {
		t.Fatal(err)
	}
	first := Reading{ID: "r1", ShipmentID: "s", SensorID: "sensor", Temperature: 1, ObservedAt: now, Signature: "sig"}
	if _, err := store.RecordReading(ctx, first); err != nil {
		t.Fatal(err)
	}
	stale := first
	stale.ID = "r2"
	stale.Temperature = 20
	if _, err := store.RecordReading(ctx, stale); !errors.Is(err, ErrReadingRejected) {
		t.Fatalf("stale reading=%v", err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store, err = Open(path, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	shipment, err := store.Shipment(ctx, "s")
	if err != nil {
		t.Fatal(err)
	}
	if shipment.LastTemperature != 1 || shipment.ConsecutiveBreaches != 0 || shipment.Version != 2 {
		t.Fatalf("persistent shipment=%+v", shipment)
	}
}

type verifierFunc func(context.Context, Reading) error

func (f verifierFunc) Verify(ctx context.Context, reading Reading) error { return f(ctx, reading) }

type publisherStub struct {
	opened, recovered int
}

func (p *publisherStub) Opened(context.Context, Shipment, Excursion) error {
	p.opened++
	return nil
}

func (p *publisherStub) Recovered(context.Context, Shipment, Excursion) error {
	p.recovered++
	return nil
}

func TestServiceVerifiesBeforePersistingAndPublishesTransitions(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	store, _ := Open(filepath.Join(t.TempDir(), "service.db"), func() time.Time { return now })
	defer store.Close()
	ctx := context.Background()
	_ = store.Register(ctx, RegisterRequest{Shipment: Shipment{ID: "s", ContainerID: "c", Custodian: "airside", MinTemperature: 2, MaxTemperature: 6}, Actor: "a"})
	reject := errors.New("signature mismatch")
	service, _ := NewService(store, verifierFunc(func(context.Context, Reading) error { return reject }), &publisherStub{})
	reading := Reading{ID: "bad", ShipmentID: "s", SensorID: "probe", Temperature: 9, ObservedAt: now, Signature: "bad"}
	if err := service.Ingest(ctx, reading); !errors.Is(err, reject) {
		t.Fatalf("signature error=%v", err)
	}
	shipment, _ := store.Shipment(ctx, "s")
	if !shipment.LastReadingAt.IsZero() {
		t.Fatalf("rejected reading persisted=%+v", shipment)
	}
	publisher := &publisherStub{}
	service, _ = NewService(store, verifierFunc(func(context.Context, Reading) error { return nil }), publisher)
	reading.ID = "hot"
	reading.Signature = "ok"
	if err := service.Ingest(ctx, reading); err != nil {
		t.Fatal(err)
	}
	reading.ID = "normal"
	reading.Temperature = 4
	reading.ObservedAt = now.Add(time.Minute)
	if err := service.Ingest(ctx, reading); err != nil {
		t.Fatal(err)
	}
	if publisher.opened != 1 || publisher.recovered != 1 {
		t.Fatalf("published opened=%d recovered=%d", publisher.opened, publisher.recovered)
	}
}
