package repository

import (
	"context"
	"fmt"
	"time"

	"environment-sample-platform/internal/domain"
)

func (p *Postgres) OpenDispositionCount(ctx context.Context, planID string) (int, error) {
	var count int
	if err := p.pool.QueryRow(ctx, `SELECT count(*) FROM dispositions d JOIN samples s ON s.id=d.sample_id WHERE s.plan_id=$1 AND d.status IN ('open','in_progress')`, planID).Scan(&count); err != nil {
		return 0, fmt.Errorf("open disposition count: %w", err)
	}
	return count, nil
}

func (p *Postgres) ComplianceReport(ctx context.Context, planID string, now time.Time) (domain.ComplianceReport, error) {
	progress, err := p.PlanProgress(ctx, planID)
	if err != nil {
		return domain.ComplianceReport{}, err
	}
	expiring, err := p.ExpiringSamplesForPlan(ctx, planID, now.Add(48*time.Hour), 100)
	if err != nil {
		return domain.ComplianceReport{}, err
	}
	count, err := p.OpenDispositionCount(ctx, planID)
	if err != nil {
		return domain.ComplianceReport{}, err
	}
	return domain.ComplianceReport{PlanID: planID, GeneratedAt: now.UTC(), Progress: progress, Expiring: expiring, OpenDispositions: count}, nil
}
