package worker

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"environment-sample-platform/internal/domain"
)

type SampleExpiryRepository interface {
	ExpiringSamples(context.Context, time.Time, int) ([]domain.Sample, error)
}

type SampleExpiryReconciler struct {
	repo    SampleExpiryRepository
	log     *slog.Logger
	metrics *Metrics
}

func NewSampleExpiryReconciler(repo SampleExpiryRepository, logger *slog.Logger, metrics *Metrics) *SampleExpiryReconciler {
	if logger == nil {
		logger = slog.Default()
	}
	if metrics == nil {
		metrics = &Metrics{}
	}
	return &SampleExpiryReconciler{repo: repo, log: logger, metrics: metrics}
}

func (r *SampleExpiryReconciler) Reconcile(ctx context.Context, now time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if r.repo == nil {
		return fmt.Errorf("sample expiry repository is nil")
	}
	r.metrics.RecordRun()
	items, err := r.repo.ExpiringSamples(ctx, now, 100)
	if err != nil {
		r.metrics.RecordFailure()
		return err
	}
	r.metrics.RecordDue(len(items))
	for _, item := range items {
		r.log.Warn("sample is near expiry", "sample_id", item.ID, "external_code", item.ExternalCode, "expires_at", item.ExpiresAt)
	}
	return nil
}
