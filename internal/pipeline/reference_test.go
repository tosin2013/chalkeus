package pipeline

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tosin2013/chalkeus/internal/evidence"
	"github.com/tosin2013/chalkeus/internal/fixture"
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

// T011: the patch comes from the change bundle against the parentless snapshot commit the
// worker built on (not the target's commit, which the snapshot bundle doesn't hold), and an
// empty change is refused.
func TestDiffOfChange(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	dir := t.TempDir()
	run := func(d string, args ...string) string {
		t.Helper()
		c := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@invalid"}, args...)...)
		c.Dir = d
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	target := filepath.Join(dir, "target")
	_ = os.MkdirAll(target, 0o755)
	run(target, "init", "-q", "-b", "main")
	_ = os.WriteFile(filepath.Join(target, "app.ts"), []byte("a\n"), 0o644)
	run(target, "add", "-A")
	run(target, "commit", "-qm", "one")
	_ = os.WriteFile(filepath.Join(target, "app.ts"), []byte("a2\n"), 0o644)
	run(target, "commit", "-qam", "two")
	base := run(target, "rev-parse", "HEAD")
	snapBundle := filepath.Join(dir, "snapshot.bundle")
	snap, err := fixture.Snapshot(target, base, snapBundle)
	if err != nil {
		t.Fatal(err)
	}
	work := filepath.Join(dir, "work") // the worker: a clone of the snapshot bundle
	run(dir, "clone", "-q", snapBundle, work)
	if got := run(work, "rev-parse", "HEAD"); got != snap {
		t.Fatalf("worker HEAD %s, snapshot %s", got, snap)
	}
	run(work, "commit", "-q", "--allow-empty", "-m", "nothing")
	empty := filepath.Join(dir, "empty.bundle")
	run(work, "bundle", "create", "-q", empty, snap+"..HEAD")
	if _, _, err := diffOfChange(snapBundle, empty, snap); err == nil {
		t.Fatal("an empty change gave a patch")
	}
	_ = os.WriteFile(filepath.Join(work, "app.ts"), []byte("b\n"), 0o644)
	_ = os.WriteFile(filepath.Join(work, "registry.ts"), []byte("r\n"), 0o644)
	run(work, "add", "-A")
	run(work, "commit", "-qm", "change")
	change := filepath.Join(dir, "change.bundle")
	run(work, "bundle", "create", "-q", change, snap+"..HEAD")
	if _, _, err := diffOfChange(snapBundle, change, base); err == nil {
		t.Fatal("the target's commit isn't in the snapshot bundle; diffing against it must fail")
	}
	patch, files, err := diffOfChange(snapBundle, change, snap)
	if err != nil || files != 2 || !strings.Contains(string(patch), "registry.ts") || !strings.Contains(string(patch), "-a2") {
		t.Fatalf("patch files=%d err=%v\n%s", files, err, patch)
	}
	// The patch applies to the target's own commit (what `author prove` applies it to).
	run(target, "checkout", "-q", base)
	pf := filepath.Join(dir, "ref.patch")
	_ = os.WriteFile(pf, patch, 0o644)
	run(target, "apply", "--check", pf)
}
