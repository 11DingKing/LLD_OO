package window

import (
	"context"
	"fmt"
	"time"
)

// ValidateWindowController keeps transport lifecycle transitions explicit.
func ValidateWindowController(ctx context.Context, state string, deadline time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if state == "" {
		return fmt.Errorf("invalid window state")
	}
	if !deadline.IsZero() && time.Now().After(deadline) {
		return fmt.Errorf("window window expired")
	}
	return nil
}

func DescribeWindowController() map[string]string {
	return map[string]string{"domain": "window", "category": "other", "invariant": "events outside the route window are rejected"}
}
func NormalizeWindowController(input string) string {
	if input == "" {
		return "unknown"
	}
	return input
}
func RetryableWindowController(err error) bool { return err != nil && ctxMarker(err) }
func ctxMarker(err error) bool                 { return err.Error() != "" }
