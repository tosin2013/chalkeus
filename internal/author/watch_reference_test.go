package author

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tosin2013/chalkeus/internal/evidence"
)

// 057 US4: a pass with nothing to draft builds at most one needed reference, once per spec version.
func TestPassBuildsOneReference(t *testing.T) {
	w, we, _ := watchWorld(t)
	w.res.HiddenFiles = 3 // the tests are merged: nothing to draft
	w.res.SpecSHA256 = "spec1"
	need := Need{Needed: true, Reason: "8 tasks, no reference"}
	we.RefNeed = func(context.Context, Env, string, string, string, string) (Need, error) { return need, nil }
	builds := 0
	we.BuildReference = func(ctx context.Context, item, slice string) (*ReferenceRecord, error) {
		builds++
		rec := &ReferenceRecord{ID: "ref-1", Target: "proj", Item: item, SpecSHA256: "spec1", Result: "not_built", Code: CodeReferenceNotBuilt}
		dir := filepath.Join(ReferencesDir(filepath.Dir(Root(w.env.EvidenceRoot)), "proj"), rec.ID)
		if err := evidence.WriteJSON(filepath.Join(dir, "reference.json"), rec); err != nil {
			t.Fatal(err)
		}
		return rec, &Error{Code: CodeReferenceNotBuilt}
	}
	if out, err := Pass(context.Background(), we); err != nil || out != PassReference || builds != 1 {
		t.Fatalf("%s %v builds=%d\n%s", out, err, builds, w.out)
	}
	if !strings.Contains(w.out.String(), "reference 006: "+CodeReferenceNotBuilt) {
		t.Fatalf("%s", w.out)
	}
	// Not again for the same spec version, whatever the result (no automatic retry).
	if out, _ := Pass(context.Background(), we); out != PassIdle || builds != 1 {
		t.Fatalf("retried: %s builds=%d", out, builds)
	}
	// A small item is skipped with its reason.
	w.res.SpecSHA256 = "spec2"
	need = Need{Small: true, Reason: "3 tasks, under the minimum of 5"}
	if out, _ := Pass(context.Background(), we); out != PassIdle || builds != 1 || !strings.Contains(w.out.String(), "skip reference 006: 3 tasks") {
		t.Fatalf("small: %s builds=%d\n%s", out, builds, w.out)
	}
	// Without FORGE_REFERENCE_AUTO=on the watcher never builds.
	we.BuildReference = nil
	need = Need{Needed: true}
	if out, _ := Pass(context.Background(), we); out != PassIdle || builds != 1 {
		t.Fatalf("auto off: %s builds=%d", out, builds)
	}
}
