package pipeline

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tosin2013/chalkeus/internal/retryfeedback"
	"github.com/tosin2013/chalkeus/internal/worker"
)

const g4Grade = `{"version":1,"checks":[{"id":"G1_bundle_applies","result":"pass","detail":"ok"},
{"id":"G4_visible_tests","result":"fail","detail":"FAIL tests/x.test.ts\n  Expected: 0\n  Received: null"},
{"id":"G5_hidden_tests","result":"skipped","detail":"earlier check failed"}]}`

func gradedAttempt(t *testing.T, p *P, r interface {
	AttemptDir(string, int) (string, error)
}) string {
	t.Helper()
	dir, err := r.AttemptDir("A", 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "grade.json"), []byte(g4Grade), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// 051 US3: the pause shows what the next attempt will be told, keeps it in the evidence and in
// the decision note, and the next prompt gets the same bytes.
func TestRetryPauseShowsAndRecordsTheSummary(t *testing.T) {
	p, r, out := newP(t)
	r.State["mode"] = map[string]any{"worker_deadline_s": 3600.0, "spend_cap_usd": 3.0, "token_cap": 2000000.0}
	dir := gradedAttempt(t, p, r)
	p.confirmRetry(r, "A", 2, 3)
	if !strings.Contains(out.String(), "The next attempt will be told:\n\n# Previous attempt") ||
		!strings.Contains(out.String(), "- Grading checks: G1 pass, G4 fail, G5 skipped") {
		t.Fatalf("pause output: %s", out.String())
	}
	s, ok := retryfeedback.ReadFiles(dir)
	if !ok {
		t.Fatal("summary not recorded in attempt 1's evidence")
	}
	note, _ := r.State["decision_note"].(map[string]any)
	if text, _ := note["text"].(string); !strings.Contains(text, s.Text) {
		t.Fatalf("decision note lacks the summary: %q", text)
	}
	if got := worker.PreviousAttempt(r, "A", 2); got != s.Text {
		t.Fatalf("next prompt section differs:\n%q\n%q", got, s.Text)
	}
	if worker.PreviousAttempt(r, "A", 1) != "" {
		t.Fatal("attempt 1 gets no section")
	}
	// Asked again (a resumed run): the recorded summary is reused, same text.
	out.Reset()
	p.confirmRetry(r, "A", 2, 3)
	if !strings.Contains(out.String(), s.Text) {
		t.Fatal("a resumed pause must show the recorded summary")
	}
}

func TestRetryFeedbackOff(t *testing.T) {
	p, r, out := newP(t)
	p.Target.RetryFeedback = "off"
	dir := gradedAttempt(t, p, r)
	p.confirmRetry(r, "A", 2, 3)
	if !strings.Contains(out.String(), "Retry feedback is off for this target (FORGE_RETRY_FEEDBACK=off)") {
		t.Fatalf("pause output: %s", out.String())
	}
	if _, ok := retryfeedback.ReadFiles(dir); ok || worker.PreviousAttempt(r, "A", 2) != "" {
		t.Fatal("feedback off must record nothing")
	}
	if r.State["retry_feedback"] != "off" {
		t.Fatalf("setting not kept: %v", r.State["retry_feedback"])
	}
}

// An item run whose hidden-test list can't be read gets no feedback (fail closed).
func TestRetryFeedbackWithheld(t *testing.T) {
	p, r, out := newP(t)
	r.State["readiness"] = map[string]any{"references": []any{}}
	dir := gradedAttempt(t, p, r)
	p.confirmRetry(r, "A", 2, 3)
	if !strings.Contains(out.String(), "Retry feedback withheld: companion.json is unreadable") {
		t.Fatalf("pause output: %s", out.String())
	}
	if _, ok := retryfeedback.ReadFiles(dir); ok || worker.PreviousAttempt(r, "A", 2) != "" {
		t.Fatal("withheld feedback must record nothing")
	}
}
