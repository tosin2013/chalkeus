package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tosin2013/chalkeus/internal/catalog"
	"github.com/tosin2013/chalkeus/internal/config"
	"github.com/tosin2013/chalkeus/internal/doctor"
)

func writeFile(t *testing.T, p, body string) {
	t.Helper()
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// Two runs: one before 052 (model from config.json), one with a two-model list (052 US5).
func resultRuns(t *testing.T) string {
	root := t.TempDir()
	old := filepath.Join(root, "20261214T165152Z")
	writeFile(t, filepath.Join(old, "run.json"), `{"created":"2026-12-14T16:51:52Z","target":{"name":"documcp"},"slice":"US1","tasks":{"007":{"attempts":[
 {"n":1,"result":"fail","spend":{"tokens":100,"cost_usd":1.5}},{"n":2,"result":"fail","spend":{"tokens":200,"cost_usd":1.75}}]}}}`)
	writeFile(t, filepath.Join(old, "config.json"), `{"PILOT_MODEL":"deepseek/deepseek-v4-pro"}`)
	writeFile(t, filepath.Join(old, "attempts", "007-1", "grade.json"), `{"checks":[{"id":"G4_visible_tests","result":"fail","detail":"FAIL tests/hidden-secret-name.test.ts"}]}`)
	writeFile(t, filepath.Join(old, "events.jsonl"), `{"at":"2026-12-14T17:00:00Z","attempt":1,"event":"attempt_running","stage":"attempt","task":"007"}
{"at":"2026-12-14T17:30:00Z","attempt":1,"event":"attempt_collected","stage":"attempt","task":"007"}`)
	nw := filepath.Join(root, "20261215T100000Z")
	writeFile(t, filepath.Join(nw, "run.json"), `{"created":"2026-12-15T10:00:00Z","target":{"name":"documcp"},"slice":"US2","models":["opencode-go/glm-5.4","deepseek/deepseek-v4-pro"],
 "attempt_models":{"007":{"1":{"model":"opencode-go/glm-5.4"},"2":{"model":"deepseek/deepseek-v4-pro"}}},
 "tasks":{"007":{"attempts":[{"n":1,"result":"fail","spend":{"tokens":50}},{"n":2,"result":"pass","state":"passed","spend":{"tokens":70,"cost_usd":0.5}}]}}}`)
	priv := filepath.Join(root, "20261215T110000Z")
	writeFile(t, filepath.Join(priv, "run.json"), `{"created":"2026-12-15T11:00:00Z","target":{"name":"secretproj"},"tasks":{"001":{"attempts":[{"n":1,"result":"pass"}]}}}`)
	return root
}

func TestModelResults(t *testing.T) {
	root := resultRuns(t)
	rows, read, _ := modelResults([]string{root}, "", "", map[string]bool{"secretproj": true})
	if read != 2 {
		t.Fatalf("the private target's run is left out unless named: read %d", read)
	}
	by := map[string]ModelRow{}
	for _, r := range rows {
		by[r.Model] = r
	}
	ds := by["deepseek/deepseek-v4-pro"]
	if ds.Attempts != 3 || ds.Items != 2 || ds.ItemsPassed != 1 || ds.FirstAttemptPasses != 0 || ds.Tokens != 370 || ds.FailedChecks["G4"] != 1 || ds.Minutes != 30 {
		t.Fatalf("deepseek: %+v", ds)
	}
	if ds.CostUSD == nil || *ds.CostUSD != 3.75 {
		t.Fatalf("cost: %v", ds.CostUSD)
	}
	if g := by["opencode-go/glm-5.4"]; g.Attempts != 1 || g.ItemsPassed != 0 || g.CostUSD != nil {
		t.Fatalf("glm (no cost reported): %+v", g)
	}
	rows, read, _ = modelResults([]string{root}, "secretproj", "", map[string]bool{"secretproj": true})
	if read != 1 || len(rows) != 1 || rows[0].Model != "unknown" {
		t.Fatalf("named private target: %d %+v", read, rows)
	}
	if _, read, _ = modelResults([]string{root}, "", "2026-12-15", nil); read != 2 {
		t.Fatalf("--since: %d", read)
	}
	var a, b bytes.Buffer
	r1, n1, s1 := modelResults([]string{root, root}, "", "", nil)
	_ = printResults(&a, r1, n1, s1, true)
	r2, n2, s2 := modelResults([]string{root}, "", "", nil)
	_ = printResults(&b, r2, n2, s2, true)
	if a.String() != b.String() {
		t.Fatal("the same runs (read twice) must give the same bytes")
	}
	if strings.Contains(a.String(), "hidden-secret-name") || strings.Contains(a.String(), "tests/") {
		t.Fatal("the report must hold check names only, never their output")
	}
}

func stubCatalog(t *testing.T) {
	t.Helper()
	old := doctorCatalog
	t.Cleanup(func() { doctorCatalog = old })
	doctorCatalog = func(context.Context, *config.Config) (*catalog.Catalog, string, error) {
		raw, err := os.ReadFile("../catalog/testdata/api.json")
		if err != nil {
			t.Fatal(err)
		}
		c, err := catalog.Parse(raw)
		return c, "", err
	}
}

func modelsCfg(t *testing.T) *config.Config {
	t.Helper()
	d := t.TempDir()
	md := filepath.Join(d, "opencode")
	_ = os.MkdirAll(md, 0o700)
	writeFile(t, filepath.Join(md, "opencode.json"), `{"model":"deepseek/deepseek-v4-pro","providers":{
 "deepseek":{"settings":{"apiKey":"{file:~/.config/opencode/deepseek_api_key}","baseURL":"https://ds.invalid/v1"}},
 "opencode-go":{"settings":{"apiKey":"{file:~/.config/opencode/opencode-go_api_key}","baseURL":"https://go.invalid/v1"}}}}`)
	writeFile(t, filepath.Join(md, "deepseek_api_key"), "k")
	writeFile(t, filepath.Join(md, "opencode-go_api_key"), "k")
	return &config.Config{Values: map[string]string{"PILOT_MODEL": "deepseek/deepseek-v4-pro"}, ModelDir: md, ConfigDir: d}
}

func TestAvailableModels(t *testing.T) {
	stubCatalog(t)
	cfg := modelsCfg(t)
	var out, errOut bytes.Buffer
	if err := availableModels(context.Background(), &out, &errOut, cfg, "opencode-go", false, false); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "opencode-go/glm-5.4  tools=yes  context=200000  free=no") ||
		!strings.Contains(out.String(), "opencode-go/beam-free  tools=yes  context=1048576  free=yes") ||
		strings.Contains(out.String(), "deepseek/") {
		t.Fatalf("listing: %s", out.String())
	}
	out.Reset()
	if err := availableModels(context.Background(), &out, &errOut, cfg, "", true, false); err != nil {
		t.Fatal(err)
	}
	// The first listing covered opencode-go only, so deepseek's model is new; opencode-go's aren't.
	if !strings.Contains(out.String(), "deepseek/deepseek-v4-pro") || strings.Contains(out.String(), "opencode-go/") {
		t.Fatalf("--new: %s", out.String())
	}
	out.Reset()
	_ = availableModels(context.Background(), &out, &errOut, cfg, "", true, false)
	if !strings.Contains(out.String(), "no models") {
		t.Fatalf("--new again: %s", out.String())
	}
	var seen map[string]string
	raw, _ := os.ReadFile(filepath.Join(catalog.Dir(cfg), "seen.json"))
	_ = json.Unmarshal(raw, &seen)
	if len(seen) != 5 {
		t.Fatalf("seen: %v", seen)
	}
}

func TestDoctorModels(t *testing.T) {
	stubCatalog(t)
	cfg := modelsCfg(t)
	var r doctor.Report
	doctorModels(context.Background(), &r, cfg, config.Target{Name: "x", FreeModels: "off", Private: "off",
		Models: []string{"deepseek/deepseek-v4-pro", "opencode-go/beam-free", "opencode-go/no-tools", "opencode-go/nope", "zai/glm"}})
	want := map[string]string{"model deepseek/deepseek-v4-pro": doctor.Pass, "model opencode-go/beam-free": doctor.Fail,
		"model opencode-go/no-tools": doctor.Fail, "model opencode-go/nope": doctor.Fail, "model zai/glm": doctor.Fail}
	for _, row := range r.Rows {
		if w, ok := want[row.Check]; ok {
			if row.Status != w {
				t.Errorf("%s: %s (%s), want %s", row.Check, row.Status, row.Detail, w)
			}
			delete(want, row.Check)
		}
	}
	if len(want) != 0 {
		t.Fatalf("missing rows: %v", want)
	}
}
