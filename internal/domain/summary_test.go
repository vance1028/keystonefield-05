package domain

import "testing"

func TestStatusCountsIncludesOnlyObservedStatuses(t *testing.T) {
	counts := StatusCounts([]Sample{{Status: SampleReceived}, {Status: SampleReceived}, {Status: SampleRejected}})
	if counts[SampleReceived] != 2 || counts[SampleRejected] != 1 || counts[SampleApproved] != 0 {
		t.Fatalf("counts=%v", counts)
	}
}

func TestPlanProgressCompleteRequiresNoRejectedSamples(t *testing.T) {
	progress := PlanProgress{Required: 2, Collected: 2}
	if !progress.Complete() {
		t.Fatal("complete progress rejected")
	}
	progress.Rejected = 1
	if progress.Complete() {
		t.Fatal("rejected progress marked complete")
	}
}

func TestOperatorCanAction(t *testing.T) {
	operator := Operator{ID: "o", Name: "Supervisor", Role: RoleSupervisor}
	if !operator.Can("dispose") || !operator.Can("review_result") {
		t.Fatal("supervisor permissions missing")
	}
	field := Operator{ID: "f", Name: "Field", Role: RoleFieldAgent}
	if field.Can("dispose") {
		t.Fatal("field agent can dispose")
	}
}
