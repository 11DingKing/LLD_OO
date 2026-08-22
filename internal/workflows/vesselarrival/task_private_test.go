package vesselarrival

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestVesselArrivalPrivateContract(t *testing.T) {
	entered := make(chan struct{})
	runner, err := New(WaitFunc(func(ctx context.Context, _ string) error { close(entered); <-ctx.Done(); return ctx.Err() }))
	if err != nil {
		t.Fatal(err)
	}
	defer runner.Close()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- runner.Execute(ctx, "job") }()
	<-entered
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("cancellation cause lost: %v", err)
		}
		completed, readErr := runner.Completed(context.Background(), "job")
		if readErr != nil {
			t.Fatal(readErr)
		}
		if completed {
			t.Fatal("cancelled workflow was persisted as completed")
		}
	case <-time.After(200 * time.Millisecond):
		t.Fatal("caller cancellation did not stop dependency wait")
	}
}
