package service

import (
	"context"
	"fmt"
	"time"

	"environment-sample-platform/internal/domain"
	"environment-sample-platform/internal/repository"
)

func (s *Service) OpenDisposition(ctx context.Context, meta RequestMeta, in repository.DispositionInput) (string, error) {
	if in.DueAt.IsZero() {
		in.DueAt = s.now().Add(72 * time.Hour)
	}
	disposition := domain.Disposition{SampleID: in.SampleID, Kind: in.Kind, Status: domain.DispositionOpen, Reason: in.Reason, DueAt: in.DueAt}
	if err := disposition.Validate(s.now()); err != nil {
		return "", err
	}
	var id string
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		var err error
		id, err = tx.CreateDisposition(ctx, in)
		if err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "disposition", id, "open", "success", nil))
	})
	return id, err
}

func (s *Service) CloseDisposition(ctx context.Context, meta RequestMeta, id string) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		repo, ok := tx.(interface {
			CloseDisposition(context.Context, string, time.Time) error
		})
		if !ok {
			return fmt.Errorf("disposition repository unavailable")
		}
		if err := repo.CloseDisposition(ctx, id, s.now()); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "disposition", id, "close", "success", nil))
	})
}

func (s *Service) MarkDispositionInProgress(ctx context.Context, meta RequestMeta, id string) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		repo, ok := tx.(interface {
			MarkDispositionInProgress(context.Context, string) error
		})
		if !ok {
			return fmt.Errorf("disposition repository unavailable")
		}
		if err := repo.MarkDispositionInProgress(ctx, id); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "disposition", id, "start", "success", nil))
	})
}
