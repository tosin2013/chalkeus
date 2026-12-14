package retryfeedback

import (
	"encoding/json"
	"errors"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/tosin2013/chalkeus/internal/verbose"
)

// Filter holds what must never reach a worker: the run's hidden test paths (from companion.json)
// and the reference's path and SHA-256 (from readiness), as P11 and P11r check them.
type Filter struct {
	HiddenPaths []string
	RefMarkers  []string
}

// LoadFilter reads the run's filter. An item run (state has readiness) needs a readable,
// non-empty companion.json: without it nothing can be filtered, so it is an error (fail closed).
// The fixture pilot (no companion) gets an empty filter.
func LoadFilter(runDir string, state map[string]any) (Filter, error) {
	var f Filter
	raw, err := os.ReadFile(filepath.Join(runDir, "companion.json"))
	_, item := state["readiness"].(map[string]any)
	if err != nil {
		if item {
			return f, errors.New("companion.json is unreadable, so hidden test paths can't be filtered")
		}
		return f, nil
	}
	var c struct {
		Files []struct {
			Path string `json:"path"`
		} `json:"files"`
	}
	if json.Unmarshal(raw, &c) != nil || len(c.Files) == 0 {
		return f, errors.New("companion.json lists no hidden tests, so they can't be filtered")
	}
	for _, x := range c.Files {
		if p := strings.TrimSpace(x.Path); p != "" {
			f.HiddenPaths = append(f.HiddenPaths, p)
		}
	}
	r, _ := state["readiness"].(map[string]any)
	refs, _ := r["references"].([]any)
	for _, x := range refs {
		ref, _ := x.(map[string]any)
		for _, k := range []string{"path", "sha256"} {
			if v, _ := ref[k].(string); strings.TrimSpace(v) != "" {
				f.RefMarkers = append(f.RefMarkers, strings.TrimSpace(v))
			}
		}
	}
	return f, nil
}

// markers are the strings a line must not contain: each hidden path, its last element (jest and
// pytest often print a short label), and the reference's markers. A base name shorter than 4
// characters is skipped so it can't blank out ordinary text.
func (f Filter) markers() []string {
	var out []string
	for _, p := range f.HiddenPaths {
		out = append(out, p)
		if b := path.Base(filepath.ToSlash(p)); len(b) >= 4 && b != p {
			out = append(out, b)
		}
	}
	return append(out, f.RefMarkers...)
}

// line returns s unless it names a hidden test or the reference.
func (f Filter) line(s string) (string, bool) {
	for _, m := range f.markers() {
		if strings.Contains(s, m) {
			return "", false
		}
	}
	return s, true
}

// Leaks reports whether text names a hidden test path or a reference marker.
func (f Filter) Leaks(text string) bool {
	_, ok := f.line(text)
	return !ok
}

// tail cleans G4's output, drops lines that name a hidden test or the reference, keeps the last
// MaxTail characters at a line boundary, neutralises code fences and redacts registered secrets.
func (f Filter) tail(out string) (string, int) {
	withheld := 0
	var keep []string
	for _, ln := range strings.Split(clean(out), "\n") {
		if _, ok := f.line(ln); !ok {
			withheld++
			continue
		}
		keep = append(keep, strings.ReplaceAll(ln, "```", "'''"))
	}
	s := strings.Trim(strings.Join(keep, "\n"), "\n")
	if len(s) > MaxTail {
		s = s[len(s)-MaxTail:]
		if i := strings.IndexByte(s, '\n'); i >= 0 && i < len(s)-1 {
			s = s[i+1:]
		}
	}
	return verbose.Redact(s), withheld
}
