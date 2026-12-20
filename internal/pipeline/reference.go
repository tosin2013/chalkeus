package pipeline

import (
	"archive/tar"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/tosin2013/chalkeus/internal/checks"
	"github.com/tosin2013/chalkeus/internal/config"
	"github.com/tosin2013/chalkeus/internal/evidence"
	"github.com/tosin2013/chalkeus/internal/grader"
	"github.com/tosin2013/chalkeus/internal/images"
	"github.com/tosin2013/chalkeus/internal/readiness"
	"github.com/tosin2013/chalkeus/internal/retryfeedback"
	"github.com/tosin2013/chalkeus/internal/worker"
)

// Reference-build outcomes (057 data-model.md); the author package maps them to its codes.
const (
	RefBuilt     = "built"
	RefNotBuilt  = "not_built"
	RefCapped    = "capped"
	RefBaseFails = "base_fails"
	RefIsolation = "isolation"
	RefHarness   = "harness_error"
)

// ReferenceBuild is what P.BuildReference returns. Patch is the diff only (no preamble), held in
// memory: it is never written to the build's evidence (057 FR-009).
type ReferenceBuild struct {
	Outcome    string           `json:"outcome"`
	Base       string           `json:"base_commit"`
	Model      string           `json:"model"`
	Attempt    map[string]any   `json:"attempt,omitempty"` // the worker's record: state, reason, spend
	Baseline   map[string]any   `json:"-"`                 // the candidate baseline's report
	Report     map[string]any   `json:"-"`                 // the candidate's grade report
	Checks     []map[string]any `json:"checks"`            // G1–G8 id and result (no detail)
	Isolation  []map[string]any `json:"isolation"`         // P01–P11r, R01, R02 id, result, detail
	DurationS  int              `json:"duration_s"`
	Detail     string           `json:"detail,omitempty"`   // why, for a refusal or a harness error
	Feedback   string           `json:"feedback,omitempty"` // 051's safe summary of a failed build
	Patch      []byte           `json:"-"`
	PatchFiles int              `json:"patch_files,omitempty"`
}

