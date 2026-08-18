package integration

import (
	"testing"

	"environment-sample-platform/internal/domain"
	"environment-sample-platform/internal/repository"
	"environment-sample-platform/internal/service"
	"github.com/google/uuid"
)

func TestOperatorCreationRollsBackWhenAuditWriteFails(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	svc := service.New(repository.NewPostgres(pool))
	missingOperator := uuid.NewString()
	_, err := svc.RegisterOperator(ctx, service.RequestMeta{RequestID: "rollback", OperatorID: &missingOperator}, "Rollback Operator", domain.RoleSupervisor)
	if err == nil {
		t.Fatal("operator creation succeeded despite rejected audit event")
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM operators WHERE name='Rollback Operator'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("operator survived audit rollback: %d", count)
	}
}

func TestBatchTransitionRollsBackWhenAuditWriteFails(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	repo := repository.NewPostgres(pool)
	batchID, err := repo.CreateBatch(ctx, repository.BatchInput{Code: "ROLLBACK-BATCH", Method: "metals", Capacity: 1})
	if err != nil {
		t.Fatal(err)
	}
	missingOperator := uuid.NewString()
	err = service.New(repo).StartBatch(ctx, service.RequestMeta{RequestID: "rollback", OperatorID: &missingOperator}, batchID, 1)
	if err == nil {
		t.Fatal("batch transition succeeded despite rejected audit event")
	}
	var status string
	var version int64
	if err := pool.QueryRow(ctx, `SELECT status,version FROM test_batches WHERE id=$1`, batchID).Scan(&status, &version); err != nil {
		t.Fatal(err)
	}
	if status != string(domain.BatchPlanned) || version != 1 {
		t.Fatalf("batch survived audit rollback: status=%s version=%d", status, version)
	}
}
