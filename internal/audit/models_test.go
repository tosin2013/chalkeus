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
