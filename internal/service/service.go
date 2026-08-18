package service

import (
	"context"
	"fmt"
	"time"

	"environment-sample-platform/internal/domain"
	"environment-sample-platform/internal/repository"
	"github.com/google/uuid"
)

type Clock func() time.Time

type Service struct {
	repo repository.Repository
	now  Clock
}

func New(repo repository.Repository) *Service {
	return &Service{repo: repo, now: func() time.Time { return time.Now().UTC() }}
}

func (s *Service) WithClock(clock Clock) *Service {
	if clock != nil {
		s.now = clock
	}
	return s
}

type RequestMeta struct {
	RequestID  string
	OperatorID *string
}

type CreatePlanRequest struct {
	Code      string
	Name      string
	Timezone  string
	StartsAt  time.Time
	EndsAt    time.Time
	CreatedBy string
	Sites     []repository.SiteInput
}

type CreatePlanResponse struct {
	Plan    domain.Plan
	SiteIDs []string
}

func (s *Service) CreatePlan(ctx context.Context, meta RequestMeta, in CreatePlanRequest) (CreatePlanResponse, error) {
	if in.Code == "" || in.Name == "" || in.CreatedBy == "" || len(in.Sites) == 0 {
		return CreatePlanResponse{}, fmt.Errorf("code, name, creator and sites are required: %w", domain.ErrConflict)
	}
	if err := domain.ValidateBusinessCode(in.Code); err != nil {
		return CreatePlanResponse{}, err
	}
	if err := validateCode(in.Name, "plan name"); err != nil {
		return CreatePlanResponse{}, err
	}
	if _, err := time.LoadLocation(in.Timezone); err != nil {
		return CreatePlanResponse{}, fmt.Errorf("invalid plan timezone: %w", domain.ErrConflict)
	}
	seenSites := make(map[string]struct{}, len(in.Sites))
	for _, site := range in.Sites {
		if err := (domain.Site{Code: site.Code, Address: site.Address, RequiredSamples: site.RequiredSamples}).Validate(); err != nil {
			return CreatePlanResponse{}, err
		}
		if err := domain.ValidateBusinessCode(site.Code); err != nil {
			return CreatePlanResponse{}, err
		}
		if _, exists := seenSites[site.Code]; exists {
			return CreatePlanResponse{}, fmt.Errorf("duplicate site code %s: %w", site.Code, domain.ErrConflict)
		}
		seenSites[site.Code] = struct{}{}
	}
	plan := domain.Plan{ID: uuid.NewString(), Code: in.Code, Name: in.Name, Status: domain.PlanDraft, Timezone: in.Timezone, StartsAt: in.StartsAt, EndsAt: in.EndsAt, Version: 1, CreatedBy: in.CreatedBy}
	if err := plan.ValidateWindow(s.now()); err != nil {
		return CreatePlanResponse{}, err
	}
	response := CreatePlanResponse{Plan: plan, SiteIDs: make([]string, 0, len(in.Sites))}
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		if err := tx.CreatePlan(ctx, &plan); err != nil {
			return err
		}
		for _, site := range in.Sites {
			site.PlanID = plan.ID
			id, err := tx.CreateSite(ctx, site)
			if err != nil {
				return err
			}
			response.SiteIDs = append(response.SiteIDs, id)
		}
		return tx.WriteAudit(ctx, audit(meta, "sampling_plan", plan.ID, "create", "success", nil))
	})
	if err != nil {
		return CreatePlanResponse{}, err
	}
	return response, nil
}

func (s *Service) SchedulePlan(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.advancePlan(ctx, meta, id, domain.PlanScheduled, version, "schedule")
}

func (s *Service) StartCollection(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.advancePlan(ctx, meta, id, domain.PlanCollecting, version, "start_collection")
}

func (s *Service) ClosePlan(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.advancePlan(ctx, meta, id, domain.PlanClosed, version, "close")
}

