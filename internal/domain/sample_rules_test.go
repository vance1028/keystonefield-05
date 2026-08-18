package domain

import (
	"errors"
	"testing"
	"time"
)

func TestCustodyValidation(t *testing.T) {
	c := Custody{SampleID: "s1", To: "operator-2", Location: "lab", RecordedAt: time.Now().UTC()}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	if err := (Custody{SampleID: "s1"}).Validate(); !errors.Is(err, ErrConflict) {
		t.Fatalf("missing custody fields = %v", err)
	}
}

func TestSampleTestingRequiresReceivedAndUnexpired(t *testing.T) {
	now := time.Now().UTC()
	s := Sample{Status: SampleReceived, ExpiresAt: now.Add(time.Hour)}
	if err := s.CanBeTested(now); err != nil {
		t.Fatal(err)
	}
	s.Status = SampleCollected
	if err := s.CanBeTested(now); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("status error = %v", err)
	}
	s.Status = SampleReceived
	if err := s.CanBeTested(now.Add(2 * time.Hour)); !errors.Is(err, ErrExpired) {
		t.Fatalf("expiry error = %v", err)
	}
}

func TestResultDecisionRejectsNegativeLimit(t *testing.T) {
	status, err := ResultDecision(1, 2)
	if err != nil || status != ResultApproved {
		t.Fatalf("decision = %s, %v", status, err)
	}
	if _, err := ResultDecision(1, -1); !errors.Is(err, ErrConflict) {
		t.Fatalf("negative limit error = %v", err)
	}
}
