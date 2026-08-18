package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"environment-sample-platform/internal/db"
	"environment-sample-platform/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type Postgres struct {
	pool *db.Pool
}

func NewPostgres(pool *db.Pool) *Postgres { return &Postgres{pool: pool} }

func (p *Postgres) InTx(ctx context.Context, fn func(Repository) error) error {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	if err := fn(&transaction{tx: tx}); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	return nil
}

func (p *Postgres) Close() error { p.pool.Close(); return nil }

func (p *Postgres) CreatePlan(ctx context.Context, plan *domain.Plan) error {
	return createPlan(ctx, p.pool, plan)
}

func (p *Postgres) GetPlan(ctx context.Context, id string) (domain.Plan, error) {
	return getPlan(ctx, p.pool, id)
}

func (p *Postgres) AdvancePlan(ctx context.Context, id string, status domain.PlanStatus, version int64) error {
	return advancePlan(ctx, p.pool, id, status, version)
}

func (p *Postgres) CreateSite(ctx context.Context, in SiteInput) (string, error) {
	return createSite(ctx, p.pool, in)
}
func (p *Postgres) CreateSample(ctx context.Context, in SampleInput) (domain.Sample, error) {
	return createSample(ctx, p.pool, in)
}
func (p *Postgres) GetSample(ctx context.Context, id string) (domain.Sample, error) {
	return getSample(ctx, p.pool, id)
}
func (p *Postgres) MoveSample(ctx context.Context, id string, status domain.SampleStatus, version int64, now time.Time) error {
	return moveSample(ctx, p.pool, id, status, version, now)
}
func (p *Postgres) RecordCustody(ctx context.Context, in CustodyInput) error {
	return recordCustody(ctx, p.pool, in)
}
func (p *Postgres) CreateBatch(ctx context.Context, in BatchInput) (string, error) {
	return createBatch(ctx, p.pool, in)
}
func (p *Postgres) AttachSamples(ctx context.Context, batchID string, sampleIDs []string) error {
	return attachSamples(ctx, p.pool, batchID, sampleIDs)
}
func (p *Postgres) CreateResult(ctx context.Context, in ResultInput) (string, error) {
	return createResult(ctx, p.pool, in)
}
func (p *Postgres) ApproveResult(ctx context.Context, id string, accepted bool, version int64, now time.Time) error {
	return approveResult(ctx, p.pool, id, accepted, version, now)
}
func (p *Postgres) CreateDisposition(ctx context.Context, in DispositionInput) (string, error) {
	return createDisposition(ctx, p.pool, in)
}
func (p *Postgres) ListSamples(ctx context.Context, offset, limit int, planID string, status domain.SampleStatus) (Page, error) {
	return listSamples(ctx, p.pool, offset, limit, planID, status)
}
func (p *Postgres) DueDispositions(ctx context.Context, before time.Time, limit int) ([]DispositionInput, error) {
	return dueDispositions(ctx, p.pool, before, limit)
}
func (p *Postgres) WriteAudit(ctx context.Context, in AuditInput) error {
	return writeAudit(ctx, p.pool, in)
}

type transaction struct{ tx pgx.Tx }

