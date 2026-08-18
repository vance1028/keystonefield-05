package domain

import (
	"fmt"
	"strings"
	"time"
)

type SampleRequest struct {
	PlanID       string
	SiteID       string
	ExternalCode string
	ExpiresAt    time.Time
}

type BulkItemResult struct {
	Index        int    `json:"index"`
	ExternalCode string `json:"external_code"`
	SampleID     string `json:"sample_id,omitempty"`
	Error        string `json:"error,omitempty"`
}

func (r SampleRequest) Validate(now time.Time) error {
	if strings.TrimSpace(r.PlanID) == "" || strings.TrimSpace(r.SiteID) == "" || strings.TrimSpace(r.ExternalCode) == "" {
		return fmt.Errorf("sample plan, site and code are required: %w", ErrConflict)
	}
	if r.ExpiresAt.Before(now) {
		return ErrExpired
	}
	return nil
}

func ValidateBulkRequests(requests []SampleRequest, now time.Time) error {
	seen := make(map[string]struct{}, len(requests))
	for _, request := range requests {
		if err := request.Validate(now); err != nil {
			return err
		}
		if _, ok := seen[request.ExternalCode]; ok {
			return fmt.Errorf("duplicate external code %s: %w", request.ExternalCode, ErrConflict)
		}
		seen[request.ExternalCode] = struct{}{}
	}
	return nil
}
