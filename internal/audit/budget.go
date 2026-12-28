package audit

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/tosin2013/chalkeus/internal/evidence"
	"github.com/tosin2013/chalkeus/internal/images"
	"github.com/tosin2013/chalkeus/internal/pyrepr"
)

var (
	manifestDeadlineRE = regexp.MustCompile(`activeDeadlineSeconds:\s*(\d+)`)
	manifestSpendRE    = regexp.MustCompile(`name: PILOT_SPEND_CAP_USD, value: "([^"]*)"`)
)

// budgetAU16 (059 part 2, research R7): when the item chose its own Budget or Deadline, every
// staged attempt's worker manifest carries the run's recorded deadline and spend cap, and neither
// recorded value is above its recorded maximum. Runs where the item chose nothing (and fixture
// runs, and runs from before 059 part 2) get no row, so their audit is unchanged (FR-013).
func budgetAU16(d string) (evidence.CheckRow, bool) {
	var st map[string]any
	if !readJSON(filepath.Join(d, "run.json"), &st) {
		return evidence.CheckRow{}, false
	}
	state, _ := st["state"].(map[string]any)
	if state == nil {
		state = st
	}
	b, _ := state["budget"].(map[string]any)
	if b == nil || (b["spend_source"] != "item" && b["deadline_source"] != "item") {
		return evidence.CheckRow{}, false
	}
	num := func(v any) float64 { f, _ := strconv.ParseFloat(fmt.Sprint(v), 64); return f }
	w, _ := b["worker"].(map[string]any)
	deadline, spend := int(num(w["deadline_s"])), num(b["spend_cap_usd"])
	var bad []string
	if m := num(b["max_spend_cap_usd"]); m == 0 || spend > m+1e-9 {
		bad = append(bad, fmt.Sprintf("spend cap $%.2f is above the recorded maximum $%.2f", spend, m))
	}
	if m := int(num(b["max_deadline_s"])); m == 0 || deadline > m {
		bad = append(bad, fmt.Sprintf("deadline %d s is above the recorded maximum %d s", deadline, m))
	}
	dirs, _ := filepath.Glob(filepath.Join(d, "attempts", "*-*"))
	sort.Strings(dirs)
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
		checked++
		if m := manifestDeadlineRE.FindStringSubmatch(string(raw)); m == nil || m[1] != strconv.Itoa(deadline) {
			got := "none"
			if m != nil {
				got = m[1]
			}
			bad = append(bad, fmt.Sprintf("%s: worker deadline %s s, run's %d s", name, got, deadline))
		}
		m := manifestSpendRE.FindStringSubmatch(string(raw))
		if m == nil {
			bad = append(bad, name+": no spend cap in the worker's manifest")
			continue
		}
		if v, err := strconv.ParseFloat(m[1], 64); err != nil || v > spend+1e-9 || v < spend-1e-9 {
			bad = append(bad, fmt.Sprintf("%s: worker spend cap %q, run's $%.2f", name, m[1], spend))
		}
	}
	claim := fmt.Sprintf("every attempt ran with the run's budget ($%.2f, %d min per attempt), within the recorded maximums (%d attempts checked)", spend, deadline/60, checked)
	return row("AU16", len(bad) == 0, claim, pyrepr.Strings(bad)), true
}

// budgetAU17 (030 T033): the roles' budget the run used (run.json budget) is the one the owner
// approved in the mode (mode.budget_roles). Runs recorded before 030 Phase 6 have no budget_roles
// in their mode and get no row, so their audit is unchanged.
func budgetAU17(d string) (evidence.CheckRow, bool) {
	var st map[string]any
	if !readJSON(filepath.Join(d, "run.json"), &st) {
		return evidence.CheckRow{}, false
	}
	state, _ := st["state"].(map[string]any)
	if state == nil {
		state = st
	}
	mode, _ := state["mode"].(map[string]any)
	approved, _ := mode["budget_roles"].(string)
	if approved == "" {
		return evidence.CheckRow{}, false
	}
	var b images.Budget
	raw, err := json.Marshal(state["budget"])
	if err != nil || json.Unmarshal(raw, &b) != nil || b.Worker.DeadlineS == 0 {
		return row("AU17", false, "the run used the roles' budget approved in its mode (030)", "run.json records no budget"), true
	}
	used := b.RolesLine()
	var bad []string
	if used != approved {
		bad = append(bad, fmt.Sprintf("approved %q, recorded %q", approved, used))
	}
	return row("AU17", len(bad) == 0, "the run used the roles' budget approved in its mode (030)", pyrepr.Strings(bad)), true
}
