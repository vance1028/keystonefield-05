package repository

import (
	"context"
	"time"

	"environment-sample-platform/internal/domain"
)

type Page struct {
	Items  []domain.Sample
	Total  int
	Offset int
	Limit  int
}

type SiteInput struct {
	PlanID          string `json:"plan_id"`
	Code            string `json:"code"`
	Address         string `json:"address"`
	RequiredSamples int    `json:"required_samples"`
}

type SampleInput struct {
	PlanID       string    `json:"plan_id"`
	SiteID       string    `json:"site_id"`
	ExternalCode string    `json:"external_code"`
	ExpiresAt    time.Time `json:"expires_at"`
}

type CustodyInput struct {
	SampleID   string
	From       *string
	To         string
	Location   string
	RecordedAt time.Time
	Note       string
}

type BatchInput struct {
	Code     string `json:"code"`
	Method   string `json:"method"`
	Capacity int    `json:"capacity"`
}

type ResultInput struct {
	SampleID   string    `json:"sample_id"`
	BatchID    string    `json:"batch_id"`
	AnalystID  string    `json:"analyst_id"`
	Value      float64   `json:"value"`
	Unit       string    `json:"unit"`
	LimitValue float64   `json:"limit_value"`
	MeasuredAt time.Time `json:"measured_at"`
}

type DispositionInput struct {
	SampleID string    `json:"sample_id"`
	Kind     string    `json:"kind"`
	Reason   string    `json:"reason"`
	DueAt    time.Time `json:"due_at"`
}

type AuditInput struct {
	RequestID  string
	OperatorID *string
	ObjectType string
	ObjectID   string
	Action     string
	Outcome    string
	Detail     []byte
}

type Repository interface {
	InTx(context.Context, func(Repository) error) error
	CreatePlan(context.Context, *domain.Plan) error
	GetPlan(context.Context, string) (domain.Plan, error)
	AdvancePlan(context.Context, string, domain.PlanStatus, int64) error
	CreateSite(context.Context, SiteInput) (string, error)
	CreateSample(context.Context, SampleInput) (domain.Sample, error)
	GetSample(context.Context, string) (domain.Sample, error)
	MoveSample(context.Context, string, domain.SampleStatus, int64, time.Time) error
	RecordCustody(context.Context, CustodyInput) error
	CreateBatch(context.Context, BatchInput) (string, error)
	AttachSamples(context.Context, string, []string) error
	CreateResult(context.Context, ResultInput) (string, error)
	ApproveResult(context.Context, string, bool, int64, time.Time) error
	CreateDisposition(context.Context, DispositionInput) (string, error)
	ListSamples(context.Context, int, int, string, domain.SampleStatus) (Page, error)
	DueDispositions(context.Context, time.Time, int) ([]DispositionInput, error)
	WriteAudit(context.Context, AuditInput) error
	Close() error
}
