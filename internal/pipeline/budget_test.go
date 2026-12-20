package pipeline

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/tosin2013/chalkeus/internal/config"
	"github.com/tosin2013/chalkeus/internal/evidence"
	"github.com/tosin2013/chalkeus/internal/readiness"
)

// budgetP is an item run's P with forge.env's spend cap at $1.00.
func budgetP(t *testing.T, tg config.Target, rc readiness.RunChoices) (*P, *evidence.Run, func() map[string]any) {
	t.Helper()
	p, r, _ := newP(t)
	p.Cfg.Values["PILOT_SPEND_CAP_USD"] = "1.00"
	tg.Name, tg.Repo, tg.Branch = "documcp", "o/documcp", "main"
	p.Target = tg
	p.itemRC = &rc
	run := func() map[string]any { b, _ := r.State["budget"].(map[string]any); return b }
	if code, why := p.checkBudget(r); code != "" {
		t.Fatalf("%s %s", code, why)
	}
	return p, r, run
}

// US1 AS1, FR-003, FR-007 (T010, T012, T013): the item's values are used, stored and staged.
func TestItemBudgetUsed(t *testing.T) {
	p, r, stored := budgetP(t, config.Target{MaxSpendCapUSD: 5, MaxWorkerDeadlineS: 5400}, readiness.RunChoices{Budget: 3, DeadlineS: 3600})
	b := stored()
	if b["spend_cap_usd"] != 3.0 || b["spend_source"] != "item" || b["deadline_source"] != "item" || b["max_spend_cap_usd"] != 5.0 {
		t.Fatalf("stored budget: %v", b)
	}
	lim := p.workerLimits(r)
	if lim.SpendCapUSD != 3 || lim.DeadlineS != 3600 || lim.SpendCap("1.00") != "3.00" {
		t.Fatalf("worker limits: %+v", lim)
	}
	if m := p.ModeOf(); fmt.Sprint(m["spend_cap_usd"]) != "3.0" || m["worker_deadline_s"] != 3600 {
		t.Fatalf("mode: %v", m)
	}
	line := p.budget.Line(p.Cfg.RetryLimit())
	for _, w := range []string{"spend cap $3.00 per attempt (from the item's entry)", "deadline 60 min per attempt (from the item's entry)", "max $5.00 / 90 min", "run at most $9.00"} {
		if !strings.Contains(line, w) {
			t.Errorf("mode line %q lacks %q", line, w)
		}
	}
	// Quickstart 3 / US2 AS3 (T019): a forge.env edit or a changed Notes line after the start
	// doesn't change a resumed run's limits.
	p.budget = nil
	p.Cfg.Values["PILOT_SPEND_CAP_USD"] = "9.00"
	p.itemRC = &readiness.RunChoices{Budget: 4, DeadlineS: 4200}
	if lim := p.workerLimits(r); lim.SpendCapUSD != 3 || lim.DeadlineS != 3600 {
		t.Fatalf("resumed run must keep its budget: %+v", lim)
	}
	if code, _ := p.checkBudget(r); code != "" || p.budget.SpendCapUSD != 3 {
		t.Fatalf("re-check of a started run: %s %+v", code, p.budget)
	}
}

// FR-004 (T011): over the maximum refuses, and nothing is stored.
func TestItemBudgetOverMax(t *testing.T) {
	p, r, _ := newP(t)
	p.Cfg.Values["PILOT_SPEND_CAP_USD"] = "1.00"
	p.Target = config.Target{Name: "documcp", Repo: "o/documcp", Branch: "main"}
	p.itemRC = &readiness.RunChoices{Budget: 3}
	code, why := p.checkBudget(r)
	if code != "ITEM_BUDGET_OVER_MAX" || !strings.Contains(why, "$1.00") || !strings.Contains(why, "FORGE_MAX_SPEND_CAP_USD") {
		t.Fatalf("%s %s", code, why)
	}
	if _, ok := r.State["budget"]; ok || p.budget != nil {
		t.Fatal("a refused run must not store a budget")
	}
}

// FR-013 (T016): an item without lines has the defaults, today's mode keys, and no item choice.
func TestItemBudgetNoLinesUnchanged(t *testing.T) {
	p, _, stored := budgetP(t, config.Target{}, readiness.RunChoices{})
	if b := stored(); b["spend_cap_usd"] != 1.0 || b["spend_source"] != "default" || b["deadline_source"] != "default" {
		t.Fatalf("stored: %v", b)
	}
	if p.budget.ItemChoice() {
		t.Fatal("no item choice")
	}
	m := p.ModeOf()
	var keys []string
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	if strings.Join(keys, ",") != "name,retry_limit,spend_cap_usd,token_cap,worker_deadline_s" || fmt.Sprint(m["spend_cap_usd"]) != "1.0" {
		t.Fatalf("mode: %v", m)
	}
	if line := p.budget.Line(2); !strings.Contains(line, "(default)") || !strings.Contains(line, "max: the defaults") {
		t.Fatalf("line: %q", line)
	}
}

// A fixture run keeps today's budget: no spend cap is stored, so the worker reads forge.env.
func TestFixtureBudgetUnchanged(t *testing.T) {
	p, r, _ := newP(t)
	p.Cfg.Values["PILOT_SPEND_CAP_USD"] = "1.00"
	if code, _ := p.checkBudget(r); code != "" {
		t.Fatal(code)
	}
	if b, _ := r.State["budget"].(map[string]any); b["spend_cap_usd"] != nil || p.workerLimits(r).SpendCapUSD != 0 {
		t.Fatalf("fixture budget: %v", b)
	}
}

// US3 AS4–AS5, FR-011 (T023): the run records the recommendation and whether it was followed.
func TestItemBudgetRecommendationRecorded(t *testing.T) {
	maxed := config.Target{MaxSpendCapUSD: 5, MaxWorkerDeadlineS: 5400}
	for name, c := range map[string]struct {
		rc   readiness.RunChoices
		want string
		over bool
	}{
		"matches":      {readiness.RunChoices{Budget: 2.5, DeadlineS: 3000, BudgetRecommended: 2.5, DeadlineRecommendedS: 3000}, "matches", false},
		"differs":      {readiness.RunChoices{Budget: 3, BudgetRecommended: 2.5, DeadlineRecommendedS: 3000}, "differs", false},
		"none":         {readiness.RunChoices{Budget: 3}, "none", false},
		"over the max": {readiness.RunChoices{BudgetRecommended: 8, DeadlineRecommendedS: 3000}, "differs", true},
	} {
		p, r, _ := budgetP(t, maxed, c.rc)
		rcm, _ := r.State["run_choices"].(map[string]any)
		if rcm["budget_matched"] != c.want || (rcm["budget_recommended_over_max"] == true) != c.over {
			t.Errorf("%s: %v", name, rcm)
		}
		if p.budget.SpendCapUSD == 8 {
			t.Errorf("%s: a recommendation must never set the limit", name)
		}
	}
	// No budget lines: nothing recorded (part 1's no-choice runs stay unchanged).
	if _, r, _ := budgetP(t, maxed, readiness.RunChoices{}); r.State["run_choices"] != nil {
		t.Fatalf("no lines: %v", r.State["run_choices"])
	}
}
