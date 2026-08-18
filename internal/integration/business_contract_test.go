package integration

import (
	"errors"
	"testing"
	"time"

	"environment-sample-platform/internal/domain"
	"environment-sample-platform/internal/repository"
	"environment-sample-platform/internal/service"
)

func TestPlanProgressCountsEachSiteRequirementOnce(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	operator := insertOperator(t, ctx, pool, "field_agent")
	svc := service.New(repository.NewPostgres(pool))
	now := time.Now().UTC()
	plan, err := svc.CreatePlan(ctx, service.RequestMeta{RequestID: "progress"}, service.CreatePlanRequest{
		Code: "PROGRESS", Name: "Progress", Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: operator,
		Sites: []repository.SiteInput{{Code: "P-1", Address: "A", RequiredSamples: 2}},
	})
	if err != nil {
		t.Fatal(err)
	}
	repo := repository.NewPostgres(pool)
	for _, code := range []string{"P-S1", "P-S2"} {
		if _, err := repo.CreateSample(ctx, repository.SampleInput{PlanID: plan.Plan.ID, SiteID: plan.SiteIDs[0], ExternalCode: code, ExpiresAt: now.Add(time.Hour)}); err != nil {
			t.Fatal(err)
		}
	}
	progress, err := repo.PlanProgress(ctx, plan.Plan.ID)
	if err != nil {
		t.Fatal(err)
	}
	if progress.Sites != 1 || progress.Required != 2 {
		t.Fatalf("progress=%+v", progress)
	}
}

func TestComplianceReportContainsOnlyItsPlanSamples(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	operator := insertOperator(t, ctx, pool, "field_agent")
	svc := service.New(repository.NewPostgres(pool))
	now := time.Now().UTC()
	create := func(code string) service.CreatePlanResponse {
		plan, err := svc.CreatePlan(ctx, service.RequestMeta{RequestID: code}, service.CreatePlanRequest{
			Code: code, Name: code, Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: operator,
			Sites: []repository.SiteInput{{Code: code + "-SITE", Address: "A", RequiredSamples: 1}},
		})
		if err != nil {
			t.Fatal(err)
		}
		return plan
	}
	first, second := create("REPORT-A"), create("REPORT-B")
	repo := repository.NewPostgres(pool)
	for _, item := range []struct{ plan, site, code string }{{first.Plan.ID, first.SiteIDs[0], "REPORT-S1"}, {second.Plan.ID, second.SiteIDs[0], "REPORT-S2"}} {
		if _, err := repo.CreateSample(ctx, repository.SampleInput{PlanID: item.plan, SiteID: item.site, ExternalCode: item.code, ExpiresAt: now.Add(time.Hour)}); err != nil {
			t.Fatal(err)
		}
	}
	report, err := repo.ComplianceReport(ctx, first.Plan.ID, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Expiring) != 1 || report.Expiring[0].PlanID != first.Plan.ID {
		t.Fatalf("expiring=%+v", report.Expiring)
	}
}

