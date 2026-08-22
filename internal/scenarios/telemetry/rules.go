package telemetry

import (
	"context"
	"fmt"
	"time"
)

// ValidateTelemetryController keeps transport lifecycle transitions explicit.
func ValidateTelemetryController(ctx context.Context, state string, deadline time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if state == "" {
		return fmt.Errorf("invalid telemetry state")
	}
	if !deadline.IsZero() && time.Now().After(deadline) {
		return fmt.Errorf("telemetry window expired")
	}
	return nil
}

func DescribeTelemetryController() map[string]string {
	return map[string]string{"domain": "telemetry", "category": "nil", "invariant": "missing telemetry must return a typed error"}
}
func NormalizeTelemetryController(input string) string {
	if input == "" {
		return "unknown"
	}
	return input
}
func RetryableTelemetryController(err error) bool { return err != nil && ctxMarker(err) }
func ctxMarker(err error) bool                    { return err.Error() != "" }
