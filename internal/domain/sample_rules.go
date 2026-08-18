package domain

import (
	"fmt"
	"strings"
	"time"
)

type Custody struct {
	SampleID   string
	From       string
	To         string
	Location   string
	RecordedAt time.Time
}

func (c Custody) Validate() error {
	if strings.TrimSpace(c.SampleID) == "" || strings.TrimSpace(c.To) == "" || strings.TrimSpace(c.Location) == "" {
		return fmt.Errorf("custody sample, receiver and location are required: %w", ErrConflict)
	}
	if !c.RecordedAt.IsZero() && c.RecordedAt.After(time.Now().UTC().Add(5*time.Minute)) {
		return fmt.Errorf("custody timestamp is in the future: %w", ErrConflict)
	}
	return nil
}

func (s Sample) CanBeTested(now time.Time) error {
	if s.Status != SampleReceived {
		return fmt.Errorf("sample is not received: %w", ErrInvalidTransition)
	}
	if now.After(s.ExpiresAt) {
		return ErrExpired
	}
	return nil
}

func (s Sample) CanBeDisposed() bool { return s.Status == SampleApproved || s.Status == SampleRejected }

func ResultDecision(value, limit float64) (ResultStatus, error) {
	if limit < 0 {
		return "", fmt.Errorf("limit cannot be negative: %w", ErrConflict)
	}
	if value > limit {
		return ResultRejected, nil
	}
	return ResultApproved, nil
}
