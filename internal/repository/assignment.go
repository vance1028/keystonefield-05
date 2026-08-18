package repository

import (
	"context"
	"fmt"
	"time"

	"environment-sample-platform/internal/domain"
	"github.com/google/uuid"
)

func (p *Postgres) CreateAssignment(ctx context.Context, assignment domain.Assignment) error {
	return createAssignment(ctx, p.pool, assignment)
}

func (t *transaction) CreateAssignment(ctx context.Context, assignment domain.Assignment) error {
	return createAssignment(ctx, t.tx, assignment)
}

func createAssignment(ctx context.Context, q sqler, assignment domain.Assignment) error {
	if err := assignment.Validate(); err != nil {
		return err
	}
	_, err := q.Exec(ctx, `INSERT INTO assignments(id,plan_id,site_id,operator_id,status,starts_at,ends_at) VALUES ($1,$2,$3,$4,$5,$6,$7)`, assignment.ID, assignment.PlanID, assignment.SiteID, assignment.OperatorID, assignment.Status, assignment.StartsAt, assignment.EndsAt)
	return wrapWrite(err)
}

func (p *Postgres) AdvanceAssignment(ctx context.Context, id, next string, version int64) error {
	return advanceAssignment(ctx, p.pool, id, next, version)
}

func (t *transaction) AdvanceAssignment(ctx context.Context, id, next string, version int64) error {
	return advanceAssignment(ctx, t.tx, id, next, version)
}

func advanceAssignment(ctx context.Context, q sqler, id, next string, version int64) error {
	allowedFrom := []string{}
	switch next {
	case "active":
		allowedFrom = []string{"planned"}
	case "completed":
		allowedFrom = []string{"active"}
	case "cancelled":
		allowedFrom = []string{"planned", "active"}
	default:
		return domain.ErrInvalidTransition
	}
	result, err := q.Exec(ctx, `UPDATE assignments SET status=$1,version=version+1 WHERE id=$2 AND version=$3 AND status=ANY($4)`, next, id, version, allowedFrom)
	if err != nil {
		return fmt.Errorf("advance assignment: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrConflict
	}
	return nil
}

func NewAssignment(planID, siteID, operatorID string, startsAt, endsAt time.Time) domain.Assignment {
	return domain.Assignment{ID: uuid.NewString(), PlanID: planID, SiteID: siteID, OperatorID: operatorID, StartsAt: startsAt, EndsAt: endsAt, Status: "planned"}
}