// BuildReference builds a reference change for item (057 research R1): the preparation of
// `author check` in dir (no hidden tests of the item reach the grader), a baseline whose own
// tests must pass, one worker attempt with model, the isolation checks, and grading without the
// hidden tests. It never publishes and never retries.
func (p *P) BuildReference(dir, id, item string, res readiness.Result, model string) (ReferenceBuild, error) {
	started := time.Now()
	b := ReferenceBuild{Model: model, Base: res.Commit}
	imgs, err := images.Load(p.L)
	if err != nil {
		return b, err
	}
	p.Imgs = imgs
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return b, err
	}
	run := &evidence.Run{Dir: dir, ID: id, State: map[string]any{"run_id": id}}
	run.SetItemRun(map[string]any{"name": p.Target.Name, "repo": p.Target.Repo, "branch": p.Target.Branch,
		"toolchain": p.Target.Toolchain}, item)
	run.State["candidate"] = true
	run.Task(item)["base_revision"] = res.Commit
	run.State["readiness"] = map[string]any{"spec_dir": res.SpecDir, "allowed_paths": toAnyList(res.AllowedPaths),
		"title": res.Title, "change_type": p.Target.ChangeType, "tests_may_change": toAnyList(res.TestsMayChange)}
	if res.Slice != nil {
		run.SetSlice(res.Slice.ID)
		r := run.State["readiness"].(map[string]any)
		r["slice"], r["earlier"] = res.Slice, toAnyList(res.Earlier)
	}
	if mc := res.ManifestChange; mc != nil {
		var m map[string]any
		raw, _ := json.Marshal(mc)
		_ = json.Unmarshal(raw, &m)
		run.State["manifest_change"] = m
	}
	run.State["models"] = []any{model}
	setAttemptModel(run, item, 1, model, "reference", "")
	if cat, _, err := loadCatalog(p.Cfg); err == nil && cat != nil {
		_ = evidence.WriteJSON(filepath.Join(run.Dir, CatalogFile), cat.SnapshotOf([]string{model}))
	}
	_ = run.Save()
	in := p.itemDir(run)
	defer func() { _ = os.RemoveAll(filepath.Dir(in)) }() // the snapshot, inputs and earlier slices' tests
	if err := os.MkdirAll(in, 0o700); err != nil {
		return b, err
	}
	if res.Slice != nil && len(res.Earlier) > 0 {
		if err := p.writeEarlierOverlays(in, res.Earlier); err != nil {
			return b, err
		}
	}
	defer func() {
		if p.C != nil {
			p.C.DeleteNS(grader.NS(item), true)
		}
	}()
	finish := func(outcome, detail string) (ReferenceBuild, error) {
		b.Outcome, b.Detail, b.DurationS = outcome, detail, int(time.Since(started).Seconds())
		if outcome == RefNotBuilt || outcome == RefCapped { // FR-007: check names, cap, visible output only
			if f, err := retryfeedback.LoadFilter(run.Dir, run.State); err == nil {
				adir, _ := run.AttemptDir(item, 1)
				if sum, err := retryfeedback.Build(adir, item, 1, f, p.retryLimits(run)); err == nil {
					b.Feedback = sum.Text
				}
			}
		}
		b.Isolation = isolationRows(run, item)
		return b, nil
	}
	if err := p.prepareItem(run); err != nil {
		return b, err
	}
	// The base's own tests must pass (G4); the hidden tests are never run (candidate baseline).
	mp, err := p.writeBaselineMeta(run)
	if err != nil {
		return b, err
	}
	b.Baseline = grader.GradeItem(p.L, p.C, p.Runner, run, p.Imgs, item, 0, p.itemGrading(run), mp, filepath.Dir(mp))
	if b.Baseline["result"] != "pass" {
		return finish(RefBaseFails, "the project's own tests fail on the base")
	}
	clone, err := p.cloneAt(res.Commit)
	if err != nil {
		return finish(RefHarness, err.Error())
	}
	wd := worker.Deps{L: p.L, C: p.C, Runner: p.Runner, Limits: p.workerLimits(run), Network: p.Network,
		Checks: func(task string, n int, ns string) { p.workerChecks(run).RunWorkerChecks(run, p.Imgs, task, n, ns) },
		Item:   p.workerItem(run),
		Model: func(task string, n int) (string, *config.ModelEntry) {
			return model, modelEntry(run, model)
		}}
	b.Attempt = worker.RunAttempt(wd, run, p.Cfg, p.Imgs, item, 1, clone, res.Commit)
	_ = os.RemoveAll(clone)
	adir, _ := run.AttemptDir(item, 1)
	defer func() { // R7: no change or inputs are kept in the build's evidence
		_ = os.Remove(filepath.Join(adir, "change.bundle"))
		_ = os.RemoveAll(worker.InputsDir(p.L, run.ID, item, 1))
	}()
	if bad := failedIsolation(isolationRows(run, item)); bad != "" {
		return finish(RefIsolation, bad)
	}
	if b.Attempt["state"] != "collected" {
		if capped(b.Attempt) {
			return finish(RefCapped, fmt.Sprint(b.Attempt["reason"]))
		}
		return finish(RefNotBuilt, fmt.Sprint(b.Attempt["reason"]))
	}
	g := p.itemGrading(run)
	staged, err := grader.StageItemInputs(g, filepath.Join(adir, "meta.json"), adir, false, false)
	if err != nil {
		return finish(RefIsolation, "R02: "+err.Error())
	}
	ok, detail := checks.GraderHiddenAbsent(hiddenFiles(run), tarNames(staged))
	_, _ = run.RecordCheck(io.Discard, "checks/results.jsonl", "R02", "057 FR-005", passFail(ok),
		"no hidden test of the item reaches the reference build's grader", item+"-1 "+detail)
	if !ok {
		return finish(RefIsolation, "R02 "+detail)
	}
	b.Report = grader.GradeItem(p.L, p.C, p.Runner, run, p.Imgs, item, 1, g, filepath.Join(adir, "meta.json"), adir)
	for _, c := range anyList(b.Report["checks"]) {
		if m, _ := c.(map[string]any); m != nil {
			b.Checks = append(b.Checks, map[string]any{"id": m["id"], "result": m["result"]})
		}
	}
	if b.Report["result"] != "pass" {
		return finish(RefNotBuilt, "grading failed")
	}
	// The worker built on the parentless snapshot commit (the manifest commit included, 029), not
	// on the target's commit, which the snapshot bundle doesn't hold; Base keeps the target's
	// commit for provenance.
	snap, _ := run.State["snapshot"].(map[string]any)
	snapCommit, _ := snap["snapshot_commit"].(string)
	if snapCommit == "" {
		return finish(RefHarness, "the run records no snapshot commit")
	}
	patch, files, err := diffOfChange(g.SnapshotBundle, filepath.Join(adir, "change.bundle"), snapCommit)
	if err != nil {
		return finish(RefHarness, "the change could not be turned into a patch: "+err.Error())
	}
	b.Patch, b.PatchFiles = patch, files
	return finish(RefBuilt, "")
}

