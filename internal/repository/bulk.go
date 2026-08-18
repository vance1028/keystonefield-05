package repository

import (
	"context"
	"fmt"

	"environment-sample-platform/internal/domain"
)

func (p *Postgres) CreateSamplesBulk(ctx context.Context, inputs []SampleInput) ([]domain.Sample, error) {
	var samples []domain.Sample
	err := p.InTx(ctx, func(tx Repository) error {
		for _, input := range inputs {
			sample, err := tx.CreateSample(ctx, input)
			if err != nil {
				return fmt.Errorf("create sample %s: %w", input.ExternalCode, err)
			}
			samples = append(samples, sample)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return append([]domain.Sample(nil), samples...), nil
}

func ValidateBulkCapacity(inputs []SampleInput, capacity int) error {
	if capacity < 1 || len(inputs) > capacity {
		return domain.ErrCapacityExceeded
	}
	return nil
}
