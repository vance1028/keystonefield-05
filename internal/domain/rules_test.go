package domain

import (
	"errors"
	"testing"
	"time"
)

func TestCanAssignChecksRoleAndIdentity(t *testing.T) {
	start := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	assignment := Assignment{ID: "a", PlanID: "p", SiteID: "s", OperatorID: "op", StartsAt: start, EndsAt: start.Add(time.Hour), Status: "planned"}
	field := Operator{ID: "op", Name: "Field", Role: RoleFieldAgent}
	if err := CanAssign(field, assignment); err != nil {
		t.Fatal(err)
	}
	analyst := Operator{ID: "lab", Name: "Lab", Role: RoleLabAnalyst}
	if err := CanAssign(analyst, assignment); !errors.Is(err, ErrConflict) {
		t.Fatalf("analyst assignment error = %v", err)
	}
	assignment.OperatorID = "other"
	if err := CanAssign(field, assignment); !errors.Is(err, ErrConflict) {
		t.Fatalf("identity error = %v", err)
	}
}

func TestCanReviewRequiresPendingResultPermission(t *testing.T) {
	reviewer := Operator{ID: "r", Name: "Reviewer", Role: RoleReviewer}
	if err := CanReview(reviewer, ResultPending); err != nil {
		t.Fatal(err)
	}
	if err := CanReview(reviewer, ResultApproved); !errors.Is(err, ErrConflict) {
		t.Fatalf("approved error = %v", err)
	}
	field := Operator{ID: "f", Name: "Field", Role: RoleFieldAgent}
	if err := CanReview(field, ResultPending); !errors.Is(err, ErrConflict) {
		t.Fatalf("field review error = %v", err)
	}
}

func TestTransitionMetadataAndPaths(t *testing.T) {
	valid := Transition{From: "planned", To: "active", Actor: "op", RequestID: "req"}
	if err := valid.Validate(); err != nil {
		t.Fatal(err)
	}
	if err := (Transition{From: "planned", To: "planned", Actor: "op", RequestID: "req"}).Validate(); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("same-state error = %v", err)
	}
	if err := TransitionPath("planned", []string{"active", "completed"}); err != nil {
		t.Fatal(err)
	}
	if err := TransitionPath("planned", []string{"planned"}); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("duplicate path error = %v", err)
	}
}

func TestComplianceReportStatus(t *testing.T) {
	r := ComplianceReport{Progress: PlanProgress{Required: 2, Collected: 2}}
	if r.Status() != "complete" {
		t.Fatalf("status=%s", r.Status())
	}
	r.Progress.Rejected = 1
	if !r.AtRisk() || r.Status() != "attention_required" {
		t.Fatalf("risk status=%s", r.Status())
	}
}
