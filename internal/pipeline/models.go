package pipeline

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/tosin2013/chalkeus/internal/catalog"
	"github.com/tosin2013/chalkeus/internal/config"
	"github.com/tosin2013/chalkeus/internal/evidence"
	"github.com/tosin2013/chalkeus/internal/readiness"
)

// 052 model profiles: an item run keeps its target's model list (run.json state.models), checks
// it before the mode, and records each attempt's model (state.attempt_models, event
// attempt_model). Fixture runs and runs from before 052 keep forge.env's model and config.

// CatalogFile is the run's copy of the catalogue entries it used (052 FR-008).
const CatalogFile = "catalog.json"

// loadCatalog fetches the catalogue (replaced in tests).
var loadCatalog = func(cfg *config.Config) (*catalog.Catalog, string, error) {
	return catalog.Load(context.Background(), cfg, true)
}

// runModels is the run's model list (nil for runs without one: fixture runs, runs before 052).
func runModels(run *evidence.Run) []string {
	var out []string
	if xs, ok := run.State["models"].([]any); ok {
		for _, x := range xs {
			if s, ok := x.(string); ok {
				out = append(out, s)
			}
		}
	}
	if xs, ok := run.State["models"].([]string); ok {
		out = append(out, xs...)
	}
	return out
}

// checkModels stores the target's model list in the run, saves the catalogue entries it uses,
// and says why the run must be refused ("" when it may go on). Called before the mode (FR-006).
func (p *P) checkModels(run *evidence.Run) (code, why string) {
	return p.checkModelsFor(run, readiness.RunChoices{})
}

// checkModelsFor is checkModels with the item's run choices (059): it validates them against the
// target's limits and stores the effective order in state.models (the target's own list stays in
// state.target_models), so attempts, retries, the retry check and AU15 all follow it.
func (p *P) checkModelsFor(run *evidence.Run, rc readiness.RunChoices) (code, why string) {
	models := p.Cfg.Models(p.Target)
	if len(models) == 0 {
		return "MODEL_NONE", "no model: set FORGE_MODEL in forge.env or FORGE_MODELS in the target profile"
	}
	cat, warn, err := loadCatalog(p.Cfg)
	if warn != "" {
		p.say("  models: %s", warn)
	}
	if err != nil {
		p.say("  models: no model catalogue (%v); the worker's config gets no model entry", err)
	}
	free := p.freeModels(run)
	for _, m := range models {
		if w := p.Cfg.ProviderProblem(m); w != "" {
			return "MODEL_PROVIDER", fmt.Sprintf("%s: %s", m, w)
		}
		e, inCat := cat.Lookup(m)
		isFree := config.IsFreeName(m) || (inCat && e.Free())
		if isFree && p.Target.Private == "on" {
			return "MODEL_FREE_PRIVATE", fmt.Sprintf("%s is a free or contributor model (it may train on requests); target %s is private (FORGE_PRIVATE=on) and never uses one", m, p.Target.Name)
		}
		if isFree && !free {
			return "MODEL_FREE", fmt.Sprintf("%s is a free or contributor model (it may train on requests); set FORGE_ALLOW_FREE_MODELS=on in targets/%s.env to allow it", m, p.Target.Name)
		}
		prov, _, _ := strings.Cut(m, "/")
		if cat != nil && !inCat && len(cat.Provider(prov)) > 0 {
			return "MODEL_UNKNOWN", fmt.Sprintf("%s is not in OpenCode's model catalogue for provider %s: check the name with `./chalkeus forge models --available --provider %s`", m, prov, prov)
		}
		if inCat && !e.ToolCall {
			return "MODEL_NO_TOOLS", fmt.Sprintf("%s can't call tools (OpenCode's catalogue); a worker needs tool calls", m)
		}
	}
	isFree := func(m string) bool {
		e, ok := cat.Lookup(m)
		return config.IsFreeName(m) || (ok && e.Free())
	}
	effective, choices, code, why := ApplyRunChoices(models, rc, isFree, free, p.Target.Private == "on", p.Target.Name)
	if code != "" {
		return code, why
	}
	run.State["models"] = toAnyList(effective)
	if choices != nil {
		run.State["target_models"] = toAnyList(models)
		run.State["run_choices"] = choices
	}
	if cat != nil {
		_ = evidence.WriteJSON(filepath.Join(run.Dir, CatalogFile), cat.SnapshotOf(models))
	}
	_ = run.Save()
	return "", ""
}

