package repository

import (
	"context"
	"fmt"

	"environment-sample-platform/internal/domain"
)

func (p *Postgres) StartBatch(ctx context.Context, id string, version int64) error {
	return changeBatch(ctx, p.pool, id, domain.BatchRunning, version)
}
func (p *Postgres) CompleteBatch(ctx context.Context, id string, version int64) error {
	return changeBatch(ctx, p.pool, id, domain.BatchCompleted, version)
}
func (p *Postgres) CancelBatch(ctx context.Context, id string, version int64) error {
	return changeBatch(ctx, p.pool, id, domain.BatchCancelled, version)
}
func (t *transaction) StartBatch(ctx context.Context, id string, version int64) error {
	return changeBatch(ctx, t.tx, id, domain.BatchRunning, version)
}
func (t *transaction) CompleteBatch(ctx context.Context, id string, version int64) error {
	return changeBatch(ctx, t.tx, id, domain.BatchCompleted, version)
}
func (t *transaction) CancelBatch(ctx context.Context, id string, version int64) error {
	return changeBatch(ctx, t.tx, id, domain.BatchCancelled, version)
}

func changeBatch(ctx context.Context, q sqler, id string, status domain.BatchStatus, version int64) error {
	if status == domain.BatchCancelled {
		var changed int
		err := q.QueryRow(ctx, `WITH changed AS (
			UPDATE test_batches SET status='cancelled',version=version+1,completed_at=now()
			WHERE id=$1 AND version=$2 AND status IN ('planned','running')
			AND NOT EXISTS (SELECT 1 FROM test_results WHERE batch_id=$1)
			RETURNING id
		), restored AS (
			UPDATE samples s SET status='received',version=version+1
			FROM test_batch_samples bs, changed
			WHERE bs.batch_id=changed.id AND s.id=bs.sample_id AND s.status='testing'
			RETURNING s.id
		)
		SELECT count(*) FROM changed`, id, version).Scan(&changed)
		if err != nil {
			return fmt.Errorf("cancel batch: %w", err)
		}
		if changed != 1 {
			return domain.ErrConflict
		}
		return nil
	}
	allowedFrom := []string{}
	switch status {
	case domain.BatchRunning:
		allowedFrom = []string{string(domain.BatchPlanned)}
	case domain.BatchCompleted:
		allowedFrom = []string{string(domain.BatchRunning)}
	default:
		return domain.ErrInvalidTransition
	}
	result, err := q.Exec(ctx, `UPDATE test_batches SET status=$1,version=version+1,started_at=CASE WHEN $1='running' THEN now() ELSE started_at END,completed_at=CASE WHEN $1='completed' THEN now() ELSE completed_at END
		WHERE id=$2 AND version=$3 AND status=ANY($4)
		AND ($1 <> 'completed' OR NOT EXISTS (
			SELECT 1 FROM test_batch_samples bs
			LEFT JOIN test_results r ON r.batch_id=bs.batch_id AND r.sample_id=bs.sample_id
			WHERE bs.batch_id=$2 AND (r.id IS NULL OR r.status='pending')
		))`, status, id, version, allowedFrom)
	if err != nil {
		return fmt.Errorf("change batch: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrConflict
	}
	return nil
}
