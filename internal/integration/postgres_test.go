package integration

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"environment-sample-platform/internal/db"
	"environment-sample-platform/internal/domain"
	"environment-sample-platform/internal/repository"
	"environment-sample-platform/internal/service"
	"github.com/google/uuid"
)

func openDatabase(t *testing.T) (*db.Pool, context.Context) {
	t.Helper()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL is required for PostgreSQL integration tests")
	}
	ctx := context.Background()
	pool, err := db.Open(ctx, url, 5, 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(ctx, pool); err != nil {
		pool.Close()
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `TRUNCATE TABLE audit_events, dispositions, test_results, test_batch_samples, test_batches, custody_events, samples, sampling_sites, sampling_plans, operators, idempotency_keys CASCADE`); err != nil {
		pool.Close()
		t.Fatal(err)
	}
	return pool, ctx
}

func insertOperator(t *testing.T, ctx context.Context, pool *db.Pool, role string) string {
	t.Helper()
	id := uuid.NewString()
	if _, err := pool.Exec(ctx, `INSERT INTO operators(id,name,role) VALUES ($1,$2,$3)`, id, "Test Operator", role); err != nil {
		t.Fatal(err)
	}
	return id
}

func createWorkflow(t *testing.T, ctx context.Context, svc *service.Service, operator string) (service.CreatePlanResponse, domain.Sample) {
	t.Helper()
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	svc.WithClock(func() time.Time { return now })
	plan, err := svc.CreatePlan(ctx, service.RequestMeta{RequestID: "req-create"}, service.CreatePlanRequest{
		Code: "PLAN-001", Name: "North river survey", Timezone: "Asia/Shanghai", StartsAt: now, EndsAt: now.Add(24 * time.Hour), CreatedBy: operator,
		Sites: []repository.SiteInput{{Code: "N-01", Address: "North gate", RequiredSamples: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.SchedulePlan(ctx, service.RequestMeta{RequestID: "req-schedule"}, plan.Plan.ID, 1); err != nil {
		t.Fatal(err)
	}
	if err := svc.StartCollection(ctx, service.RequestMeta{RequestID: "req-collect"}, plan.Plan.ID, 2); err != nil {
		t.Fatal(err)
	}
	sample, err := svc.CreateSample(ctx, service.RequestMeta{RequestID: "req-sample"}, repository.SampleInput{PlanID: plan.Plan.ID, SiteID: plan.SiteIDs[0], ExternalCode: "S-001", ExpiresAt: now.Add(12 * time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.CollectSample(ctx, service.RequestMeta{RequestID: "req-collect-sample"}, sample.ID, 1); err != nil {
		t.Fatal(err)
	}
	if err := svc.HandoffSample(ctx, service.RequestMeta{RequestID: "req-handoff"}, repository.CustodyInput{SampleID: sample.ID, To: operator, Location: "North gate", RecordedAt: now}, 2); err != nil {
		t.Fatal(err)
	}
	if err := svc.ReceiveSample(ctx, service.RequestMeta{RequestID: "req-receive"}, repository.CustodyInput{SampleID: sample.ID, To: operator, Location: "Laboratory", RecordedAt: now}, 3); err != nil {
		t.Fatal(err)
	}
	page, err := svc.ListSamples(ctx, 0, 10, plan.Plan.ID, domain.SampleReceived)
	if err != nil || len(page.Items) != 1 {
		t.Fatalf("sample listing = %+v, %v", page, err)
	}
	return plan, page.Items[0]
}

func TestSampleWorkflowPersistsAcrossOperations(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	operator := insertOperator(t, ctx, pool, "field_agent")
	svc := service.New(repository.NewPostgres(pool))
	plan, sample := createWorkflow(t, ctx, svc, operator)
	if plan.Plan.Status != domain.PlanDraft {
		t.Fatalf("created plan status = %s", plan.Plan.Status)
	}
	if sample.Status != domain.SampleReceived {
		t.Fatalf("sample status = %s", sample.Status)
	}
	if sample.Version != 4 {
		t.Fatalf("sample version = %d", sample.Version)
	}
	var auditCount int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_events WHERE object_id=$1`, sample.ID).Scan(&auditCount); err != nil {
		t.Fatal(err)
	}
	if auditCount != 4 {
		t.Fatalf("audit count = %d, want 4", auditCount)
	}
}

func TestPlanCreationRollsBackWhenASecondSiteViolatesConstraint(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	operator := insertOperator(t, ctx, pool, "supervisor")
	svc := service.New(repository.NewPostgres(pool))
	now := time.Now().UTC()
	_, err := svc.CreatePlan(ctx, service.RequestMeta{RequestID: "req-rollback"}, service.CreatePlanRequest{
		Code: "PLAN-ROLLBACK", Name: "Rollback test", Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: operator,
		Sites: []repository.SiteInput{{Code: "GOOD", Address: "A", RequiredSamples: 1}, {Code: "BAD", Address: "B", RequiredSamples: 0}},
	})
	if err == nil {
		t.Fatal("invalid second site was accepted")
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM sampling_plans WHERE code='PLAN-ROLLBACK'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("plan survived rollback: %d", count)
	}
}

func TestConcurrentSampleTransitionAllowsOnlyOneVersionWinner(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	operator := insertOperator(t, ctx, pool, "field_agent")
	svc := service.New(repository.NewPostgres(pool))
	repo := repository.NewPostgres(pool)
	plan, sample := createWorkflow(t, ctx, svc, operator)
	_ = plan
	// The workflow leaves the sample at received/version 4. Two workers race to start testing.
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results <- repo.MoveSample(ctx, sample.ID, domain.SampleTesting, 4, time.Now().UTC())
		}()
	}
	wg.Wait()
	close(results)
	var success, conflict int
	for err := range results {
		if err == nil {
			success++
		} else if errors.Is(err, domain.ErrConflict) {
			conflict++
		}
	}
	if success != 1 || conflict != 1 {
		t.Fatalf("success=%d conflict=%d", success, conflict)
	}
}

func TestMigrationAndStateSurviveDatabaseReopen(t *testing.T) {
	pool, ctx := openDatabase(t)
	operator := insertOperator(t, ctx, pool, "field_agent")
	svc := service.New(repository.NewPostgres(pool))
	_, sample := createWorkflow(t, ctx, svc, operator)
	pool.Close()
	url := os.Getenv("DATABASE_URL")
	reopened, err := db.Open(ctx, url, 5, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	loaded, err := repository.NewPostgres(reopened).GetSample(ctx, sample.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.ExternalCode != "S-001" || loaded.Status != domain.SampleReceived {
		t.Fatalf("reopened sample = %+v", loaded)
	}
}
