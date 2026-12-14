package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 052 FR-002: --add keeps the existing provider and default model, adds the new provider and its
// key file, and adds its host to FORGE_MODEL_EGRESS_HOSTS once.
func TestImportAddKeepsTheOthers(t *testing.T) {
	e := setupImport(t)
	if _, err := e.run("", "me/me-pilot-fixture", false); err != nil {
		t.Fatal(err)
	}
	doc := hostConfig()
	doc["providers"] = map[string]any{"go": map[string]any{
		"settings": map[string]any{"baseURL": "https://go.example/v1", "apiKey": "{file:~/.config/opencode/go_api_key}"},
		"models":   map[string]any{"glm": map[string]any{}}}}
	doc["model"] = "go/glm"
	e.writeSrc(t, doc)
	_ = os.WriteFile(filepath.Join(e.src, "go_api_key"), []byte("go-secret\n"), 0o600)
	var out strings.Builder
	if err := RunImportAdd(e.src, "go/glm", "", e.root, false, &out); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "go.example") || strings.Contains(out.String(), "secret") {
		t.Fatalf("the output names the host or a key: %s", out.String())
	}
	dest := filepath.Join(e.cfg, "opencode")
	raw, _ := os.ReadFile(filepath.Join(dest, "opencode.json"))
	var got map[string]any
	_ = json.Unmarshal(raw, &got)
	provs := got["providers"].(map[string]any)
	if _, ok := provs["corp"]; !ok || provs["go"] == nil || got["model"] != "corp/m1" {
		t.Fatalf("merged config: %s", raw)
	}
	for _, k := range []string{"corp_api_key", "go_api_key"} {
		if mode(t, filepath.Join(dest, k)) != 0o600 {
			t.Fatalf("%s mode", k)
		}
	}
	env, _ := os.ReadFile(SettingsFile(e.cfg))
	if !strings.Contains(string(env), "FORGE_MODEL_EGRESS_HOSTS="+importHost+",go.example\n") {
		t.Fatalf("forge.env: %s", env)
	}
	// Again: refused without --force; with --force only that provider is replaced.
	if err := RunImportAdd(e.src, "go/glm", "", e.root, false, &out); err == nil || !strings.Contains(err.Error(), "--force") {
		t.Fatalf("want a refusal: %v", err)
	}
	if err := RunImportAdd(e.src, "go/glm", "", e.root, true, &out); err != nil {
		t.Fatal(err)
	}
	env2, _ := os.ReadFile(SettingsFile(e.cfg))
	if strings.Count(string(env2), "go.example") != 1 {
		t.Fatalf("host added twice: %s", env2)
	}
}

func TestAddHost(t *testing.T) {
	if ch, b := addHost("A=1\nFORGE_MODEL_EGRESS_HOSTS=a.example\n", "b.example"); !ch || b != "A=1\nFORGE_MODEL_EGRESS_HOSTS=a.example,b.example\n" {
		t.Fatalf("%v %q", ch, b)
	}
	if ch, _ := addHost("FORGE_MODEL_EGRESS_HOSTS=a.example, b.example\n", "b.example"); ch {
		t.Fatal("already there")
	}
	if _, b := addHost("A=1", "b.example"); b != "A=1\nFORGE_MODEL_EGRESS_HOSTS=b.example\n" {
		t.Fatalf("%q", b)
	}
}
