package pipeline

import (
	"strings"
	"testing"

	"github.com/tosin2013/chalkeus/internal/config"
	"github.com/tosin2013/chalkeus/internal/decisions"
	"github.com/tosin2013/chalkeus/internal/readiness"
)

const (
	freeM = "opencode-go/beam-free"
	glmM  = "opencode-go/glm-5.4"
	dsM   = "deepseek/deepseek-v4-pro"
)

// US1: the item names its model.
func TestRunChoicesItemModel(t *testing.T) {
	p, r, _ := modelsP(t, config.Target{Name: "documcp", Models: []string{glmM, dsM}})
	if code, why := p.checkModelsFor(r, readiness.RunChoices{Model: dsM}); code != "" {
		t.Fatalf("%s %s", code, why)
	}
	if got := runModels(r); strings.Join(got, ",") != dsM+","+glmM {
		t.Fatalf("effective order: %v", got)
	}
	if c := runChoices(r); c["model_source"] != "item" || c["matched"] != "none" {
		t.Fatalf("run_choices: %v", c)
	}
	if m := attemptModel(r, "007", 1); m != dsM {
		t.Fatalf("attempt 1: %s", m)
	}
	am := attemptModels(r)["007"].(map[string]any)["1"].(map[string]any)
	if am["chosen_by"] != "item" {
		t.Fatalf("chosen_by: %v", am)
	}
	if m := nextModel(r, "007", 2); m != glmM {
		t.Fatalf("retry follows the list after the item's model: %s", m)
	}
	if ml := modelLine(r); !strings.Contains(ml, "model: "+dsM+", from the item's entry") {
		t.Fatalf("mode line: %q", ml)
	}
}

func TestRunChoicesNoLinesUnchanged(t *testing.T) {
	p, r, _ := modelsP(t, config.Target{Name: "documcp", Models: []string{glmM, dsM}})
	if code, _ := p.checkModelsFor(r, readiness.RunChoices{}); code != "" {
		t.Fatal(code)
	}
	if runChoices(r) != nil || r.State["target_models"] != nil {
		t.Fatal("no choices: nothing new is recorded")
	}
	if ml := modelLine(r); ml != "model: "+glmM+" (list: "+glmM+", "+dsM+")" {
		t.Fatalf("mode line unchanged: %q", ml)
	}
}

func TestRunChoicesRefusals(t *testing.T) {
	cases := []struct {
		target config.Target
		rc     readiness.RunChoices
		code   string
	}{
		{config.Target{Name: "x", Models: []string{glmM}}, readiness.RunChoices{Model: dsM}, "ITEM_MODEL_NOT_LISTED"},
		{config.Target{Name: "x", Models: []string{glmM}}, readiness.RunChoices{Model: freeM}, "ITEM_MODEL_FREE_NOT_ALLOWED"},
		{config.Target{Name: "x"}, readiness.RunChoices{Model: glmM}, "ITEM_MODEL_NOT_LISTED"}, // forge.env's model only
		{config.Target{Name: "x", Models: []string{freeM}, FreeModels: "on"}, readiness.RunChoices{Risk: "high"}, "ITEM_NO_ALLOWED_MODEL"},
		{config.Target{Name: "x", Models: []string{glmM}, Private: "on"}, readiness.RunChoices{Model: freeM}, "MODEL_FREE_PRIVATE"},
	}
	for _, c := range cases {
		p, r, _ := modelsP(t, c.target)
		if code, why := p.checkModelsFor(r, c.rc); code != c.code {
			t.Errorf("%v %+v: got %s (%s), want %s", c.target.Models, c.rc, code, why, c.code)
		}
	}
}

// US2: high-risk items skip free models unless they name one.
func TestRunChoicesHighRisk(t *testing.T) {
	p, r, _ := modelsP(t, config.Target{Name: "documcp", Models: []string{freeM, glmM}, FreeModels: "on"})
	if code, why := p.checkModelsFor(r, readiness.RunChoices{Risk: "high"}); code != "" {
		t.Fatalf("%s %s", code, why)
	}
	if got := runModels(r); strings.Join(got, ",") != glmM {
		t.Fatalf("free skipped: %v", got)
	}
	if c := runChoices(r); c["model_source"] != "target-default-free-skipped" {
		t.Fatalf("source: %v", c)
	}
	if ml := modelLine(r); !strings.Contains(ml, "free models skipped (Risk: high)") {
		t.Fatalf("mode line: %q", ml)
	}
	if m := attemptModel(r, "007", 1); m != glmM {
		t.Fatalf("attempt 1: %s", m)
	}
	r.State["state"], r.State["pending"] = "paused(awaiting-retry)", map[string]any{"task": "007", "n": 2}
	if code, msg := decisions.RecordModel(r, "retry", "harness", "", nil, freeM); code != 2 || !strings.Contains(msg, "ITEM_MODEL_FREE_HIGH_RISK") {
		t.Fatalf("a free retry model must be refused: %d %s", code, msg)
	}
	if r.State["state"] != "paused(awaiting-retry)" {
		t.Fatal("the pause stays")
	}
}

func TestRunChoicesHighRiskNamedFree(t *testing.T) {
	p, r, _ := modelsP(t, config.Target{Name: "documcp", Models: []string{glmM, freeM}, FreeModels: "on"})
	if code, why := p.checkModelsFor(r, readiness.RunChoices{Risk: "high", Model: freeM}); code != "" {
		t.Fatalf("%s %s", code, why)
	}
	if got := runModels(r); strings.Join(got, ",") != freeM+","+glmM {
		t.Fatalf("named free model first, nothing skipped: %v", got)
	}
	if ml := modelLine(r); !strings.Contains(ml, "chosen in planning for a high-risk item; a free model may train on requests") {
		t.Fatalf("mode line: %q", ml)
	}
}

// US3: the recommendation is recorded, never used.
func TestRunChoicesRecommendation(t *testing.T) {
	p, r, _ := modelsP(t, config.Target{Name: "documcp", Models: []string{glmM, dsM}})
	if code, _ := p.checkModelsFor(r, readiness.RunChoices{Recommended: dsM, RecommendedReasons: "why"}); code != "" {
		t.Fatal(code)
	}
	if got := runModels(r); got[0] != glmM {
		t.Fatalf("a recommendation never chooses: %v", got)
	}
	if c := runChoices(r); c["matched"] != "false" || c["recommended_listed"] != true {
		t.Fatalf("run_choices: %v", c)
	}
	if ml := modelLine(r); !strings.Contains(ml, "recommended: "+dsM+" (differs)") {
		t.Fatalf("mode line: %q", ml)
	}
	p, r, _ = modelsP(t, config.Target{Name: "documcp", Models: []string{glmM, dsM}})
	_, _ = p.checkModelsFor(r, readiness.RunChoices{Model: dsM, Recommended: dsM})
	if c := runChoices(r); c["matched"] != "true" || !strings.Contains(modelLine(r), "recommended: same") {
		t.Fatalf("matched: %v %q", c, modelLine(r))
	}
	p, r, _ = modelsP(t, config.Target{Name: "documcp", Models: []string{glmM}})
	if code, _ := p.checkModelsFor(r, readiness.RunChoices{Recommended: "zai/gone"}); code != "" {
		t.Fatalf("a stale recommendation is not refused: %s", code)
	}
	if !strings.Contains(modelLine(r), "not one of the target's models; ignored") {
		t.Fatalf("stale noted: %q", modelLine(r))
	}
}
