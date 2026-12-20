package author

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/tosin2013/chalkeus/internal/fixture"
	"github.com/tosin2013/chalkeus/internal/readiness"
	"github.com/tosin2013/chalkeus/internal/slice"
)

// PreambleMagic starts a forge-built reference (057 research R5). `git apply` ignores the lines
// before the first `diff --git`, so the preamble travels inside the patch file.
const PreambleMagic = "Chalkeus-Reference: v1"

// Preamble is the provenance of a forge-built reference.
type Preamble struct {
	Model, SpecSHA256, Base string
	Checks                  []string
}

// WritePreamble is the text put before a forge-built reference's diff.
func WritePreamble(p Preamble) []byte {
	return []byte(fmt.Sprintf("%s\nModel: %s\nSpec-SHA256: %s\nBase: %s\nChecks: %s\n\n",
		PreambleMagic, p.Model, p.SpecSHA256, p.Base, strings.Join(p.Checks, " ")))
}

// ParsePreamble reads a reference's preamble; ok is false for a hand-written reference.
func ParsePreamble(patch []byte) (p Preamble, ok bool) {
	sc := bufio.NewScanner(bytes.NewReader(patch))
	if !sc.Scan() || strings.TrimSpace(sc.Text()) != PreambleMagic {
		return p, false
	}
	for sc.Scan() {
		line := sc.Text()
		if line == "" || strings.HasPrefix(line, "diff --git") {
			break
		}
		k, v, _ := strings.Cut(line, ":")
		v = strings.TrimSpace(v)
		switch k {
		case "Model":
			p.Model = v
		case "Spec-SHA256":
			p.SpecSHA256 = v
		case "Base":
			p.Base = v
		case "Checks":
			p.Checks = strings.Fields(v)
		}
	}
	return p, true
}

// Hidden-test and reference states of ReferenceNeed (data-model.md).
const (
	HiddenMerged    = "merged"
	HiddenDraftOpen = "draft_open"
	HiddenNone      = "none"

	RefNoFile       = "none_file"
	RefPresent      = "present"
	RefStale        = "stale"
	RefNoneRecorded = "none_recorded"
)

// NeedInputs are the facts ReferenceNeed judges.
type NeedInputs struct {
	SpecSHA256   string
	Tasks        int
	MinTasks     int
	Hidden       string // HiddenMerged, HiddenDraftOpen or HiddenNone
	Reference    []byte // the companion's reference file, nil when there is none
	NoneRecorded bool   // the folder's proof records reference: none
}

// Need is whether an item or slice needs a reference (057 FR-001, FR-011).
type Need struct {
	Needed      bool   `json:"needed"`
	Code        string `json:"code,omitempty"` // the refusal when a build may not start at all
	Reason      string `json:"reason"`
	HiddenTests string `json:"hidden_tests"`
	Reference   string `json:"reference"`
	Tasks       int    `json:"tasks"`
	MinTasks    int    `json:"min_tasks"`
	// Small is true when only the size threshold says no: the command may still build one
	// (owner's choice), automatic drafting doesn't.
	Small bool `json:"small,omitempty"`
}

