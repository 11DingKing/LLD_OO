package vesselarrival

import (
	"context"
	"testing"
	"time"
)

func TestVesselArrivalHealthyWorkflow(t *testing.T) {
	w := WaitFunc(func(context.Context, string) error { return nil })
	r := New(w)
	if err := r.Execute(context.Background(), "job"); err != nil {
		t.Fatal(err)
	}
	if !r.Completed("job") {
		t.Fatal("not completed")
	}
	_ = time.Second
}
