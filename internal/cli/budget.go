package cli

import (
	"encoding/json"
	"fmt"
	"math"

	"github.com/spf13/cobra"

	"github.com/tosin2013/chalkeus/internal/config"
	"github.com/tosin2013/chalkeus/internal/images"
	"github.com/tosin2013/chalkeus/internal/readiness"
)

// 059 part 2 (research R5): `forge budget --recommend` suggests an item's per-attempt spend cap and
// deadline from the target's past passing attempts, as a line to paste under the item's Notes. It
// reads only; it never writes `Budget:` or `Deadline:` (the human's choices) or any file.

func budgetCmd() *cobra.Command {
	c := &cobra.Command{Use: "budget", Short: "recommend an item's per-attempt budget from the target's past runs (--recommend)", Args: cobra.NoArgs, RunE: runBudget}
	c.Flags().Bool("recommend", false, "with --target and --item: a `Budget recommended:` line to paste under the item's Notes")
	c.Flags().String("target", "", "the target")
	c.Flags().String("item", "", "the item")
	c.Flags().StringSlice("from", nil, "more run folders to read (default: the current evidence folder)")
	c.Flags().Bool("json", false, "print JSON")
	return c
}

// BudgetRecommendation is `forge budget --recommend`'s answer (contracts/cli.md).
type BudgetRecommendation struct {
	BudgetUSD float64        `json:"budget_usd"`
	DeadlineS int            `json:"deadline_s"`
	Reasons   []string       `json:"reasons"`
	History   BudgetHistory  `json:"history"`
	Maximums  BudgetMaximums `json:"maximums"`
}

// BudgetHistory is what the recommendation is drawn from.
type BudgetHistory struct {
	Passing     int     `json:"passing"`
	MaxSpendUSD float64 `json:"max_spend_usd"`
	MaxMinutes  float64 `json:"max_minutes"`
}

// BudgetMaximums are the limits the recommendation stays within.
type BudgetMaximums struct {
	SpendUSD  float64 `json:"spend_usd"`
	DeadlineS int     `json:"deadline_s"`
}

// budgetHeadroom is the margin above the most any passing attempt needed (research R5).
const budgetHeadroom = 1.25

// recommendBudget is the recommendation from the target's result rows; b is the target's budget
// with no item choice (its defaults and maximums).
func recommendBudget(target string, rc readiness.RunChoices, b images.Budget, rows []ModelRow) BudgetRecommendation {
	r := BudgetRecommendation{BudgetUSD: b.SpendCapUSD, DeadlineS: b.Worker.DeadlineS,
		Maximums: BudgetMaximums{SpendUSD: b.MaxSpendCapUSD, DeadlineS: b.MaxDeadlineS}}
	for _, row := range rows {
		r.History.Passing += row.PassingAttempts
		r.History.MaxSpendUSD = max(r.History.MaxSpendUSD, row.MaxPassSpendUSD)
		r.History.MaxMinutes = max(r.History.MaxMinutes, row.MaxPassMinutes)
	}
	h := r.History
	if h.Passing < 2 {
		r.Reasons = append(r.Reasons, fmt.Sprintf("too little history on this target (%d passing attempts on %s): the defaults", h.Passing, target))
	} else {
		why := fmt.Sprintf("%d passing attempts on %s: at most $%.2f and %.0f min; +25%%", h.Passing, target, h.MaxSpendUSD, math.Ceil(h.MaxMinutes))
		if h.MaxSpendUSD > 0 {
			r.BudgetUSD = math.Min(math.Ceil(h.MaxSpendUSD*budgetHeadroom/0.25-1e-9)*0.25, b.MaxSpendCapUSD)
		} else {
			why += "; no cost recorded, so the spend cap stays the default"
		}
		if h.MaxMinutes > 0 {
			mins := max(int(math.Ceil(h.MaxMinutes*budgetHeadroom-1e-9)), readiness.MinDeadlineS/60)
			r.DeadlineS = min(mins*60, b.MaxDeadlineS)
		}
		if r.BudgetUSD >= b.MaxSpendCapUSD-1e-9 || r.DeadlineS >= b.MaxDeadlineS {
			why += "; capped at the target's maximums"
		}
		r.Reasons = append(r.Reasons, why)
	}
	if rc.HighRisk() {
		r.Reasons = append(r.Reasons, "the item is Risk: high (noted; risk doesn't change the budget)")
	}
	return r
}

// budgetLine is the recommendation as a Notes line.
func budgetLine(r BudgetRecommendation) string {
	line := fmt.Sprintf("  - Budget recommended: $%.2f, %dm", r.BudgetUSD, r.DeadlineS/60)
	if len(r.Reasons) > 0 {
		line += " — " + r.Reasons[0]
		for _, x := range r.Reasons[1:] {
			line += "; " + x
		}
	}
	return line
}

func runBudget(cmd *cobra.Command, _ []string) error {
	if rec, _ := cmd.Flags().GetBool("recommend"); !rec {
		return Exit(ExitError, "use --recommend --target <name> --item NNN")
	}
	l, err := layout()
	if err != nil {
		return err
	}
	cfg, err := config.Load(l.Root, false, false)
	if err != nil {
		return err
	}
	item, _ := cmd.Flags().GetString("item")
	name, _ := cmd.Flags().GetString("target")
	if item == "" || name == "" {
		return Exit(ExitError, "--recommend needs --target <name> and --item NNN")
	}
	t, err := loadTarget(cmd, l, cfg)
	if err != nil {
		return err
	}
	rm, err := targetRoadmap(t)
	if err != nil {
		return Exit(ExitError, "reading %s's roadmap: %v", name, err)
	}
	rc := readiness.ParseRunChoices(rm, item)
	cat, _ := images.LoadCatalog(l)
	tc, _ := cat.For(t)
	b, code, why := images.ApplyItem(images.Resolve(tc, t.Toolchain, t), 0, 0, t, images.DefaultSpend(cfg.Get("PILOT_SPEND_CAP_USD")))
	if code != "" {
		return Exit(ExitError, "%s: %s", code, why)
	}
	from, _ := cmd.Flags().GetStringSlice("from")
	private := map[string]bool{}
	if t.Private == "on" {
		private[name] = true
	}
	rows, _, _ := modelResults(append([]string{l.EvidenceRoot()}, from...), name, "", private)
	r := recommendBudget(name, rc, b, rows)
	out := cmd.OutOrStdout()
	if asJSON, _ := cmd.Flags().GetBool("json"); asJSON {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		return enc.Encode(r)
	}
	_, _ = fmt.Fprintln(out, budgetLine(r))
	return nil
}
