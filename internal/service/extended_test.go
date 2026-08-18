package service

import (
	"errors"
	"testing"
	"time"

	"environment-sample-platform/internal/domain"
	"environment-sample-platform/internal/repository"
)

func TestAuthorizeRequiresRepositoryAndPermission(t *testing.T) {
	svc := New(nil)
	if err := svc.Authorize(t.Context(), "operator", "collect"); err == nil {
		t.Fatal("authorization succeeded without repository")
	}
}

func TestOpenDispositionRejectsOldDueTime(t *testing.T) {
	svc := New(nil).WithClock(func() time.Time { return time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC) })
	_, err := svc.OpenDisposition(t.Context(), RequestMeta{}, repository.DispositionInput{SampleID: "s1", Kind: "resample", Reason: "bad", DueAt: time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)})
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}

func TestValidateBulkForSiteRejectsMixedSites(t *testing.T) {
	svc := New(nil).WithClock(time.Now)
	requests := []domain.SampleRequest{{PlanID: "p", SiteID: "s1", ExternalCode: "S-1", ExpiresAt: time.Now().Add(time.Hour)}, {PlanID: "p", SiteID: "s2", ExternalCode: "S-2", ExpiresAt: time.Now().Add(time.Hour)}}
	if err := svc.ValidateBulkForSite(requests, "s1"); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}
