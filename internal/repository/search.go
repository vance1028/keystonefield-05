package repository

import (
	"context"
	"fmt"

	"environment-sample-platform/internal/domain"
)

func (p *Postgres) SearchSamples(ctx context.Context, request domain.SearchRequest) (Page, error) {
	request = request.Normalize()
	where := "WHERE TRUE"
	args := []any{request.Limit, request.Offset}
	countArgs := make([]any, 0, 3)
	countWhere := "WHERE TRUE"
	if request.Filter.PlanID != "" {
		args = append(args, request.Filter.PlanID)
		where += fmt.Sprintf(" AND plan_id=$%d", len(args))
		countArgs = append(countArgs, request.Filter.PlanID)
		countWhere += fmt.Sprintf(" AND plan_id=$%d", len(countArgs))
	}
	if request.Filter.Status != "" {
		args = append(args, request.Filter.Status)
		where += fmt.Sprintf(" AND status=$%d", len(args))
		countArgs = append(countArgs, request.Filter.Status)
		countWhere += fmt.Sprintf(" AND status=$%d", len(countArgs))
	}
	if request.Filter.Search != "" {
		args = append(args, "%"+request.Filter.Search+"%")
		where += fmt.Sprintf(" AND lower(external_code) LIKE lower($%d)", len(args))
		countArgs = append(countArgs, "%"+request.Filter.Search+"%")
		countWhere += fmt.Sprintf(" AND lower(external_code) LIKE lower($%d)", len(countArgs))
	}
	order := "created_at"
	switch request.Sort {
	case domain.SortExpiry:
		order = "expires_at"
	case domain.SortCode:
		order = "external_code"
	}
	direction := "ASC"
	if request.Desc {
		direction = "DESC"
	}
	query := fmt.Sprintf(`SELECT id,plan_id,site_id,external_code,status,collected_at,received_at,expires_at,version FROM samples %s ORDER BY %s %s LIMIT $1 OFFSET $2`, where, order, direction)
	rows, err := p.pool.Query(ctx, query, args...)
	if err != nil {
		return Page{}, fmt.Errorf("search samples: %w", err)
	}
	defer rows.Close()
	page := Page{Items: make([]domain.Sample, 0), Offset: request.Offset, Limit: request.Limit}
	for rows.Next() {
		var item domain.Sample
		if err := rows.Scan(&item.ID, &item.PlanID, &item.SiteID, &item.ExternalCode, &item.Status, &item.CollectedAt, &item.ReceivedAt, &item.ExpiresAt, &item.Version); err != nil {
			return Page{}, err
		}
		page.Items = append(page.Items, item)
	}
	if err := rows.Err(); err != nil {
		return Page{}, err
	}
	countQuery := fmt.Sprintf("SELECT count(*) FROM samples %s", countWhere)
	if err := p.pool.QueryRow(ctx, countQuery, countArgs...).Scan(&page.Total); err != nil {
		return Page{}, fmt.Errorf("count samples: %w", err)
	}
	return page, nil
}
