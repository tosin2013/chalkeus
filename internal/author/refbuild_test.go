package author

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tosin2013/chalkeus/internal/config"
	"github.com/tosin2013/chalkeus/internal/readiness"
)

type refFakes struct {
	need    Need
	outcome BuildOutcome
	built   int
	opened  int
	path    string
	content []byte
	problem string
}

func refEnv(t *testing.T, f *refFakes) RefEnv {
	t.Helper()
	tg := config.Target{Name: "documcp", CompanionRepo: "o/acceptance"}
	return RefEnv{
		Env: Env{Target: tg, EvidenceRoot: t.TempDir(), Out: &bytes.Buffer{},
			Ready: func(config.Target, string, string) (readiness.Result, error) {
				return readiness.Result{Decision: "allow", Commit: "base1", SpecSHA256: "spec1"}, nil
			}},
		Model: "opencode-go/glm-5.4",
		Problem: func() (string, string) {
			if f.problem != "" {
				return f.problem, "why"
			}
			return "", ""
		},
		LoadNeed: func(context.Context, Env, string, string, string, string) (Need, error) { return f.need, nil },
		Build: func(dir, id, item string, res readiness.Result, model string) (BuildOutcome, error) {
			f.built++
			return f.outcome, nil
		},
		OpenPR: func(ctx context.Context, path string, content []byte, branch, title, body string) (string, error) {
			f.opened++
			f.path, f.content = path, content
			if strings.Contains(body, "hidden.test") {
				return "", errors.New("the PR body names a hidden test")
			}
			return "https://example.invalid/pull/34", nil
		},
		Now: func() time.Time { return time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC) },
	}
}

var built = BuildOutcome{Outcome: "built", Base: "base1", Patch: []byte("diff --git a/x b/x\n"), PatchFiles: 1,
	Checks: []map[string]any{{"id": "G1_bundle_applies", "result": "pass"}, {"id": "G4_visible_tests", "result": "pass"},
		{"id": "G5_hidden_tests", "result": "skipped"}}}

func TestBuildRefusalsStartNoJob(t *testing.T) {
	for _, c := range []string{CodeReferenceExists, CodeReferenceNoneRecorded, CodeReferenceNoHiddenTests} {
		f := &refFakes{need: Need{Code: c, Reason: "r"}, outcome: built}
		rec, err := Build(context.Background(), refEnv(t, f), "007", "US3", false, "command")
		if code(err) != c || f.built != 0 || f.opened != 0 || rec.Result != "refused" {
			t.Fatalf("%s: err=%v built=%d opened=%d rec=%+v", c, err, f.built, f.opened, rec)
		}
		if (&Error{Code: c}).ExitCode() != 10 {
			t.Fatalf("%s is a refusal (exit 10)", c)
		}
	}
	f := &refFakes{need: Need{Needed: true}, outcome: built, problem: CodeReferenceModelSame}
	if _, err := Build(context.Background(), refEnv(t, f), "007", "", false, "command"); code(err) != CodeReferenceModelSame || f.built != 0 {
		t.Fatalf("model same: %v built=%d", err, f.built)
	}
	f = &refFakes{need: Need{Needed: true}, outcome: built, problem: "MODEL_FREE_PRIVATE"}
	if _, err := Build(context.Background(), refEnv(t, f), "007", "", false, "command"); code(err) != CodeReferenceModelSame || f.built != 0 {
		t.Fatalf("private free model: %v built=%d", err, f.built)
	}
}

func TestBuildOpensOnePRWithPreamble(t *testing.T) {
	f := &refFakes{need: Need{Needed: true, Reason: "needed"}, outcome: built}
	e := refEnv(t, f)
	rec, err := Build(context.Background(), e, "007", "US3", false, "command")
	if err != nil || f.opened != 1 || rec.Code != CodeReferenceBuilt || rec.PRURL == "" {
		t.Fatalf("err=%v opened=%d rec=%+v", err, f.opened, rec)
	}
	if f.path != "references/007/US3.patch" {
		t.Fatalf("path %q", f.path)
	}
	p, ok := ParsePreamble(f.content)
	if !ok || p.Model != "opencode-go/glm-5.4" || p.SpecSHA256 != "spec1" || p.Base != "base1" || strings.Join(p.Checks, " ") != "G1 G4" {
		t.Fatalf("preamble %+v %v", p, ok)
	}
	raw, err := os.ReadFile(filepath.Join(ReferencesDir(e.EvidenceRoot, "documcp"), rec.ID, "reference.json"))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(raw, []byte("diff --git")) || !bytes.Contains(raw, []byte(`"sha256"`)) {
		t.Fatalf("reference.json must hold the hash, never the patch: %s", raw)
	}
}

func TestBuildReplace(t *testing.T) {
	f := &refFakes{need: Need{Code: CodeReferenceExists, Reference: RefPresent}, outcome: built}
	if _, err := Build(context.Background(), refEnv(t, f), "007", "", true, "command"); err != nil || f.opened != 1 {
		t.Fatalf("--replace: %v opened=%d", err, f.opened)
	}
}

// T024: a build that fails opens no PR, records not_built, and the owner may run it again.
func TestBuildNotBuilt(t *testing.T) {
	for _, c := range []struct{ outcome, code, result string }{
		{"not_built", CodeReferenceNotBuilt, "not_built"}, {"capped", CodeReferenceCapped, "capped"},
		{"isolation", CodeReferenceIsolation, "refused"}, {"base_fails", CodeReferenceBaseFails, "refused"}} {
		f := &refFakes{need: Need{Needed: true}, outcome: BuildOutcome{Outcome: c.outcome, Feedback: "G4 failed"}}
		e := refEnv(t, f)
		rec, err := Build(context.Background(), e, "007", "", false, "command")
		if code(err) != c.code || f.opened != 0 || rec.Result != c.result {
			t.Fatalf("%s: err=%v opened=%d rec=%+v", c.outcome, err, f.opened, rec)
		}
		if _, err := os.Stat(filepath.Join(ReferencesDir(e.EvidenceRoot, "documcp"), rec.ID, "reference.json")); err != nil {
			t.Fatalf("%s: no reference.json: %v", c.outcome, err)
		}
		if c.outcome == "not_built" && (&Error{Code: c.code}).ExitCode() != 1 {
			t.Fatal("not built is a failed result (exit 1)")
		}
		if c.outcome == "not_built" && !strings.Contains(err.Error(), "may not be buildable yet") {
			t.Fatalf("hint missing: %v", err)
		}
		if _, err := Build(context.Background(), e, "007", "", false, "command"); f.built != 2 {
			t.Fatalf("%s: the owner may ask again: %v", c.outcome, err)
		}
	}
}

// A target on another Git host is refused before any build (the PR goes through GitHub).
func TestBuildRefusesOtherHosts(t *testing.T) {
	f := &refFakes{need: Need{Needed: true}, outcome: built}
	e := refEnv(t, f)
	e.OpenPR = nil
	e.Target.SCM = "gitlab"
	if _, err := Build(context.Background(), e, "007", "", false, "command"); code(err) != CodeReferenceHost || f.built != 0 {
		t.Fatalf("%v built=%d", err, f.built)
	}
}
