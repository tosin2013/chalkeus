package author

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/tosin2013/chalkeus/internal/config"
	"github.com/tosin2013/chalkeus/internal/prompt"
)

// Candidate is a roadmap item the watcher may draft for: active, startable, every dependency
// satisfied, in roadmap order (024 R2).
type Candidate struct{ ID, Title string }

// Candidates reads `spec status --json` and returns the items worth checking.
func Candidates(statusJSON string) ([]Candidate, error) {
	var doc struct {
		Items []struct {
			ID           string `json:"id"`
			Title        string `json:"title"`
			Status       string `json:"status"`
			Active       bool   `json:"active"`
			Dependencies []struct {
				Satisfied bool   `json:"satisfied"`
				State     string `json:"state"`
			} `json:"dependencies"`
		} `json:"items"`
	}
	if err := json.Unmarshal([]byte(statusJSON), &doc); err != nil {
		return nil, fmt.Errorf("the target's roadmap could not be read: %v", err)
	}
	var out []Candidate
	for _, it := range doc.Items {
		if !it.Active || (it.Status != "planned" && it.Status != "specced" && it.Status != "in-progress") {
			continue
		}
		ok := true
		for _, d := range it.Dependencies {
			ok = ok && (d.Satisfied || d.State == "satisfied")
		}
		if ok {
			out = append(out, Candidate{ID: it.ID, Title: it.Title})
		}
	}
	return out, nil
}

// WatchEnv is what `./chalkeus forge author watch` needs (024 FR-002).
type WatchEnv struct {
	Env
	Status   func() (string, error) // spec status --json of the target's branch (a fresh clone)
	Job      func(ctx context.Context, d *Draft, attempt int, prompt string) JobRecord
	Baseline Baseline
	// Only limits a pass to one item ("" = every candidate); step mode (021) drafts one item.
	Only string
	// Slices gives an item's current slice (026: the first one not merged), "" for an item that
	// isn't sliced. Nil: every item is drafted whole, as before.
	Slices func(statusJSON, item string) string
	// Redraft (`author watch --redraft`, the owner's choice): draft again even when this spec
	// version already had an automatic draft, for example after a forge fix (F12). Once per item
	// and slice per watcher process, so a failing draft isn't retried in a loop.
	Redraft   bool
	redrafted map[string]bool
	// BuildReference (057 US4) builds an item's reference change; nil unless the target set
	// FORGE_REFERENCE_AUTO=on. A pass with nothing to draft builds at most one reference.
	BuildReference func(ctx context.Context, item, slice string) (*ReferenceRecord, error)
	// RefNeed gathers the need rule's facts (nil: LoadNeed from the companion).
	RefNeed func(ctx context.Context, e Env, item, slice, specSHA, status string) (Need, error)
}

// Outcome of one watcher pass.
const (
	PassIdle    = "idle"    // nothing eligible
	PassOpened  = "opened"  // a companion PR opened
	PassFailed  = "failed"  // a draft failed after its attempts
	PassStopped = "stopped" // cancelled
	// PassReference: a reference build ran (057), whatever its result.
	PassReference = "reference"
)

// Pass is one poll: it drafts the first eligible item, if any (one at a time, FR-002).
func Pass(ctx context.Context, w WatchEnv) (string, error) {
	js, err := w.Status()
	if err != nil {
		return "", err
	}
	cands, err := Candidates(js)
	if err != nil {
		return "", err
	}
	for _, c := range cands {
		if w.Only != "" && c.ID != w.Only {
			continue
		}
		if ctx.Err() != nil {
			return PassStopped, nil
		}
		ww := w
		if w.Slices != nil {
			ww.Slice = w.Slices(js, c.ID)
		}
		why, specSHA, err := ww.skip(ctx, c.ID)
		if err != nil {
			return "", err
		}
		label := c.ID
		if ww.Slice != "" {
			label += " " + ww.Slice
		}
		if why != "" {
			fmt.Fprintf(w.Out, "skip %s: %s\n", label, why)
			continue
		}
		return ww.draft(ctx, c.ID, specSHA)
	}
	if w.BuildReference != nil {
		return w.referencePass(ctx, js, cands)
	}
	return PassIdle, nil
}

