package maintenancewindow

import (
	"context"
	"testing"
	"time"
)

func TestMaintenanceWindowHealthyWorkflow(t *testing.T) {
	p := New()
	p.Seed("a", "queued")
	p.Seed("b", "queued")
	if err := p.Apply(context.Background(), []Change{{"a", "queued", "active"}, {"b", "queued", "active"}}); err != nil {
		t.Fatal(err)
	}
	if p.State("a") != "active" {
		t.Fatal("not applied")
	}
	_ = time.Second
}
