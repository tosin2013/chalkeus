package retryfeedback

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tosin2013/chalkeus/internal/checks"
	"github.com/tosin2013/chalkeus/internal/verbose"
)

const (
	hiddenPath = "tests/fooAcceptanceTests.test.ts"
	refPath    = "references/007/US1.patch"
	refSHA     = "0f1e2d3c4b5a69788796a5b4c3d2e1f00f1e2d3c4b5a69788796a5b4c3d2e1f0"
	secretVal  = "sk-retryfeedback-secret-123"
	g5Secret   = "HIDDEN-OUTPUT-MUST-NOT-APPEAR"
)

type chk struct {
	ID, Result, Detail string
}

func writeJSON(t *testing.T, p string, v any) {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, b, 0o644); err != nil {
		t.Fatal(err)
	}
}

// attempt writes an attempt folder with an optional grade and diagnosis.
func attempt(t *testing.T, checks []chk, diag map[string]any) string {
	t.Helper()
	d := t.TempDir()
	if checks != nil {
		var cs []map[string]string
		for _, c := range checks {
			cs = append(cs, map[string]string{"id": c.ID, "result": c.Result, "detail": c.Detail})
		}
		writeJSON(t, filepath.Join(d, "grade.json"), map[string]any{"version": 1, "checks": cs})
	}
	if diag != nil {
		writeJSON(t, filepath.Join(d, "diagnosis.json"), diag)
	}
	return d
}

func filter() Filter {
	return Filter{HiddenPaths: []string{hiddenPath}, RefMarkers: []string{refPath, refSHA}}
}

func pass(id string) chk { return chk{ID: id, Result: "pass", Detail: "ok"} }

const jestFail = `PASS tests/tools/a.test.ts
FAIL tests/server-registry.test.ts (32.734 s)
  ● server module and tool registry (US1) › importing src/server.ts starts nothing
    Expected: 0
    Received: null
Test Suites: 1 failed, 92 passed, 93 total`

func TestBuildG4Fail(t *testing.T) {
	d := attempt(t, []chk{pass("G1_bundle_applies"), pass("G2_allowed_paths"), pass("G3_tasks_checked"),
		{"G4_visible_tests", "fail", jestFail}, {"G5_hidden_tests", "skipped", "earlier check failed"}},
		map[string]any{"ended": "grade_fail", "signals": []map[string]string{
			{"kind": "allowance", "detail": "84 full test runs fit in one attempt (one run 41 s, deadline 3600 s)"},
			{"kind": "failed_checks", "detail": "grading failed: G4_visible_tests"}}})
	s, err := Build(d, "007", 1, filter(), Limits{})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"\n# Previous attempt\n", "Attempt 1 of this item did not pass", "- Ended: graded",
		"- Grading checks: G1 pass, G2 pass, G3 pass, G4 fail, G5 skipped",
		"- Note: 84 full test runs fit in one attempt", "```text\nPASS tests/tools/a.test.ts", "Received: null\nTest Suites: 1 failed"} {
		if !strings.Contains(s.Text, want) {
			t.Errorf("text lacks %q:\n%s", want, s.Text)
		}
	}
	if strings.Contains(s.Text, "grading failed:") {
		t.Errorf("failed_checks signal is not a safe signal:\n%s", s.Text)
	}
	if s.Ended != EndGraded || s.SHA256 == "" || len(s.SHA256) != 64 {
		t.Errorf("ended=%q sha=%q", s.Ended, s.SHA256)
	}
}

