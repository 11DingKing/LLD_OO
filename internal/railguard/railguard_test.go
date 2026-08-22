package railguard

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestDetectionPersistsSignalsAndResolution(t *testing.T) {
	now := time.Date(2026, 8, 22, 10, 0, 0, 0, time.UTC)
	store, err := Open(t.TempDir()+"/rail.db", func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	input := DetectionInput{ID: "d1", Section: "K42", ObjectClass: "person", Risk: 95, Signals: []Observation{{SensorID: "camera-1", Kind: "video", Confidence: .98, ObservedAt: now}, {SensorID: "radar-1", Kind: "radar", Confidence: .91, ObservedAt: now.Add(time.Second)}}}
	if err := store.CreateDetection(context.Background(), input, "rail-police"); err != nil {
		t.Fatal(err)
	}
	detection, err := store.Detection(context.Background(), "d1")
	if err != nil || len(detection.Observations) != 2 {
		t.Fatalf("detection=%+v err=%v", detection, err)
	}
	if err := store.Resolve(context.Background(), "d1", 1); err != nil {
		t.Fatal(err)
	}
	if err := store.Resolve(context.Background(), "d1", 1); !errors.Is(err, ErrAlreadyResolved) {
		t.Fatalf("second resolve=%v", err)
	}
	escalation, err := store.Escalation(context.Background(), "d1")
	if err != nil || escalation.Status != "cancelled" {
		t.Fatalf("escalation=%+v err=%v", escalation, err)
	}
}

func TestEscalationLeaseRetryAndOwnership(t *testing.T) {
	now := time.Date(2026, 8, 22, 10, 0, 0, 0, time.UTC)
	store, _ := Open(t.TempDir()+"/lease.db", func() time.Time { return now })
	defer store.Close()
	input := DetectionInput{ID: "d1", Section: "K1", ObjectClass: "debris", Risk: 70, Signals: []Observation{{SensorID: "c", Kind: "video", Confidence: .8, ObservedAt: now}, {SensorID: "r", Kind: "radar", Confidence: .7, ObservedAt: now}}}
	_ = store.CreateDetection(context.Background(), input, "maintenance")
	if _, err := store.ClaimEscalation(context.Background(), "d1", "worker-a", time.Minute); err != nil {
		t.Fatal(err)
	}
	if _, err := store.ClaimEscalation(context.Background(), "d1", "worker-b", time.Minute); !errors.Is(err, ErrEscalationClaimed) {
		t.Fatalf("second claim=%v", err)
	}
	failure := errors.New("gateway down")
	if err := store.FinishEscalation(context.Background(), "d1", "worker-a", failure); err != nil {
		t.Fatal(err)
	}
	claimed, err := store.ClaimEscalation(context.Background(), "d1", "worker-b", time.Minute)
	if err != nil || claimed.Attempts != 2 {
		t.Fatalf("claimed=%+v err=%v", claimed, err)
	}
	if err := store.FinishEscalation(context.Background(), "d1", "worker-b", nil); err != nil {
		t.Fatal(err)
	}
}
