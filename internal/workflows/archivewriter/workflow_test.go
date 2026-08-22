package archivewriter

import (
	"context"
	"testing"
	"time"
)

func TestArchiveWriterHealthyWorkflow(t *testing.T) {
	p := NewPool()
	svc := New(p)
	if err := svc.Handle(context.Background(), "ok", true); err != nil {
		t.Fatal(err)
	}
	if p.Leases() != 0 {
		t.Fatal("lease retained")
	}
	_ = time.Second
}
