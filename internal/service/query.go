package service

import (
	"context"

	"environment-sample-platform/internal/domain"
	"environment-sample-platform/internal/pagination"
)

func (s *Service) SearchSamples(ctx context.Context, query pagination.Query, planID string, status domain.SampleStatus) (pagination.Page[domain.Sample], error) {
	query = pagination.Normalize(query.Offset, query.Limit)
	page, err := s.repo.ListSamples(ctx, query.Offset, query.Limit, planID, status)
	if err != nil {
		return pagination.Page[domain.Sample]{}, err
	}
	return pagination.From(page.Items, page.Total, query), nil
}