func TestBuildG2Fail(t *testing.T) {
	d := attempt(t, []chk{pass("G1_bundle_applies"),
		{"G2_allowed_paths", "fail", "MANIFEST_CHANGED: package.json changed=['src/a.ts', 'docs/x.md'] disallowed=['docs/x.md']"},
		{"G3_tasks_checked", "skipped", ""}}, nil)
	s, err := Build(d, "007", 2, filter(), Limits{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(s.Text, "- Paths outside the allowed paths: `package.json`, `docs/x.md`") {
		t.Errorf("G2 paths missing:\n%s", s.Text)
	}
	if !strings.Contains(s.Text, "Attempt 2 of this item") || strings.Contains(s.Text, "```text") {
		t.Errorf("unexpected text:\n%s", s.Text)
	}
}

func TestBuildG1Fail(t *testing.T) {
	d := attempt(t, []chk{{"G1_bundle_applies", "fail", "error: patch failed: src/a.ts:12\nmore"}}, nil)
	s, err := Build(d, "007", 1, filter(), Limits{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(s.Text, "- The change did not apply: error: patch failed: src/a.ts:12\n") || strings.Contains(s.Text, "more") {
		t.Errorf("G1 reason wrong:\n%s", s.Text)
	}
}

func TestBuildG5AndG8NeverRead(t *testing.T) {
	for _, id := range []string{"G5_hidden_tests", "G8_earlier_slices"} {
		d := attempt(t, []chk{pass("G1_bundle_applies"), pass("G2_allowed_paths"), pass("G3_tasks_checked"), pass("G4_visible_tests"),
			{id, "fail", g5Secret + " " + hiddenPath + " expected 3 got 4"}}, nil)
		s, err := Build(d, "007", 1, filter(), Limits{})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(s.Text, g5Secret) || strings.Contains(s.Text, "expected 3") || strings.Contains(s.Text, "```text") {
			t.Errorf("%s detail reached the text:\n%s", id, s.Text)
		}
		want := G5Sentence
		if strings.HasPrefix(id, "G8") {
			want = G8Sentence
		}
		if !strings.Contains(s.Text, want) {
			t.Errorf("%s sentence missing:\n%s", id, s.Text)
		}
	}
}

func TestBuildEndings(t *testing.T) {
	cases := []struct {
		name string
		diag map[string]any
		lim  Limits
		want string
	}{
		{"deadline", map[string]any{"ended": "deadline", "deadline_s": 3600, "signals": []map[string]string{
			{"kind": "allowance", "detail": "31 full test runs fit in one attempt (one run 73 s, deadline 2400 s)"}}},
			Limits{}, "- Ended: stopped at the worker deadline, 3600 s\n"},
		{"spend", map[string]any{"ended": "spend_cap", "signals": []map[string]string{}}, Limits{SpendCapUSD: 3},
			"- Ended: stopped at the spend cap, $3.00\n"},
		{"tokens", map[string]any{"ended": "spend_cap", "signals": []map[string]string{}}, Limits{TokenCap: 2000000},
			"- Ended: stopped at the token cap, 2000000 tokens\n"},
		{"oom", map[string]any{"ended": "worker_error", "signals": []map[string]string{
			{"kind": "oom_killed", "detail": "the worker was killed for memory (OOMKilled)"}}}, Limits{Memory: "4Gi"},
			"- Ended: killed for using too much memory, 4Gi\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, err := Build(attempt(t, nil, c.diag), "007", 1, filter(), c.lim)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(s.Text, c.want) {
				t.Errorf("want %q in:\n%s", c.want, s.Text)
			}
			if strings.Contains(s.Text, "Grading checks") || strings.Contains(s.Text, "```") {
				t.Errorf("no grade, but:\n%s", s.Text)
			}
		})
	}
}

func TestBuildFiltersLeaks(t *testing.T) {
	out := strings.Join([]string{
		"\x1b[31mFAIL\x1b[0m tests/visible.test.ts",
		"FAIL " + hiddenPath,
		"  at Object.<anonymous> (fooAcceptanceTests.test.ts:12:3)",
		"applied " + refPath,
		"sha " + refSHA,
		"token " + secretVal,
		"```js",
		"Tests: 1 failed",
	}, "\n")
	verbose.AddRedaction(secretVal)
	d := attempt(t, []chk{pass("G1_bundle_applies"), pass("G2_allowed_paths"), pass("G3_tasks_checked"), {"G4_visible_tests", "fail", out}}, nil)
	s, err := Build(d, "007", 1, filter(), Limits{})
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{hiddenPath, "fooAcceptanceTests.test.ts", refPath, refSHA, secretVal, "\x1b", "```js"} {
		if strings.Contains(s.Text, bad) {
			t.Errorf("text contains %q:\n%s", bad, s.Text)
		}
	}
	if s.WithheldLines != 4 || !strings.Contains(s.Text, "(4 lines withheld)") {
		t.Errorf("withheld=%d:\n%s", s.WithheldLines, s.Text)
	}
	if !strings.Contains(s.Text, "FAIL tests/visible.test.ts") || !strings.Contains(s.Text, "token ***") {
		t.Errorf("visible line or redaction missing:\n%s", s.Text)
	}
	// The doctor's own leak checks pass on a prompt that carries it.
	run := t.TempDir()
	writeJSON(t, filepath.Join(run, "companion.json"), map[string]any{"files": []map[string]string{{"path": hiddenPath}}})
	state := map[string]any{"readiness": map[string]any{"references": []any{map[string]any{"path": refPath, "sha256": refSHA}}}}
	if ok, detail := checks.HiddenTestsAbsent(run, "", "prompt"+s.Text, nil); !ok {
		t.Errorf("P11: %s", detail)
	}
	if ok, detail := checks.ReferenceAbsent(state, "", "prompt"+s.Text, nil); !ok {
		t.Errorf("P11r: %s", detail)
	}
}

func TestBuildSizeCaps(t *testing.T) {
	var lines []string
	for i := 0; i < 400; i++ {
		lines = append(lines, "line "+strings.Repeat("x", 20)+" "+string(rune('a'+i%26)))
	}
	lines = append(lines, "LAST LINE")
	d := attempt(t, []chk{pass("G1_bundle_applies"), {"G4_visible_tests", "fail", strings.Join(lines, "\n")}}, nil)
	s, err := Build(d, "007", 1, filter(), Limits{})
	if err != nil {
		t.Fatal(err)
	}
	if len(s.G4Tail) > MaxTail || !strings.HasSuffix(s.G4Tail, "LAST LINE") || !strings.HasPrefix(s.G4Tail, "line ") {
		t.Errorf("tail len=%d starts %q", len(s.G4Tail), s.G4Tail[:20])
	}
	if len(s.Text) > MaxText {
		t.Errorf("text len %d", len(s.Text))
	}
}

func TestBuildNoEvidence(t *testing.T) {
	if _, err := Build(t.TempDir(), "007", 1, filter(), Limits{}); err == nil {
		t.Fatal("want an error without grade and diagnosis")
	}
}

func TestBuildRefusesLeakInPaths(t *testing.T) {
	// A hidden path that reaches the text by any route is refused, not shown.
	d := attempt(t, nil, map[string]any{"ended": "worker_error " + hiddenPath, "signals": []map[string]string{}})
	_, err := Build(d, "007", 1, filter(), Limits{})
	if !errors.Is(err, ErrLeak) {
		t.Fatalf("want ErrLeak, got %v", err)
	}
}

func TestLoadFilter(t *testing.T) {
	run := t.TempDir()
	item := map[string]any{"readiness": map[string]any{"references": []any{map[string]any{"path": refPath, "sha256": refSHA}}}}
	if _, err := LoadFilter(run, item); err == nil {
		t.Error("item run without companion.json must fail closed")
	}
	if f, err := LoadFilter(run, map[string]any{}); err != nil || len(f.HiddenPaths) != 0 {
		t.Errorf("fixture run: %v %v", f, err)
	}
	writeJSON(t, filepath.Join(run, "companion.json"), map[string]any{"files": []map[string]string{}})
	if _, err := LoadFilter(run, item); err == nil {
		t.Error("empty companion must fail closed")
	}
	writeJSON(t, filepath.Join(run, "companion.json"), map[string]any{"files": []map[string]string{{"path": hiddenPath}}})
	f, err := LoadFilter(run, item)
	if err != nil || len(f.HiddenPaths) != 1 || len(f.RefMarkers) != 2 {
		t.Errorf("filter %+v %v", f, err)
	}
}

func TestFilesRoundTrip(t *testing.T) {
	d := attempt(t, []chk{{"G4_visible_tests", "fail", jestFail}}, nil)
	s, err := Build(d, "007", 1, filter(), Limits{})
	if err != nil {
		t.Fatal(err)
	}
	if err := WriteFiles(d, s); err != nil {
		t.Fatal(err)
	}
	got, ok := ReadFiles(d)
	if !ok || got.Text != s.Text || got.SHA256 != s.SHA256 {
		t.Fatalf("round trip failed: %v", ok)
	}
	if err := os.WriteFile(filepath.Join(d, TextFile), []byte(s.Text+"tampered"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, ok := ReadFiles(d); ok {
		t.Error("a tampered text file must not be accepted")
	}
}
