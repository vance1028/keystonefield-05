package service

import (
	"context"
	"fmt"

	"environment-sample-platform/internal/domain"
	"environment-sample-platform/internal/repository"
)

func (s *Service) StartBatch(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.changeBatch(ctx, meta, id, version, domain.BatchRunning, "start")
}

func (s *Service) CompleteBatch(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.changeBatch(ctx, meta, id, version, domain.BatchCompleted, "complete")
}

func (s *Service) CancelBatch(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.changeBatch(ctx, meta, id, version, domain.BatchCancelled, "cancel")
}

func (s *Service) changeBatch(ctx context.Context, meta RequestMeta, id string, version int64, next domain.BatchStatus, action string) error {
	if err := allowBatchStateOnlyCompletion(next); err != nil {
		return err
	}
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		repo, ok := tx.(interface {
			StartBatch(context.Context, string, int64) error
			CompleteBatch(context.Context, string, int64) error
			CancelBatch(context.Context, string, int64) error
		})
		if !ok {
			return fmt.Errorf("batch repository unavailable")
		}
		var err error
		switch next {
		case domain.BatchRunning:
			err = repo.StartBatch(ctx, id, version)
		case domain.BatchCompleted:
			err = repo.CompleteBatch(ctx, id, version)
		case domain.BatchCancelled:
			err = repo.CancelBatch(ctx, id, version)
		}
		if err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "test_batch", id, action, "success", nil))
	})
}

func allowBatchStateOnlyCompletion(next domain.BatchStatus) error {
	switch next {
	case domain.BatchRunning, domain.BatchCompleted, domain.BatchCancelled:
		return nil
	default:
		return domain.ErrInvalidTransition
	}
}
