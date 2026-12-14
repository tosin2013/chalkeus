package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// twoProviders writes an operator model dir with deepseek and opencode-go (052).
func twoProviders(t *testing.T, c *Config) {
	t.Helper()
	c.ModelDir = filepath.Join(c.ConfigDir, "opencode")
	if err := os.MkdirAll(c.ModelDir, 0o700); err != nil {
		t.Fatal(err)
	}
	doc := `{"$schema":"https://opencode.ai/config.json","model":"deepseek/deepseek-v4-pro","providers":{
 "deepseek":{"models":{"deepseek-v4-pro":{}},"settings":{"apiKey":"{file:~/.config/opencode/deepseek_api_key}","baseURL":"https://ds.invalid/v1"}},
 "opencode-go":{"models":{"glm-5.4":{}},"settings":{"apiKey":"{file:~/.config/opencode/opencode-go_api_key}","baseURL":"https://go.invalid/v1"}}}}`
	for name, body := range map[string]string{"opencode.json": doc, "deepseek_api_key": "ds-secret\n", "opencode-go_api_key": "go-secret\n"} {
		if err := os.WriteFile(filepath.Join(c.ModelDir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestTargetModels(t *testing.T) {
	c := targetCfg(t)
	writeTarget(t, c, "greeting", goodTarget)
	got, err := c.LoadTarget("greeting", "tosin2013/specfoundry")
	if err != nil || len(got.Models) != 0 || got.Private != "off" {
		t.Fatalf("default: %v %v %q", err, got.Models, got.Private)
	}
	if m := c.Models(got); len(m) != 1 || m[0] != "p/m" {
		t.Fatalf("without a list the worker model applies: %v", m)
	}
	writeTarget(t, c, "greeting", goodTarget+"FORGE_MODELS=opencode-go/glm-5.4, opencode-go/kimi-k3.1-pro\nFORGE_PRIVATE=on\n")
	if got, err = c.LoadTarget("greeting", "tosin2013/specfoundry"); err != nil || got.Private != "on" {
		t.Fatalf("list: %v %q", err, got.Private)
	}
	if m := c.Models(got); strings.Join(m, ",") != "opencode-go/glm-5.4,opencode-go/kimi-k3.1-pro" {
		t.Fatalf("models: %v", m)
	}
	for _, bad := range []string{"FORGE_MODELS=glm\n", "FORGE_MODELS=a/b,a/b\n", "FORGE_PRIVATE=yes\n"} {
		writeTarget(t, c, "greeting", goodTarget+bad)
		if _, err := c.LoadTarget("greeting", "tosin2013/specfoundry"); err == nil {
			t.Fatalf("%q: want a refusal", bad)
		}
	}
}

func TestProvidersAndProblems(t *testing.T) {
	c := targetCfg(t)
	twoProviders(t, c)
	ps, err := c.Providers()
	if err != nil || len(ps) != 2 || ps[0].ID != "deepseek" || ps[1].KeyFile != "opencode-go_api_key" {
		t.Fatalf("providers: %v %+v", err, ps)
	}
	if why := c.ProviderProblem("opencode-go/glm-5.4"); why != "" {
		t.Fatal(why)
	}
	if why := c.ProviderProblem("zai/glm"); !strings.Contains(why, "not configured") {
		t.Fatalf("unconfigured: %q", why)
	}
	_ = os.Remove(filepath.Join(c.ModelDir, "opencode-go_api_key"))
	if why := c.ProviderProblem("opencode-go/glm-5.4"); !strings.Contains(why, "missing") {
		t.Fatalf("missing key: %q", why)
	}
}

func TestIsFreeName(t *testing.T) {
	for m, want := range map[string]bool{"opencode-go/beam-free": true, "opencode-go/beam-contributor": true,
		"opencode-go/muse-spark-1.3-contributor": true, "deepseek/deepseek-v4-pro": false, "openrouter/x:free": true} {
		if IsFreeName(m) != want {
			t.Errorf("%s: want %v", m, want)
		}
	}
}

// One provider and one key reach the worker (052 FR-003), with the model's entry (FR-008).
func TestWriteAttemptModelDir(t *testing.T) {
	c := targetCfg(t)
	twoProviders(t, c)
	dst := filepath.Join(t.TempDir(), "attempt")
	files, err := c.WriteAttemptModelDir("opencode-go/kimi-k3.1-pro", &ModelEntry{Name: "Kimi", Context: 256000, Output: 32000, ToolCall: true}, dst)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 2 || filepath.Base(files[1]) != "opencode-go_api_key" {
		t.Fatalf("files: %v", files)
	}
	ents, _ := os.ReadDir(dst)
	if len(ents) != 2 {
		t.Fatalf("dir holds %d files", len(ents))
	}
	st, _ := os.Stat(dst)
	if st.Mode().Perm() != 0o700 {
		t.Fatalf("dir mode %v", st.Mode().Perm())
	}
	raw, _ := os.ReadFile(files[0])
	if strings.Contains(string(raw), "deepseek") || strings.Contains(string(raw), "secret") {
		t.Fatalf("the other provider or a key leaked: %s", raw)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if doc["model"] != "opencode-go/kimi-k3.1-pro" {
		t.Fatalf("model: %v", doc["model"])
	}
	m := doc["providers"].(map[string]any)["opencode-go"].(map[string]any)["models"].(map[string]any)
	if _, ok := m["glm-5.4"]; ok || len(m) != 1 {
		t.Fatalf("only the attempt's model is listed: %v", m)
	}
	e := m["kimi-k3.1-pro"].(map[string]any)
	if e["name"] != "Kimi" || e["limit"].(map[string]any)["context"].(float64) != 256000 {
		t.Fatalf("entry: %v", e)
	}
	if err := CheckModelDir(dst); err != nil {
		t.Fatalf("the attempt dir must pass the worker config check: %v", err)
	}
	if _, err := c.WriteAttemptModelDir("zai/glm", nil, filepath.Join(t.TempDir(), "x")); err == nil {
		t.Fatal("an unconfigured provider must be refused")
	}
}
