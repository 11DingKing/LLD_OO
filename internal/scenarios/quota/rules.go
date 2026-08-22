package quota

import (
	"context"
	"fmt"
	"time"
)

// ValidateQuotaController keeps transport lifecycle transitions explicit.
func ValidateQuotaController(ctx context.Context, state string, deadline time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if state == "" {
		return fmt.Errorf("invalid quota state")
	}
	if !deadline.IsZero() && time.Now().After(deadline) {
		return fmt.Errorf("quota window expired")
	}
	return nil
}

func DescribeQuotaController() map[string]string {
	return map[string]string{"domain": "quota", "category": "other", "invariant": "quota never becomes negative"}
}
func NormalizeQuotaController(input string) string {
	if input == "" {
		return "unknown"
	}
	return input
}
func RetryableQuotaController(err error) bool { return err != nil && ctxMarker(err) }
func ctxMarker(err error) bool                { return err.Error() != "" }
