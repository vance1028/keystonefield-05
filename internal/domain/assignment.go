package domain

import (
	"fmt"
	"time"
)

type Assignment struct {
	ID         string
	PlanID     string
	SiteID     string
	OperatorID string
	StartsAt   time.Time
	EndsAt     time.Time
	Status     string
}

func (a Assignment) Validate() error {
	if a.ID == "" || a.PlanID == "" || a.SiteID == "" || a.OperatorID == "" {
		return fmt.Errorf("assignment ids are required: %w", ErrConflict)
	}
	if !a.EndsAt.After(a.StartsAt) {
		return fmt.Errorf("assignment window is invalid: %w", ErrConflict)
	}
	if a.Status != "planned" && a.Status != "active" && a.Status != "completed" && a.Status != "cancelled" {
		return fmt.Errorf("assignment status is invalid: %w", ErrConflict)
	}
	return nil
}

func (a Assignment) ActiveAt(now time.Time) bool {
	return a.Status == "active" && !now.Before(a.StartsAt) && now.Before(a.EndsAt)
}

func (a Assignment) CanMoveTo(next string) bool {
	switch a.Status {
	case "planned":
		return next == "active" || next == "cancelled"
	case "active":
		return next == "completed" || next == "cancelled"
	default:
		return false
	}
}
