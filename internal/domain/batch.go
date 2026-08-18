package domain

import (
	"fmt"
	"strings"
)

type Batch struct {
	ID       string
	Code     string
	Status   BatchStatus
	Method   string
	Capacity int
	Samples  []string
	Version  int64
}

func (b Batch) Validate() error {
	if strings.TrimSpace(b.Code) == "" || strings.TrimSpace(b.Method) == "" {
		return fmt.Errorf("batch code and method are required: %w", ErrConflict)
	}
	if b.Capacity < 1 {
		return fmt.Errorf("batch capacity must be positive: %w", ErrConflict)
	}
	if len(b.Samples) > b.Capacity {
		return ErrCapacityExceeded
	}
	return nil
}

func (b Batch) AddSamples(ids []string) (Batch, error) {
	seen := make(map[string]struct{}, len(b.Samples))
	for _, id := range b.Samples {
		seen[id] = struct{}{}
	}
	for _, id := range ids {
		if strings.TrimSpace(id) == "" {
			return Batch{}, fmt.Errorf("sample id is empty: %w", ErrConflict)
		}
		if _, exists := seen[id]; exists {
			return Batch{}, fmt.Errorf("duplicate sample in batch: %w", ErrConflict)
		}
		seen[id] = struct{}{}
	}
	if len(b.Samples)+len(ids) > b.Capacity {
		return Batch{}, ErrCapacityExceeded
	}
	b.Samples = append(append([]string(nil), b.Samples...), ids...)
	return b, nil
}
