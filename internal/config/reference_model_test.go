package config

import (
	"strings"
	"testing"
)

// 057 research R3: the reference model and its problems.
func TestReferenceModel(t *testing.T) {
	c := targetCfg(t)
	twoProviders(t, c)
	c.Values["PILOT_MODEL"] = "deepseek/deepseek-v4-pro"
	one := Target{Name: "x"}
	if m := c.ReferenceModel(one); m != "" {
		t.Fatalf("one model, no setting: %q", m)
	}
	if code, _ := c.ReferenceModelProblem(one); code != "REFERENCE_MODEL_SAME" {
		t.Fatalf("no reference model: %q", code)
	}
	two := Target{Name: "x", Models: []string{"deepseek/deepseek-v4-pro", "opencode-go/glm-5.4"}}
	if m := c.ReferenceModel(two); m != "opencode-go/glm-5.4" {
		t.Fatalf("second listed model: %q", m)
	}
	if code, why := c.ReferenceModelProblem(two); code != "" {
		t.Fatalf("second model refused: %s %s", code, why)
	}
	same := two
	same.ReferenceModel = "deepseek/deepseek-v4-pro"
	if code, _ := c.ReferenceModelProblem(same); code != "REFERENCE_MODEL_SAME" {
		t.Fatalf("workers' first model allowed: %q", code)
	}
	c.Values["PILOT_REFERENCE_MODEL"] = "opencode-go/glm-5.4"
	if m := c.ReferenceModel(one); m != "opencode-go/glm-5.4" {
		t.Fatalf("forge.env: %q", m)
	}
	free := Target{Name: "x", Models: []string{"deepseek/deepseek-v4-pro"}, ReferenceModel: "opencode-go/muse-ember-1.1-free"}
	if code, _ := c.ReferenceModelProblem(free); code != "MODEL_FREE" {
		t.Fatalf("free without opt-in: %q", code)
	}
	free.FreeModels = "on"
	if code, why := c.ReferenceModelProblem(free); code != "" {
		t.Fatalf("free with opt-in: %s %s", code, why)
	}
	free.Private = "on"
	if code, _ := c.ReferenceModelProblem(free); code != "MODEL_FREE_PRIVATE" {
		t.Fatalf("free on a private target: %q", code)
	}
	if code, why := c.ReferenceModelProblem(Target{Name: "x", Models: []string{"deepseek/deepseek-v4-pro"}, ReferenceModel: "openai/gpt"}); code != "MODEL_PROVIDER" || !strings.Contains(why, "FORGE_REFERENCE_MODEL") {
		t.Fatalf("unconfigured provider: %s %s", code, why)
	}
}

func TestReferenceProfileSettings(t *testing.T) {
	c := targetCfg(t)
	writeTarget(t, c, "greeting", goodTarget)
	tg, err := c.LoadTarget("greeting", "")
	if err != nil {
		t.Fatal(err)
	}
	if tg.ReferenceMinTasks != 5 || tg.ReferenceAuto != "off" || tg.ReferenceModel != "" {
		t.Fatalf("defaults: %d %q %q", tg.ReferenceMinTasks, tg.ReferenceAuto, tg.ReferenceModel)
	}
	writeTarget(t, c, "greeting", goodTarget+"FORGE_REFERENCE_MODEL=opencode-go/glm-5.4\nFORGE_REFERENCE_MIN_TASKS=0\nFORGE_REFERENCE_AUTO=on\n")
	if tg, err = c.LoadTarget("greeting", ""); err != nil {
		t.Fatal(err)
	}
	if tg.ReferenceMinTasks != 0 || tg.ReferenceAuto != "on" || tg.ReferenceModel != "opencode-go/glm-5.4" {
		t.Fatalf("set: %d %q %q", tg.ReferenceMinTasks, tg.ReferenceAuto, tg.ReferenceModel)
	}
	for _, bad := range []string{"FORGE_REFERENCE_AUTO=yes\n", "FORGE_REFERENCE_MIN_TASKS=-1\n", "FORGE_REFERENCE_MODEL=noslash\n"} {
		writeTarget(t, c, "greeting", goodTarget+bad)
		if _, err := c.LoadTarget("greeting", ""); err == nil || !strings.Contains(err.Error(), "TARGET_INVALID") {
			t.Fatalf("%q accepted: %v", bad, err)
		}
	}
}
