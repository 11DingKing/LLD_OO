package heartbeat

import (
	"context"
	"fmt"
	"time"
)

// ValidateHeartbeatController keeps transport lifecycle transitions explicit.
func ValidateHeartbeatController(ctx context.Context, state string, deadline time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if state == "" {
		return fmt.Errorf("invalid heartbeat state")
	}
	if !deadline.IsZero() && time.Now().After(deadline) {
		return fmt.Errorf("heartbeat window expired")
	}
	return nil
}

func DescribeHeartbeatController() map[string]string {
	return map[string]string{"domain": "heartbeat", "category": "context", "invariant": "heartbeat waits honor caller cancellation"}
}
func NormalizeHeartbeatController(input string) string {
	if input == "" {
		return "unknown"
	}
	return input
}
func RetryableHeartbeatController(err error) bool { return err != nil && ctxMarker(err) }
func ctxMarker(err error) bool                    { return err.Error() != "" }
