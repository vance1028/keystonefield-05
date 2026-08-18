package worker

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"environment-sample-platform/internal/service"
)

type DispositionWorker struct {
	service  *service.Service
	interval time.Duration
	log      *slog.Logger
}

func NewDispositionWorker(svc *service.Service, interval time.Duration, logger *slog.Logger) *DispositionWorker {
	if interval <= 0 {
		interval = time.Minute
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &DispositionWorker{service: svc, interval: interval, log: logger}
}

func (w *DispositionWorker) Run(ctx context.Context) error {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		if w.service == nil {
			return fmt.Errorf("disposition service is nil")
		}
		if err := w.reconcile(ctx); err != nil && ctx.Err() == nil {
			w.log.Error("disposition reconciliation failed", "error", err)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func (w *DispositionWorker) reconcile(ctx context.Context) error {
	items, err := w.service.DueDispositions(ctx, time.Now().UTC(), 100)
	if err != nil {
		return err
	}
	for _, item := range items {
		w.log.Warn("disposition is due", "sample_id", item.SampleID, "kind", item.Kind, "due_at", item.DueAt)
	}
	return nil
}
