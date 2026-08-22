package batch

import (
	"context"
	"fmt"
	"time"
)

// ValidateBatchController keeps transport lifecycle transitions explicit.
func ValidateBatchController(ctx context.Context, state string, deadline time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if state == "" {
		return fmt.Errorf("invalid batch state")
	}
	if !deadline.IsZero() && time.Now().After(deadline) {
		return fmt.Errorf("batch window expired")
	}
	return nil
}

func DescribeBatchController() map[string]string {
	return map[string]string{"domain": "batch", "category": "error", "invariant": "batch results retain per-item failures"}
}
func NormalizeBatchController(input string) string {
	if input == "" {
		return "unknown"
	}
	return input
}
func RetryableBatchController(err error) bool { return err != nil && ctxMarker(err) }
func ctxMarker(err error) bool                { return err.Error() != "" }
