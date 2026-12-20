package author

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestPreambleRoundTripAndGitApply(t *testing.T) {
	pre := WritePreamble(Preamble{Model: "opencode-go/glm-5.4", SpecSHA256: "abc", Base: "123", Checks: []string{"G1", "G2", "G4"}})
	p, ok := ParsePreamble(append(pre, []byte("diff --git a/f b/f\n")...))
	if !ok || p.Model != "opencode-go/glm-5.4" || p.SpecSHA256 != "abc" || p.Base != "123" || len(p.Checks) != 3 {
		t.Fatalf("parsed %+v %v", p, ok)
	}
	if _, ok := ParsePreamble([]byte("diff --git a/f b/f\n")); ok {
		t.Fatal("a hand-written reference has no preamble")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	dir := t.TempDir()
	run := func(args ...string) string {
		t.Helper()
		c := exec.Command("git", args...)
		c.Dir = dir
		c.Env = append(os.Environ(), "GIT_AUTHOR_NAME=x", "GIT_AUTHOR_EMAIL=x@x", "GIT_COMMITTER_NAME=x", "GIT_COMMITTER_EMAIL=x@x")
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
		return string(out)
	}
	run("init", "-q")
	_ = os.WriteFile(filepath.Join(dir, "f"), []byte("a\n"), 0o644)
	run("add", "f")
	run("commit", "-qm", "i")
	_ = os.WriteFile(filepath.Join(dir, "f"), []byte("b\n"), 0o644)
	diff := run("diff")
	run("checkout", "-q", "f")
	patch := filepath.Join(dir, "p.patch")
	_ = os.WriteFile(patch, append(pre, diff...), 0o644)
	run("apply", "--check", patch) // research R5: git apply ignores the preamble
}

func TestReferenceNeed(t *testing.T) {
	stale := append(WritePreamble(Preamble{SpecSHA256: "old"}), "diff --git a/f b/f\n"...)
	current := append(WritePreamble(Preamble{SpecSHA256: "now"}), "diff --git a/f b/f\n"...)
	cases := []struct {
		name   string
		in     NeedInputs
		needed bool
		code   string
		ref    string
		small  bool
	}{
		{"needed, merged", NeedInputs{SpecSHA256: "now", Tasks: 9, MinTasks: 5, Hidden: HiddenMerged}, true, "", RefNoFile, false},
		{"draft open: merge first", NeedInputs{Tasks: 5, MinTasks: 5, Hidden: HiddenDraftOpen}, false, CodeReferenceNoHiddenTests, RefNoFile, false},
		{"no hidden tests", NeedInputs{Tasks: 9, MinTasks: 5, Hidden: HiddenNone}, false, CodeReferenceNoHiddenTests, RefNoFile, false},
		{"none recorded", NeedInputs{Tasks: 9, MinTasks: 5, Hidden: HiddenMerged, NoneRecorded: true}, false, CodeReferenceNoneRecorded, RefNoneRecorded, false},
		{"hand-written present", NeedInputs{SpecSHA256: "now", Tasks: 9, MinTasks: 5, Hidden: HiddenMerged, Reference: []byte("diff --git a/f b/f\n")}, false, CodeReferenceExists, RefPresent, false},
		{"forge-built current", NeedInputs{SpecSHA256: "now", Tasks: 9, MinTasks: 5, Hidden: HiddenMerged, Reference: current}, false, CodeReferenceExists, RefPresent, false},
		{"forge-built stale", NeedInputs{SpecSHA256: "now", Tasks: 9, MinTasks: 5, Hidden: HiddenMerged, Reference: stale}, true, "", RefStale, false},
		{"small", NeedInputs{Tasks: 3, MinTasks: 5, Hidden: HiddenMerged}, false, "", RefNoFile, true},
		{"threshold 0", NeedInputs{Tasks: 0, MinTasks: 0, Hidden: HiddenMerged}, true, "", RefNoFile, false},
	}
	for _, c := range cases {
		n := ReferenceNeed(c.in)
		if n.Needed != c.needed || n.Code != c.code || n.Reference != c.ref || n.Small != c.small || n.Reason == "" {
			t.Errorf("%s: %+v", c.name, n)
		}
	}
}

func TestTaskCount(t *testing.T) {
	st := `{"items":[{"id":"007","tasks":{"total":12,"phases":[
	 {"heading":"Phase 1: Setup","story":null,"checked":0,"total":2},
	 {"heading":"Phase 3: User Story 1","story":1,"checked":0,"total":4},
	 {"heading":"Phase 4: User Story 2","story":2,"checked":0,"total":6}]}}]}`
	if n := TaskCount(st, "007", ""); n != 12 {
		t.Fatalf("whole item: %d", n)
	}
	if n := TaskCount(st, "008", ""); n != 0 {
		t.Fatalf("other item: %d", n)
	}
	if n := TaskCount(st, "007", "US2"); n == 0 {
		t.Fatalf("slice US2: %d", n)
	}
}
