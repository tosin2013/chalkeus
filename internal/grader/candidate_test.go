package grader

import (
	"archive/tar"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tosin2013/chalkeus/internal/stage"
)

func names(t *testing.T, b []byte) []string {
	t.Helper()
	var out []string
	r := tar.NewReader(bytes.NewReader(b))
	for {
		h, err := r.Next()
		if err == io.EOF {
			return out
		}
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, h.Name)
	}
}

func oneFileTar(t *testing.T, name string) []byte {
	t.Helper()
	s := stage.New()
	if err := s.AddBytes(name, []byte("x")); err != nil {
		t.Fatal(err)
	}
	b, err := s.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// 057 T009: a candidate's grading inputs never carry its item's hidden tests.
func TestStageItemInputsCandidate(t *testing.T) {
	dir := t.TempDir()
	for _, f := range []string{"snapshot.bundle", "meta.json"} {
		_ = os.WriteFile(filepath.Join(dir, f), []byte("x"), 0o600)
	}
	g := ItemGrading{SnapshotBundle: filepath.Join(dir, "snapshot.bundle"), Overlay: oneFileTar(t, "tests/test_hidden.py"),
		Earlier: [][]byte{oneFileTar(t, "tests/test_us1.py")}}
	meta := filepath.Join(dir, "meta.json")
	b, err := StageItemInputs(g, meta, dir, true, false)
	if err != nil || !strings.Contains(strings.Join(names(t, b), " "), "grading/overlay/tests/test_hidden.py") {
		t.Fatalf("an attempt's baseline stages the overlay: %v %v", names(t, b), err)
	}
	g.Candidate = true
	if _, err := StageItemInputs(g, meta, dir, true, false); err == nil {
		t.Fatal("a candidate with an overlay was staged")
	}
	g.Overlay = nil
	b, err = StageItemInputs(g, meta, dir, true, false)
	if err != nil {
		t.Fatal(err)
	}
	all := strings.Join(names(t, b), " ")
	if strings.Contains(all, "grading/overlay") || !strings.Contains(all, "grading/earlier/0/tests/test_us1.py") {
		t.Fatalf("candidate inputs: %s", all)
	}
	g.Reference = []byte("diff")
	if _, err := StageItemInputs(g, meta, dir, true, true); err == nil {
		t.Fatal("a candidate was staged in reference mode")
	}
}
