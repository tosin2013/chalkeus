package checks

import (
	"fmt"
	"strings"

	"github.com/tosin2013/chalkeus/internal/pyrepr"
)

// CompanionAbsent is R01's rule (057 research R11): no companion path of the item (hidden tests
// of every slice, acceptance maps, proofs, references) appears in a reference build's worker
// ConfigMaps or prompt, and the staged inputs are exactly the expected three.
func CompanionAbsent(paths []string, configMaps, prompt string, staged []string) (bool, string) {
	text := configMaps + "\n" + prompt
	var leaks []string
	for _, p := range paths {
		if p != "" && strings.Contains(text, p) {
			leaks = append(leaks, p)
		}
	}
	want := map[string]bool{"base.bundle": true, "meta.json": true, "prompt.md": true}
	for _, n := range staged {
		if !want[n] {
			leaks = append(leaks, "staged:"+n)
		}
	}
	return len(leaks) == 0, fmt.Sprintf("companion_paths=%d leaks=%s", len(paths), pyrepr.Value(strsAny(leaks)))
}

// GraderHiddenAbsent is R02's rule (057 research R11): a reference build's grading inputs hold
// none of its item's hidden tests: nothing under grading/overlay and no hidden-test path outside
// the earlier slices' folders (G8 keeps those, as for any attempt).
func GraderHiddenAbsent(hidden []string, staged []string) (bool, string) {
	var leaks []string
	for _, n := range staged {
		if strings.HasPrefix(n, "grading/overlay") || n == "grading/reference.patch" {
			leaks = append(leaks, n)
			continue
		}
		if strings.HasPrefix(n, "grading/earlier/") {
			continue
		}
		for _, h := range hidden {
			if h != "" && strings.HasSuffix(n, "/"+h) {
				leaks = append(leaks, n)
			}
		}
	}
	return len(leaks) == 0, fmt.Sprintf("staged=%d hidden_files=%d leaks=%s", len(staged), len(hidden), pyrepr.Value(strsAny(leaks)))
}
