package audit

import (
	"strings"
	"testing"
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
