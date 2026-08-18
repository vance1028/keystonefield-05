package domain

import (
	"errors"
	"testing"
	"time"
)

func TestPlanWindowValidation(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	valid := Plan{Timezone: "Asia/Shanghai", StartsAt: now, EndsAt: now.Add(time.Hour), Status: PlanDraft}
	if err := valid.ValidateWindow(now); err != nil {
		t.Fatal(err)
	}
	invalid := valid
	invalid.EndsAt = invalid.StartsAt
	if err := invalid.ValidateWindow(now); !errors.Is(err, ErrConflict) {
		t.Fatalf("equal window error = %v", err)
	}
	late := valid
	late.Status = PlanScheduled
	if err := late.ValidateWindow(now.Add(2 * time.Hour)); !errors.Is(err, ErrExpired) {
		t.Fatalf("late window error = %v", err)
	}
}

func TestPlanCollectionWindow(t *testing.T) {
	start := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	p := Plan{Status: PlanCollecting, StartsAt: start, EndsAt: start.Add(time.Hour)}
	if !p.CanCollectAt(start) {
		t.Fatal("start boundary should be included")
	}
	if p.CanCollectAt(start.Add(time.Hour)) {
		t.Fatal("end boundary should be excluded")
	}
	if p.RemainingWindow(start.Add(30*time.Minute)) != 30*time.Minute {
		t.Fatal("remaining window mismatch")
	}
	if p.RemainingWindow(start.Add(2*time.Hour)) != 0 {
		t.Fatal("expired window should be zero")
	}
}

func TestSiteValidation(t *testing.T) {
	site := Site{Code: "S-1", Address: "North gate", RequiredSamples: 2}
	if err := site.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, invalid := range []Site{{Address: "x", RequiredSamples: 1}, {Code: "x", RequiredSamples: 0}, {Code: "x", Address: "x", RequiredSamples: 2, Collected: 3}} {
		if err := invalid.Validate(); !errors.Is(err, ErrConflict) {
			t.Fatalf("invalid site error = %v", err)
		}
	}
}
