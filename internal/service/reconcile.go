package service

import (
	"context"
	"fmt"
	"time"

	"environment-sample-platform/internal/domain"
	"environment-sample-platform/internal/repository"
)

func (s *Service) MarkExpiredSamples(ctx context.Context, now time.Time, limit int) (repository.ReconcileResult, error) {
	repo, ok := s.repo.(interface {
		MarkExpiredSamples(context.Context, time.Time, int) (repository.ReconcileResult, error)
	})
	if !ok {
		return repository.ReconcileResult{}, fmt.Errorf("reconcile repository unavailable")
	}
	return repo.MarkExpiredSamples(ctx, now, limit)
}

func (s *Service) SearchSamplesAdvanced(ctx context.Context, request domain.SearchRequest) (repository.Page, error) {
	repo, ok := s.repo.(interface {
		SearchSamples(context.Context, domain.SearchRequest) (repository.Page, error)
	})
	if !ok {
		return repository.Page{}, fmt.Errorf("search repository unavailable")
	}
	return repo.SearchSamples(ctx, request)
}
