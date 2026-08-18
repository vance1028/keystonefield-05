package service

import (
	"context"
	"fmt"

	"environment-sample-platform/internal/domain"
	"environment-sample-platform/internal/repository"
)

func (s *Service) CreateSamplesBulk(ctx context.Context, meta RequestMeta, requests []domain.SampleRequest) ([]domain.BulkItemResult, error) {
	now := s.now()
	if len(requests) == 0 {
		return nil, fmt.Errorf("at least one sample is required: %w", domain.ErrConflict)
	}
	if err := domain.ValidateBulkRequests(requests, now); err != nil {
		return nil, err
	}
	inputs := make([]repository.SampleInput, len(requests))
	for i, request := range requests {
		inputs[i] = repository.SampleInput{PlanID: request.PlanID, SiteID: request.SiteID, ExternalCode: request.ExternalCode, ExpiresAt: request.ExpiresAt}
	}
	var samples []domain.Sample
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		for _, input := range inputs {
			placement, ok := tx.(interface {
				ValidatePlanSite(context.Context, string, string) error
			})
			if !ok {
				return fmt.Errorf("sample placement repository unavailable")
			}
			if err := placement.ValidatePlanSite(ctx, input.PlanID, input.SiteID); err != nil {
				return err
			}
			sample, err := tx.CreateSample(ctx, input)
			if err != nil {
				return err
			}
			samples = append(samples, sample)
		}
		return tx.WriteAudit(ctx, audit(meta, "sample_batch", requests[0].PlanID, "create_bulk", "success", nil))
	})
	if err != nil {
		return nil, err
	}
	result := make([]domain.BulkItemResult, len(samples))
	for i, sample := range samples {
		result[i] = domain.BulkItemResult{Index: i, ExternalCode: sample.ExternalCode, SampleID: sample.ID}
	}
	return result, nil
}

func (s *Service) ValidateBulkForSite(requests []domain.SampleRequest, siteID string) error {
	if err := domain.ValidateBulkRequests(requests, s.now()); err != nil {
		return err
	}
	for _, request := range requests {
		if request.SiteID != siteID {
			return fmt.Errorf("sample site differs from batch site: %w", domain.ErrConflict)
		}
	}
	return nil
}
