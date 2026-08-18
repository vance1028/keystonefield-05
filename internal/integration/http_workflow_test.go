package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"environment-sample-platform/internal/domain"
	"environment-sample-platform/internal/httpapi"
	"environment-sample-platform/internal/repository"
	"environment-sample-platform/internal/service"
)

func apiRequest(t *testing.T, handler http.Handler, method, path string, body any, operatorID string, wantStatus int, target any) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(encoded)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Request-ID", "http-contract")
	if operatorID != "" {
		req.Header.Set("X-Operator-ID", operatorID)
	}
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if res.Code != wantStatus {
		t.Fatalf("%s %s status=%d want=%d body=%s", method, path, res.Code, wantStatus, res.Body.String())
	}
	if res.Header().Get("X-Request-ID") != "http-contract" {
		t.Fatalf("%s %s request id=%q", method, path, res.Header().Get("X-Request-ID"))
	}
	if target != nil {
		if err := json.Unmarshal(res.Body.Bytes(), target); err != nil {
			t.Fatalf("%s %s decode response: %v body=%s", method, path, err, res.Body.String())
		}
	}
}

func createOperatorHTTP(t *testing.T, handler http.Handler, name string, role domain.OperatorRole) domain.Operator {
	t.Helper()
	var operator domain.Operator
	apiRequest(t, handler, http.MethodPost, "/v1/operators", map[string]any{"name": name, "role": role}, "", http.StatusCreated, &operator)
	if operator.ID == "" || operator.Role != role {
		t.Fatalf("operator=%+v", operator)
	}
	return operator
}

