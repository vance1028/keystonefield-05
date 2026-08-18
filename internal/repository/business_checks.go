package repository

import (
	"context"
	"fmt"

	"environment-sample-platform/internal/domain"
	"github.com/jackc/pgx/v5"
)

func (p *Postgres) ValidatePlanSite(ctx context.Context, planID, siteID string) error {
	return validatePlanSite(ctx, p.pool, planID, siteID)
}

func (t *transaction) ValidatePlanSite(ctx context.Context, planID, siteID string) error {
	return validatePlanSite(ctx, t.tx, planID, siteID)
}

func validatePlanSite(ctx context.Context, q sqler, planID, siteID string) error {
	var exists bool
	if err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM sampling_sites WHERE id=$1 AND plan_id=$2)`, siteID, planID).Scan(&exists); err != nil {
		return fmt.Errorf("validate plan site: %w", err)
	}
	if !exists {
		return fmt.Errorf("site does not belong to plan: %w", domain.ErrConflict)
	}
	return nil
}

func (p *Postgres) ValidateResultTarget(ctx context.Context, sampleID, batchID string) error {
	return validateResultTarget(ctx, p.pool, sampleID, batchID)
}

func (t *transaction) ValidateResultTarget(ctx context.Context, sampleID, batchID string) error {
	return validateResultTarget(ctx, t.tx, sampleID, batchID)
}

func validateResultTarget(ctx context.Context, q sqler, sampleID, batchID string) error {
	var sampleStatus, batchStatus string
	err := q.QueryRow(ctx, `SELECT s.status,b.status FROM test_batch_samples bs JOIN samples s ON s.id=bs.sample_id JOIN test_batches b ON b.id=bs.batch_id WHERE bs.sample_id=$1 AND bs.batch_id=$2`, sampleID, batchID).Scan(&sampleStatus, &batchStatus)
	if err == pgx.ErrNoRows {
		return fmt.Errorf("sample is not attached to batch: %w", domain.ErrConflict)
	}
	if err != nil {
		return fmt.Errorf("validate result target: %w", err)
	}
	if sampleStatus != string(domain.SampleTesting) || batchStatus != string(domain.BatchRunning) {
		return fmt.Errorf("sample and batch are not ready for result: %w", domain.ErrInvalidTransition)
	}
	return nil
}

func (p *Postgres) ResultSampleID(ctx context.Context, resultID string) (string, error) {
	return resultSampleID(ctx, p.pool, resultID)
}

func (t *transaction) ResultSampleID(ctx context.Context, resultID string) (string, error) {
	return resultSampleID(ctx, t.tx, resultID)
}

func resultSampleID(ctx context.Context, q sqler, resultID string) (string, error) {
	var sampleID string
	if err := q.QueryRow(ctx, `SELECT sample_id FROM test_results WHERE id=$1`, resultID).Scan(&sampleID); err == pgx.ErrNoRows {
		return "", domain.ErrNotFound
	} else if err != nil {
		return "", fmt.Errorf("get result sample: %w", err)
	}
	return sampleID, nil
}
