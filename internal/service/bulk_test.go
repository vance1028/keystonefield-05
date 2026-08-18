package service

import (
	"errors"
	"testing"
	"time"

	"environment-sample-platform/internal/domain"
)

func TestCreateSamplesBulkRejectsEmptyInput(t *testing.T) {
	svc := New(nil)
	if _, err := svc.CreateSamplesBulk(t.Context(), RequestMeta{}, nil); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}

func TestSearchRequestUsesStableDefaults(t *testing.T) {
	request := domain.SearchRequest{}
	request = request.Normalize()
	if request.Sort != domain.SortCreated || request.Limit != 50 || request.Offset != 0 {
		t.Fatalf("request=%+v", request)
	}
}

func TestValidateBulkForSiteAcceptsSameSite(t *testing.T) {
	svc := New(nil).WithClock(func() time.Time { return time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC) })
	requests := []domain.SampleRequest{{PlanID: "p", SiteID: "s", ExternalCode: "S-1", ExpiresAt: time.Date(2026, 8, 19, 9, 0, 0, 0, time.UTC)}}
	if err := svc.ValidateBulkForSite(requests, "s"); err != nil {
		t.Fatal(err)
	}
}
