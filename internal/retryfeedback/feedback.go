// Package retryfeedback builds the safe summary of a failed attempt that the next attempt's
// prompt gets when the owner approves a retry (051). It reads only the attempt's own evidence:
// grade.json (check results, G1's reason, G2's paths and G4's output; never the details of G5 or
// G8, which run with hidden tests) and diagnosis.json (how the attempt ended, safe signals). The
// text is filtered against the run's hidden-test paths and the reference, cleaned, capped and
// redacted, and then checked again; a summary that would leak is refused (fail closed).
package retryfeedback

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/tosin2013/chalkeus/internal/diagnose"
	"github.com/tosin2013/chalkeus/internal/verbose"
)

// Limits on the summary (spec FR-004, SC-005).
const (
	MaxTail     = 4000 // characters of the project's own test output (G4), keeping the end
	MaxText     = 6000 // characters of the whole section
	maxG1Reason = 300
	Heading     = "# Previous attempt"
	G5Sentence  = "The item's acceptance tests also failed; their output is not shown."
	G8Sentence  = "The earlier slices' acceptance tests failed with this change; their output is not shown."
)

// Endings (data-model.md).
const (
	EndGraded      = "graded"
	EndDeadline    = "deadline"
	EndSpendCap    = "spend_cap"
	EndTokenCap    = "token_cap"
	EndOOM         = "oom"
	EndWorkerError = "worker_error"
)

// Check is one grading check's id and result.
type Check struct {
	ID     string `json:"id"`
	Result string `json:"result"`
}

// Summary is the previous-attempt summary (data-model.md).
type Summary struct {
	Version       int      `json:"version"`
	Task          string   `json:"task"`
	Attempt       int      `json:"attempt"`
	Ended         string   `json:"ended"`
	Limit         string   `json:"limit"`
	Checks        []Check  `json:"checks"`
	G1Reason      string   `json:"g1_reason,omitempty"`
	G2Paths       []string `json:"g2_paths,omitempty"`
	G4Tail        string   `json:"g4_tail,omitempty"`
	G5Failed      bool     `json:"g5_failed"`
	G8Failed      bool     `json:"g8_failed"`
	Signals       []string `json:"signals"`
	WithheldLines int      `json:"withheld_lines"`
	Text          string   `json:"text"`
	SHA256        string   `json:"sha256"`
}

// Limits are the attempt's budget, for the "Ended" line. Zero values are not shown.
type Limits struct {
	DeadlineS   int
	SpendCapUSD float64
	TokenCap    int
	Memory      string
}

// safeSignals are the 033 signal kinds whose wording may reach the worker: they describe the
// attempt's budget and environment, never test content.
var safeSignals = map[string]bool{
	diagnose.KindAllowance: true, diagnose.KindRepeatDeadline: true, diagnose.KindEgressRefused: true,
	diagnose.KindOOMKilled: true, diagnose.KindInstallError: true,
}

type gradeFile struct {
	Checks []struct {
		ID     string `json:"id"`
		Result string `json:"result"`
		Detail string `json:"detail"`
	} `json:"checks"`
}

// ErrLeak is returned when the built text still names a hidden test or the reference.
var ErrLeak = errors.New("the summary would name a hidden test or the reference")

// Build makes the summary of the attempt whose evidence is in attemptDir (task and attempt
// number from the folder's diagnosis, or the caller). It never reads G5's or G8's details.
func Build(attemptDir, task string, attempt int, f Filter, lim Limits) (Summary, error) {
	s := Summary{Version: 1, Task: task, Attempt: attempt, Checks: []Check{}, Signals: []string{}}
	d, haveDiag := diagnose.Read(attemptDir)
	var g gradeFile
	raw, gerr := os.ReadFile(filepath.Join(attemptDir, "grade.json"))
	haveGrade := gerr == nil && json.Unmarshal(raw, &g) == nil && len(g.Checks) > 0
	if !haveDiag && !haveGrade {
		return Summary{}, fmt.Errorf("attempt %d has neither a grade nor a diagnosis", attempt)
	}
	oom := false
	if haveDiag {
		for _, sg := range d.Signals {
			if sg.Kind == diagnose.KindOOMKilled {
				oom = true
			}
			if safeSignals[sg.Kind] && strings.TrimSpace(sg.Detail) != "" {
				s.Signals = append(s.Signals, sg.Detail)
			}
		}
		if lim.DeadlineS == 0 {
			lim.DeadlineS = d.DeadlineS
		}
	}
	s.Ended, s.Limit = ending(d.Ended, haveGrade, oom, lim)

	var g4 string
	for _, c := range g.Checks {
		s.Checks = append(s.Checks, Check{ID: c.ID, Result: c.Result})
		if c.Result != "fail" {
			continue
		}
		switch checkNum(c.ID) {
		case 1:
			s.G1Reason = clip(firstLine(clean(c.Detail)), maxG1Reason)
		case 2:
			s.G2Paths = g2Paths(c.Detail)
		case 4:
			g4 = c.Detail
		case 5:
			s.G5Failed = true // its detail is the hidden tests' output: never read
		case 8:
			s.G8Failed = true // runs with earlier slices' hidden tests: never read
		}
	}
	if g4 != "" {
		s.G4Tail, s.WithheldLines = f.tail(g4)
	}
	s.G1Reason, _ = f.line(s.G1Reason)
	var kept []string
	for _, p := range s.G2Paths {
		if q, ok := f.line(p); ok {
			kept = append(kept, q)
		} else {
			s.WithheldLines++
		}
	}
	s.G2Paths = kept
	var sigs []string
	for _, x := range s.Signals {
		if q, ok := f.line(verbose.Redact(clean(x))); ok {
			sigs = append(sigs, q)
		}
	}
	s.Signals = append([]string{}, sigs...)

	s.Text = render(s)
	if f.Leaks(s.Text) {
		return Summary{}, ErrLeak
	}
	sum := sha256.Sum256([]byte(s.Text))
	s.SHA256 = hex.EncodeToString(sum[:])
	return s, nil
}