func (t *transaction) InTx(_ context.Context, _ func(Repository) error) error {
	return errors.New("nested transaction")
}
func (t *transaction) Close() error { return nil }
func (t *transaction) CreatePlan(ctx context.Context, p *domain.Plan) error {
	return createPlan(ctx, t.tx, p)
}
func (t *transaction) GetPlan(ctx context.Context, id string) (domain.Plan, error) {
	return getPlan(ctx, t.tx, id)
}
func (t *transaction) AdvancePlan(ctx context.Context, id string, s domain.PlanStatus, v int64) error {
	return advancePlan(ctx, t.tx, id, s, v)
}
func (t *transaction) CreateSite(ctx context.Context, in SiteInput) (string, error) {
	return createSite(ctx, t.tx, in)
}
func (t *transaction) CreateSample(ctx context.Context, in SampleInput) (domain.Sample, error) {
	return createSample(ctx, t.tx, in)
}
func (t *transaction) GetSample(ctx context.Context, id string) (domain.Sample, error) {
	return getSample(ctx, t.tx, id)
}
func (t *transaction) MoveSample(ctx context.Context, id string, s domain.SampleStatus, v int64, now time.Time) error {
	return moveSample(ctx, t.tx, id, s, v, now)
}
func (t *transaction) RecordCustody(ctx context.Context, in CustodyInput) error {
	return recordCustody(ctx, t.tx, in)
}
func (t *transaction) CreateBatch(ctx context.Context, in BatchInput) (string, error) {
	return createBatch(ctx, t.tx, in)
}
func (t *transaction) AttachSamples(ctx context.Context, id string, ids []string) error {
	return attachSamples(ctx, t.tx, id, ids)
}
func (t *transaction) CreateResult(ctx context.Context, in ResultInput) (string, error) {
	return createResult(ctx, t.tx, in)
}
func (t *transaction) ApproveResult(ctx context.Context, id string, accepted bool, v int64, now time.Time) error {
	return approveResult(ctx, t.tx, id, accepted, v, now)
}
func (t *transaction) CreateDisposition(ctx context.Context, in DispositionInput) (string, error) {
	return createDisposition(ctx, t.tx, in)
}
func (t *transaction) ListSamples(ctx context.Context, offset, limit int, planID string, status domain.SampleStatus) (Page, error) {
	return listSamples(ctx, t.tx, offset, limit, planID, status)
}
func (t *transaction) DueDispositions(ctx context.Context, before time.Time, limit int) ([]DispositionInput, error) {
	return dueDispositions(ctx, t.tx, before, limit)
}
func (t *transaction) WriteAudit(ctx context.Context, in AuditInput) error {
	return writeAudit(ctx, t.tx, in)
}

type sqler interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

func createPlan(ctx context.Context, q sqler, plan *domain.Plan) error {
	_, err := q.Exec(ctx, `INSERT INTO sampling_plans(id,code,name,status,timezone,starts_at,ends_at,version,created_by) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`, plan.ID, plan.Code, plan.Name, plan.Status, plan.Timezone, plan.StartsAt, plan.EndsAt, plan.Version, plan.CreatedBy)
	return wrapWrite(err)
}

func getPlan(ctx context.Context, q sqler, id string) (domain.Plan, error) {
	var p domain.Plan
	err := q.QueryRow(ctx, `SELECT id,code,name,status,timezone,starts_at,ends_at,version,created_by FROM sampling_plans WHERE id=$1`, id).Scan(&p.ID, &p.Code, &p.Name, &p.Status, &p.Timezone, &p.StartsAt, &p.EndsAt, &p.Version, &p.CreatedBy)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Plan{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Plan{}, fmt.Errorf("get plan: %w", err)
	}
	return p, nil
}

