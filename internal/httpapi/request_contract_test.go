package httpapi

import (
	"encoding/json"
	"testing"
	"time"

	"environment-sample-platform/internal/repository"
)

func TestRepositoryInputsDecodePublicJSONFields(t *testing.T) {
	measuredAt := "2026-08-18T09:00:00Z"

	var sample repository.SampleInput
	decodeContractJSON(t, `{"plan_id":"plan-1","site_id":"site-1","external_code":"S-1","expires_at":"2026-08-18T10:00:00Z"}`, &sample)
	if sample.PlanID != "plan-1" || sample.SiteID != "site-1" || sample.ExternalCode != "S-1" || sample.ExpiresAt.IsZero() {
		t.Fatalf("sample input = %+v", sample)
	}

	var batch batchRequest
	decodeContractJSON(t, `{"code":"B-1","method":"metals","capacity":2,"sample_ids":["sample-1"]}`, &batch)
	if batch.Code != "B-1" || batch.Method != "metals" || batch.Capacity != 2 || len(batch.SampleIDs) != 1 {
		t.Fatalf("batch input = %+v", batch)
	}

	var result repository.ResultInput
	decodeContractJSON(t, `{"sample_id":"sample-1","batch_id":"batch-1","analyst_id":"analyst-1","value":2.5,"unit":"mg/L","limit_value":5,"measured_at":"`+measuredAt+`"}`, &result)
	if result.SampleID != "sample-1" || result.BatchID != "batch-1" || result.AnalystID != "analyst-1" || result.MeasuredAt.IsZero() {
		t.Fatalf("result input = %+v", result)
	}

	var disposition repository.DispositionInput
	decodeContractJSON(t, `{"sample_id":"sample-1","kind":"retest","reason":"verification","due_at":"2026-08-18T11:00:00Z"}`, &disposition)
	if disposition.SampleID != "sample-1" || disposition.Kind != "retest" || disposition.DueAt.IsZero() {
		t.Fatalf("disposition input = %+v", disposition)
	}

	if result.MeasuredAt.Format(time.RFC3339) != measuredAt {
		t.Fatalf("measured_at = %s", result.MeasuredAt.Format(time.RFC3339))
	}
}

func decodeContractJSON(t *testing.T, value string, destination any) {
	t.Helper()
	if err := json.Unmarshal([]byte(value), destination); err != nil {
		t.Fatal(err)
	}
}
