package service

import (
	"context"
	"fmt"

	"environment-sample-platform/internal/domain"
	"environment-sample-platform/internal/repository"
)

func (s *Service) ListPlans(ctx context.Context, filter repository.PlanFilter) ([]domain.Plan, int, error) {
	repo, ok := s.repo.(interface {
		ListPlans(context.Context, repository.PlanFilter) ([]domain.Plan, int, error)
	})
	if !ok {
		return nil, 0, fmt.Errorf("plan query repository unavailable")
	}
	items, total, err := repo.ListPlans(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	return append([]domain.Plan(nil), items...), total, nil
}

func (s *Service) ListPlanSites(ctx context.Context, planID string) ([]domain.Site, error) {
	repo, ok := s.repo.(interface {
		ListPlanSites(context.Context, string) ([]domain.Site, error)
	})
	if !ok {
		return nil, fmt.Errorf("site query repository unavailable")
	}
	items, err := repo.ListPlanSites(ctx, planID)
	if err != nil {
		return nil, err
	}
	return append([]domain.Site(nil), items...), nil
}
