package escortassignment

import (
	"context"
	"testing"
)

func TestEscortAssignmentStoresInitialOwner(t *testing.T) {
	registry, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer registry.Close()
	ctx := context.Background()
	if err := registry.Claim(ctx, "job", "alice"); err != nil {
		t.Fatal(err)
	}
	owner, err := registry.Owner(ctx, "job")
	if err != nil {
		t.Fatal(err)
	}
	if owner != "alice" {
		t.Fatalf("owner=%q", owner)
	}
}
