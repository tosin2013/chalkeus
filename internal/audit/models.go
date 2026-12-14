package audit

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/tosin2013/chalkeus/internal/evidence"
	"github.com/tosin2013/chalkeus/internal/pyrepr"
)

var manifestModelRE = regexp.MustCompile(`name: PILOT_MODEL, value: "([^"]*)"`)

// modelsAU15 (052): every attempt's worker ran a model of the run's list, and the model its Job
// was given (manifests.yaml) is the one recorded for the attempt. Runs without a model list
// (fixture runs, runs from before 052) get no row.
func modelsAU15(d string) (evidence.CheckRow, bool) {
	var st map[string]any
	if !readJSON(filepath.Join(d, "run.json"), &st) {
		return evidence.CheckRow{}, false
	}
	state, _ := st["state"].(map[string]any)
	if state == nil {
		state = st
	}
	xs, ok := state["models"].([]any)
	if !ok || len(xs) == 0 {
		return evidence.CheckRow{}, false
	}
	list := map[string]bool{}
	for _, x := range xs {
		if s, ok := x.(string); ok {
			list[s] = true
		}
	}
	am, _ := state["attempt_models"].(map[string]any)
	dirs, _ := filepath.Glob(filepath.Join(d, "attempts", "*-*"))
	sort.Strings(dirs)
	var bad []string
	checked := 0
	for _, a := range dirs {
		name := filepath.Base(a)
		i := strings.LastIndex(name, "-")
		if i < 0 {
			continue
		}
		if _, err := strconv.Atoi(name[i+1:]); err != nil {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(a, "manifests.yaml"))
		if err != nil {
			continue // never staged: no worker ran
		}
		m := manifestModelRE.FindStringSubmatch(string(raw))
		if m == nil {
			bad = append(bad, name+": no model in the worker's manifest")
			continue
		}
		t, _ := am[name[:i]].(map[string]any)
		rec, _ := t[name[i+1:]].(map[string]any)
		want, _ := rec["model"].(string)
		switch {
		case !list[m[1]]:
			bad = append(bad, fmt.Sprintf("%s: %s is not in the run's list", name, m[1]))
		case want != m[1]:
			bad = append(bad, fmt.Sprintf("%s: ran %s, recorded %q", name, m[1], want))
		default:
			checked++
		}
	}
	return row("AU15", len(bad) == 0, "every attempt used a model of its target's list, as recorded (052)",
		fmt.Sprintf("attempts=%d %s", checked, pyrepr.Strings(bad))), true
}
