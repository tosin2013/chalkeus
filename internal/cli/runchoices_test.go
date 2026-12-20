package cli

import (
	"strings"
	"testing"

	"github.com/tosin2013/chalkeus/internal/config"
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
