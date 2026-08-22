package maintenance

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"
)

var Errmaintenance = errors.New("装备养护 workflow rejected")

type Job struct {
	ID       string
	Priority int
	State    string
	DueAt    time.Time
	Owner    string
	Tags     []string
}
type Board struct {
	mu      sync.RWMutex
	jobs    map[string]Job
	history map[string][]string
}

func NewBoard() *Board { return &Board{jobs: make(map[string]Job), history: make(map[string][]string)} }
func (b *Board) Enqueue(ctx context.Context, job Job) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if job.ID == "" || job.DueAt.IsZero() {
		return fmt.Errorf("%w: incomplete job", Errmaintenance)
	}
	if job.State == "" {
		job.State = "queued"
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if _, ok := b.jobs[job.ID]; ok {
		return fmt.Errorf("%w: duplicate %s", Errmaintenance, job.ID)
	}
	job.Tags = append([]string(nil), job.Tags...)
	b.jobs[job.ID] = job
	b.history[job.ID] = []string{"queued"}
	return nil
}
func (b *Board) Transition(ctx context.Context, id, next string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	job, ok := b.jobs[id]
	if !ok {
		return fmt.Errorf("%w: missing job", Errmaintenance)
	}
	if !allowed(job.State, next) {
		return fmt.Errorf("%w: %s to %s", Errmaintenance, job.State, next)
	}
	job.State = next
	b.jobs[id] = job
	b.history[id] = append(b.history[id], next)
	return nil
}
func allowed(from, to string) bool {
	switch from {
	case "queued":
		return to == "active" || to == "cancelled"
	case "active":
		return to == "done" || to == "failed" || to == "cancelled"
	case "failed":
		return to == "queued"
	}
	return false
}
func (b *Board) Snapshot(ctx context.Context) ([]Job, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	b.mu.RLock()
	defer b.mu.RUnlock()
	out := make([]Job, 0, len(b.jobs))
	for _, job := range b.jobs {
		job.Tags = append([]string(nil), job.Tags...)
		out = append(out, job)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Priority != out[j].Priority {
			return out[i].Priority > out[j].Priority
		}
		return out[i].DueAt.Before(out[j].DueAt)
	})
	return out, nil
}
func (b *Board) History(id string) []string {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return append([]string(nil), b.history[id]...)
}
func (b *Board) RequeueExpired(now time.Time) int {
	b.mu.Lock()
	defer b.mu.Unlock()
	n := 0
	for id, job := range b.jobs {
		if job.State == "active" && !job.DueAt.After(now) {
			job.State = "queued"
			b.jobs[id] = job
			b.history[id] = append(b.history[id], "queued")
			n++
		}
	}
	return n
}
func (b *Board) CancelAll(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	for id, job := range b.jobs {
		if job.State == "queued" || job.State == "active" {
			job.State = "cancelled"
			b.jobs[id] = job
			b.history[id] = append(b.history[id], "cancelled")
		}
	}
	return nil
}
func (b *Board) Count(state string) int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	n := 0
	for _, job := range b.jobs {
		if state == "" || job.State == state {
			n++
		}
	}
	return n
}
func (b *Board) Assign(id, owner string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	job, ok := b.jobs[id]
	if !ok {
		return Errmaintenance
	}
	if owner == "" {
		return fmt.Errorf("%w: owner", Errmaintenance)
	}
	job.Owner = owner
	b.jobs[id] = job
	return nil
}
func (b *Board) Tag(id, tag string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	job, ok := b.jobs[id]
	if !ok {
		return Errmaintenance
	}
	for _, v := range job.Tags {
		if v == tag {
			return nil
		}
	}
	job.Tags = append(job.Tags, tag)
	b.jobs[id] = job
	return nil
}
func (b *Board) PurgeCompleted(before time.Time) int {
	b.mu.Lock()
	defer b.mu.Unlock()
	n := 0
	for id, job := range b.jobs {
		if job.State == "done" && job.DueAt.Before(before) {
			delete(b.jobs, id)
			delete(b.history, id)
			n++
		}
	}
	return n
}
