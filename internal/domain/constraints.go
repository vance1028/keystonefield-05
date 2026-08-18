package domain

import (
	"fmt"
	"time"
)

type ConstraintSet struct {
	MaxSamplesPerBatch  int
	MinimumRemainingTTL time.Duration
	RequireCustodyChain bool
}

func (c ConstraintSet) Validate() error {
	if c.MaxSamplesPerBatch < 1 {
		return fmt.Errorf("max samples per batch must be positive: %w", ErrConflict)
	}
	if c.MinimumRemainingTTL < 0 {
		return fmt.Errorf("minimum ttl cannot be negative: %w", ErrConflict)
	}
	return nil
}

func (c ConstraintSet) AllowsSample(sample Sample, now time.Time) bool {
	if sample.Status != SampleReceived {
		return false
	}
	return sample.ExpiresAt.Sub(now) >= c.MinimumRemainingTTL
}

func SamePlan(samples []Sample) bool {
	if len(samples) < 2 {
		return true
	}
	plan := samples[0].PlanID
	for _, sample := range samples[1:] {
		if sample.PlanID != plan {
			return false
		}
	}
	return true
}
