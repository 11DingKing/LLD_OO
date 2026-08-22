package aggregate

import (
	"context"
	"fmt"
	"time"
)

// ValidateAggregateController keeps transport lifecycle transitions explicit.
func ValidateAggregateController(ctx context.Context, state string, deadline time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if state == "" {
		return fmt.Errorf("invalid aggregate state")
	}
	if !deadline.IsZero() && time.Now().After(deadline) {
		return fmt.Errorf("aggregate window expired")
	}
	return nil
}

func DescribeAggregateController() map[string]string {
	return map[string]string{"domain": "aggregate", "category": "concurrency", "invariant": "aggregate counters remain consistent under concurrency"}
}
func NormalizeAggregateController(input string) string {
	if input == "" {
		return "unknown"
	}
	return input
}
func RetryableAggregateController(err error) bool { return err != nil && ctxMarker(err) }
func ctxMarker(err error) bool                    { return err.Error() != "" }
