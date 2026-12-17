package pipeline

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tosin2013/chalkeus/internal/evidence"
	"github.com/tosin2013/chalkeus/internal/stage"
)

func TestIsolationGate(t *testing.T) {
	run := &evidence.Run{Dir: t.TempDir(), ID: "ref-1", State: map[string]any{}}
	for _, r := range []struct{ id, res string }{{"P01", "pass"}, {"P11", "pass"}, {"P11r", "pass"}, {"R01", "fail"}, {"G9", "pass"}} {
		if _, err := run.RecordCheck(io.Discard, "checks/results.jsonl", r.id, "x", r.res, "d", "007-1"); err != nil {
			t.Fatal(err)
		}
	}
	rows := isolationRows(run, "007")
	if len(rows) != 4 {
		t.Fatalf("rows: %v", rows)
	}
	if bad := failedIsolation(rows); bad != "R01" {
		t.Fatalf("failed: %q", bad)
	}
	if failedIsolation(rows[:3]) != "" {
		t.Fatal("all passing rows reported a failure")
	}
}

func TestCapped(t *testing.T) {
	for _, c := range []struct {
		att  map[string]any
		want bool
	}{
		{map[string]any{"reason": "deadline"}, true},
		{map[string]any{"reason": "spend_cap"}, true},
		{map[string]any{"reason": "harness_error", "spend": map[string]any{"stopped_by_cap": true}}, true},
		{map[string]any{"reason": "no_change"}, false},
	} {
		if capped(c.att) != c.want {
			t.Errorf("%v: want %v", c.att, c.want)
		}
	}
}

func TestHiddenFilesAndTarNames(t *testing.T) {
	run := &evidence.Run{Dir: t.TempDir()}
	_ = os.WriteFile(filepath.Join(run.Dir, "companion.json"), []byte(`{"files":[{"path":"tests/hidden.test.ts","sha256":"x"}]}`), 0o600)
	if got := hiddenFiles(run); len(got) != 1 || got[0] != "tests/hidden.test.ts" {
		t.Fatalf("hidden: %v", got)
	}
	s := stage.New()
	_ = s.AddBytes("in/meta.json", []byte("{}"))
	b, _ := s.Bytes()
	if n := strings.Join(tarNames(b), " "); !strings.Contains(n, "in/meta.json") { // directory entries too
		t.Fatalf("names: %v", n)
	}
}

// T011: the patch comes from the change bundle against the base, and an empty change is refused.
func TestDiffOfChange(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	dir := t.TempDir()
	repo := filepath.Join(dir, "repo")
	git := func(args ...string) string {
		t.Helper()
		c := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@invalid"}, args...)...)
		c.Dir = repo
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	_ = os.MkdirAll(repo, 0o755)
	git("init", "-q", "-b", "main")
	_ = os.WriteFile(filepath.Join(repo, "app.ts"), []byte("a\n"), 0o644)
	git("add", "-A")
	git("commit", "-qm", "base")
	base := git("rev-parse", "HEAD")
	snap := filepath.Join(dir, "snapshot.bundle")
	git("bundle", "create", "-q", snap, "main")
	empty := filepath.Join(dir, "empty.bundle")
	git("commit", "-q", "--allow-empty", "-m", "nothing")
	git("bundle", "create", "-q", empty, base+"..HEAD")
	if _, _, err := diffOfChange(snap, empty, base); err == nil {
		t.Fatal("an empty change gave a patch")
	}
	_ = os.WriteFile(filepath.Join(repo, "app.ts"), []byte("b\n"), 0o644)
	_ = os.WriteFile(filepath.Join(repo, "registry.ts"), []byte("r\n"), 0o644)
	git("add", "-A")
	git("commit", "-qm", "change")
	change := filepath.Join(dir, "change.bundle")
	git("bundle", "create", "-q", change, base+"..HEAD")
	patch, files, err := diffOfChange(snap, change, base)
	if err != nil || files != 2 || !strings.Contains(string(patch), "registry.ts") {
		t.Fatalf("patch files=%d err=%v\n%s", files, err, patch)
	}
}