// referencePass builds the first needed reference (057 US4, research R8): at most one per pass,
// once per item, slice and spec version whatever its result; small items are skipped.
func (w WatchEnv) referencePass(ctx context.Context, js string, cands []Candidate) (string, error) {
	load := w.RefNeed
	if load == nil {
		load = LoadNeed
	}
	for _, c := range cands {
		if w.Only != "" && c.ID != w.Only {
			continue
		}
		if ctx.Err() != nil {
			return PassStopped, nil
		}
		sl := ""
		if w.Slices != nil {
			sl = w.Slices(js, c.ID)
		}
		label := strings.TrimSpace(c.ID + " " + sl)
		res, err := w.Ready(w.Target, c.ID, sl)
		if err != nil {
			return "", err
		}
		if res.Decision != "allow" {
			continue
		}
		if prev := PreviousReference(w.EvidenceRoot, w.Target.Name, c.ID, sl, res.SpecSHA256); prev != "" {
			continue
		}
		need, err := load(ctx, w.Env, c.ID, sl, res.SpecSHA256, js)
		if err != nil {
			return "", err
		}
		if !need.Needed {
			if need.Small || need.Code == CodeReferenceNoneRecorded {
				fmt.Fprintf(w.Out, "skip reference %s: %s\n", label, need.Reason)
			}
			continue
		}
		fmt.Fprintf(w.Out, "reference %s: %s\n", label, need.Reason)
		rec, err := w.BuildReference(ctx, c.ID, sl)
		if rec != nil {
			fmt.Fprintf(w.Out, "reference %s: %s %s\n", label, rec.Code, rec.PRURL)
		}
		var ae *Error
		if err != nil && !errors.As(err, &ae) {
			return "", err
		}
		return PassReference, nil
	}
	return PassIdle, nil
}

// PreviousReference is the id of an earlier reference build of this item, slice and spec version
// (any result), or "" (057 research R8: no automatic retry). Refusals before a build save no
// record, so every record here cost a build or its preparation.
func PreviousReference(evidenceRoot, target, item, slice, specSHA string) string {
	for _, d := range DraftRoots(evidenceRoot) {
		root := filepath.Join(filepath.Dir(d), "references", target)
		entries, _ := os.ReadDir(root)
		for _, e := range entries {
			raw, err := os.ReadFile(filepath.Join(root, e.Name(), "reference.json"))
			if err != nil {
				continue
			}
			var r ReferenceRecord
			if json.Unmarshal(raw, &r) == nil && r.Item == item && r.Slice == slice && r.SpecSHA256 == specSHA {
				return r.ID
			}
		}
	}
	return ""
}

// skip says why an item isn't eligible ("" if it is) (024 R2).
func (w WatchEnv) skip(ctx context.Context, item string) (string, string, error) {
	res, err := w.Ready(w.Target, item, w.Slice)
	if err != nil {
		return "", "", err
	}
	if res.Decision != "allow" {
		if len(res.Reasons) > 0 {
			return "not ready (" + res.Reasons[0] + ")", "", nil
		}
		return "not ready", "", nil
	}
	if res.HiddenFiles > 0 {
		return "hidden tests already merged", "", nil
	}
	id, err := w.Identity(ctx, w.Target)
	if err != nil {
		return "", "", err
	}
	if open, err := w.OpenAuthorPRs(ctx, id, w.Target.CompanionRepo, branchPrefix(item)); err != nil {
		return "", "", err
	} else if len(open) > 0 {
		return "a draft pull request is open (" + open[0] + ")", "", nil
	}
	if prev := w.previousAuto(item, w.Slice, res.SpecSHA256); prev != "" && !w.takeRedraft(item, w.Slice) {
		return "already drafted automatically for this spec version (" + prev + "); change the spec or draft by hand", "", nil
	}
	return "", res.SpecSHA256, nil
}

// AutoDrafted reports whether an automatic draft of this item for this spec version already got
// as far as a check (021: step mode then stops asking for a redraft).
func AutoDrafted(evidenceRoot, target, item, slice, specSHA string) bool {
	w := WatchEnv{Env: Env{EvidenceRoot: evidenceRoot, Target: config.Target{Name: target}}}
	return w.previousAuto(item, slice, specSHA) != ""
}

// previousAuto is the id of an earlier automatic draft of this item for the same spec that got as
// far as a check (or a PR), or "". A draft that never produced files (an infrastructure failure,
// such as a Job that couldn't start) doesn't count, so the next pass tries again.
//
// It looks in every draft folder of the checkout, not only the active feature's: changing the
// active Spec Kit feature moves the evidence root, and the earlier drafts must still count, or an
// item would be drafted again (021 audit known limit; fixed in 025).
func (w WatchEnv) previousAuto(item, slice, specSHA string) string {
	for _, root := range DraftRoots(w.EvidenceRoot) {
		entries, _ := os.ReadDir(root)
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			d, err := LoadDraft(root, e.Name(), "", "")
			if err == nil && d.Trigger == "auto" && d.Target == w.Target.Name && d.Item == item && d.Slice == slice && d.SpecSHA256 == specSHA &&
				(len(d.Checks) > 0 || d.State == "submitted") {
				return d.ID
			}
		}
	}
	return ""
}

