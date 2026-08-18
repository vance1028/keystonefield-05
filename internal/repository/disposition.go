package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"environment-sample-platform/internal/domain"
	"github.com/jackc/pgx/v5"
)

func (p *Postgres) CloseDisposition(ctx context.Context, id string, now time.Time) error {
	return closeDisposition(ctx, p.pool, id, now)
}
func (t *transaction) CloseDisposition(ctx context.Context, id string, now time.Time) error {
	return closeDisposition(ctx, t.tx, id, now)
}

func (p *Postgres) GetDisposition(ctx context.Context, id string) (domain.Disposition, error) {
	var d domain.Disposition
	err := p.pool.QueryRow(ctx, `SELECT id,sample_id,kind,status,reason,due_at,closed_at FROM dispositions WHERE id=$1`, id).Scan(&d.ID, &d.SampleID, &d.Kind, &d.Status, &d.Reason, &d.DueAt, &d.ClosedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Disposition{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Disposition{}, fmt.Errorf("get disposition: %w", err)
	}
	return d, nil
}

func closeDisposition(ctx context.Context, q sqler, id string, now time.Time) error {
	result, err := q.Exec(ctx, `UPDATE dispositions SET status='closed',closed_at=$1 WHERE id=$2 AND status IN ('open','in_progress')`, now, id)
	if err != nil {
		return fmt.Errorf("close disposition: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrConflict
	}
	return nil
}

func (p *Postgres) MarkDispositionInProgress(ctx context.Context, id string) error {
	return markDispositionInProgress(ctx, p.pool, id)
}

func (t *transaction) MarkDispositionInProgress(ctx context.Context, id string) error {
	return markDispositionInProgress(ctx, t.tx, id)
}

func markDispositionInProgress(ctx context.Context, q sqler, id string) error {
	result, err := q.Exec(ctx, `UPDATE dispositions SET status='in_progress' WHERE id=$1 AND status='open'`, id)
	if err != nil {
		return fmt.Errorf("mark disposition in progress: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrConflict
	}
	return nil
}
