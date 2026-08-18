package domain

import (
	"fmt"
	"strings"
	"time"
)

type Site struct {
	ID              string
	PlanID          string
	Code            string
	Address         string
	RequiredSamples int
	Collected       int
}

func (s Site) Validate() error {
	if strings.TrimSpace(s.Code) == "" || strings.TrimSpace(s.Address) == "" {
		return fmt.Errorf("site code and address are required: %w", ErrConflict)
	}
	if s.RequiredSamples < 1 {
		return fmt.Errorf("site requires at least one sample: %w", ErrConflict)
	}
	if s.Collected < 0 || s.Collected > s.RequiredSamples {
		return fmt.Errorf("site collection count is invalid: %w", ErrConflict)
	}
	return nil
}

func (p Plan) CanCollectAt(now time.Time) bool {
	return p.Status == PlanCollecting && !now.Before(p.StartsAt) && now.Before(p.EndsAt)
}

func (p Plan) RemainingWindow(now time.Time) time.Duration {
	if now.After(p.EndsAt) {
		return 0
	}
	return p.EndsAt.Sub(now)
}

func (p Plan) Summary() map[string]any {
	return map[string]any{"id": p.ID, "code": p.Code, "status": p.Status, "timezone": p.Timezone, "starts_at": p.StartsAt, "ends_at": p.EndsAt, "version": p.Version}
}
