package audit

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/tosin2013/chalkeus/internal/images"
)

const au16State = `{"budget":{"worker":{"deadline_s":3600},"spend_cap_usd":3,"spend_source":"item","deadline_source":"item","max_spend_cap_usd":5,"max_deadline_s":5400}}`

const au16Manifest = "spec:\n  activeDeadlineSeconds: 3600\n            - {name: PILOT_SPEND_CAP_USD, value: \"3.00\"}\n"

// 059 part 2 (T015): AU16 checks each attempt's manifest against the run's recorded budget.
func TestAU16(t *testing.T) {
	r, ok := budgetAU16(au15Run(t, au16State, au16Manifest))
	if !ok || r.Result != "pass" {
		t.Fatalf("matching manifest: %+v", r)
	}
	// Tamper: the manifest's deadline or spend cap edited.
	r, _ = budgetAU16(au15Run(t, au16State, strings.Replace(au16Manifest, "3600", "7200", 1)))
	if r.Result != "fail" || !strings.Contains(r.Detail, "worker deadline 7200") {
		t.Fatalf("edited deadline: %+v", r)
	}
	r, _ = budgetAU16(au15Run(t, au16State, strings.Replace(au16Manifest, `"3.00"`, `"9.00"`, 1)))
	if r.Result != "fail" || !strings.Contains(r.Detail, "worker spend cap") {
		t.Fatalf("edited spend cap: %+v", r)
	}
	// Tamper: the recorded value raised above the recorded maximum.
	r, _ = budgetAU16(au15Run(t, strings.Replace(au16State, `"spend_cap_usd":3`, `"spend_cap_usd":8`, 1), strings.Replace(au16Manifest, `"3.00"`, `"8.00"`, 1)))
	if r.Result != "fail" || !strings.Contains(r.Detail, "above the recorded maximum") {
		t.Fatalf("value above maximum: %+v", r)
	}
	// No item choice, fixture runs and older runs: no row.
	for _, st := range []string{
		`{"budget":{"worker":{"deadline_s":1200},"spend_cap_usd":1,"spend_source":"default","deadline_source":"default"}}`,
		`{"budget":{"worker":{"deadline_s":1200},"source":"default"}}`,
		`{"state":"succeeded"}`,
	} {
		if _, ok := budgetAU16(au15Run(t, st, au16Manifest)); ok {
			t.Errorf("%s: want no row", st)
		}
	}
}

// 030 T031: AU17 compares run.json's budget with the roles' budget approved in the mode; runs
// without budget_roles in their mode get no row.
func TestAU17(t *testing.T) {
	b := images.Budget{Worker: images.Role{CPU: "2", Memory: "2Gi", DeadlineS: 1200}, Grader: images.Role{CPU: "3", Memory: "2Gi", DeadlineS: 600, CommandTimeoutS: 300},
		Prefetch: images.Role{CPU: "3", Memory: "2Gi", DeadlineS: 600}, Author: images.Role{CPU: "2", Memory: "2Gi", DeadlineS: 1200}, Raised: []string{"FORGE_GRADER_CPU"}}
	state := func(approved string) string {
		j, _ := json.Marshal(map[string]any{"budget": b, "mode": map[string]any{"name": "step-by-step", "budget_roles": approved}})
		return string(j)
	}
	if r, ok := budgetAU17(au15Run(t, state(b.RolesLine()), "")); !ok || r.Result != "pass" {
		t.Fatalf("%v %+v", ok, r)
	}
	if r, _ := budgetAU17(au15Run(t, state(strings.Replace(b.RolesLine(), "3*", "4*", 1)), "")); r.Result != "fail" {
		t.Fatalf("%+v", r)
	}
	if _, ok := budgetAU17(au15Run(t, `{"mode":{"name":"step-by-step"},"budget":{"worker":{"deadline_s":1200}}}`, "")); ok {
		t.Fatal("a run from before 030 Phase 6 must get no row")
	}
}