// modelEntry is m's entry from the run's catalogue copy (nil when it has none).
func modelEntry(run *evidence.Run, m string) *config.ModelEntry {
	raw, err := os.ReadFile(filepath.Join(run.Dir, CatalogFile))
	if err != nil {
		return nil
	}
	var s catalog.Snapshot
	if json.Unmarshal(raw, &s) != nil {
		return nil
	}
	e, ok := s.Entries[m]
	if !ok {
		return nil
	}
	return e.ConfigEntry()
}

func attemptModels(run *evidence.Run) map[string]any {
	am, _ := run.State["attempt_models"].(map[string]any)
	if am == nil {
		am = map[string]any{}
		run.State["attempt_models"] = am
	}
	return am
}

// recordedModel is the model recorded for attempt n of task ("" when none).
func recordedModel(run *evidence.Run, task string, n int) string {
	am, _ := run.State["attempt_models"].(map[string]any)
	t, _ := am[task].(map[string]any)
	a, _ := t[strconv.Itoa(n)].(map[string]any)
	m, _ := a["model"].(string)
	return m
}

// nextModel is the default model of attempt n: the list's first for attempt 1, else the model
// after attempt n-1's in the list, or the last one when attempt n-1 used the last (FR-005).
func nextModel(run *evidence.Run, task string, n int) string {
	ms := runModels(run)
	if len(ms) == 0 {
		return ""
	}
	if n <= 1 {
		return ms[0]
	}
	prev := recordedModel(run, task, n-1)
	for i, m := range ms {
		if m == prev && i+1 < len(ms) {
			return ms[i+1]
		}
	}
	if prev == "" {
		return ms[0]
	}
	return ms[len(ms)-1]
}

// listed says whether m is in the run's list.
func listed(run *evidence.Run, m string) bool {
	for _, x := range runModels(run) {
		if x == m {
			return true
		}
	}
	return false
}

// setAttemptModel records attempt n's model and who chose it (default, retry), with the channel.
func setAttemptModel(run *evidence.Run, task string, n int, m, chosenBy, channel string) {
	am := attemptModels(run)
	t, _ := am[task].(map[string]any)
	if t == nil {
		t = map[string]any{}
		am[task] = t
	}
	rec := map[string]any{"model": m, "chosen_by": chosenBy}
	if channel != "" {
		rec["channel"] = channel
	}
	t[strconv.Itoa(n)] = rec
	_ = run.Save()
	_ = run.Event("attempt", task, n, "attempt_model", fmt.Sprintf("model=%s chosen_by=%s", m, chosenBy))
}

// attemptModel is attempt n's model, recording the default when none was chosen yet.
func attemptModel(run *evidence.Run, task string, n int) string {
	if m := recordedModel(run, task, n); m != "" {
		return m
	}
	m := nextModel(run, task, n)
	if m != "" {
		by := "default"
		if c := runChoices(run); n <= 1 && c != nil && c["model_source"] == "item" && c["model"] == m {
			by = "item" // 059: the item's entry chose attempt 1's model
		}
		setAttemptModel(run, task, n, m, by, "")
	}
	return m
}

// modelLine is the mode's model line (FR-004): attempt 1's model and the list.
func modelLine(run *evidence.Run) string {
	ms := runModels(run)
	if len(ms) == 0 {
		return ""
	}
	s := "model: " + ms[0]
	if c := runChoices(run); c != nil {
		switch c["model_source"] {
		case "item":
			s += ", from the item's entry"
		case "target-default-free-skipped":
			s += ", target default; free models skipped (Risk: high)"
		}
		if b, _ := c["free_chosen_high_risk"].(bool); b {
			s += " — chosen in planning for a high-risk item; a free model may train on requests"
		}
		if r, _ := c["recommended"].(string); r != "" {
			switch {
			case c["recommended_listed"] == false:
				s += "; recommended: " + r + " (not one of the target's models; ignored)"
			case c["matched"] == "true":
				s += "; recommended: same"
			default:
				s += "; recommended: " + r + " (differs)"
			}
		}
	}
	if len(ms) > 1 {
		s += " (list: " + strings.Join(ms, ", ") + ")"
	}
	for _, m := range ms {
		if config.IsFreeName(m) || isFreeInRun(run, m) {
			s += "; " + m + " is a free or contributor model: it may train on requests"
		}
	}
	return s
}

