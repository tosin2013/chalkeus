package cli

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/tosin2013/chalkeus/internal/config"
	"github.com/tosin2013/chalkeus/internal/images"
	"github.com/tosin2013/chalkeus/internal/readiness"
)

func budgetDefaults(t *testing.T, tg config.Target) images.Budget {
	t.Helper()
	b, code, why := images.ApplyItem(images.Resolve(images.Toolchain{}, "", tg), 0, 0, tg, 1)
	if code != "" {
		t.Fatal(code, why)
	}
	return b
}

// 059 part 2 (T020): the recommendation from past passing attempts.
func TestRecommendBudget(t *testing.T) {
	b := budgetDefaults(t, config.Target{MaxSpendCapUSD: 5, MaxWorkerDeadlineS: 5400})
	rows := []ModelRow{{PassingAttempts: 2, MaxPassSpendUSD: 1.90, MaxPassMinutes: 30}, {PassingAttempts: 1, MaxPassSpendUSD: 0.40, MaxPassMinutes: 41}}
	r := recommendBudget("documcp", readiness.RunChoices{}, b, rows)
	if r.BudgetUSD != 2.5 || r.DeadlineS != 52*60 || r.History.Passing != 3 {
		t.Fatalf("got %+v", r)
	}
	if got := budgetLine(r); got != "  - Budget recommended: $2.50, 52m — 3 passing attempts on documcp: at most $1.90 and 41 min; +25%" {
		t.Fatalf("line: %q", got)
	}
	// Parses back as the item's recommendation.
	rc := readiness.ParseRunChoices("### 001 — x  [status: planned]\n\n- **Notes:** n\n"+budgetLine(r)+"\n", "001")
	if rc.BudgetRecommended != 2.5 || rc.DeadlineRecommendedS != 52*60 {
		t.Fatalf("round trip: %+v", rc)
	}
	// Capped at the maximums.
	big := []ModelRow{{PassingAttempts: 2, MaxPassSpendUSD: 6, MaxPassMinutes: 100}}
	if r := recommendBudget("documcp", readiness.RunChoices{}, b, big); r.BudgetUSD != 5 || r.DeadlineS != 5400 || !strings.Contains(r.Reasons[0], "capped") {
		t.Fatalf("capped: %+v", r)
	}
	// Under 2 passing attempts: the defaults.
	if r := recommendBudget("documcp", readiness.RunChoices{}, b, rows[1:]); r.BudgetUSD != 1 || r.DeadlineS != 1200 || !strings.Contains(r.Reasons[0], "too little history on this target") {
		t.Fatalf("little history: %+v", r)
	}
	// Risk: high is noted, not used.
	hr := recommendBudget("documcp", readiness.RunChoices{Risk: "high"}, b, rows)
	if hr.BudgetUSD != 2.5 || !strings.Contains(strings.Join(hr.Reasons, ";"), "Risk: high") {
		t.Fatalf("high risk: %+v", hr)
	}
	raw, _ := json.Marshal(r)
	for _, k := range []string{`"budget_usd"`, `"deadline_s"`, `"reasons"`, `"history"`, `"passing"`, `"max_spend_usd"`, `"max_minutes"`, `"maximums"`} {
		if !strings.Contains(string(raw), k) {
			t.Errorf("json lacks %s: %s", k, raw)
		}
	}
}
