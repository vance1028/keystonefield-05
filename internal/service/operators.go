package service

import (
	"context"
	"fmt"

	"environment-sample-platform/internal/domain"
	"environment-sample-platform/internal/repository"
	"github.com/google/uuid"
)

func (s *Service) RegisterOperator(ctx context.Context, meta RequestMeta, name string, role domain.OperatorRole) (domain.Operator, error) {
	operator := domain.Operator{ID: uuid.NewString(), Name: name, Role: role}
	if err := operator.Validate(); err != nil {
		return domain.Operator{}, err
	}
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		repo, ok := tx.(interface {
			CreateOperator(context.Context, domain.Operator) error
		})
		if !ok {
			return fmt.Errorf("operator repository unavailable")
		}
		if err := repo.CreateOperator(ctx, operator); err != nil {
			return fmt.Errorf("register operator: %w", err)
		}
		return tx.WriteAudit(ctx, audit(meta, "operator", operator.ID, "create", "success", nil))
	})
	if err != nil {
		return domain.Operator{}, err
	}
	return operator, nil
}

func (s *Service) LoadOperator(ctx context.Context, id string) (domain.Operator, error) {
	if repo, ok := s.repo.(interface {
		GetOperator(context.Context, string) (domain.Operator, error)
	}); ok {
		return repo.GetOperator(ctx, id)
	}
	return domain.Operator{}, fmt.Errorf("operator repository unavailable")
}

var _ repository.Repository = (*repository.Postgres)(nil)
