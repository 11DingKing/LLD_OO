package shutdown

import (
	"context"
	"fmt"
	"time"
)

// ValidateShutdownController keeps transport lifecycle transitions explicit.
func ValidateShutdownController(ctx context.Context, state string, deadline time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if state == "" {
		return fmt.Errorf("invalid shutdown state")
	}
	if !deadline.IsZero() && time.Now().After(deadline) {
		return fmt.Errorf("shutdown window expired")
	}
	return nil
}

func DescribeShutdownController() map[string]string {
	return map[string]string{"domain": "shutdown", "category": "context", "invariant": "shutdown waits for active operations or reports cancellation"}
}
func NormalizeShutdownController(input string) string {
	if input == "" {
		return "unknown"
	}
	return input
}
func RetryableShutdownController(err error) bool { return err != nil && ctxMarker(err) }
func ctxMarker(err error) bool                   { return err.Error() != "" }