// ReferenceNeed judges in.
func ReferenceNeed(in NeedInputs) Need {
	n := Need{HiddenTests: in.Hidden, Tasks: in.Tasks, MinTasks: in.MinTasks, Reference: RefNoFile}
	switch {
	case in.NoneRecorded:
		n.Reference = RefNoneRecorded
	case in.Reference != nil:
		n.Reference = RefPresent
		if p, ok := ParsePreamble(in.Reference); ok && in.SpecSHA256 != "" && p.SpecSHA256 != in.SpecSHA256 {
			n.Reference = RefStale // built for an older spec: counts as missing
		}
	}
	switch {
	case n.Reference == RefNoneRecorded:
		n.Code, n.Reason = CodeReferenceNoneRecorded, refDetail[CodeReferenceNoneRecorded]
	case in.Hidden == HiddenDraftOpen:
		// The build records the hidden tests' paths (P11, R01) from the companion's default
		// branch; a draft's tests aren't there yet, so the build couldn't prove it kept them out.
		n.Code, n.Reason = CodeReferenceNoHiddenTests, "the hidden tests are still in an open draft pull request: merge it, then build the reference"
	case in.Hidden != HiddenMerged:
		n.HiddenTests = HiddenNone
		n.Code, n.Reason = CodeReferenceNoHiddenTests, refDetail[CodeReferenceNoHiddenTests]
	case n.Reference == RefPresent:
		n.Code, n.Reason = CodeReferenceExists, refDetail[CodeReferenceExists]
	case in.Tasks < in.MinTasks:
		n.Small = true
		n.Reason = fmt.Sprintf("%d tasks, below FORGE_REFERENCE_MIN_TASKS=%d", in.Tasks, in.MinTasks)
	default:
		n.Needed = true
		why := "no reference"
		if n.Reference == RefStale {
			why = "the reference was built for an older spec"
		}
		n.Reason = fmt.Sprintf("hidden tests %s, %s, %d tasks ≥ %d", strings.ReplaceAll(n.HiddenTests, "_", " "), why, in.Tasks, in.MinTasks)
	}
	return n
}

// TaskCount is the number of tasks of an item, or of one slice of it, from `spec status --json`.
func TaskCount(statusJSON, item, sliceID string) int {
	var st struct {
		Items []map[string]any `json:"items"`
	}
	if json.Unmarshal([]byte(statusJSON), &st) != nil {
		return 0
	}
	for _, it := range st.Items {
		if fmt.Sprint(it["id"]) != item {
			continue
		}
		if sliceID != "" {
			if phases, ok := slice.Parse(it); ok {
				if sls, err := slice.FromPhases(phases); err == nil {
					if s, ok := slice.Find(sls, sliceID); ok {
						return s.Total
					}
				}
			}
			return 0
		}
		tasks, _ := it["tasks"].(map[string]any)
		if f, ok := tasks["total"].(float64); ok {
			return int(f)
		}
	}
	return 0
}

// LoadNeed gathers ReferenceNeed's facts for an item or slice from a fresh companion clone and its
// open author pull requests, and judges them. specSHA is the item's spec hash at the base.
func LoadNeed(ctx context.Context, e Env, item, sliceID, specSHA, statusJSON string) (Need, error) {
	t := e.Target
	dir, _, err := fixture.FreshClone(t.Host(), t.CompanionRepo, "", 1)
	if err != nil {
		return Need{}, fmt.Errorf("companion repository %s: %v", t.CompanionRepo, err)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	in := NeedInputs{SpecSHA256: specSHA, Tasks: TaskCount(statusJSON, item, sliceID), MinTasks: t.ReferenceMinTasks, Hidden: HiddenNone}
	folder := t.CompanionItemDir(item)
	if sliceID != "" {
		folder = t.CompanionSliceDir(item, sliceID)
	}
	if hasTests(filepath.Join(dir, filepath.FromSlash(folder))) {
		in.Hidden = HiddenMerged
	} else if e.Identity != nil && e.OpenAuthorPRs != nil {
		if id, err := e.Identity(ctx, t); err == nil {
			if prs, err := e.OpenAuthorPRs(ctx, id, t.CompanionRepo, branchPrefix(item)); err == nil && len(prs) > 0 {
				in.Hidden = HiddenDraftOpen
			}
		}
	}
	if b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(t.CompanionReferencePath(item, sliceID)))); err == nil {
		in.Reference = b
	}
	if _, p := readiness.ProofStatus(dir, t, item, sliceID); p != nil && p.Reference == "none" {
		in.NoneRecorded = true
	}
	return ReferenceNeed(in), nil
}

// hasTests is true when dir holds a file other than the acceptance map.
func hasTests(dir string) bool {
	found := false
	_ = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && d.Name() != ".acceptance-map.json" {
			found = true
			return filepath.SkipAll
		}
		return nil
	})
	return found
}
