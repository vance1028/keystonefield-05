package service

import (
	"context"
	"fmt"

	"environment-sample-platform/internal/domain"
	"environment-sample-platform/internal/repository"
)

func (s *Service) ListOperators(ctx context.Context, role domain.OperatorRole, limit, offset int) ([]domain.Operator, int, error) {
	repo, ok := s.repo.(interface {
		ListOperators(context.Context, domain.OperatorRole, int, int) ([]domain.Operator, int, error)
	})
	if !ok {
		return nil, 0, fmt.Errorf("operator query repository unavailable")
	}
	items, total, err := repo.ListOperators(ctx, role, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	return append([]domain.Operator(nil), items...), total, nil
}

func (s *Service) RenameOperator(ctx context.Context, meta RequestMeta, id, name string) error {
	if err := validateCode(name, "operator name"); err != nil {
		return err
	}
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		repo, ok := tx.(interface {
			RenameOperator(context.Context, string, string) error
		})
		if !ok {
			return fmt.Errorf("operator mutation repository unavailable")
		}
		if err := repo.RenameOperator(ctx, id, name); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "operator", id, "rename", "success", nil))
	})
}
