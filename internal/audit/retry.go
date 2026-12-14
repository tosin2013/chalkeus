package audit

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/tosin2013/chalkeus/internal/evidence"
	"github.com/tosin2013/chalkeus/internal/pyrepr"
	"github.com/tosin2013/chalkeus/internal/retryfeedback"
)

// retryAU14 (051): every retry's prompt carries exactly the previous-attempt summary recorded in
// the attempt before it (the text the owner saw at the pause), and nothing when none was recorded;
// a first attempt never has one. Runs started before 051 (no retry_feedback in run.json) get no
// row, so their audit is unchanged.
func retryAU14(d string) (evidence.CheckRow, bool) {
	var st map[string]any
	if !readJSON(filepath.Join(d, "run.json"), &st) {
		return evidence.CheckRow{}, false
	}
	if _, ok := st["retry_feedback"]; !ok {
		return evidence.CheckRow{}, false
	}
	dirs, _ := filepath.Glob(filepath.Join(d, "attempts", "*-*"))
	sort.Strings(dirs)
	var bad []string
	carried := 0
	for _, a := range dirs {
		name := filepath.Base(a)
		i := strings.LastIndex(name, "-")
		n, err := strconv.Atoi(name[i+1:])
		if i < 0 || err != nil {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(a, "prompt.md"))
		if err != nil {
			continue // an attempt that never staged has no prompt; AU11 reports missing prompts
		}
		p := string(raw)
		has := strings.Contains(p, "\n"+retryfeedback.Heading+"\n")
		if n == 1 {
			if has {
				bad = append(bad, name+": first attempt has a previous-attempt section")
			}
			continue
		}
		prev := filepath.Join(d, "attempts", fmt.Sprintf("%s-%d", name[:i], n-1))
		s, ok := retryfeedback.ReadFiles(prev)
		_, jerr := os.Stat(filepath.Join(prev, retryfeedback.JSONFile))
		switch {
		case !ok && jerr == nil:
			bad = append(bad, name+": the recorded summary's hash or text doesn't match")
		case !ok && has:
			bad = append(bad, name+": a previous-attempt section with no recorded summary")
		case ok && !strings.HasSuffix(p, strings.TrimRight(s.Text, "\n")+"\n"):
			bad = append(bad, name+": the prompt doesn't end with the recorded summary")
		case ok:
			carried++
		}
	}
	return row("AU14", len(bad) == 0, "every retry prompt carries exactly the recorded previous-attempt summary (051)",
		fmt.Sprintf("carried=%d %s", carried, pyrepr.Strings(bad))), true
}
