package cancel

import (
	"context"
	"fmt"
	"time"
)

// ValidateCancelController keeps transport lifecycle transitions explicit.
func ValidateCancelController(ctx context.Context, state string, deadline time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if state == "" {
		return fmt.Errorf("invalid cancel state")
	}
	if !deadline.IsZero() && time.Now().After(deadline) {
		return fmt.Errorf("cancel window expired")
	}
	return nil
}

func DescribeCancelController() map[string]string {
	return map[string]string{"domain": "cancel", "category": "context", "invariant": "cancellation is persisted before acknowledgement"}
}
func NormalizeCancelController(input string) string {
	if input == "" {
		return "unknown"
	}
	return input
}
func RetryableCancelController(err error) bool { return err != nil && ctxMarker(err) }
func ctxMarker(err error) bool                 { return err.Error() != "" }
