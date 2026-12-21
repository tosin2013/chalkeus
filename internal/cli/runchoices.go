package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/tosin2013/chalkeus/internal/config"
	"github.com/tosin2013/chalkeus/internal/fixture"
	"github.com/tosin2013/chalkeus/internal/images"
	"github.com/tosin2013/chalkeus/internal/pipeline"
	"github.com/tosin2013/chalkeus/internal/readiness"
)

// 059: the item's run choices in `forge gate` and `forge models --recommend`, using the same
// rules as the run (pipeline.ApplyRunChoices).

// isFreeFunc says whether a model is free or contributor: by name, and by the catalogue when it
// loads (offline, the name rule alone).
func isFreeFunc(ctx context.Context, cfg *config.Config) func(string) bool {
	if ctx == nil {
		ctx = context.Background()
	}
	cat, _, _ := doctorCatalog(ctx, cfg)
	return func(m string) bool {
		if config.IsFreeName(m) {
			return true
		}
		if cat == nil {
			return false
		}
		e, ok := cat.Lookup(m)
		return ok && e.Free()
	}
}

// gateModelLine is gate's model line, or a refusal code and reason.
// gateBudgetLine (059 part 2, FR-006) is the budget an item's run would use, as the mode shows it,
// or the refusal (ITEM_BUDGET_OVER_MAX, TARGET_INVALID).
func gateBudgetLine(tc images.Toolchain, t config.Target, rc readiness.RunChoices, spendCap string, retryLimit int) (line, code, why string) {
	b, code, why := images.ApplyItem(images.Resolve(tc, t.Toolchain, t), rc.Budget, rc.DeadlineS, t, images.DefaultSpend(spendCap))
	if code != "" {
		return "", code, why
	}
	return b.Line(retryLimit), "", ""
}

func gateModelLine(target []string, rc readiness.RunChoices, isFree func(string) bool, t config.Target) (line, code, why string) {
	if len(target) == 0 {
		return "", "", ""
	}
	order, choices, code, why := pipeline.ApplyRunChoices(target, rc, isFree, t.FreeModels == "on", t.Private == "on", t.Name)
	if code != "" {
		return "", code, why
	}
	src := "target default"
	if choices != nil {
		switch choices["model_source"] {
		case "item":
			src = "from the item's entry"
		case "target-default-free-skipped":
			src = "target default; free models skipped: Risk: high"
		}
	}
	rec := "none"
	if rc.Recommended != "" {
		rec = rc.Recommended + " (differs)"
		if rc.Recommended == order[0] {
			rec = rc.Recommended + " (matches)"
		}
	}
	return fmt.Sprintf("model: %s (%s); recommended: %s", order[0], src, rec), "", ""
}

// Recommendation is `forge models --recommend`'s answer.
type Recommendation struct {
	Model    string              `json:"model"`
	Eligible []string            `json:"eligible"`
	Excluded []map[string]string `json:"excluded"`
	Reasons  []string            `json:"reasons"`
	History  map[string]ModelRow `json:"history"`
}

// recommend picks the eligible model with the best first-attempt pass rate on this target (at
// least 2 items), list order breaking ties; with no such history, the list's first model.
func recommend(target []string, rc readiness.RunChoices, isFree func(string) bool, t config.Target, rows []ModelRow) (Recommendation, string, string) {
	rc.Model, rc.Recommended = "", "" // a recommendation looks at the whole list
	order, _, code, why := pipeline.ApplyRunChoices(target, rc, isFree, t.FreeModels == "on", t.Private == "on", t.Name)
	r := Recommendation{Eligible: order, History: map[string]ModelRow{}, Excluded: []map[string]string{}}
	if code != "" {
		return r, code, why
	}
	for _, m := range target {
		found := false
		for _, e := range order {
			found = found || e == m
		}
		if !found {
			r.Excluded = append(r.Excluded, map[string]string{"model": m, "why": "free or contributor model; the item is Risk: high"})
		}
	}
	for _, row := range rows {
		if row.Target == t.Name {
			r.History[row.Model] = row
		}
	}
	best, bestRate := "", -1.0
	for _, m := range order { // list order: the first of equal rates wins
		h, ok := r.History[m]
		if !ok || h.Items < 2 {
			continue
		}
		if rate := float64(h.FirstAttemptPasses) / float64(h.Items); rate > bestRate {
			best, bestRate = m, rate
		}
	}
	if best == "" {
		r.Model = order[0]
		r.Reasons = append(r.Reasons, "no model has 2 or more items on "+t.Name+" yet; the target's first allowed model")
	} else {
		h := r.History[best]
		r.Model = best
		r.Reasons = append(r.Reasons, fmt.Sprintf("%d of %d items passed on the first attempt on %s", h.FirstAttemptPasses, h.Items, t.Name))
	}
	if rc.HighRisk() {
		r.Reasons = append(r.Reasons, "Risk: high: free models excluded")
	}
	if !isFree(r.Model) {
		r.Reasons = append(r.Reasons, "not a free or contributor model")
	}
	sort.Slice(r.Excluded, func(i, j int) bool { return r.Excluded[i]["model"] < r.Excluded[j]["model"] })
	return r, "", ""
}

// targetRoadmap reads the target's roadmap from a fresh clone (removed after).
func targetRoadmap(t config.Target) (string, error) {
	d, _, err := fixture.FreshClone(t.Host(), t.Repo, t.Branch, 1)
	if err != nil {
		return "", err
	}
	defer func() { _ = os.RemoveAll(d) }()
	raw, err := os.ReadFile(filepath.Join(d, ".specify", "memory", "roadmap.md"))
	return string(raw), err
}

// recommendLine is the Notes line to paste.
func recommendLine(r Recommendation) string {
	return "  - Model recommended: " + r.Model + " — " + strings.Join(r.Reasons, "; ")
}
