package vesselarrival

import (
	"context"
	"testing"
)

func TestVesselArrivalCompletesAcknowledgedWait(t *testing.T) {
	runner, err := New(WaitFunc(func(context.Context, string) error { return nil }))
	if err != nil {
		t.Fatal(err)
	}
	defer runner.Close()
	ctx := context.Background()
	if err := runner.Execute(ctx, "job"); err != nil {
		t.Fatal(err)
	}
	completed, err := runner.Completed(ctx, "job")
	if err != nil {
		t.Fatal(err)
	}
	if !completed {
		t.Fatal("acknowledged workflow was not completed")
	}
}