func (s *Service) advancePlan(ctx context.Context, meta RequestMeta, id string, next domain.PlanStatus, version int64, action string) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		plan, err := tx.GetPlan(ctx, id)
		if err != nil {
			return err
		}
		if !plan.Status.CanMoveTo(next) {
			return fmt.Errorf("plan %s: %w", id, domain.ErrInvalidTransition)
		}
		if err := tx.AdvancePlan(ctx, id, next, version); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "sampling_plan", id, action, "success", nil))
	})
}

func (s *Service) CreateSample(ctx context.Context, meta RequestMeta, in repository.SampleInput) (domain.Sample, error) {
	request := domain.SampleRequest{PlanID: in.PlanID, SiteID: in.SiteID, ExternalCode: in.ExternalCode, ExpiresAt: in.ExpiresAt}
	if err := request.Validate(s.now()); err != nil {
		return domain.Sample{}, err
	}
	if err := domain.ValidateBusinessCode(in.ExternalCode); err != nil {
		return domain.Sample{}, err
	}
	var sample domain.Sample
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		placement, ok := tx.(interface {
			ValidatePlanSite(context.Context, string, string) error
		})
		if !ok {
			return fmt.Errorf("sample placement repository unavailable")
		}
		if err := placement.ValidatePlanSite(ctx, in.PlanID, in.SiteID); err != nil {
			return err
		}
		var err error
		sample, err = tx.CreateSample(ctx, in)
		if err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "sample", sample.ID, "create", "success", nil))
	})
	return sample, err
}

func (s *Service) CollectSample(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.moveSample(ctx, meta, id, version, domain.SampleCollected, "collect")
}

func (s *Service) HandoffSample(ctx context.Context, meta RequestMeta, in repository.CustodyInput, version int64) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		if err := tx.MoveSample(ctx, in.SampleID, domain.SampleTransit, version, in.RecordedAt); err != nil {
			return err
		}
		if err := tx.RecordCustody(ctx, in); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "sample", in.SampleID, "handoff", "success", nil))
	})
}

func (s *Service) ReceiveSample(ctx context.Context, meta RequestMeta, in repository.CustodyInput, version int64) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		if err := tx.MoveSample(ctx, in.SampleID, domain.SampleReceived, version, in.RecordedAt); err != nil {
			return err
		}
		if err := tx.RecordCustody(ctx, in); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "sample", in.SampleID, "receive", "success", nil))
	})
}

func (s *Service) CreateBatch(ctx context.Context, meta RequestMeta, in repository.BatchInput, sampleIDs []string) (string, error) {
	if len(sampleIDs) == 0 || len(sampleIDs) > in.Capacity {
		return "", domain.ErrCapacityExceeded
	}
	if err := (domain.Batch{Code: in.Code, Method: in.Method, Capacity: in.Capacity, Samples: sampleIDs}).Validate(); err != nil {
		return "", err
	}
	if err := domain.ValidateBusinessCode(in.Code); err != nil {
		return "", err
	}
	if err := validateIDs(sampleIDs); err != nil {
		return "", err
	}
	var id string
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		var err error
		id, err = tx.CreateBatch(ctx, in)
		if err != nil {
			return err
		}
		if err := tx.AttachSamples(ctx, id, append([]string(nil), sampleIDs...)); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "test_batch", id, "create", "success", nil))
	})
	return id, err
}

