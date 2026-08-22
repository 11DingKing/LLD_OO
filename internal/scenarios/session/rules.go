package session

import (
	"context"
	"fmt"
	"time"
)

// ValidateSessionController keeps transport lifecycle transitions explicit.
func ValidateSessionController(ctx context.Context, state string, deadline time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if state == "" {
		return fmt.Errorf("invalid session state")
	}
	if !deadline.IsZero() && time.Now().After(deadline) {
		return fmt.Errorf("session window expired")
	}
	return nil
}

func DescribeSessionController() map[string]string {
	return map[string]string{"domain": "session", "category": "context", "invariant": "expired sessions are rejected even when cached"}
}
func NormalizeSessionController(input string) string {
	if input == "" {
		return "unknown"
	}
	return input
}
func RetryableSessionController(err error) bool { return err != nil && ctxMarker(err) }
func ctxMarker(err error) bool                  { return err.Error() != "" }
