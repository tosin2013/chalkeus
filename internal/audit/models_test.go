package audit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func au15Run(t *testing.T, state, manifest string) string {
	t.Helper()
	d := t.TempDir()
	_ = os.WriteFile(filepath.Join(d, "run.json"), []byte(state), 0o644)
	a := filepath.Join(d, "attempts", "007-1")
	_ = os.MkdirAll(a, 0o755)
	if manifest != "" {
		_ = os.WriteFile(filepath.Join(a, "manifests.yaml"), []byte(manifest), 0o644)
	}
	return d
}

const au15State = `{"models":["opencode-go/glm-5.4","deepseek/deepseek-v4-pro"],"attempt_models":{"007":{"1":{"model":"opencode-go/glm-5.4","chosen_by":"default"}}}}`

func TestAU15(t *testing.T) {
	if _, ok := modelsAU15(au15Run(t, `{"state":"succeeded"}`, "")); ok {
		t.Fatal("a run without a list gets no row")
	}
	r, ok := modelsAU15(au15Run(t, au15State, `- {name: PILOT_MODEL, value: "opencode-go/glm-5.4"}`))
	if !ok || r.Result != "pass" {
		t.Fatalf("recorded and listed: %+v", r)
	}
	r, _ = modelsAU15(au15Run(t, au15State, `- {name: PILOT_MODEL, value: "deepseek/deepseek-v4-pro"}`))
	if r.Result != "fail" || !strings.Contains(r.Detail, "recorded") {
		t.Fatalf("ran another model than recorded: %+v", r)
	}
	r, _ = modelsAU15(au15Run(t, au15State, `- {name: PILOT_MODEL, value: "zai/glm"}`))
	if r.Result != "fail" || !strings.Contains(r.Detail, "not in the run's list") {
		t.Fatalf("unlisted: %+v", r)
	}
}

func TestAU15RunChoices(t *testing.T) {
	item := `{"models":["deepseek/deepseek-v4-pro","opencode-go/glm-5.4"],"run_choices":{"model":"deepseek/deepseek-v4-pro","model_source":"item"},"attempt_models":{"007":{"1":{"model":"opencode-go/glm-5.4","chosen_by":"default"}}}}`
	r, _ := modelsAU15(au15Run(t, item, `- {name: PILOT_MODEL, value: "opencode-go/glm-5.4"}`))
	if r.Result != "fail" || !strings.Contains(r.Detail, "the item chose") {
		t.Fatalf("attempt 1 must use the item's model: %+v", r)
	}
	ok := strings.Replace(item, `"1":{"model":"opencode-go/glm-5.4","chosen_by":"default"}`, `"1":{"model":"deepseek/deepseek-v4-pro","chosen_by":"item"}`, 1)
	if r, _ := modelsAU15(au15Run(t, ok, `- {name: PILOT_MODEL, value: "deepseek/deepseek-v4-pro"}`)); r.Result != "pass" {
		t.Fatalf("item model used: %+v", r)
	}
	// Tamper: a free model added back to the list after a high-risk run skipped it.
	risk := `{"models":["opencode-go/beam-free","opencode-go/glm-5.4"],"run_choices":{"risk":"high","model_source":"target-default-free-skipped","excluded_free":["opencode-go/beam-free"]},"attempt_models":{"007":{"1":{"model":"opencode-go/beam-free","chosen_by":"default"}}}}`
	r, _ = modelsAU15(au15Run(t, risk, `- {name: PILOT_MODEL, value: "opencode-go/beam-free"}`))
	if r.Result != "fail" || !strings.Contains(r.Detail, "Risk: high") {
		t.Fatalf("free model on a high-risk item: %+v", r)
	}
}
