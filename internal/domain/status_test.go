package domain

import (
	"errors"
	"testing"
	"time"
)

func TestPlanTransitions(t *testing.T) {
	cases := []struct {
		from, to PlanStatus
		want     bool
	}{
		{PlanDraft, PlanScheduled, true},
		{PlanScheduled, PlanCollecting, true},
		{PlanCollecting, PlanClosed, true},
		{PlanDraft, PlanCollecting, false},
		{PlanClosed, PlanDraft, false},
	}
	for _, tc := range cases {
		if got := tc.from.CanMoveTo(tc.to); got != tc.want {
			t.Errorf("%s -> %s = %v, want %v", tc.from, tc.to, got, tc.want)
		}
	}
}

func TestSampleMoveSetsTimestampsAndVersion(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	sample := Sample{ID: "s1", ExternalCode: "S-1", Status: SamplePlanned, ExpiresAt: now.Add(time.Hour), Version: 3}
	updated, err := sample.Move(SampleCollected, now)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != SampleCollected || updated.Version != 4 || updated.CollectedAt == nil || !updated.CollectedAt.Equal(now) {
		t.Fatalf("unexpected collected sample: %+v", updated)
	}
}

func TestSampleRejectsInvalidMoveAndExpiredSample(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	sample := Sample{ExternalCode: "S-1", Status: SamplePlanned, ExpiresAt: now.Add(-time.Minute), Version: 1}
	if _, err := sample.Move(SampleReceived, now); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("invalid transition error = %v", err)
	}
	sample.Status = SampleCollected
	if _, err := sample.Move(SampleTransit, now); !errors.Is(err, ErrExpired) {
		t.Fatalf("expired error = %v", err)
	}
}

func TestResultOutcomeUsesInclusiveLimit(t *testing.T) {
	if ResultApproved != ResultStatus("approved") {
		t.Fatal("approved value changed")
	}
	if ResultStatus(ResultApproved).Outcome(10, 10) != ResultApproved {
		t.Fatal("value at limit should be approved")
	}
	if ResultStatus(ResultApproved).Outcome(10.01, 10) != ResultRejected {
		t.Fatal("value over limit should be rejected")
	}
}
