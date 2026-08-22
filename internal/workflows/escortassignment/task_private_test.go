package escortassignment

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
)

func TestEscortAssignmentPrivateContract(t *testing.T) {
	registry, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer registry.Close()
	release := make(chan struct{})
	var arrivals atomic.Int32
	registry.SetBeforeCommitHook(func() {
		if arrivals.Add(1) == 2 {
			close(release)
		}
		<-release
	})
	start := make(chan struct{})
	results := make(chan error, 2)
	var workers sync.WaitGroup
	for _, owner := range []string{"alice", "bob"} {
		workers.Add(1)
		go func(owner string) {
			defer workers.Done()
			<-start
			results <- registry.Claim(context.Background(), "job", owner)
		}(owner)
	}
	close(start)
	workers.Wait()
	close(results)
	successes := 0
	for err := range results {
		if err == nil {
			successes++
		}
	}
	owner, err := registry.Owner(context.Background(), "job")
	if err != nil {
		t.Fatal(err)
	}
	if successes != 1 || owner == "" {
		t.Fatalf("concurrent claims successes=%d owner=%q", successes, owner)
	}
}
