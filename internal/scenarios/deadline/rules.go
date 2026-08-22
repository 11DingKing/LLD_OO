package deadline

import (
	"context"
	"fmt"
	"time"
)

// ValidateDeadlineController keeps transport lifecycle transitions explicit.
func ValidateDeadlineController(ctx context.Context, state string, deadline time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if state == "" {
		return fmt.Errorf("invalid deadline state")
	}
	if !deadline.IsZero() && time.Now().After(deadline) {
		return fmt.Errorf("deadline window expired")
	}
	return nil
}

func DescribeDeadlineController() map[string]string {
	return map[string]string{"domain": "deadline", "category": "context", "invariant": "context deadline must stop the dispatch acknowledgement"}
}
func NormalizeDeadlineController(input string) string {
	if input == "" {
		return "unknown"
	}
	return input
}
func RetryableDeadlineController(err error) bool { return err != nil && ctxMarker(err) }
func ctxMarker(err error) bool                   { return err.Error() != "" }
