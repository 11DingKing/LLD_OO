package backoff

import (
	"context"
	"fmt"
	"time"
)

// ValidateBackoffController keeps transport lifecycle transitions explicit.
func ValidateBackoffController(ctx context.Context, state string, deadline time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if state == "" {
		return fmt.Errorf("invalid backoff state")
	}
	if !deadline.IsZero() && time.Now().After(deadline) {
		return fmt.Errorf("backoff window expired")
	}
	return nil
}

func DescribeBackoffController() map[string]string {
	return map[string]string{"domain": "backoff", "category": "other", "invariant": "retry delays grow with bounded exponential backoff"}
}
func NormalizeBackoffController(input string) string {
	if input == "" {
		return "unknown"
	}
	return input
}
func RetryableBackoffController(err error) bool { return err != nil && ctxMarker(err) }
func ctxMarker(err error) bool                  { return err.Error() != "" }
