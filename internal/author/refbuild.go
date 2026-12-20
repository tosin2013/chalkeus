package author

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/go-github/v85/github"
	"github.com/tosin2013/chalkeus/internal/evidence"
	"github.com/tosin2013/chalkeus/internal/ghloop"
	"github.com/tosin2013/chalkeus/internal/readiness"
)

// BuildOutcome is what a reference builder returns (pipeline.BuildReference, adapted by the CLI).
type BuildOutcome struct {
	Outcome    string // built, not_built, capped, base_fails, isolation, harness_error
	Base       string
	Patch      []byte // the diff only, in memory
	PatchFiles int
	Attempt    map[string]any
	Checks     []map[string]any
	Isolation  []map[string]any
	DurationS  int
	Detail     string
	Feedback   string // 051's safe summary of a failed build (check names, cap, visible output)
}

// Builder builds a reference for item in the evidence folder dir.
type Builder func(dir, id, item string, res readiness.Result, model string) (BuildOutcome, error)

// RefEnv is what `author reference` needs beside Env.
type RefEnv struct {
	Env
	Model   string // the reference model (config.ReferenceModel)
	Problem func() (code, why string)
	Status  func() (string, error) // the target's `spec status --json`
	Build   Builder
	// OpenPR opens the reference pull request (nil: openReferencePR with the author's identity).
	OpenPR func(ctx context.Context, path string, content []byte, branch, title, body string) (string, error)
	Now    func() time.Time
	// LoadNeed gathers the need rule's facts (nil: LoadNeed from the companion).
	LoadNeed func(ctx context.Context, e Env, item, sliceID, specSHA, status string) (Need, error)
}

// ReferenceRecord is reference.json (057 data-model.md): never the patch's content.
type ReferenceRecord struct {
	ID         string           `json:"id"`
	Target     string           `json:"target"`
	Item       string           `json:"item"`
	Slice      string           `json:"slice,omitempty"`
	SpecSHA256 string           `json:"spec_sha256"`
	BaseCommit string           `json:"base_commit,omitempty"`
	Model      string           `json:"model"`
	StartedBy  string           `json:"started_by"`
	Need       Need             `json:"need"`
	Spend      map[string]any   `json:"spend,omitempty"`
	DurationS  int              `json:"duration_s"`
	Isolation  []map[string]any `json:"isolation,omitempty"`
	Checks     []map[string]any `json:"checks,omitempty"`
	Result     string           `json:"result"` // built, not_built, capped, refused, harness_error
	Code       string           `json:"code"`
	Detail     string           `json:"detail,omitempty"`
	Feedback   string           `json:"feedback,omitempty"`
	Patch      *PatchInfo       `json:"patch,omitempty"`
	PRURL      string           `json:"pr_url,omitempty"`
}

// PatchInfo describes the reference without its content (FR-009).
type PatchInfo struct {
	SHA256 string `json:"sha256"`
	Bytes  int    `json:"bytes"`
	Files  int    `json:"files"`
}

// ReferencesDir is where reference builds keep their evidence.
func ReferencesDir(evidenceRoot, target string) string {
	return filepath.Join(evidenceRoot, "references", target)
}

