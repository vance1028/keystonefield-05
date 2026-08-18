package service

import (
	"context"
	"fmt"

	"environment-sample-platform/internal/domain"
	"environment-sample-platform/internal/repository"
)

func (s *Service) VerifyCustody(ctx context.Context, sampleID string) ([]repository.CustodyRecord, error) {
	repo, ok := s.repo.(interface {
		ListCustody(context.Context, string) ([]repository.CustodyRecord, error)
	})
	if !ok {
		return nil, fmt.Errorf("custody repository unavailable")
	}
	items, err := repo.ListCustody(ctx, sampleID)
	if err != nil {
		return nil, err
	}
	if err := repository.ValidateCustodySequence(items); err != nil {
		return nil, err
	}
	return append([]repository.CustodyRecord(nil), items...), nil
}

func (s *Service) HandoffChecked(ctx context.Context, meta RequestMeta, in repository.CustodyInput, version int64) error {
	if in.RecordedAt.IsZero() {
		in.RecordedAt = s.now()
	}
	custody := domain.Custody{SampleID: in.SampleID, To: in.To, Location: in.Location, RecordedAt: in.RecordedAt}
	if err := custody.Validate(); err != nil {
		return err
	}
	return s.HandoffSample(ctx, meta, in, version)
}

func (s *Service) ReceiveChecked(ctx context.Context, meta RequestMeta, in repository.CustodyInput, version int64) error {
	if in.RecordedAt.IsZero() {
		in.RecordedAt = s.now()
	}
	custody := domain.Custody{SampleID: in.SampleID, To: in.To, Location: in.Location, RecordedAt: in.RecordedAt}
	if err := custody.Validate(); err != nil {
		return err
	}
	return s.ReceiveSample(ctx, meta, in, version)
}
