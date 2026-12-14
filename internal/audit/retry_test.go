package audit

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tosin2013/chalkeus/internal/retryfeedback"
)

func retryRun(t *testing.T, state map[string]any) string {
	t.Helper()
	d := t.TempDir()
	b, _ := json.Marshal(state)
	if err := os.WriteFile(filepath.Join(d, "run.json"), b, 0o644); err != nil {
		t.Fatal(err)
	}
	return d
}

func attemptPrompt(t *testing.T, d, name, prompt string) string {
	t.Helper()
	a := filepath.Join(d, "attempts", name)
	if err := os.MkdirAll(a, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(a, "prompt.md"), []byte(prompt), 0o644); err != nil {
		t.Fatal(err)
	}
	return a
}

func recorded(t *testing.T, dir string) retryfeedback.Summary {
	t.Helper()
	g := `{"checks":[{"id":"G4_visible_tests","result":"fail","detail":"FAIL x"}]}`
	if err := os.WriteFile(filepath.Join(dir, "grade.json"), []byte(g), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := retryfeedback.Build(dir, "007", 1, retryfeedback.Filter{}, retryfeedback.Limits{})
	if err != nil {
		t.Fatal(err)
	}
	if err := retryfeedback.WriteFiles(dir, s); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestAU14(t *testing.T) {
	if _, ok := retryAU14(retryRun(t, map[string]any{"run_id": "x"})); ok {
		t.Fatal("a run from before 051 gets no AU14 row")
	}
	base := "prompt body\n# Task list (`t`)\n\n- [ ] T001\n"
	cases := []struct {
		name   string
		second func(s retryfeedback.Summary) string
		tamper bool
		pass   bool
	}{
		{"carried", func(s retryfeedback.Summary) string {
			return strings.TrimRight(base, "\n") + "\n" + strings.TrimRight(s.Text, "\n") + "\n"
		}, false, true},
		{"missing", func(retryfeedback.Summary) string { return base }, false, false},
		{"altered", func(s retryfeedback.Summary) string { return base + strings.Replace(s.Text, "FAIL x", "FAIL y", 1) }, false, false},
		{"tampered record", func(s retryfeedback.Summary) string { return base + s.Text }, true, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d := retryRun(t, map[string]any{"retry_feedback": "on"})
			a1 := attemptPrompt(t, d, "007-1", base)
			s := recorded(t, a1)
			attemptPrompt(t, d, "007-2", c.second(s))
			if c.tamper {
				_ = os.WriteFile(filepath.Join(a1, retryfeedback.TextFile), []byte("changed"), 0o644)
			}
			r, ok := retryAU14(d)
			if !ok || (r.Result == "pass") != c.pass {
				t.Fatalf("%v %+v", ok, r)
			}
		})
	}
	// No summary recorded (feedback off): attempt 2 must have no section; attempt 1 never.
	d := retryRun(t, map[string]any{"retry_feedback": "off"})
	attemptPrompt(t, d, "007-1", base)
	attemptPrompt(t, d, "007-2", base)
	if r, _ := retryAU14(d); r.Result != "pass" {
		t.Fatalf("off: %+v", r)
	}
	attemptPrompt(t, d, "007-1", base+"\n"+retryfeedback.Heading+"\n\nx\n")
	if r, _ := retryAU14(d); r.Result == "pass" {
		t.Fatalf("a first attempt with a section must fail: %+v", r)
	}
}
