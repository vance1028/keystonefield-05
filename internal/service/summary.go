package service

import (
	"context"
	"fmt"
	"time"

	"environment-sample-platform/internal/domain"
)

type Summary struct {
	Plan     domain.Plan
	Progress domain.PlanProgress
	Counts   any
}

func (s *Service) PlanSummary(ctx context.Context, planID string) (Summary, error) {
	plan, err := s.repo.GetPlan(ctx, planID)
	if err != nil {
		return Summary{}, err
	}
	progress, err := s.PlanProgress(ctx, planID)
	if err != nil {
		return Summary{}, fmt.Errorf("summary progress: %w", err)
	}
	return Summary{Plan: plan, Progress: progress, Counts: progress}, nil
}

func (s *Service) ExpiringSamples(ctx context.Context, beforeUnix int64, limit int) ([]domain.Sample, error) {
	repo, ok := s.repo.(interface {
		ExpiringSamples(context.Context, time.Time, int) ([]domain.Sample, error)
	})
	if !ok {
		return nil, fmt.Errorf("sample query repository unavailable")
	}
	return repo.ExpiringSamples(ctx, time.Unix(beforeUnix, 0).UTC(), limit)
}
