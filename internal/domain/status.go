package domain

import (
	"fmt"
	"time"
)

type PlanStatus string

const (
	PlanDraft      PlanStatus = "draft"
	PlanScheduled  PlanStatus = "scheduled"
	PlanCollecting PlanStatus = "collecting"
	PlanClosed     PlanStatus = "closed"
)

func (s PlanStatus) CanMoveTo(next PlanStatus) bool {
	switch s {
	case PlanDraft:
		return next == PlanScheduled
	case PlanScheduled:
		return next == PlanCollecting || next == PlanClosed
	case PlanCollecting:
		return next == PlanClosed
	default:
		return false
	}
}

type SampleStatus string

const (
	SamplePlanned   SampleStatus = "planned"
	SampleCollected SampleStatus = "collected"
	SampleTransit   SampleStatus = "in_transit"
	SampleReceived  SampleStatus = "received"
	SampleTesting   SampleStatus = "testing"
	SampleApproved  SampleStatus = "approved"
	SampleRejected  SampleStatus = "rejected"
	SampleDisposed  SampleStatus = "disposed"
)

func (s SampleStatus) CanMoveTo(next SampleStatus) bool {
	switch s {
	case SamplePlanned:
		return next == SampleCollected
	case SampleCollected:
		return next == SampleTransit
	case SampleTransit:
		return next == SampleReceived
	case SampleReceived:
		return next == SampleTesting
	case SampleTesting:
		return next == SampleApproved || next == SampleRejected
	case SampleRejected:
		return next == SampleDisposed
	case SampleApproved:
		return next == SampleDisposed
	default:
		return false
	}
}

type Plan struct {
	ID        string
	Code      string
	Name      string
	Status    PlanStatus
	Timezone  string
	StartsAt  time.Time
	EndsAt    time.Time
	Version   int64
	CreatedBy string
}

func (p Plan) ValidateWindow(now time.Time) error {
	if p.EndsAt.Before(p.StartsAt) || p.EndsAt.Equal(p.StartsAt) {
		return fmt.Errorf("plan end must be after start: %w", ErrConflict)
	}
	if p.Timezone == "" {
		return fmt.Errorf("timezone is required: %w", ErrConflict)
	}
	if now.After(p.EndsAt) && p.Status != PlanClosed {
		return fmt.Errorf("plan window has elapsed: %w", ErrExpired)
	}
	return nil
}

type Sample struct {
	ID           string
	PlanID       string
	SiteID       string
	ExternalCode string
	Status       SampleStatus
	CollectedAt  *time.Time
	ReceivedAt   *time.Time
	ExpiresAt    time.Time
	Version      int64
}

func (s Sample) Move(next SampleStatus, now time.Time) (Sample, error) {
	if !s.Status.CanMoveTo(next) {
		return Sample{}, fmt.Errorf("%s -> %s: %w", s.Status, next, ErrInvalidTransition)
	}
	if now.After(s.ExpiresAt) && next != SampleDisposed {
		return Sample{}, fmt.Errorf("sample %s expired: %w", s.ExternalCode, ErrExpired)
	}
	s.Status = next
	s.Version++
	if next == SampleCollected {
		s.CollectedAt = &now
	}
	if next == SampleReceived {
		s.ReceivedAt = &now
	}
	return s, nil
}

type BatchStatus string

const (
	BatchPlanned   BatchStatus = "planned"
	BatchRunning   BatchStatus = "running"
	BatchCompleted BatchStatus = "completed"
	BatchCancelled BatchStatus = "cancelled"
)

func (s BatchStatus) CanMoveTo(next BatchStatus) bool {
	switch s {
	case BatchPlanned:
		return next == BatchRunning || next == BatchCancelled
	case BatchRunning:
		return next == BatchCompleted || next == BatchCancelled
	default:
		return false
	}
}

type ResultStatus string

const (
	ResultPending  ResultStatus = "pending"
	ResultApproved ResultStatus = "approved"
	ResultRejected ResultStatus = "rejected"
)

func (r ResultStatus) Outcome(value, limit float64) ResultStatus {
	if value > limit {
		return ResultRejected
	}
	return ResultApproved
}
