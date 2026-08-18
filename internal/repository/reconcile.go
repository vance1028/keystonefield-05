package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type ReconcileResult struct {
	Scanned int
	Marked  int
	Failed  int
}

func (p *Postgres) MarkExpiredSamples(ctx context.Context, now time.Time, limit int) (ReconcileResult, error) {
	if limit < 1 || limit > 500 {
		limit = 100
	}
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return ReconcileResult{}, fmt.Errorf("begin expired sample reconciliation: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	rows, err := tx.Query(ctx, `SELECT id FROM samples WHERE status IN ('planned','collected','in_transit','received','testing') AND expires_at < $1 ORDER BY expires_at LIMIT $2 FOR UPDATE SKIP LOCKED`, now, limit)
	if err != nil {
		return ReconcileResult{}, fmt.Errorf("select expired samples: %w", err)
	}
	defer rows.Close()
	ids := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return ReconcileResult{}, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return ReconcileResult{}, err
	}
	rows.Close()
	result := ReconcileResult{Scanned: len(ids)}
	for _, id := range ids {
		updated, err := tx.Exec(ctx, `UPDATE samples SET status='rejected',version=version+1 WHERE id=$1 AND status IN ('planned','collected','in_transit','received','testing')`, id)
		if err != nil {
			return ReconcileResult{}, fmt.Errorf("mark sample %s expired: %w", id, err)
		}
		if updated.RowsAffected() != 1 {
			result.Failed++
			continue
		}
		if _, err := tx.Exec(ctx, `INSERT INTO audit_events(id,request_id,object_type,object_id,action,outcome,detail) VALUES ($1,$2,'sample',$3,'expire','success','{}'::jsonb)`, uuid.NewString(), "worker:sample-expiration", id); err != nil {
			return ReconcileResult{}, fmt.Errorf("audit expired sample %s: %w", id, err)
		}
		result.Marked++
	}
	if err := tx.Commit(ctx); err != nil {
		return ReconcileResult{}, fmt.Errorf("commit expired sample reconciliation: %w", err)
	}
	return result, nil
}
