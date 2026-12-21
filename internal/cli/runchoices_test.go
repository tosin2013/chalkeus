package cli

import (
	"strings"
	"testing"

	"github.com/tosin2013/chalkeus/internal/config"
	"github.com/tosin2013/chalkeus/internal/images"
	"github.com/tosin2013/chalkeus/internal/readiness"
)

func nameFree(m string) bool { return config.IsFreeName(m) }

const (
	rFree = "opencode-go/beam-free"
	rGLM  = "opencode-go/glm-5.4"
	rDS   = "deepseek/deepseek-v4-pro"
)

func TestRecommendBestFirstAttemptRate(t *testing.T) {
	tg := config.Target{Name: "documcp", FreeModels: "on"}
	rows := []ModelRow{
		{Model: rGLM, Target: "documcp", Items: 4, FirstAttemptPasses: 2},
		{Model: rDS, Target: "documcp", Items: 3, FirstAttemptPasses: 3},
		{Model: rDS, Target: "other", Items: 9, FirstAttemptPasses: 0}, // another target: ignored
	}
	r, code, _ := recommend([]string{rGLM, rDS}, readiness.RunChoices{}, nameFree, tg, rows)
	if code != "" || r.Model != rDS || !strings.Contains(recommendLine(r), "3 of 3 items passed on the first attempt on documcp") {
		t.Fatalf("%s %+v", code, r)
	}
	if !strings.HasPrefix(recommendLine(r), "  - Model recommended: "+rDS+" — ") {
		t.Fatalf("paste line: %q", recommendLine(r))
	}
	// One item is too little history: the list's first model.
	r, _, _ = recommend([]string{rGLM, rDS}, readiness.RunChoices{}, nameFree, tg, []ModelRow{{Model: rDS, Target: "documcp", Items: 1, FirstAttemptPasses: 1}})
	if r.Model != rGLM || !strings.Contains(r.Reasons[0], "no model has 2 or more items") {
		t.Fatalf("no history: %+v", r)
	}
	// Ties: list order.
	r, _, _ = recommend([]string{rGLM, rDS}, readiness.RunChoices{}, nameFree, tg, []ModelRow{
		{Model: rDS, Target: "documcp", Items: 2, FirstAttemptPasses: 1}, {Model: rGLM, Target: "documcp", Items: 2, FirstAttemptPasses: 1}})
	if r.Model != rGLM {
		t.Fatalf("tie: %+v", r)
	}
}

func TestRecommendHighRisk(t *testing.T) {
	tg := config.Target{Name: "documcp", FreeModels: "on"}
	rows := []ModelRow{{Model: rFree, Target: "documcp", Items: 5, FirstAttemptPasses: 5}}
	r, code, _ := recommend([]string{rFree, rGLM}, readiness.RunChoices{Risk: "high"}, nameFree, tg, rows)
	if code != "" || r.Model != rGLM || len(r.Excluded) != 1 || r.Excluded[0]["model"] != rFree {
		t.Fatalf("free excluded for high risk: %s %+v", code, r)
	}
	if !strings.Contains(recommendLine(r), "Risk: high: free models excluded") {
		t.Fatalf("reason: %q", recommendLine(r))
	}
	if _, code, _ := recommend([]string{rFree}, readiness.RunChoices{Risk: "high"}, nameFree, tg, nil); code != "ITEM_NO_ALLOWED_MODEL" {
		t.Fatalf("nothing eligible: %s", code)
	}
}

func TestGateModelLine(t *testing.T) {
	tg := config.Target{Name: "documcp", FreeModels: "on"}
	line, code, _ := gateModelLine([]string{rGLM, rDS}, readiness.RunChoices{Model: rDS, Recommended: rDS}, nameFree, tg)
	if code != "" || line != "model: "+rDS+" (from the item's entry); recommended: "+rDS+" (matches)" {
		t.Fatalf("%s %q", code, line)
	}
	line, _, _ = gateModelLine([]string{rFree, rGLM}, readiness.RunChoices{Risk: "high"}, nameFree, tg)
	if line != "model: "+rGLM+" (target default; free models skipped: Risk: high); recommended: none" {
		t.Fatalf("%q", line)
	}
	if _, code, _ := gateModelLine([]string{rGLM}, readiness.RunChoices{Model: rDS}, nameFree, tg); code != "ITEM_MODEL_NOT_LISTED" {
		t.Fatalf("unlisted: %s", code)
	}
}

// 059 part 2 (T014): forge gate's budget line, or the refusal.
func TestGateBudgetLine(t *testing.T) {
	tc := images.Toolchain{}
	tg := config.Target{Name: "documcp", MaxSpendCapUSD: 5, MaxWorkerDeadlineS: 5400}
	line, code, _ := gateBudgetLine(tc, tg, readiness.RunChoices{Budget: 3, DeadlineS: 3600}, "1.00", 2)
	want := "budget: spend cap $3.00 per attempt (from the item's entry), deadline 60 min per attempt (from the item's entry); max $5.00 / 90 min; run at most $9.00 (3 attempts)"
	if code != "" || line != want {
		t.Fatalf("got %q %s\nwant %q", line, code, want)
	}
	if line, _, _ := gateBudgetLine(tc, config.Target{Name: "documcp"}, readiness.RunChoices{}, "1.00", 2); !strings.Contains(line, "$1.00 per attempt (default)") || !strings.Contains(line, "max: the defaults") {
		t.Fatalf("defaults: %q", line)
	}
	if _, code, why := gateBudgetLine(tc, config.Target{Name: "documcp"}, readiness.RunChoices{Budget: 3}, "1.00", 2); code != "ITEM_BUDGET_OVER_MAX" || !strings.Contains(why, "$1.00") {
		t.Fatalf("refusal: %s %s", code, why)
	}
}
