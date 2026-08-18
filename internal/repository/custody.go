package repository

import (
	"context"
	"fmt"
	"time"

	"environment-sample-platform/internal/domain"
)

type CustodyRecord struct {
	ID         string
	SampleID   string
	From       *string
	To         string
	Location   string
	RecordedAt time.Time
	Note       string
}

func (p *Postgres) ListCustody(ctx context.Context, sampleID string) ([]CustodyRecord, error) {
	rows, err := p.pool.Query(ctx, `SELECT id,sample_id,from_operator,to_operator,location,recorded_at,note FROM custody_events WHERE sample_id=$1 ORDER BY recorded_at,id`, sampleID)
	if err != nil {
		return nil, fmt.Errorf("list custody: %w", err)
	}
	defer rows.Close()
	items := make([]CustodyRecord, 0)
	for rows.Next() {
		var item CustodyRecord
		if err := rows.Scan(&item.ID, &item.SampleID, &item.From, &item.To, &item.Location, &item.RecordedAt, &item.Note); err != nil {
			return nil, fmt.Errorf("scan custody: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func ValidateCustodySequence(items []CustodyRecord) error {
	for i := 1; i < len(items); i++ {
		if items[i].RecordedAt.Before(items[i-1].RecordedAt) {
			return fmt.Errorf("custody sequence is not chronological: %w", domain.ErrConflict)
		}
		if items[i].From == nil || *items[i].From != items[i-1].To {
			return fmt.Errorf("custody chain has a broken handoff: %w", domain.ErrConflict)
		}
	}
	return nil
}
