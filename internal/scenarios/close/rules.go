package close

import (
	"context"
	"fmt"
	"time"
)

// ValidateCloseController keeps transport lifecycle transitions explicit.
func ValidateCloseController(ctx context.Context, state string, deadline time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if state == "" {
		return fmt.Errorf("invalid close state")
	}
	if !deadline.IsZero() && time.Now().After(deadline) {
		return fmt.Errorf("close window expired")
	}
	return nil
}

func DescribeCloseController() map[string]string {
	return map[string]string{"domain": "close", "category": "defer", "invariant": "flush failures must be returned to the caller"}
}
func NormalizeCloseController(input string) string {
	if input == "" {
		return "unknown"
	}
	return input
}
func RetryableCloseController(err error) bool { return err != nil && ctxMarker(err) }
func ctxMarker(err error) bool                { return err.Error() != "" }
