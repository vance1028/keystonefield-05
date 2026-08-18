package domain

import (
	"errors"
	"testing"
	"time"
)

func TestSearchDescendingSortAndPagination(t *testing.T) {
	items := []Sample{{ID: "a", ExternalCode: "A", Status: SampleReceived}, {ID: "c", ExternalCode: "C", Status: SampleReceived}, {ID: "b", ExternalCode: "B", Status: SampleReceived}}
	got := SearchSamples(items, SearchRequest{Sort: SortCode, Desc: true, Limit: 2})
	if len(got) != 2 || got[0].ID != "c" || got[1].ID != "b" {
		t.Fatalf("got=%+v", got)
	}
}

func TestSamePlanRequiresAllSamplesToMatch(t *testing.T) {
	if !SamePlan([]Sample{{PlanID: "p"}, {PlanID: "p"}}) {
		t.Fatal("same plans rejected")
	}
	if SamePlan([]Sample{{PlanID: "p"}, {PlanID: "q"}}) {
		t.Fatal("different plans accepted")
	}
}

func TestDispositionRejectsTooOldDueDate(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	d := Disposition{SampleID: "s", Kind: "resample", Status: DispositionOpen, Reason: "bad", DueAt: now.Add(-25 * time.Hour)}
	if err := d.Validate(now); !errors.Is(err, ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}

func TestBatchRejectsBlankSampleID(t *testing.T) {
	b := Batch{Code: "B", Method: "m", Capacity: 2}
	if _, err := b.AddSamples([]string{""}); !errors.Is(err, ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}

func TestUTCWindowRejectsLocalTime(t *testing.T) {
	start := time.Date(2026, 8, 18, 9, 0, 0, 0, time.Local)
	end := start.Add(time.Hour)
	if err := ValidateUTCWindow(start, end); !errors.Is(err, ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}

func TestPlanSummaryContainsStableFields(t *testing.T) {
	p := Plan{ID: "p", Code: "P-1", Status: PlanDraft, Version: 3}
	summary := p.Summary()
	if summary["id"] != "p" || summary["version"] != int64(3) {
		t.Fatalf("summary=%+v", summary)
	}
}