func passFail(ok bool) string {
	if ok {
		return "pass"
	}
	return "fail"
}

// capped is true when the worker stopped at its deadline, spend cap or token cap.
func capped(att map[string]any) bool {
	r := fmt.Sprint(att["reason"])
	if strings.Contains(r, "deadline") || strings.Contains(r, "cap") {
		return true
	}
	sp, _ := att["spend"].(map[string]any)
	a, _ := sp["stopped_by_cap"].(bool)
	d, _ := sp["stopped_by_deadline"].(bool)
	return a || d
}

// isolationRows are the build's isolation checks (P01–P11r, R01, R02) from its checks file.
func isolationRows(run *evidence.Run, item string) []map[string]any {
	raw, err := os.ReadFile(filepath.Join(run.Dir, "checks", "results.jsonl"))
	if err != nil {
		return nil
	}
	var out []map[string]any
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		var r map[string]any
		if json.Unmarshal([]byte(line), &r) != nil {
			continue
		}
		id := fmt.Sprint(r["id"])
		if strings.HasPrefix(id, "P") || strings.HasPrefix(id, "R0") {
			out = append(out, map[string]any{"id": id, "result": r["result"], "detail": r["detail"]})
		}
	}
	return out
}

// failedIsolation names the failed isolation rows ("" when none failed).
func failedIsolation(rows []map[string]any) string {
	var bad []string
	for _, r := range rows {
		if r["result"] == "fail" {
			bad = append(bad, fmt.Sprint(r["id"]))
		}
	}
	return strings.Join(bad, ", ")
}

// hiddenFiles are the item's hidden-test paths (project layout) from the build's companion.json.
func hiddenFiles(run *evidence.Run) []string {
	var c grader.Companion
	raw, err := os.ReadFile(filepath.Join(run.Dir, "companion.json"))
	if err != nil || json.Unmarshal(raw, &c) != nil {
		return nil
	}
	out := make([]string, 0, len(c.Files))
	for _, f := range c.Files {
		out = append(out, f.Path)
	}
	return out
}

// diffOfChange is the change bundle's diff from base, and the number of files it touches.
func diffOfChange(snapshot, change, base string) ([]byte, int, error) {
	tmp, err := os.MkdirTemp("", "chalkeus-ref-")
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	repo := filepath.Join(tmp, "repo")
	git := func(args ...string) ([]byte, error) {
		c := exec.Command("git", args...)
		c.Dir = repo
		out, err := c.Output()
		if err != nil {
			return nil, fmt.Errorf("git %s: %v", args[0], err)
		}
		return out, nil
	}
	if out, err := exec.Command("git", "clone", "--quiet", snapshot, repo).CombinedOutput(); err != nil {
		return nil, 0, fmt.Errorf("git clone: %v %s", err, out)
	}
	if _, err := git("fetch", "--quiet", change, "HEAD:refs/pilot/graded"); err != nil {
		return nil, 0, err
	}
	diff, err := git("diff", "--binary", base, "refs/pilot/graded")
	if err != nil {
		return nil, 0, err
	}
	names, err := git("diff", "--name-only", base, "refs/pilot/graded")
	if err != nil {
		return nil, 0, err
	}
	n := len(strings.Fields(string(names)))
	if n == 0 {
		return nil, 0, fmt.Errorf("the change is empty")
	}
	return diff, n, nil
}

// tarNames lists a tarball's entry names.
func tarNames(b []byte) []string {
	var out []string
	r := tar.NewReader(bytes.NewReader(b))
	for {
		h, err := r.Next()
		if err != nil {
			return out
		}
		out = append(out, h.Name)
	}
}
