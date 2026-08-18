package worker

import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

type BatchJob struct {
	ID          string
	Attempts    int
	MaxAttempts int
}
type BatchExecutor interface {
	Execute(context.Context, BatchJob) error
}

type BatchProcessor struct {
	executor BatchExecutor
	policy   RetryPolicy
	logger   *slog.Logger
	metrics  *Metrics
}

func NewBatchProcessor(executor BatchExecutor, policy RetryPolicy, logger *slog.Logger, metrics *Metrics) *BatchProcessor {
	if logger == nil {
		logger = slog.Default()
	}
	if metrics == nil {
		metrics = &Metrics{}
	}
	return &BatchProcessor{executor: executor, policy: policy, logger: logger, metrics: metrics}
}

func (p *BatchProcessor) Process(ctx context.Context, job BatchJob) error {
	if job.ID == "" {
		return fmt.Errorf("batch job id is required")
	}
	if p.executor == nil {
		return fmt.Errorf("batch executor is nil")
	}
	policy := p.policy
	if job.MaxAttempts > 0 && policy.Attempts > job.MaxAttempts {
		policy.Attempts = job.MaxAttempts
	}
	start := time.Now()
	err := RunWithRetry(ctx, policy, func(callCtx context.Context) error { job.Attempts++; return p.executor.Execute(callCtx, job) })
	p.metrics.RecordRun()
	if err != nil {
		p.metrics.RecordFailure()
		p.logger.Error("batch job failed", "batch_id", job.ID, "attempts", job.Attempts, "duration", time.Since(start), "error", err)
		return err
	}
	p.logger.Info("batch job completed", "batch_id", job.ID, "attempts", job.Attempts, "duration", time.Since(start))
	return nil
}
