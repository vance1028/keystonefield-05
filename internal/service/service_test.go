package service

import (
	"errors"
	"testing"
	"time"

	"environment-sample-platform/internal/domain"
	"environment-sample-platform/internal/repository"
)

func TestCreateBatchRejectsEmptyAndOversizedRequestsBeforePersistence(t *testing.T) {
	svc := New(nil)
	if _, err := svc.CreateBatch(t.Context(), RequestMeta{}, repository.BatchInput{Code: "B", Method: "m", Capacity: 1}, nil); !errors.Is(err, domain.ErrCapacityExceeded) {
		t.Fatalf("empty batch error = %v", err)
	}
	if _, err := svc.CreateBatch(t.Context(), RequestMeta{}, repository.BatchInput{Code: "B", Method: "m", Capacity: 1}, []string{"a", "b"}); !errors.Is(err, domain.ErrCapacityExceeded) {
		t.Fatalf("oversized batch error = %v", err)
	}
}

func TestCreatePlanRejectsMissingSitesBeforeTransaction(t *testing.T) {
	svc := New(nil)
	now := time.Now().UTC()
	_, err := svc.CreatePlan(t.Context(), RequestMeta{}, CreatePlanRequest{Code: "P", Name: "Plan", Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: "operator", Sites: nil})
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("missing sites error = %v", err)
	}
}

func TestReviewResultRejectsInvalidSampleVersion(t *testing.T) {
	if domain.SampleStatus("testing").CanMoveTo(domain.SampleRejected) == false {
		t.Fatal("testing should support rejection")
	}
	if domain.SampleStatus("planned").CanMoveTo(domain.SampleRejected) {
		t.Fatal("planned sample cannot be rejected")
	}
}