func TestBatchRejectsSamplesThatAreNotReadyForTesting(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	operator := insertOperator(t, ctx, pool, "field_agent")
	svc := service.New(repository.NewPostgres(pool))
	now := time.Now().UTC()
	plan, err := svc.CreatePlan(ctx, service.RequestMeta{RequestID: "batch"}, service.CreatePlanRequest{
		Code: "BATCH-READY", Name: "Batch", Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: operator,
		Sites: []repository.SiteInput{{Code: "B-1", Address: "A", RequiredSamples: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	sample, err := svc.CreateSample(ctx, service.RequestMeta{RequestID: "sample"}, repository.SampleInput{PlanID: plan.Plan.ID, SiteID: plan.SiteIDs[0], ExternalCode: "B-S1", ExpiresAt: now.Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.CreateBatch(ctx, service.RequestMeta{RequestID: "batch-create"}, repository.BatchInput{Code: "B-1", Method: "metals", Capacity: 1}, []string{sample.ID})
	if !errors.Is(err, domain.ErrInvalidTransition) {
		t.Fatalf("err=%v", err)
	}
	var batches int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM test_batches WHERE code='B-1'`).Scan(&batches); err != nil {
		t.Fatal(err)
	}
	if batches != 0 {
		t.Fatalf("partial batch count=%d", batches)
	}
}

func TestBatchAndAssignmentRejectSkippedStates(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	repo := repository.NewPostgres(pool)
	batchID, err := repo.CreateBatch(ctx, repository.BatchInput{Code: "STATE-B", Method: "metals", Capacity: 1})
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.CompleteBatch(ctx, batchID, 1); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("batch err=%v", err)
	}
	operator := insertOperator(t, ctx, pool, "field_agent")
	svc := service.New(repo)
	now := time.Now().UTC()
	plan, err := svc.CreatePlan(ctx, service.RequestMeta{RequestID: "assignment"}, service.CreatePlanRequest{
		Code: "ASSIGN-STATE", Name: "Assignment", Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: operator,
		Sites: []repository.SiteInput{{Code: "A-1", Address: "A", RequiredSamples: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	assignment := repository.NewAssignment(plan.Plan.ID, plan.SiteIDs[0], operator, now, now.Add(time.Hour))
	if err := repo.CreateAssignment(ctx, assignment); err != nil {
		t.Fatal(err)
	}
	if err := repo.AdvanceAssignment(ctx, assignment.ID, "completed", 1); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("assignment err=%v", err)
	}
}

func TestSampleRejectsSiteFromAnotherPlan(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	operator := insertOperator(t, ctx, pool, "field_agent")
	svc := service.New(repository.NewPostgres(pool))
	now := time.Now().UTC()
	create := func(code string) service.CreatePlanResponse {
		plan, err := svc.CreatePlan(ctx, service.RequestMeta{RequestID: code}, service.CreatePlanRequest{
			Code: code, Name: code, Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: operator,
			Sites: []repository.SiteInput{{Code: code + "-SITE", Address: "A", RequiredSamples: 1}},
		})
		if err != nil {
			t.Fatal(err)
		}
		return plan
	}
	first := create("SITE-PLAN-A")
	second := create("SITE-PLAN-B")
	_, err := svc.CreateSample(ctx, service.RequestMeta{RequestID: "mismatch"}, repository.SampleInput{
		PlanID: first.Plan.ID, SiteID: second.SiteIDs[0], ExternalCode: "MISMATCH-01", ExpiresAt: now.Add(time.Hour),
	})
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("error=%v", err)
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM samples WHERE external_code='MISMATCH-01'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("mismatched sample persisted: %d", count)
	}
}

func TestExpiredSampleReconciliationWritesAudit(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	operator := insertOperator(t, ctx, pool, "field_agent")
	svc := service.New(repository.NewPostgres(pool))
	now := time.Now().UTC()
	plan, err := svc.CreatePlan(ctx, service.RequestMeta{RequestID: "expiry-plan"}, service.CreatePlanRequest{
		Code: "EXPIRY-PLAN", Name: "Expiry", Timezone: "UTC", StartsAt: now.Add(-time.Hour), EndsAt: now.Add(time.Hour), CreatedBy: operator,
		Sites: []repository.SiteInput{{Code: "EXPIRY-SITE", Address: "A", RequiredSamples: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var sampleID string
	if err := pool.QueryRow(ctx, `INSERT INTO samples(id,plan_id,site_id,external_code,status,expires_at,version) VALUES (gen_random_uuid(),$1,$2,'EXPIRED-01','planned',$3,1) RETURNING id`, plan.Plan.ID, plan.SiteIDs[0], now.Add(-time.Minute)).Scan(&sampleID); err != nil {
		t.Fatal(err)
	}
	result, err := svc.MarkExpiredSamples(ctx, now, 10)
	if err != nil {
		t.Fatal(err)
	}
	if result.Marked != 1 || result.Failed != 0 {
		t.Fatalf("result=%+v", result)
	}
	var status string
	var audits int
	if err := pool.QueryRow(ctx, `SELECT status FROM samples WHERE id=$1`, sampleID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_events WHERE object_id=$1 AND action='expire'`, sampleID).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if status != string(domain.SampleRejected) || audits != 1 {
		t.Fatalf("status=%s audits=%d", status, audits)
	}
}
