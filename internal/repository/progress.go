package repository

import (
	"context"
	"fmt"

	"environment-sample-platform/internal/domain"
)

func (p *Postgres) PlanProgress(ctx context.Context, planID string) (domain.PlanProgress, error) {
	return planProgress(ctx, p.pool, planID)
}

func planProgress(ctx context.Context, q sqler, planID string) (domain.PlanProgress, error) {
	var progress domain.PlanProgress
	progress.PlanID = planID
	err := q.QueryRow(ctx, `SELECT
		(SELECT count(*) FROM sampling_sites WHERE plan_id=$1),
		COALESCE((SELECT sum(required_samples) FROM sampling_sites WHERE plan_id=$1),0),
		count(*) FILTER (WHERE status='collected'),
		count(*) FILTER (WHERE status='received'),
		count(*) FILTER (WHERE status='testing'),
		count(*) FILTER (WHERE status='approved'),
		count(*) FILTER (WHERE status='rejected'),
		count(*) FILTER (WHERE status='disposed')
		FROM samples WHERE plan_id=$1`, planID).Scan(&progress.Sites, &progress.Required, &progress.Collected, &progress.Received, &progress.Testing, &progress.Approved, &progress.Rejected, &progress.Disposed)
	if err != nil {
		return domain.PlanProgress{}, fmt.Errorf("plan progress: %w", err)
	}
	return progress, nil
}
