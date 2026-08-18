package integration

import (
	"errors"
	"testing"
	"time"

	"environment-sample-platform/internal/domain"
	"environment-sample-platform/internal/repository"
	"environment-sample-platform/internal/service"
)

func resultWorkflow(t *testing.T) (*service.Service, *repository.Postgres, string, string, string, string) {
	t.Helper()
	pool, ctx := openDatabase(t)
	t.Cleanup(pool.Close)
	field := insertOperator(t, ctx, pool, "field_agent")
	analyst := insertOperator(t, ctx, pool, "lab_analyst")
	now := time.Now().UTC()
	svc := service.New(repository.NewPostgres(pool)).WithClock(func() time.Time { return now })
	plan, err := svc.CreatePlan(ctx, service.RequestMeta{RequestID: "result-plan"}, service.CreatePlanRequest{
		Code: "RESULT-PLAN", Name: "Result plan", Timezone: "UTC", StartsAt: now.Add(-time.Hour), EndsAt: now.Add(time.Hour), CreatedBy: field,
		Sites: []repository.SiteInput{{Code: "RESULT-SITE", Address: "Lab", RequiredSamples: 2}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.SchedulePlan(ctx, service.RequestMeta{RequestID: "schedule"}, plan.Plan.ID, 1); err != nil {
		t.Fatal(err)
	}
	if err := svc.StartCollection(ctx, service.RequestMeta{RequestID: "collecting"}, plan.Plan.ID, 2); err != nil {
		t.Fatal(err)
	}
	ids := make([]string, 0, 2)
	for i, code := range []string{"RESULT-SAMPLE-1", "RESULT-SAMPLE-2"} {
		sample, err := svc.CreateSample(ctx, service.RequestMeta{RequestID: code}, repository.SampleInput{PlanID: plan.Plan.ID, SiteID: plan.SiteIDs[0], ExternalCode: code, ExpiresAt: now.Add(time.Hour)})
		if err != nil {
			t.Fatal(err)
		}
		if err := svc.CollectSample(ctx, service.RequestMeta{RequestID: "collect"}, sample.ID, 1); err != nil {
			t.Fatal(err)
		}
		if err := svc.HandoffChecked(ctx, service.RequestMeta{RequestID: "handoff"}, repository.CustodyInput{SampleID: sample.ID, To: field, Location: "Field", RecordedAt: now}, 2); err != nil {
			t.Fatal(err)
		}
		from := field
		if err := svc.ReceiveChecked(ctx, service.RequestMeta{RequestID: "receive"}, repository.CustodyInput{SampleID: sample.ID, From: &from, To: analyst, Location: "Lab", RecordedAt: now.Add(time.Duration(i+1) * time.Minute)}, 3); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, sample.ID)
	}
	return svc, repository.NewPostgres(pool), analyst, ids[0], ids[1], plan.Plan.ID
}

func assertConflict(t *testing.T, err error) {
	t.Helper()
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}

func TestBatchCompletionRequiresReviewedResults(t *testing.T) {
	svc, _, _, first, _, _ := resultWorkflow(t)
	batchID, err := svc.CreateBatch(t.Context(), service.RequestMeta{RequestID: "batch"}, repository.BatchInput{Code: "PENDING-BATCH", Method: "metals", Capacity: 1}, []string{first})
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.StartBatch(t.Context(), service.RequestMeta{RequestID: "start"}, batchID, 1); err != nil {
		t.Fatal(err)
	}
	if err := svc.CompleteBatch(t.Context(), service.RequestMeta{RequestID: "complete"}, batchID, 2); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}
