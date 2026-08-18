package domain

import (
	"fmt"
	"strings"
	"time"
)

type DispositionStatus string

const (
	DispositionOpen       DispositionStatus = "open"
	DispositionInProgress DispositionStatus = "in_progress"
	DispositionClosed     DispositionStatus = "closed"
)

type Disposition struct {
	ID       string
	SampleID string
	Kind     string
	Status   DispositionStatus
	Reason   string
	DueAt    time.Time
	ClosedAt *time.Time
}

func (d Disposition) Validate(now time.Time) error {
	if d.SampleID == "" || strings.TrimSpace(d.Kind) == "" || strings.TrimSpace(d.Reason) == "" {
		return fmt.Errorf("disposition fields are required: %w", ErrConflict)
	}
	switch d.Kind {
	case "resample", "retest", "remediation", "destroy":
	default:
		return fmt.Errorf("disposition kind is invalid: %w", ErrConflict)
	}
	if d.DueAt.Before(now.Add(-24 * time.Hour)) {
		return fmt.Errorf("disposition due time is too old: %w", ErrConflict)
	}
	if d.Status == DispositionClosed && d.ClosedAt == nil {
		return fmt.Errorf("closed disposition needs closed_at: %w", ErrConflict)
	}
	return nil
}

func (d Disposition) IsDue(now time.Time) bool {
	return d.Status != DispositionClosed && !d.DueAt.After(now)
}
