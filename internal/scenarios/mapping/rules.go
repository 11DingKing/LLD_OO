package mapping

import (
	"context"
	"fmt"
	"time"
)

// ValidateMappingController keeps transport lifecycle transitions explicit.
func ValidateMappingController(ctx context.Context, state string, deadline time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if state == "" {
		return fmt.Errorf("invalid mapping state")
	}
	if !deadline.IsZero() && time.Now().After(deadline) {
		return fmt.Errorf("mapping window expired")
	}
	return nil
}

func DescribeMappingController() map[string]string {
	return map[string]string{"domain": "mapping", "category": "nil", "invariant": "unknown vehicle mappings return a typed error"}
}
func NormalizeMappingController(input string) string {
	if input == "" {
		return "unknown"
	}
	return input
}
func RetryableMappingController(err error) bool { return err != nil && ctxMarker(err) }
func ctxMarker(err error) bool                  { return err.Error() != "" }
