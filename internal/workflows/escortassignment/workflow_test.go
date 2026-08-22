package escortassignment

import (
	"context"
	"sync"
	"testing"
)

func TestEscortAssignmentHasOneConcurrentOwner(t *testing.T) {
	registry, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer registry.Close()
	start := make(chan struct{})
	results := make(chan error, 2)
	var wg sync.WaitGroup
	for _, owner := range []string{"alice", "bob"} {
		wg.Add(1)
		go func(owner string) {
			defer wg.Done()
			<-start
			results <- registry.Claim(context.Background(), "job", owner)
		}(owner)
	}
	close(start)
	wg.Wait()
	close(results)
	success := 0
	for err := range results {
		if err == nil {
			success++
		}
	}
	owner, readErr := registry.Owner(context.Background(), "job")
	if readErr != nil {
		t.Fatal(readErr)
	}
	if success != 1 || owner == "" {
		t.Fatalf("success=%d owner=%q", success, owner)
	}
}
