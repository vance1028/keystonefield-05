package domain

import (
	"errors"
	"testing"
	"time"
)

func TestOperatorRolesAndPermissions(t *testing.T) {
	cases := []struct {
		role       OperatorRole
		permission Permission
		want       bool
	}{
		{RoleFieldAgent, PermissionSampleCollect, true},
		{RoleFieldAgent, PermissionResultReview, false},
		{RoleLabAnalyst, PermissionResultSubmit, true},
		{RoleReviewer, PermissionResultReview, true},
		{RoleSupervisor, PermissionDispositionClose, true},
	}
	for _, tc := range cases {
		operator := Operator{ID: "op", Name: "Operator", Role: tc.role}
		if got := operator.Has(tc.permission); got != tc.want {
			t.Errorf("role=%s permission=%s got=%v want=%v", tc.role, tc.permission, got, tc.want)
		}
	}
}

func TestOperatorValidationRejectsUnknownRole(t *testing.T) {
	if err := (Operator{ID: "op", Name: "Operator", Role: "unknown"}).Validate(); !errors.Is(err, ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}

func TestAssignmentLifecycle(t *testing.T) {
	start := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	a := Assignment{ID: "a", PlanID: "p", SiteID: "s", OperatorID: "o", StartsAt: start, EndsAt: start.Add(time.Hour), Status: "planned"}
	if err := a.Validate(); err != nil {
		t.Fatal(err)
	}
	if !a.CanMoveTo("active") || a.CanMoveTo("completed") {
		t.Fatal("assignment transition graph is wrong")
	}
	if a.ActiveAt(start) {
		t.Fatal("planned assignment is not active")
	}
	a.Status = "active"
	if !a.ActiveAt(start.Add(time.Minute)) {
		t.Fatal("active assignment not active in window")
	}
	if a.ActiveAt(start.Add(time.Hour)) {
		t.Fatal("end boundary should be inactive")
	}
}

func TestSampleFilterAndSearch(t *testing.T) {
	samples := []Sample{
		{ID: "2", PlanID: "p", ExternalCode: "S-002", Status: SampleReceived, ExpiresAt: time.Date(2026, 8, 20, 0, 0, 0, 0, time.UTC)},
		{ID: "1", PlanID: "p", ExternalCode: "S-001", Status: SampleCollected, ExpiresAt: time.Date(2026, 8, 19, 0, 0, 0, 0, time.UTC)},
		{ID: "3", PlanID: "q", ExternalCode: "S-003", Status: SampleReceived, ExpiresAt: time.Date(2026, 8, 18, 0, 0, 0, 0, time.UTC)},
	}
	request := SearchRequest{Filter: SampleFilter{PlanID: " p ", Search: "002"}, Sort: SortExpiry, Limit: 10}
	items := SearchSamples(samples, request)
	if len(items) != 1 || items[0].ID != "2" {
		t.Fatalf("search result = %+v", items)
	}
	if !(SampleFilter{Status: SampleReceived}).Matches(samples[0]) {
		t.Fatal("status filter did not match")
	}
}

func TestBulkValidationDetectsDuplicateAndExpiredInput(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	valid := []SampleRequest{{PlanID: "p", SiteID: "s", ExternalCode: "S-1", ExpiresAt: now.Add(time.Hour)}}
	if err := ValidateBulkRequests(valid, now); err != nil {
		t.Fatal(err)
	}
	duplicate := append(valid, valid[0])
	if err := ValidateBulkRequests(duplicate, now); !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate error = %v", err)
	}
	expired := []SampleRequest{{PlanID: "p", SiteID: "s", ExternalCode: "S-2", ExpiresAt: now.Add(-time.Second)}}
	if err := ValidateBulkRequests(expired, now); !errors.Is(err, ErrExpired) {
		t.Fatalf("expired error = %v", err)
	}
}

func TestStateMachinesReachExpectedStates(t *testing.T) {
	planStates := DefaultPlanMachine().Reachable("draft")
	if len(planStates) != 4 {
		t.Fatalf("plan states = %v", planStates)
	}
	if err := DefaultSampleMachine().ValidatePath([]string{"planned", "collected", "in_transit", "received", "testing", "rejected", "disposed"}); err != nil {
		t.Fatal(err)
	}
	if err := DefaultBatchMachine().ValidatePath([]string{"planned", "completed"}); err == nil {
		t.Fatal("invalid batch path accepted")
	}
}

func TestConstraintSetAndRedaction(t *testing.T) {
	if err := (ConstraintSet{MaxSamplesPerBatch: 2, MinimumRemainingTTL: time.Hour}).Validate(); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	sample := Sample{Status: SampleReceived, ExpiresAt: now.Add(2 * time.Hour)}
	if !(ConstraintSet{MaxSamplesPerBatch: 2, MinimumRemainingTTL: time.Hour}).AllowsSample(sample, now) {
		t.Fatal("valid sample rejected")
	}
	if RedactExternalCode("S-1234") != "S-**34" {
		t.Fatalf("redaction mismatch")
	}
	if RedactAddress("North Gate") != "N***e" {
		t.Fatalf("address redaction mismatch")
	}
}

func TestValidationHelpers(t *testing.T) {
	if err := ValidateBusinessCode("PLAN-001"); err != nil {
		t.Fatal(err)
	}
	if err := ValidateBusinessCode("bad code"); !errors.Is(err, ErrConflict) {
		t.Fatalf("code error = %v", err)
	}
	start := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	if err := ValidateUTCWindow(start, start.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := ValidatePositiveVersion(0); !errors.Is(err, ErrConflict) {
		t.Fatalf("version error = %v", err)
	}
	if err := ValidatePage(0, 101); !errors.Is(err, ErrConflict) {
		t.Fatalf("page error = %v", err)
	}
	if err := ValidateResult(1, 2, "mg/L"); err != nil {
		t.Fatal(err)
	}
	if err := ValidateReason("ok"); !errors.Is(err, ErrConflict) {
		t.Fatalf("reason error = %v", err)
	}
}