func advancePlan(ctx context.Context, q sqler, id string, status domain.PlanStatus, version int64) error {
	result, err := q.Exec(ctx, `UPDATE sampling_plans SET status=$1,version=version+1 WHERE id=$2 AND version=$3`, status, id, version)
	if err != nil {
		return fmt.Errorf("advance plan: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrConflict
	}
	return nil
}

func createSite(ctx context.Context, q sqler, in SiteInput) (string, error) {
	id := uuid.NewString()
	_, err := q.Exec(ctx, `INSERT INTO sampling_sites(id,plan_id,code,address,required_samples) VALUES ($1,$2,$3,$4,$5)`, id, in.PlanID, in.Code, in.Address, in.RequiredSamples)
	return wrapID(err, id)
}

func createSample(ctx context.Context, q sqler, in SampleInput) (domain.Sample, error) {
	s := domain.Sample{ID: uuid.NewString(), PlanID: in.PlanID, SiteID: in.SiteID, ExternalCode: in.ExternalCode, Status: domain.SamplePlanned, ExpiresAt: in.ExpiresAt, Version: 1}
	_, err := q.Exec(ctx, `INSERT INTO samples(id,plan_id,site_id,external_code,status,expires_at,version) VALUES ($1,$2,$3,$4,$5,$6,$7)`, s.ID, s.PlanID, s.SiteID, s.ExternalCode, s.Status, s.ExpiresAt, s.Version)
	return wrapSample(err, s)
}

func getSample(ctx context.Context, q sqler, id string) (domain.Sample, error) {
	var s domain.Sample
	err := q.QueryRow(ctx, `SELECT id,plan_id,site_id,external_code,status,collected_at,received_at,expires_at,version FROM samples WHERE id=$1`, id).Scan(&s.ID, &s.PlanID, &s.SiteID, &s.ExternalCode, &s.Status, &s.CollectedAt, &s.ReceivedAt, &s.ExpiresAt, &s.Version)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Sample{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Sample{}, fmt.Errorf("get sample: %w", err)
	}
	return s, nil
}

func moveSample(ctx context.Context, q sqler, id string, status domain.SampleStatus, version int64, now time.Time) error {
	if status == domain.SampleCollected {
		result, err := q.Exec(ctx, `WITH eligible_site AS (
			SELECT id FROM sampling_sites WHERE id=(SELECT site_id FROM samples WHERE id=$3) AND collected_samples < required_samples FOR UPDATE
		), updated AS (
			UPDATE samples SET status=$1,version=version+1,collected_at=$2 WHERE id=$3 AND version=$4 AND EXISTS (SELECT 1 FROM eligible_site) RETURNING site_id
		)
		UPDATE sampling_sites SET collected_samples=collected_samples+1 WHERE id IN (SELECT site_id FROM updated)`, status, now, id, version)
		if err != nil {
			return fmt.Errorf("collect sample: %w", err)
		}
		if result.RowsAffected() != 1 {
			return domain.ErrConflict
		}
		return nil
	}
	result, err := q.Exec(ctx, `UPDATE samples SET status=$1,version=version+1,collected_at=CASE WHEN $1='collected' THEN $2 ELSE collected_at END,received_at=CASE WHEN $1='received' THEN $2 ELSE received_at END WHERE id=$3 AND version=$4`, status, now, id, version)
	if err != nil {
		return fmt.Errorf("move sample: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrConflict
	}
	return nil
}

func recordCustody(ctx context.Context, q sqler, in CustodyInput) error {
	_, err := q.Exec(ctx, `INSERT INTO custody_events(id,sample_id,from_operator,to_operator,location,recorded_at,note) VALUES ($1,$2,$3,$4,$5,$6,$7)`, uuid.NewString(), in.SampleID, in.From, in.To, in.Location, in.RecordedAt, in.Note)
	return wrapWrite(err)
}

func createBatch(ctx context.Context, q sqler, in BatchInput) (string, error) {
	id := uuid.NewString()
	_, err := q.Exec(ctx, `INSERT INTO test_batches(id,code,status,method,capacity) VALUES ($1,$2,'planned',$3,$4)`, id, in.Code, in.Method, in.Capacity)
	return wrapID(err, id)
}

func attachSamples(ctx context.Context, q sqler, batchID string, sampleIDs []string) error {
	for _, sampleID := range sampleIDs {
		if _, err := q.Exec(ctx, `INSERT INTO test_batch_samples(batch_id,sample_id) VALUES ($1,$2)`, batchID, sampleID); err != nil {
			return wrapWrite(err)
		}
		result, err := q.Exec(ctx, `UPDATE samples SET status='testing',version=version+1 WHERE id=$1 AND status='received' AND expires_at >= now()`, sampleID)
		if err != nil {
			return wrapWrite(err)
		}
		if result.RowsAffected() != 1 {
			return fmt.Errorf("sample %s is not eligible for testing: %w", sampleID, domain.ErrInvalidTransition)
		}
	}
	return nil
}

func createResult(ctx context.Context, q sqler, in ResultInput) (string, error) {
	id := uuid.NewString()
	_, err := q.Exec(ctx, `INSERT INTO test_results(id,sample_id,batch_id,analyst_id,status,value,unit,limit_value,measured_at) VALUES ($1,$2,$3,$4,'pending',$5,$6,$7,$8)`, id, in.SampleID, in.BatchID, in.AnalystID, in.Value, in.Unit, in.LimitValue, in.MeasuredAt)
	return wrapID(err, id)
}

func approveResult(ctx context.Context, q sqler, id string, accepted bool, version int64, now time.Time) error {
	status := domain.ResultApproved
	if !accepted {
		status = domain.ResultRejected
	}
	result, err := q.Exec(ctx, `UPDATE test_results SET status=$1,reviewed_at=$2,version=version+1 WHERE id=$3 AND status='pending' AND version=$4`, status, now, id, version)
	if err != nil {
		return fmt.Errorf("approve result: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrConflict
	}
	return nil
}

func createDisposition(ctx context.Context, q sqler, in DispositionInput) (string, error) {
	id := uuid.NewString()
	_, err := q.Exec(ctx, `INSERT INTO dispositions(id,sample_id,kind,status,reason,due_at) VALUES ($1,$2,$3,'open',$4,$5)`, id, in.SampleID, in.Kind, in.Reason, in.DueAt)
	return wrapID(err, id)
}

func listSamples(ctx context.Context, q sqler, offset, limit int, planID string, status domain.SampleStatus) (Page, error) {
	page := Page{Offset: offset, Limit: limit, Items: make([]domain.Sample, 0)}
	args := []any{limit, offset}
	where := "WHERE TRUE"
	if planID != "" {
		args = append(args, planID)
		where += fmt.Sprintf(" AND plan_id=$%d", len(args))
	}
	if status != "" {
		args = append(args, status)
		where += fmt.Sprintf(" AND status=$%d", len(args))
	}
	query := fmt.Sprintf(`SELECT id,plan_id,site_id,external_code,status,collected_at,received_at,expires_at,version FROM samples %s ORDER BY created_at DESC LIMIT $1 OFFSET $2`, where)
	rows, err := q.Query(ctx, query, args...)
	if err != nil {
		return Page{}, fmt.Errorf("list samples: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var s domain.Sample
		if err := rows.Scan(&s.ID, &s.PlanID, &s.SiteID, &s.ExternalCode, &s.Status, &s.CollectedAt, &s.ReceivedAt, &s.ExpiresAt, &s.Version); err != nil {
			return Page{}, fmt.Errorf("scan sample: %w", err)
		}
		page.Items = append(page.Items, s)
	}
	if err := rows.Err(); err != nil {
		return Page{}, fmt.Errorf("list sample rows: %w", err)
	}
	countWhere := "WHERE TRUE"
	countArgs := make([]any, 0, len(args)-2)
	if planID != "" {
		countArgs = append(countArgs, planID)
		countWhere += fmt.Sprintf(" AND plan_id=$%d", len(countArgs))
	}
	if status != "" {
		countArgs = append(countArgs, status)
		countWhere += fmt.Sprintf(" AND status=$%d", len(countArgs))
	}
	countQuery := fmt.Sprintf("SELECT count(*) FROM samples %s", countWhere)
	if err := q.QueryRow(ctx, countQuery, countArgs...).Scan(&page.Total); err != nil {
		return Page{}, fmt.Errorf("count samples: %w", err)
	}
	return page, nil
}

func dueDispositions(ctx context.Context, q sqler, before time.Time, limit int) ([]DispositionInput, error) {
	rows, err := q.Query(ctx, `SELECT sample_id,kind,reason,due_at FROM dispositions WHERE status IN ('open','in_progress') AND due_at <= $1 ORDER BY due_at LIMIT $2`, before, limit)
	if err != nil {
		return nil, fmt.Errorf("due dispositions: %w", err)
	}
	defer rows.Close()
	out := make([]DispositionInput, 0)
	for rows.Next() {
		var item DispositionInput
		if err := rows.Scan(&item.SampleID, &item.Kind, &item.Reason, &item.DueAt); err != nil {
			return nil, fmt.Errorf("scan disposition: %w", err)
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func writeAudit(ctx context.Context, q sqler, in AuditInput) error {
	detail := in.Detail
	if len(detail) == 0 {
		detail = []byte(`{}`)
	}
	if !json.Valid(detail) {
		return fmt.Errorf("invalid audit detail: %w", domain.ErrConflict)
	}
	_, err := q.Exec(ctx, `INSERT INTO audit_events(id,request_id,operator_id,object_type,object_id,action,outcome,detail) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`, uuid.NewString(), in.RequestID, in.OperatorID, in.ObjectType, in.ObjectID, in.Action, in.Outcome, detail)
	return wrapWrite(err)
}

func wrapWrite(err error) error {
	if err == nil {
		return nil
	}
	var postgresError *pgconn.PgError
	if errors.As(err, &postgresError) {
		switch postgresError.Code {
		case "22003", "22P02", "23502", "23503", "23505", "23514":
			return fmt.Errorf("repository write: %w: %w", err, domain.ErrConflict)
		}
	}
	return fmt.Errorf("repository write: %w", err)
}
func wrapID(err error, id string) (string, error) {
	if err != nil {
		return "", wrapWrite(err)
	}
	return id, nil
}
func wrapSample(err error, s domain.Sample) (domain.Sample, error) {
	if err != nil {
		return domain.Sample{}, wrapWrite(err)
	}
	return s, nil
}