func TestHTTPWorkflowCoversPublicBackendRoutes(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	now := time.Now().UTC().Truncate(time.Second)
	svc := service.New(repository.NewPostgres(pool)).WithClock(func() time.Time { return now })
	handler := httpapi.New(svc, pool.Ping).Handler()

	apiRequest(t, handler, http.MethodGet, "/healthz", nil, "", http.StatusOK, nil)
	apiRequest(t, handler, http.MethodGet, "/readyz", nil, "", http.StatusOK, nil)

	field := createOperatorHTTP(t, handler, "Field Agent", domain.RoleFieldAgent)
	analyst := createOperatorHTTP(t, handler, "Lab Analyst", domain.RoleLabAnalyst)
	_ = createOperatorHTTP(t, handler, "Reviewer", domain.RoleReviewer)
	apiRequest(t, handler, http.MethodPost, "/v1/operators/"+field.ID+"/rename", map[string]any{"name": "Senior Field Agent"}, field.ID, http.StatusOK, nil)
	apiRequest(t, handler, http.MethodGet, "/v1/operators?role=field_agent", nil, "", http.StatusOK, nil)

	request := map[string]any{
		"code": "HTTP-PLAN", "name": "HTTP workflow", "timezone": "UTC",
		"starts_at": now.Add(-time.Minute), "ends_at": now.Add(24 * time.Hour), "created_by": field.ID,
		"sites": []map[string]any{{"code": "SITE-01", "address": "North gate", "required_samples": 2}},
	}
	var plan service.CreatePlanResponse
	apiRequest(t, handler, http.MethodPost, "/v1/plans", request, field.ID, http.StatusCreated, &plan)
	if plan.Plan.ID == "" || len(plan.SiteIDs) != 1 {
		t.Fatalf("plan=%+v", plan)
	}
	planID, siteID := plan.Plan.ID, plan.SiteIDs[0]
	apiRequest(t, handler, http.MethodGet, "/v1/plans?search=HTTP", nil, "", http.StatusOK, nil)
	apiRequest(t, handler, http.MethodGet, "/v1/plans/"+planID+"/sites", nil, "", http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/plans/"+planID+"/schedule", map[string]any{"version": 1}, field.ID, http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/plans/"+planID+"/collecting", map[string]any{"version": 2}, field.ID, http.StatusOK, nil)

	var assignment domain.Assignment
	apiRequest(t, handler, http.MethodPost, "/v1/assignments", map[string]any{
		"plan_id": planID, "site_id": siteID, "operator_id": field.ID,
		"starts_at": now.Add(-time.Minute), "ends_at": now.Add(time.Hour),
	}, field.ID, http.StatusCreated, &assignment)
	apiRequest(t, handler, http.MethodPost, "/v1/assignments/"+assignment.ID+"/advance", map[string]any{"status": "active", "version": 1}, field.ID, http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/assignments/"+assignment.ID+"/advance", map[string]any{"status": "completed", "version": 2}, field.ID, http.StatusOK, nil)

	createSample := func(code string) domain.Sample {
		var sample domain.Sample
		apiRequest(t, handler, http.MethodPost, "/v1/samples", map[string]any{
			"plan_id": planID, "site_id": siteID, "external_code": code, "expires_at": now.Add(12 * time.Hour),
		}, field.ID, http.StatusCreated, &sample)
		apiRequest(t, handler, http.MethodPost, "/v1/samples/"+sample.ID+"/collect", map[string]any{"version": 1}, field.ID, http.StatusOK, nil)
		apiRequest(t, handler, http.MethodPost, "/v1/samples/"+sample.ID+"/handoff", map[string]any{
			"to_operator": field.ID, "location": "North gate", "recorded_at": now, "version": 2,
		}, field.ID, http.StatusOK, nil)
		apiRequest(t, handler, http.MethodPost, "/v1/samples/"+sample.ID+"/receive", map[string]any{
			"from_operator": field.ID, "to_operator": analyst.ID, "location": "Laboratory", "recorded_at": now.Add(time.Minute), "version": 3,
		}, analyst.ID, http.StatusOK, nil)
		return sample
	}

	first := createSample("HTTP-SAMPLE-01")
	apiRequest(t, handler, http.MethodGet, "/v1/samples?plan_id="+planID+"&status=received", nil, "", http.StatusOK, nil)
	var batch map[string]string
	apiRequest(t, handler, http.MethodPost, "/v1/batches", map[string]any{
		"code": "HTTP-BATCH-01", "method": "metals", "capacity": 1, "sample_ids": []string{first.ID},
	}, analyst.ID, http.StatusCreated, &batch)
	batchID := batch["id"]
	apiRequest(t, handler, http.MethodPost, "/v1/batches/"+batchID+"/start?version=1", nil, analyst.ID, http.StatusOK, nil)
	var result map[string]string
	apiRequest(t, handler, http.MethodPost, "/v1/results", map[string]any{
		"sample_id": first.ID, "batch_id": batchID, "analyst_id": analyst.ID,
		"value": 3.5, "unit": "mg/L", "limit_value": 5.0, "measured_at": now,
	}, analyst.ID, http.StatusCreated, &result)
	apiRequest(t, handler, http.MethodPost, "/v1/results/"+result["id"]+"/review", map[string]any{
		"sample_id": first.ID, "accepted": true, "result_version": 1, "sample_version": 5,
	}, field.ID, http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/batches/"+batchID+"/complete?version=2", nil, analyst.ID, http.StatusOK, nil)

	var disposition map[string]string
	apiRequest(t, handler, http.MethodPost, "/v1/dispositions", map[string]any{
		"sample_id": first.ID, "kind": "destroy", "reason": "scheduled disposal", "due_at": now.Add(time.Hour),
	}, field.ID, http.StatusCreated, &disposition)
	apiRequest(t, handler, http.MethodPost, "/v1/dispositions/"+disposition["id"]+"/start", nil, field.ID, http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/dispositions/"+disposition["id"]+"/close", nil, field.ID, http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/samples/"+first.ID+"/dispose", map[string]any{"version": 6}, field.ID, http.StatusOK, nil)

	second := createSample("HTTP-SAMPLE-02")
	var cancelBatch map[string]string
	apiRequest(t, handler, http.MethodPost, "/v1/batches", map[string]any{
		"code": "HTTP-BATCH-02", "method": "metals", "capacity": 1, "sample_ids": []string{second.ID},
	}, analyst.ID, http.StatusCreated, &cancelBatch)
	apiRequest(t, handler, http.MethodPost, "/v1/batches/"+cancelBatch["id"]+"/cancel?version=1", nil, analyst.ID, http.StatusOK, nil)
	var status string
	if err := pool.QueryRow(ctx, `SELECT status FROM samples WHERE id=$1`, second.ID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != string(domain.SampleReceived) {
		t.Fatalf("cancelled batch left sample status=%s", status)
	}
	var collected int
	if err := pool.QueryRow(ctx, `SELECT collected_samples FROM sampling_sites WHERE id=$1`, siteID).Scan(&collected); err != nil {
		t.Fatal(err)
	}
	if collected != 2 {
		t.Fatalf("site collected_samples=%d want=2", collected)
	}

	apiRequest(t, handler, http.MethodGet, "/v1/plans/"+planID+"/progress", nil, "", http.StatusOK, nil)
	apiRequest(t, handler, http.MethodGet, "/v1/plans/"+planID+"/report", nil, "", http.StatusOK, nil)
	apiRequest(t, handler, http.MethodGet, fmt.Sprintf("/v1/audit/sample/%s?limit=20", first.ID), nil, "", http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/plans/"+planID+"/close", map[string]any{"version": 3}, field.ID, http.StatusOK, nil)
}