func (s *Service) SubmitResult(ctx context.Context, meta RequestMeta, in repository.ResultInput) (string, error) {
	if in.SampleID == "" || in.BatchID == "" || in.AnalystID == "" || in.MeasuredAt.IsZero() {
		return "", fmt.Errorf("result identifiers and measured_at are required: %w", domain.ErrConflict)
	}
	if err := domain.ValidateResult(in.Value, in.LimitValue, in.Unit); err != nil {
		return "", err
	}
	var id string
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		target, ok := tx.(interface {
			ValidateResultTarget(context.Context, string, string) error
			GetOperator(context.Context, string) (domain.Operator, error)
		})
		if !ok {
			return fmt.Errorf("result target repository unavailable")
		}
		if err := target.ValidateResultTarget(ctx, in.SampleID, in.BatchID); err != nil {
			return err
		}
		analyst, err := target.GetOperator(ctx, in.AnalystID)
		if err != nil {
			return err
		}
		if analyst.Role != domain.RoleLabAnalyst && analyst.Role != domain.RoleSupervisor {
			return fmt.Errorf("operator cannot submit results: %w", domain.ErrConflict)
		}
		id, err = tx.CreateResult(ctx, in)
		if err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "test_result", id, "submit", "success", nil))
	})
	return id, err
}

func (s *Service) ReviewResult(ctx context.Context, meta RequestMeta, resultID, sampleID string, accepted bool, resultVersion, sampleVersion int64) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		result, ok := tx.(interface {
			ResultSampleID(context.Context, string) (string, error)
		})
		if !ok {
			return fmt.Errorf("result query repository unavailable")
		}
		actualSampleID, err := result.ResultSampleID(ctx, resultID)
		if err != nil {
			return err
		}
		if actualSampleID != sampleID {
			return fmt.Errorf("result and sample do not match: %w", domain.ErrConflict)
		}
		if err := tx.ApproveResult(ctx, resultID, accepted, resultVersion, s.now()); err != nil {
			return err
		}
		next := domain.SampleApproved
		if !accepted {
			next = domain.SampleRejected
		}
		if err := tx.MoveSample(ctx, sampleID, next, sampleVersion, s.now()); err != nil {
			return err
		}
		if !accepted {
			dispositionID, err := tx.CreateDisposition(ctx, repository.DispositionInput{SampleID: sampleID, Kind: "resample", Reason: "result exceeded limit", DueAt: s.now().Add(72 * time.Hour)})
			if err != nil {
				return err
			}
			if err := tx.WriteAudit(ctx, audit(meta, "disposition", dispositionID, "open", "success", nil)); err != nil {
				return err
			}
		}
		return tx.WriteAudit(ctx, audit(meta, "test_result", resultID, "review", "success", nil))
	})
}

func (s *Service) DisposeSample(ctx context.Context, meta RequestMeta, sampleID string, version int64) error {
	return s.moveSample(ctx, meta, sampleID, version, domain.SampleDisposed, "dispose")
}

func (s *Service) ListSamples(ctx context.Context, offset, limit int, planID string, status domain.SampleStatus) (repository.Page, error) {
	if offset < 0 {
		offset = 0
	}
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	return s.repo.ListSamples(ctx, offset, limit, planID, status)
}

func (s *Service) DueDispositions(ctx context.Context, before time.Time, limit int) ([]repository.DispositionInput, error) {
	return s.repo.DueDispositions(ctx, before, limit)
}

func (s *Service) moveSample(ctx context.Context, meta RequestMeta, id string, version int64, next domain.SampleStatus, action string) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		sample, err := tx.GetSample(ctx, id)
		if err != nil {
			return err
		}
		if next == domain.SampleCollected {
			plan, err := tx.GetPlan(ctx, sample.PlanID)
			if err != nil {
				return err
			}
			if !plan.CanCollectAt(s.now()) {
				return fmt.Errorf("plan is not open for collection: %w", domain.ErrInvalidTransition)
			}
		}
		updated, err := sample.Move(next, s.now())
		if err != nil {
			return err
		}
		if err := tx.MoveSample(ctx, id, updated.Status, version, s.now()); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "sample", id, action, "success", nil))
	})
}

func audit(meta RequestMeta, objectType, objectID, action, outcome string, detail []byte) repository.AuditInput {
	return repository.AuditInput{RequestID: meta.RequestID, OperatorID: meta.OperatorID, ObjectType: objectType, ObjectID: objectID, Action: action, Outcome: outcome, Detail: detail}
}
