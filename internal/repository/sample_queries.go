package repository

import (
	"context"
	"fmt"
	"time"

	"environment-sample-platform/internal/domain"
)

type SampleCounts struct {
	Planned   int
	Collected int
	Transit   int
	Received  int
	Testing   int
	Approved  int
	Rejected  int
	Disposed  int
}

func (p *Postgres) SampleCounts(ctx context.Context, planID string) (SampleCounts, error) {
	var counts SampleCounts
	err := p.pool.QueryRow(ctx, `SELECT count(*) FILTER (WHERE status='planned'),count(*) FILTER (WHERE status='collected'),count(*) FILTER (WHERE status='in_transit'),count(*) FILTER (WHERE status='received'),count(*) FILTER (WHERE status='testing'),count(*) FILTER (WHERE status='approved'),count(*) FILTER (WHERE status='rejected'),count(*) FILTER (WHERE status='disposed') FROM samples WHERE plan_id=$1`, planID).Scan(&counts.Planned, &counts.Collected, &counts.Transit, &counts.Received, &counts.Testing, &counts.Approved, &counts.Rejected, &counts.Disposed)
	if err != nil {
		return SampleCounts{}, fmt.Errorf("sample counts: %w", err)
	}
	return counts, nil
}

func (p *Postgres) ExpiringSamples(ctx context.Context, before time.Time, limit int) ([]domain.Sample, error) {
	return p.expiringSamples(ctx, "", before, limit)
}

func (p *Postgres) ExpiringSamplesForPlan(ctx context.Context, planID string, before time.Time, limit int) ([]domain.Sample, error) {
	return p.expiringSamples(ctx, planID, before, limit)
}

func (p *Postgres) expiringSamples(ctx context.Context, planID string, before time.Time, limit int) ([]domain.Sample, error) {
	if limit < 1 || limit > 1000 {
		limit = 100
	}
	query := `SELECT id,plan_id,site_id,external_code,status,collected_at,received_at,expires_at,version FROM samples WHERE status NOT IN ('approved','disposed') AND expires_at <= $1`
	args := []any{before, limit}
	if planID != "" {
		query += " AND plan_id=$3"
		args = append(args, planID)
	}
	query += " ORDER BY expires_at LIMIT $2"
	rows, err := p.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("expiring samples: %w", err)
	}
	defer rows.Close()
	items := make([]domain.Sample, 0)
	for rows.Next() {
		var sample domain.Sample
		if err := rows.Scan(&sample.ID, &sample.PlanID, &sample.SiteID, &sample.ExternalCode, &sample.Status, &sample.CollectedAt, &sample.ReceivedAt, &sample.ExpiresAt, &sample.Version); err != nil {
			return nil, fmt.Errorf("scan expiring sample: %w", err)
		}
		items = append(items, sample)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read expiring samples: %w", err)
	}
	return items, nil
}
