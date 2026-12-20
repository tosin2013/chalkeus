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
	// 059: the item's choices. Attempt 1 uses the item's Model; a Risk: high item never ran an
	// excluded free model.
	rc, _ := state["run_choices"].(map[string]any)
	itemModel, _ := rc["model"].(string)
	if rc["model_source"] != "item" {
		itemModel = ""
	}
	excluded := map[string]bool{}
	if xs, _ := rc["excluded_free"].([]any); len(xs) > 0 {
		for _, x := range xs {
			if m, ok := x.(string); ok {
				excluded[m] = true
			}
		}
	}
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
		case excluded[m[1]]:
			bad = append(bad, fmt.Sprintf("%s: ran free model %s on a Risk: high item", name, m[1]))
		case itemModel != "" && name[i+1:] == "1" && m[1] != itemModel:
			bad = append(bad, fmt.Sprintf("%s: attempt 1 ran %s, the item chose %s", name, m[1], itemModel))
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