// Build is `./chalkeus forge author reference` and automatic drafting's reference pass (057):
// the need rule, the model rule, one build, and — when it passes — the companion pull request.
// It never merges and never retries.
func Build(ctx context.Context, e RefEnv, item, sliceID string, replace bool, startedBy string) (*ReferenceRecord, error) {
	now := time.Now
	if e.Now != nil {
		now = e.Now
	}
	t := e.Target
	rec := &ReferenceRecord{ID: "ref-" + now().UTC().Format("20060102T150405Z"), Target: t.Name, Item: item,
		Slice: sliceID, Model: e.Model, StartedBy: startedBy}
	refuse := func(code, why string) (*ReferenceRecord, error) {
		rec.Result, rec.Code, rec.Detail = "refused", code, why
		return rec, &Error{Code: code, Detail: why}
	}
	if !t.Host().IsGitHub() && e.OpenPR == nil { // refuse before spending on a build it couldn't publish
		return refuse(CodeReferenceHost, refDetail[CodeReferenceHost])
	}
	res, err := e.Ready(t, item, sliceID)
	if err != nil {
		return nil, err
	}
	if res.Decision != "allow" {
		detail := strings.Join(res.Reasons, ", ")
		for _, r := range res.Rules {
			if r.Result == "fail" && r.Detail != "" {
				detail = r.Detail
				break
			}
		}
		code := "ITEM_NOT_READY"
		if len(res.Reasons) > 0 {
			code = res.Reasons[0]
		}
		return refuse(code, "the item is not ready: "+detail)
	}
	rec.SpecSHA256 = res.SpecSHA256
	status := ""
	if e.Status != nil {
		if status, err = e.Status(); err != nil {
			return nil, err
		}
	}
	load := e.LoadNeed
	if load == nil {
		load = LoadNeed
	}
	need, err := load(ctx, e.Env, item, sliceID, res.SpecSHA256, status)
	if err != nil {
		return nil, err
	}
	rec.Need = need
	if need.Code == CodeReferenceExists && replace {
		need.Code = "" // the owner asked for a new one
	}
	if need.Code != "" {
		return refuse(need.Code, need.Reason)
	}
	if e.Problem != nil {
		if code, why := e.Problem(); code != "" {
			if code != CodeReferenceModelSame {
				why = code + ": " + why
				code = CodeReferenceModelSame
			}
			return refuse(code, why)
		}
	}
	dir := filepath.Join(ReferencesDir(e.EvidenceRoot, t.Name), rec.ID)
	out, err := e.Build(filepath.Join(dir, "build"), rec.ID, item, res, e.Model)
	save := func() error { return evidence.WriteJSON(filepath.Join(dir, "reference.json"), rec) }
	if err != nil {
		rec.Result, rec.Code, rec.Detail = "harness_error", "", err.Error()
		_ = save()
		return rec, err
	}
	rec.BaseCommit, rec.DurationS, rec.Isolation, rec.Checks = out.Base, out.DurationS, out.Isolation, out.Checks
	rec.Feedback, rec.Detail = out.Feedback, out.Detail
	if out.Attempt != nil {
		rec.Spend, _ = out.Attempt["spend"].(map[string]any)
	}
	switch out.Outcome {
	case "built":
	case "base_fails":
		rec.Result, rec.Code = "refused", CodeReferenceBaseFails
	case "isolation":
		rec.Result, rec.Code = "refused", CodeReferenceIsolation
	case "capped":
		rec.Result, rec.Code = "capped", CodeReferenceCapped
	case "not_built":
		rec.Result, rec.Code = "not_built", CodeReferenceNotBuilt
	default:
		rec.Result = "harness_error"
	}
	if out.Outcome != "built" {
		if err := save(); err != nil {
			return rec, err
		}
		msg := refDetail[rec.Code]
		if msg == "" {
			msg = out.Detail
		}
		return rec, &Error{Code: rec.Code, Detail: msg}
	}
	checkIDs := []string{}
	for _, c := range out.Checks {
		if c["result"] == "pass" {
			checkIDs = append(checkIDs, strings.SplitN(fmt.Sprint(c["id"]), "_", 2)[0])
		}
	}
	content := append(WritePreamble(Preamble{Model: e.Model, SpecSHA256: res.SpecSHA256, Base: out.Base, Checks: checkIDs}), out.Patch...)
	h := sha256.Sum256(content)
	rec.Patch = &PatchInfo{SHA256: hex.EncodeToString(h[:]), Bytes: len(content), Files: out.PatchFiles}
	label := item
	if sliceID != "" {
		label = item + " " + sliceID
	}
	branch := fmt.Sprintf("reference/%s-%s", t.Name, item)
	if sliceID != "" {
		branch += "-" + strings.ToLower(sliceID)
	}
	branch += "-" + short(res.SpecSHA256) + "-" + strings.ToLower(rec.ID)
	title := fmt.Sprintf("reference(%s): %s %s reference change (forge-built)", item, t.Name, strings.TrimPrefix(label, item+" "))
	if sliceID == "" {
		title = fmt.Sprintf("reference(%s): %s reference change (forge-built)", item, t.Name)
	}
	body := ReferencePRBody(rec, label, checkIDs)
	open := e.OpenPR
	if open == nil {
		open = func(ctx context.Context, path string, content []byte, branch, title, body string) (string, error) {
			id, err := e.Identity(ctx, t)
			if err != nil {
				return "", err
			}
			return openReferencePR(ctx, id.Client, t.CompanionRepo, path, content, branch, title, body)
		}
	}
	url, err := open(ctx, t.CompanionReferencePath(item, sliceID), content, branch, title, body)
	if err != nil {
		rec.Result, rec.Detail = "harness_error", "opening the companion pull request: "+err.Error()
		_ = save()
		return rec, err
	}
	rec.Result, rec.Code, rec.PRURL = "built", CodeReferenceBuilt, url
	return rec, save()
}

