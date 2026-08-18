package domain

import (
	"fmt"
	"math"
	"regexp"
	"strings"
	"time"
)

var codePattern = regexp.MustCompile(`^[A-Z0-9][A-Z0-9_-]{2,31}$`)

func ValidateBusinessCode(value string) error {
	value = strings.TrimSpace(value)
	if !codePattern.MatchString(value) {
		return fmt.Errorf("business code %q is invalid: %w", value, ErrConflict)
	}
	return nil
}

func ValidateUTCWindow(start, end time.Time) error {
	if start.IsZero() || end.IsZero() {
		return fmt.Errorf("window endpoints are required: %w", ErrConflict)
	}
	if !end.After(start) {
		return fmt.Errorf("window end must be after start: %w", ErrConflict)
	}
	if start.Location() != time.UTC || end.Location() != time.UTC {
		return fmt.Errorf("window must use UTC: %w", ErrConflict)
	}
	return nil
}

func ValidatePositiveVersion(version int64) error {
	if version < 1 {
		return fmt.Errorf("version must be positive: %w", ErrConflict)
	}
	return nil
}

func ValidatePage(offset, limit int) error {
	if offset < 0 || limit < 1 || limit > 100 {
		return fmt.Errorf("page bounds are invalid: %w", ErrConflict)
	}
	return nil
}

func ValidateResult(value, limit float64, unit string) error {
	if math.IsNaN(value) || math.IsNaN(limit) || math.IsInf(value, 0) || math.IsInf(limit, 0) || value < 0 || limit < 0 {
		return fmt.Errorf("result values cannot be negative: %w", ErrConflict)
	}
	if strings.TrimSpace(unit) == "" {
		return fmt.Errorf("result unit is required: %w", ErrConflict)
	}
	return nil
}

func ValidateReason(reason string) error {
	if len(strings.TrimSpace(reason)) < 3 {
		return fmt.Errorf("reason is too short: %w", ErrConflict)
	}
	return nil
}
