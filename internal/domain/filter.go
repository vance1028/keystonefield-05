package domain

import "strings"

type SampleFilter struct {
	PlanID string
	Status SampleStatus
	Search string
}

func (f SampleFilter) Normalize() SampleFilter {
	f.PlanID = strings.TrimSpace(f.PlanID)
	f.Search = strings.TrimSpace(strings.ToLower(f.Search))
	return f
}

func (f SampleFilter) Matches(s Sample) bool {
	f = f.Normalize()
	if f.PlanID != "" && s.PlanID != f.PlanID {
		return false
	}
	if f.Status != "" && s.Status != f.Status {
		return false
	}
	if f.Search != "" && !strings.Contains(strings.ToLower(s.ExternalCode), f.Search) {
		return false
	}
	return true
}
