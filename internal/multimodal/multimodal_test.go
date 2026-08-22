package multimodal

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func scheduledLegs(now time.Time) []Leg {
	return []Leg{
		{ID: "rail-1", Mode: "rail", Operator: "rail-co", Origin: "Wuhan", Destination: "Shanghai", DepartureAt: now.Add(time.Hour), ArrivalAt: now.Add(4 * time.Hour), Capacity: 3},
		{ID: "ferry-1", Mode: "ferry", Operator: "ferry-co", Origin: "Shanghai", Destination: "Ningbo", DepartureAt: now.Add(5 * time.Hour), ArrivalAt: now.Add(7 * time.Hour), Capacity: 2},
	}
}

func TestPlanReservesEveryLegAtomicallyAndIsIdempotent(t *testing.T) {
	now := time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC)
	store, err := Open(filepath.Join(t.TempDir(), "plan.db"), func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := context.Background()
	for _, leg := range scheduledLegs(now) {
		if err := store.AddLeg(ctx, leg); err != nil {
			t.Fatal(err)
		}
	}
	request := PlanRequest{Journey: Journey{ID: "j-1", PassengerID: "family-1", PartySize: 2}, LegIDs: []string{"rail-1", "ferry-1"}, RequestID: "request-1", RequestedAt: now}
	journey, err := store.Plan(ctx, request)
	if err != nil || journey.Status != "reserved" {
		t.Fatalf("journey=%+v err=%v", journey, err)
	}
	duplicate, err := store.Plan(ctx, request)
	if err != nil || duplicate.ID != journey.ID {
		t.Fatalf("duplicate=%+v err=%v", duplicate, err)
	}
	for _, legID := range request.LegIDs {
		reserved, _ := store.Reserved(ctx, legID)
		if reserved != 2 {
			t.Fatalf("leg %s reserved=%d", legID, reserved)
		}
	}
	request.Journey.ID = "j-2"
	request.RequestID = "request-2"
	request.Journey.PartySize = 1
	if _, err := store.Plan(ctx, request); !errors.Is(err, ErrCapacityUnavailable) {
		t.Fatalf("capacity error=%v", err)
	}
	reserved, _ := store.Reserved(ctx, "rail-1")
	if reserved != 2 {
		t.Fatalf("first leg leaked reservation=%d", reserved)
	}
}

func TestConnectionProgressAndCancellationCompensateDifferentLegStates(t *testing.T) {
	now := time.Date(2026, 8, 22, 9, 0, 0, 0, time.UTC)
	store, _ := Open(filepath.Join(t.TempDir(), "connection.db"), func() time.Time { return now })
	defer store.Close()
	ctx := context.Background()
	for _, leg := range scheduledLegs(now) {
		_ = store.AddLeg(ctx, leg)
	}
	request := PlanRequest{Journey: Journey{ID: "j", PassengerID: "p", PartySize: 1}, LegIDs: []string{"rail-1", "ferry-1"}, RequestID: "r", RequestedAt: now}
	_, _ = store.Plan(ctx, request)
	if err := store.Board(ctx, "j", "rail-1", 1, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	late := ConnectionRequest{JourneyID: "j", ArrivedLegID: "rail-1", NextLegID: "ferry-1", ArrivalTime: now.Add(5 * time.Hour), ExpectedVersion: 2}
	if err := store.ConfirmConnection(ctx, late); !errors.Is(err, ErrConnectionWindow) {
		t.Fatalf("late connection=%v", err)
	}
	onTime := late
	onTime.ArrivalTime = now.Add(4 * time.Hour)
	if err := store.ConfirmConnection(ctx, onTime); err != nil {
		t.Fatal(err)
	}
	journey, legs, err := store.Journey(ctx, "j")
	if err != nil || journey.CurrentLeg != 1 || legs[0].Status != "arrived" {
		t.Fatalf("journey=%+v legs=%+v err=%v", journey, legs, err)
	}
	if err := store.Cancel(ctx, "j", 3, "ferry suspended"); err != nil {
		t.Fatal(err)
	}
	railReserved, _ := store.Reserved(ctx, "rail-1")
	ferryReserved, _ := store.Reserved(ctx, "ferry-1")
	if railReserved != 1 || ferryReserved != 0 {
		t.Fatalf("reserved rail=%d ferry=%d", railReserved, ferryReserved)
	}
}

func TestJourneySurvivesStoreRestart(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	path := filepath.Join(t.TempDir(), "restart.db")
	store, _ := Open(path, func() time.Time { return now })
	ctx := context.Background()
	for _, leg := range scheduledLegs(now) {
		_ = store.AddLeg(ctx, leg)
	}
	_, err := store.Plan(ctx, PlanRequest{Journey: Journey{ID: "j", PassengerID: "p", PartySize: 1}, LegIDs: []string{"rail-1", "ferry-1"}, RequestID: "restart", RequestedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	_ = store.Close()
	store, err = Open(path, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	journey, legs, err := store.Journey(ctx, "j")
	if err != nil || journey.Status != "reserved" || len(legs) != 2 {
		t.Fatalf("journey=%+v legs=%+v err=%v", journey, legs, err)
	}
}