func isFreeInRun(run *evidence.Run, m string) bool {
	raw, err := os.ReadFile(filepath.Join(run.Dir, CatalogFile))
	if err != nil {
		return false
	}
	var s catalog.Snapshot
	if json.Unmarshal(raw, &s) != nil {
		return false
	}
	e, ok := s.Entries[m]
	return ok && e.Free()
}

// retryModelLine is shown at the retry pause (FR-005).
func retryModelLine(run *evidence.Run, task string, n int) string {
	ms := runModels(run)
	if len(ms) == 0 {
		return ""
	}
	m := nextModel(run, task, n)
	prev := recordedModel(run, task, n-1)
	s := fmt.Sprintf("The retry will use %s", m)
	if m == prev {
		s += " (the same model as attempt " + strconv.Itoa(n-1) + ")"
	}
	if len(ms) > 1 {
		s += fmt.Sprintf(". Listed models: %s; pick another with `./chalkeus forge approve --run %s retry --model <model>` (on GitHub: `/approve retry model=<model>`)", strings.Join(ms, ", "), run.ID)
	}
	return s + "."
}

// ApplyRunChoices (059; also used by gate and `forge models --recommend`) turns the target's list and the item's run choices into the run's
// effective model order and its run_choices record (nil when the item has no choices). It
// refuses an unlisted or disallowed Model:, and a high-risk item with no allowed model.
func ApplyRunChoices(target []string, rc readiness.RunChoices, isFree func(string) bool, freeAllowed, private bool, targetName string) ([]string, map[string]any, string, string) {
	if rc.Model == "" && !rc.HighRisk() && rc.Recommended == "" {
		return target, nil, "", ""
	}
	in := func(m string, xs []string) bool {
		for _, x := range xs {
			if x == m {
				return true
			}
		}
		return false
	}
	if m := rc.Model; m != "" {
		switch {
		case isFree(m) && private:
			return nil, nil, "MODEL_FREE_PRIVATE", fmt.Sprintf("the item's Model: %s is a free or contributor model (it may train on requests); target %s is private and never uses one", m, targetName)
		case isFree(m) && !freeAllowed:
			return nil, nil, "ITEM_MODEL_FREE_NOT_ALLOWED", fmt.Sprintf("the item's Model: %s is a free or contributor model (it may train on requests); target %s doesn't allow free models (FORGE_ALLOW_FREE_MODELS)", m, targetName)
		case !in(m, target):
			return nil, nil, "ITEM_MODEL_NOT_LISTED", fmt.Sprintf("the item's Model: %s is not one of target %s's models (%s)", m, targetName, strings.Join(target, ", "))
		}
	}
	order := target
	source := "target-default"
	if rc.Model != "" {
		order = []string{rc.Model}
		for _, m := range target {
			if m != rc.Model {
				order = append(order, m)
			}
		}
		source = "item"
	}
	var excluded []string
	if rc.HighRisk() && (rc.Model == "" || !isFree(rc.Model)) {
		var kept []string
		for _, m := range order {
			if isFree(m) {
				excluded = append(excluded, m)
			} else {
				kept = append(kept, m)
			}
		}
		if len(kept) == 0 {
			return nil, nil, "ITEM_NO_ALLOWED_MODEL", fmt.Sprintf("the item is Risk: high and every model of target %s is a free or contributor model (%s); add a paid model to FORGE_MODELS or name a model in the item's Notes", targetName, strings.Join(target, ", "))
		}
		if len(excluded) > 0 && source == "target-default" {
			source = "target-default-free-skipped"
		}
		order = kept
	}
	matched := "none"
	if rc.Recommended != "" {
		matched = "false"
		if rc.Recommended == order[0] {
			matched = "true"
		}
	}
	choices := map[string]any{"model": rc.Model, "model_source": source, "risk": rc.Risk,
		"recommended": rc.Recommended, "recommended_reasons": rc.RecommendedReasons,
		"recommended_listed": rc.Recommended != "" && in(rc.Recommended, target), "matched": matched,
		"excluded_free": toAnyList(excluded), "free_chosen_high_risk": rc.HighRisk() && rc.Model != "" && isFree(rc.Model)}
	return order, choices, "", ""
}

// runChoices is the run's 059 record (nil when the item had none).
func runChoices(run *evidence.Run) map[string]any {
	c, _ := run.State["run_choices"].(map[string]any)
	return c
}
