package pipeline

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tosin2013/chalkeus/internal/catalog"
	"github.com/tosin2013/chalkeus/internal/config"
	"github.com/tosin2013/chalkeus/internal/decisions"
	"github.com/tosin2013/chalkeus/internal/evidence"
)

// modelsP is newP with an operator config holding deepseek and opencode-go, and a test catalogue.
func modelsP(t *testing.T, target config.Target) (*P, *evidence.Run, *strings.Builder) {
	t.Helper()
	p, r, out := newP(t)
	d := t.TempDir()
	md := filepath.Join(d, "opencode")
	_ = os.MkdirAll(md, 0o700)
	doc := `{"model":"deepseek/deepseek-v4-pro","providers":{
 "deepseek":{"models":{},"settings":{"apiKey":"{file:~/.config/opencode/deepseek_api_key}","baseURL":"https://ds.invalid/v1"}},
 "opencode-go":{"models":{},"settings":{"apiKey":"{file:~/.config/opencode/opencode-go_api_key}","baseURL":"https://go.invalid/v1"}}}}`
	for n, b := range map[string]string{"opencode.json": doc, "deepseek_api_key": "k1", "opencode-go_api_key": "k2"} {
		_ = os.WriteFile(filepath.Join(md, n), []byte(b), 0o600)
	}
	p.Cfg.ModelDir, p.Cfg.ConfigDir = md, d
	p.Cfg.Values["PILOT_MODEL"] = "deepseek/deepseek-v4-pro"
	p.Target = target
	if p.Target.FreeModels == "" {
		p.Target.FreeModels = "off"
	}
	old := loadCatalog
	t.Cleanup(func() { loadCatalog = old })
	loadCatalog = func(*config.Config) (*catalog.Catalog, string, error) {
		raw, err := os.ReadFile("../catalog/testdata/api.json")
		if err != nil {
			t.Fatal(err)
		}
		c, err := catalog.Parse(raw)
		return c, "", err
	}
	var sb strings.Builder
	p.Out = &sb
	_ = out
	return p, r, &sb
}

func TestCheckModelsDefaultAndList(t *testing.T) {
	p, r, _ := modelsP(t, config.Target{Name: "documcp"})
	if code, why := p.checkModels(r); code != "" {
		t.Fatalf("forge.env's model: %s %s", code, why)
	}
	if got := runModels(r); len(got) != 1 || got[0] != "deepseek/deepseek-v4-pro" {
		t.Fatalf("default list: %v", got)
	}
	if e := modelEntry(r, "deepseek/deepseek-v4-pro"); e == nil || e.Context != 128000 {
		t.Fatalf("the run keeps the catalogue entry: %+v", e)
	}
	p, r, _ = modelsP(t, config.Target{Name: "documcp", Models: []string{"opencode-go/glm-5.4", "deepseek/deepseek-v4-pro"}})
	if code, _ := p.checkModels(r); code != "" {
		t.Fatal(code)
	}
	if ml := modelLine(r); ml != "model: opencode-go/glm-5.4 (list: opencode-go/glm-5.4, deepseek/deepseek-v4-pro)" {
		t.Fatalf("mode line: %q", ml)
	}
}

func TestCheckModelsRefusals(t *testing.T) {
	cases := []struct {
		target config.Target
		code   string
	}{
		{config.Target{Name: "x", Models: []string{"zai/glm-5"}}, "MODEL_PROVIDER"},
		{config.Target{Name: "x", Models: []string{"opencode-go/beam-free"}}, "MODEL_FREE"},
		{config.Target{Name: "x", Models: []string{"opencode-go/beam-free"}, FreeModels: "on", Private: "on"}, "MODEL_FREE_PRIVATE"},
		{config.Target{Name: "x", Models: []string{"opencode-go/nope"}}, "MODEL_UNKNOWN"},
		{config.Target{Name: "x", Models: []string{"opencode-go/no-tools"}}, "MODEL_NO_TOOLS"},
	}
	for _, c := range cases {
		p, r, _ := modelsP(t, c.target)
		if code, why := p.checkModels(r); code != c.code {
			t.Errorf("%v: got %s (%s), want %s", c.target.Models, code, why, c.code)
		}
		if len(runModels(r)) != 0 {
			t.Errorf("%v: a refused run keeps no list", c.target.Models)
		}
	}
	p, r, _ := modelsP(t, config.Target{Name: "x", Models: []string{"opencode-go/beam-free"}, FreeModels: "on"})
	if code, _ := p.checkModels(r); code != "" {
		t.Fatalf("free with the opt-in: %s", code)
	}
	if !strings.Contains(modelLine(r), "may train on requests") {
		t.Fatalf("the mode says a free model may train: %q", modelLine(r))
	}
}

func TestRetryModelDefaultAndChoice(t *testing.T) {
	p, r, out := modelsP(t, config.Target{Name: "documcp", Models: []string{"opencode-go/glm-5.4", "deepseek/deepseek-v4-pro"}})
	if code, _ := p.checkModels(r); code != "" {
		t.Fatal(code)
	}
	if m := attemptModel(r, "007", 1); m != "opencode-go/glm-5.4" {
		t.Fatalf("attempt 1: %s", m)
	}
	if m := nextModel(r, "007", 2); m != "deepseek/deepseek-v4-pro" {
		t.Fatalf("retry default: %s", m)
	}
	// Approved with the first model again (052 US2): the retry keeps it.
	r.State["state"], r.State["pending"] = "paused(awaiting-retry)", map[string]any{"task": "007", "n": 2}
	if code, msg := decisions.RecordModel(r, "retry", "harness", "", nil, "zai/glm-5"); code != 2 || !strings.Contains(msg, "not one of this run's models") {
		t.Fatalf("unlisted: %d %s", code, msg)
	}
	if code, msg := decisions.RecordModel(r, "retry", "harness", "", nil, "opencode-go/glm-5.4"); code != 0 || !strings.Contains(msg, "with model opencode-go/glm-5.4") {
		t.Fatalf("listed: %d %s", code, msg)
	}
	ok, _ := p.confirmRetry(r, "007", 2, 3)
	if !ok {
		t.Fatal("the recorded approval should be used")
	}
	if !strings.Contains(out.String(), "The retry will use deepseek/deepseek-v4-pro") {
		t.Fatalf("pause shows the default: %s", out.String())
	}
	if m := recordedModel(r, "007", 2); m != "opencode-go/glm-5.4" {
		t.Fatalf("attempt 2's model: %s", m)
	}
	// Attempt 3 by default follows attempt 2's model in the list.
	if m := nextModel(r, "007", 3); m != "deepseek/deepseek-v4-pro" {
		t.Fatalf("after glm: %s", m)
	}
	setAttemptModel(r, "007", 3, "deepseek/deepseek-v4-pro", "default", "")
	if m := nextModel(r, "007", 4); m != "deepseek/deepseek-v4-pro" {
		t.Fatalf("the last model repeats: %s", m)
	}
}

func TestNoListKeepsOldBehaviour(t *testing.T) {
	_, r, _ := newP(t)
	if runModels(r) != nil || modelLine(r) != "" || retryModelLine(r, "A", 2) != "" {
		t.Fatal("a run without a list shows nothing new")
	}
	r.State["state"], r.State["pending"] = "paused(awaiting-retry)", map[string]any{"task": "A", "n": 2}
	if code, _ := decisions.RecordModel(r, "retry", "harness", "", nil, "p/m"); code != 2 {
		t.Fatal("--model needs a run with a list")
	}
}