// draft runs one automatic draft: start, author Job(s), check, and submit only after a passing
// check (SC-003). A failing check is retried with feedback while attempts remain (R5).
func (w WatchEnv) draft(ctx context.Context, item, specSHA string) (string, error) {
	quiet := w.Env
	quiet.Out = io.Discard // start/check print instructions meant for a human author
	d, err := Start(ctx, quiet, item, false)
	if err != nil {
		return "", err
	}
	d.Trigger, d.WatchDecision = "auto", "eligible: ready except for hidden tests"
	_ = d.Save()
	fmt.Fprintf(w.Out, "draft %s: started %s\n", item, d.ID)
	attempts := w.Target.AuthorAttempts
	if attempts < 1 {
		attempts = 1
	}
	feedbackCode, feedbackOut := "", ""
	for n := 1; n <= attempts; n++ {
		p, err := prompt.BuildAuthor(prompt.Author{Item: item, SpecSHA256: specSHA, Toolchain: w.Target.Toolchain,
			TestPaths: w.Target.TestPaths, FeedbackCode: feedbackCode, FeedbackOutput: feedbackOut})
		if err != nil {
			return "", err
		}
		rec := w.Job(ctx, d, n, p)
		d.Jobs = append(d.Jobs, rec)
		_ = d.Save()
		_ = d.Event("job", fmt.Sprintf("attempt=%d outcome=%s files=%d error=%s", n, rec.Outcome, rec.DraftFiles, rec.Error))
		if strings.HasPrefix(rec.Error, "CAPACITY_UNSCHEDULABLE") { // 030 US3: the cluster can't fit the author; another attempt won't
			d.WatchDecision = "stopped: " + rec.Error
			_ = d.Save()
			_ = d.Event("capacity_stop", rec.Error)
			fmt.Fprintf(w.Out, "draft %s: stopped, %s; no PR\n", item, rec.Error)
			return PassFailed, nil
		}
		if rec.Error == "cancelled" || ctx.Err() != nil {
			d.WatchDecision = "stopped: the watcher was interrupted"
			_ = d.Save()
			_ = d.Event("watch_stopped", "")
			fmt.Fprintf(w.Out, "draft %s: stopped, no PR\n", item)
			return PassStopped, nil
		}
		for _, c := range rec.Checks {
			if c.Result != "pass" {
				d.WatchDecision = "refused: isolation check " + c.ID + " failed"
				_ = d.Save()
				fmt.Fprintf(w.Out, "draft %s: isolation check %s failed (%s), no PR\n", item, c.ID, c.Detail)
				return PassFailed, nil
			}
		}
		if rec.DraftFiles == 0 {
			feedbackCode, feedbackOut = "", ""
			fmt.Fprintf(w.Out, "draft %s: attempt %d produced no draft (%s)\n", item, n, rec.Error)
			continue
		}
		var out bytes.Buffer
		chk := w.Env
		chk.Out = &out
		d2, cerr := Check(ctx, chk, item, w.Baseline)
		if d2 != nil {
			d = d2
			d.Trigger, d.Jobs = "auto", append([]JobRecord(nil), d.Jobs...)
		}
		if cerr == nil {
			s := w.Env
			s.Out = io.Discard
			d3, serr := Submit(ctx, s, item)
			if serr != nil {
				return "", serr
			}
			fmt.Fprintf(w.Out, "draft %s: DRAFT_OK, opened %v\n", item, d3.PR["url"])
			return PassOpened, nil
		}
		code := "error"
		if e, ok := cerr.(*Error); ok {
			code = e.Code
		}
		fmt.Fprintf(w.Out, "draft %s: attempt %d %s\n", item, n, code)
		if !redraftable[code] {
			break
		}
		feedbackCode, feedbackOut = code, d.lastOutput
	}
	d.WatchDecision = "failed after its attempts; waits for a spec change or a manual draft"
	_ = d.Save()
	fmt.Fprintf(w.Out, "draft %s: failed, no PR\n", item)
	return PassFailed, nil
}

// redraftable are the codes watch drafts again for, with the failure fed back to the author. The
// reference codes the owner must fix (REFERENCE_BROKEN, REFERENCE_DOESNT_APPLY) are not (041).
var redraftable = map[string]bool{CodeDraftHiddenPasses: true, CodeDraftSuiteFails: true, CodeDraftPathInSpec: true,
	CodeDraftFailsOnReference: true, CodeDraftPassesOnBase: true, CodeDraftFlaky: true}

// takeRedraft reports whether --redraft allows drafting item/slice again in this process, and
// uses that allowance up.
func (w WatchEnv) takeRedraft(item, slice string) bool {
	if !w.Redraft || w.redrafted == nil {
		return false
	}
	k := item + "/" + slice
	if w.redrafted[k] {
		return false
	}
	w.redrafted[k] = true
	return true
}

// EnableRedraft turns on --redraft. The allowance map is shared by the per-pass copies of the
// WatchEnv, so each item and slice is redrafted at most once per watcher process.
func (w *WatchEnv) EnableRedraft() {
	w.Redraft = true
	w.redrafted = map[string]bool{}
}