// ReferencePRBody is the reference pull request's description: provenance and checks, never
// test names or the change itself (the diff is the PR).
func ReferencePRBody(rec *ReferenceRecord, label string, checks []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Forge-built reference change for **%s %s** (roadmap 057). Review it like any change, then merge it; forge never merges.\n\n", rec.Target, label)
	fmt.Fprintf(&b, "- Model: `%s` (not the workers' first model)\n", rec.Model)
	fmt.Fprintf(&b, "- Spec SHA-256: `%s`\n- Base commit: `%s`\n", rec.SpecSHA256, rec.BaseCommit)
	fmt.Fprintf(&b, "- Checks passed: %s; G5 (hidden tests) **not used**: the reference never saw them and wasn't judged by them\n", strings.Join(checks, " "))
	if sp := rec.Spend; sp != nil {
		fmt.Fprintf(&b, "- Spend: %v tokens, $%v; %ds\n", sp["tokens"], sp["cost_usd"], rec.DurationS)
	}
	if rec.Patch != nil {
		fmt.Fprintf(&b, "- Patch: %d files, %d bytes, sha256 `%s`\n", rec.Patch.Files, rec.Patch.Bytes, rec.Patch.SHA256)
	}
	fmt.Fprintf(&b, "\nAfter merging, prove the hidden tests against it:\n\n```\n./chalkeus forge author prove --target %s --item %s", rec.Target, rec.Item)
	if rec.Slice != "" {
		fmt.Fprintf(&b, " --slice %s", rec.Slice)
	}
	b.WriteString("\n```\n")
	return b.String()
}

// openReferencePR commits one file on a new branch of the companion and opens the pull request.
func openReferencePR(ctx context.Context, c *github.Client, repo, path string, content []byte, branch, title, body string) (string, error) {
	owner, name := ghloop.SplitRepo(repo)
	r, _, err := c.Repositories.Get(ctx, owner, name)
	if err != nil {
		return "", err
	}
	base := r.GetDefaultBranch()
	ref, _, err := c.Git.GetRef(ctx, owner, name, "refs/heads/"+base)
	if err != nil {
		return "", err
	}
	parent := ref.GetObject().GetSHA()
	pc, _, err := c.Git.GetCommit(ctx, owner, name, parent)
	if err != nil {
		return "", err
	}
	blob, _, err := c.Git.CreateBlob(ctx, owner, name, github.Blob{Content: github.Ptr(string(content)), Encoding: github.Ptr("utf-8")})
	if err != nil {
		return "", err
	}
	entries := []*github.TreeEntry{{Path: github.Ptr(path), Mode: github.Ptr("100644"), Type: github.Ptr("blob"), SHA: blob.SHA}}
	pr, _, err := commitAndOpen(ctx, c, owner, name, base, parent, pc.GetTree().GetSHA(), entries, branch, title, body)
	if err != nil {
		return "", err
	}
	return pr.GetHTMLURL(), nil
}
