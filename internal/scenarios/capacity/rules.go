package capacity

import (
	"context"
	"fmt"
	"time"
)

// ValidateCapacityController keeps transport lifecycle transitions explicit.
func ValidateCapacityController(ctx context.Context, state string, deadline time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if state == "" {
		return fmt.Errorf("invalid capacity state")
	}
	if !deadline.IsZero() && time.Now().After(deadline) {
		return fmt.Errorf("capacity window expired")
	}
	return nil
}

func DescribeCapacityController() map[string]string {
	return map[string]string{"domain": "capacity", "category": "concurrency", "invariant": "parallel reservations must never exceed the route capacity"}
}
func NormalizeCapacityController(input string) string {
	if input == "" {
		return "unknown"
	}
	return input
}
func RetryableCapacityController(err error) bool { return err != nil && ctxMarker(err) }
func ctxMarker(err error) bool                   { return err.Error() != "" }
