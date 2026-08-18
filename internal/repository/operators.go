package repository

import (
	"context"
	"errors"
	"fmt"

	"environment-sample-platform/internal/domain"
	"github.com/jackc/pgx/v5"
)

func (p *Postgres) CreateOperator(ctx context.Context, operator domain.Operator) error {
	return createOperator(ctx, p.pool, operator)
}
func (t *transaction) CreateOperator(ctx context.Context, operator domain.Operator) error {
	return createOperator(ctx, t.tx, operator)
}

func (p *Postgres) GetOperator(ctx context.Context, id string) (domain.Operator, error) {
	return getOperator(ctx, p.pool, id)
}
func (t *transaction) GetOperator(ctx context.Context, id string) (domain.Operator, error) {
	return getOperator(ctx, t.tx, id)
}

func createOperator(ctx context.Context, q sqler, operator domain.Operator) error {
	if err := operator.Validate(); err != nil {
		return err
	}
	_, err := q.Exec(ctx, `INSERT INTO operators(id,name,role) VALUES ($1,$2,$3)`, operator.ID, operator.Name, operator.Role)
	return wrapWrite(err)
}

func getOperator(ctx context.Context, q sqler, id string) (domain.Operator, error) {
	var operator domain.Operator
	err := q.QueryRow(ctx, `SELECT id,name,role FROM operators WHERE id=$1`, id).Scan(&operator.ID, &operator.Name, &operator.Role)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Operator{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Operator{}, fmt.Errorf("get operator: %w", err)
	}
	return operator, nil
}
