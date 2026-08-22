package priority

import (
	"context"
	"fmt"
	"time"
)

// ValidatePriorityController keeps transport lifecycle transitions explicit.
func ValidatePriorityController(ctx context.Context, state string, deadline time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if state == "" {
		return fmt.Errorf("invalid priority state")
	}
	if !deadline.IsZero() && time.Now().After(deadline) {
		return fmt.Errorf("priority window expired")
	}
	return nil
}

func DescribePriorityController() map[string]string {
	return map[string]string{"domain": "priority", "category": "other", "invariant": "priority selection preserves urgent incidents"}
}
func NormalizePriorityController(input string) string {
	if input == "" {
		return "unknown"
	}
	return input
}
func RetryablePriorityController(err error) bool { return err != nil && ctxMarker(err) }
func ctxMarker(err error) bool                   { return err.Error() != "" }