func ending(reason string, graded, oom bool, lim Limits) (string, string) {
	switch {
	case oom:
		return EndOOM, lim.Memory
	case reason == "deadline":
		if lim.DeadlineS > 0 {
			return EndDeadline, fmt.Sprintf("%d s", lim.DeadlineS)
		}
		return EndDeadline, ""
	case reason == "spend_cap" || reason == "token_cap":
		if lim.SpendCapUSD > 0 {
			return EndSpendCap, fmt.Sprintf("$%.2f", lim.SpendCapUSD)
		}
		if lim.TokenCap > 0 {
			return EndTokenCap, fmt.Sprintf("%d tokens", lim.TokenCap)
		}
		return EndSpendCap, ""
	case graded:
		return EndGraded, ""
	}
	return EndWorkerError, clip(firstLine(clean(reason)), 120)
}

func endingLine(s Summary) string {
	with := func(what string) string {
		if s.Limit != "" {
			return what + ", " + s.Limit
		}
		return what
	}
	switch s.Ended {
	case EndGraded:
		return "graded"
	case EndDeadline:
		return with("stopped at the worker deadline")
	case EndSpendCap:
		return with("stopped at the spend cap")
	case EndTokenCap:
		return with("stopped at the token cap")
	case EndOOM:
		return with("killed for using too much memory")
	}
	if s.Limit != "" {
		return "the worker failed (" + s.Limit + ")"
	}
	return "the worker failed"
}

func render(s Summary) string {
	var b strings.Builder
	fmt.Fprintf(&b, "\n%s\n\n", Heading)
	fmt.Fprintf(&b, "Attempt %d of this item did not pass. Start again from the base: its change is not kept.\n", s.Attempt)
	b.WriteString("Use this to avoid repeating what went wrong.\n\n")
	fmt.Fprintf(&b, "- Ended: %s\n", endingLine(s))
	if len(s.Checks) > 0 {
		var xs []string
		for _, c := range s.Checks {
			xs = append(xs, shortID(c.ID)+" "+c.Result)
		}
		fmt.Fprintf(&b, "- Grading checks: %s\n", strings.Join(xs, ", "))
	}
	if s.G1Reason != "" {
		fmt.Fprintf(&b, "- The change did not apply: %s\n", s.G1Reason)
	}
	if len(s.G2Paths) > 0 {
		var xs []string
		for _, p := range s.G2Paths {
			xs = append(xs, "`"+p+"`")
		}
		fmt.Fprintf(&b, "- Paths outside the allowed paths: %s\n", strings.Join(xs, ", "))
	}
	if s.G5Failed {
		fmt.Fprintf(&b, "- %s\n", G5Sentence)
	}
	if s.G8Failed {
		fmt.Fprintf(&b, "- %s\n", G8Sentence)
	}
	for _, sg := range s.Signals {
		fmt.Fprintf(&b, "- Note: %s\n", sg)
	}
	if s.G4Tail != "" {
		b.WriteString("\nLast part of the project's own test output (G4):\n\n```text\n")
		b.WriteString(strings.TrimRight(s.G4Tail, "\n"))
		b.WriteString("\n```\n")
	}
	if s.WithheldLines > 0 {
		fmt.Fprintf(&b, "(%d lines withheld)\n", s.WithheldLines)
	}
	text := b.String()
	if len(text) > MaxText {
		text = text[:MaxText]
		if i := strings.LastIndex(text, "\n"); i > 0 {
			text = text[:i+1]
		}
		if strings.Count(text, "```")%2 == 1 {
			text += "```\n"
		}
	}
	return text
}

var checkRE = regexp.MustCompile(`^G(\d+)`)

func checkNum(id string) int {
	m := checkRE.FindStringSubmatch(id)
	if m == nil {
		return 0
	}
	n, err := strconv.Atoi(m[1])
	if err != nil {
		return 0
	}
	return n
}

func shortID(id string) string {
	if m := checkRE.FindString(id); m != "" {
		return m
	}
	return id
}

var listRE = regexp.MustCompile(`\[([^\]]*)\]`)

// g2Paths reads G2's own detail: "MANIFEST_CHANGED: a, b changed=[...] disallowed=[...]".
func g2Paths(detail string) []string {
	var out []string
	if rest, ok := strings.CutPrefix(detail, "MANIFEST_CHANGED: "); ok {
		if i := strings.Index(rest, " changed="); i >= 0 {
			for _, p := range strings.Split(rest[:i], ",") {
				if p = strings.TrimSpace(p); p != "" {
					out = append(out, p)
				}
			}
		}
	}
	if _, after, ok := strings.Cut(detail, "disallowed="); ok {
		if m := listRE.FindStringSubmatch(after); m != nil {
			for _, p := range strings.Split(m[1], ",") {
				if p = strings.Trim(strings.TrimSpace(p), `'"`); p != "" {
					out = append(out, p)
				}
			}
		}
	}
	return out
}

var ansiRE = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]|\x1b\][^\x07]*\x07`)

// clean removes terminal escapes and control characters other than newline and tab.
func clean(s string) string {
	s = ansiRE.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' {
			return r
		}
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, s)
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return strings.TrimSpace(s[:i])
	}
	return s
}

func clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
