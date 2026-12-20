package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/tosin2013/chalkeus/internal/catalog"
	"github.com/tosin2013/chalkeus/internal/config"
	"github.com/tosin2013/chalkeus/internal/paths"
	"github.com/tosin2013/chalkeus/internal/readiness"
)

// `./chalkeus forge models` (052): --available lists the configured providers' models from
// OpenCode's catalogue; without it, a results record per model from the run folders (facts
// only, no ranking, C-16). It reads only; it never changes a target's list.

func modelsCmd() *cobra.Command {
	c := &cobra.Command{Use: "models", Short: "list the models you could use (--available) or each model's results across runs", Args: cobra.NoArgs, RunE: runModels}
	c.Flags().Bool("available", false, "list the configured providers' models from OpenCode's catalogue")
	c.Flags().String("provider", "", "with --available: only this provider")
	c.Flags().Bool("new", false, "with --available: only models first seen since the last listing")
	c.Flags().String("target", "", "results for this target only (a private target appears only when named)")
	c.Flags().String("since", "", "results from runs started on or after this date (YYYY-MM-DD)")
	c.Flags().StringSlice("from", nil, "more run folders to read (default: the current evidence folder)")
	c.Flags().Bool("recommend", false, "with --target and --item: recommend a model for the item, as a line to paste under its Notes (059)")
	c.Flags().String("item", "", "with --recommend: the item")
	c.Flags().Bool("json", false, "print JSON")
	return c
}

func runModels(cmd *cobra.Command, _ []string) error {
	l, err := layout()
	if err != nil {
		return err
	}
	cfg, err := config.Load(l.Root, false, false)
	if err != nil {
		return err
	}
	asJSON, _ := cmd.Flags().GetBool("json")
	if avail, _ := cmd.Flags().GetBool("available"); avail {
		prov, _ := cmd.Flags().GetString("provider")
		onlyNew, _ := cmd.Flags().GetBool("new")
		return availableModels(cmd.Context(), cmd.OutOrStdout(), cmd.ErrOrStderr(), cfg, prov, onlyNew, asJSON)
	}
	if rec, _ := cmd.Flags().GetBool("recommend"); rec {
		return runRecommend(cmd, l, cfg, asJSON)
	}
	target, _ := cmd.Flags().GetString("target")
	since, _ := cmd.Flags().GetString("since")
	from, _ := cmd.Flags().GetStringSlice("from")
	roots := append([]string{l.EvidenceRoot()}, from...)
	private := map[string]bool{}
	for _, n := range cfg.ListTargets() {
		if t, err := cfg.LoadTarget(n, ""); err == nil && t.Private == "on" {
			private[n] = true
		}
	}
	rows, read, skipped := modelResults(roots, target, since, private)
	return printResults(cmd.OutOrStdout(), rows, read, skipped, asJSON)
}

// AvailableModel is one line of --available.
type AvailableModel struct {
	Model       string   `json:"model"`
	Tools       bool     `json:"tools"`
	Context     int      `json:"context"`
	Free        bool     `json:"free"`
	ReleaseDate string   `json:"release_date"`
	Status      string   `json:"status"`
	ListedBy    []string `json:"listed_by"`
	New         bool     `json:"new"`
}

func availableModels(ctx context.Context, out, errOut io.Writer, cfg *config.Config, only string, onlyNew, asJSON bool) error {
	if ctx == nil {
		ctx = context.Background()
	}
	cat, warn, err := doctorCatalog(ctx, cfg)
	if err != nil {
		return Exit(ExitError, "%v", err)
	}
	if warn != "" {
		fmt.Fprintln(errOut, warn)
	}
	provs, err := cfg.Providers()
	if err != nil {
		return Exit(ExitError, "%v", err)
	}
	listedBy := map[string][]string{}
	for _, n := range cfg.ListTargets() {
		if t, err := cfg.LoadTarget(n, ""); err == nil {
			for _, m := range cfg.Models(t) {
				listedBy[m] = append(listedBy[m], n)
			}
		}
	}
	seenPath := filepath.Join(catalog.Dir(cfg), "seen.json")
	seen := map[string]string{}
	if raw, err := os.ReadFile(seenPath); err == nil {
		_ = json.Unmarshal(raw, &seen)
	}
	first := len(seen) == 0
	now := time.Now().UTC().Format("2006-01-02")
	var list []AvailableModel
	for _, p := range provs {
		if only != "" && p.ID != only {
			continue
		}
		for _, e := range cat.Provider(p.ID) {
			_, was := seen[e.Model()]
			if !was {
				seen[e.Model()] = now
			}
			isNew := !was && !first
			if onlyNew && !isNew {
				continue
			}
			list = append(list, AvailableModel{Model: e.Model(), Tools: e.ToolCall, Context: e.Context, Free: e.Free(),
				ReleaseDate: e.ReleaseDate, Status: e.Status, ListedBy: listedBy[e.Model()], New: isNew})
		}
	}
	if raw, err := json.MarshalIndent(seen, "", "  "); err == nil {
		_ = os.MkdirAll(catalog.Dir(cfg), 0o700)
		_ = os.WriteFile(seenPath, append(raw, '\n'), 0o600)
	}
	if asJSON {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		return enc.Encode(list)
	}
	if len(list) == 0 {
		if onlyNew && first {
			fmt.Fprintln(out, "first listing: every model is recorded as seen; `--new` shows models added after today")
		} else {
			fmt.Fprintln(out, "no models")
		}
		return nil
	}
	for _, m := range list {
		yn := func(b bool) string {
			if b {
				return "yes"
			}
			return "no"
		}
		status := m.Status
		if status == "" {
			status = "-"
		}
		fmt.Fprintf(out, "%s  tools=%s  context=%d  free=%s  released=%s  status=%s  listed_by=%s\n", m.Model, yn(m.Tools), m.Context, yn(m.Free),
			orDash(m.ReleaseDate), status, orDash(strings.Join(m.ListedBy, ",")))
	}
	fmt.Fprintf(out, "%d model(s); free models may train on requests; a model joins a target only when you add it to FORGE_MODELS\n", len(list))
	return nil
}

// ModelRow is one model's results on one target (052 US5): facts only.
type ModelRow struct {
	Model              string         `json:"model"`
	Target             string         `json:"target"`
	Attempts           int            `json:"attempts"`
	Items              int            `json:"items"`
	ItemsPassed        int            `json:"items_passed"`
	FirstAttemptPasses int            `json:"first_attempt_passes"`
	FailedChecks       map[string]int `json:"failed_checks"`
	Minutes            float64        `json:"minutes"`
	Tokens             int            `json:"tokens"`
	CostUSD            *float64       `json:"cost_usd"`
	// 059 part 2: passing attempts and the most one of them needed (for `forge budget`; not printed).
	PassingAttempts int     `json:"-"`
	MaxPassSpendUSD float64 `json:"-"`
	MaxPassMinutes  float64 `json:"-"`
}

func modelResults(roots []string, target, since string, private map[string]bool) (rows []ModelRow, read, skipped int) {
	type key struct{ model, target string }
	acc := map[key]*ModelRow{}
	items := map[key]map[string]bool{}
	passed := map[key]map[string]bool{}
	seenRun := map[string]bool{}
	for _, root := range roots {
		dirs, _ := filepath.Glob(filepath.Join(root, "*"))
		sort.Strings(dirs)
		for _, d := range dirs {
			id := filepath.Base(d)
			if seenRun[id] {
				continue
			}
			raw, err := os.ReadFile(filepath.Join(d, "run.json"))
			if err != nil {
				continue
			}
			var st map[string]any
			if json.Unmarshal(raw, &st) != nil {
				skipped++
				continue
			}
			seenRun[id] = true
			tname := "fixture"
			if t, ok := st["target"].(map[string]any); ok {
				if n, _ := t["name"].(string); n != "" {
					tname = n
				}
			}
			if (target != "" && tname != target) || (target == "" && private[tname]) {
				continue
			}
			if since != "" {
				if c, _ := st["created"].(string); c != "" && c[:min(10, len(c))] < since {
					continue
				}
			}
			read++
			runModel := "unknown"
			if cfgRaw, err := os.ReadFile(filepath.Join(d, "config.json")); err == nil {
				var c map[string]any
				if json.Unmarshal(cfgRaw, &c) == nil {
					if m, _ := c["PILOT_MODEL"].(string); m != "" {
						runModel = m
					}
				}
			}
			am, _ := st["attempt_models"].(map[string]any)
			times := attemptTimes(d)
			tasks, _ := st["tasks"].(map[string]any)
			for task, tv := range tasks {
				t, _ := tv.(map[string]any)
				atts, _ := t["attempts"].([]any)
				slice, _ := st["slice"].(string)
				itemKey := id + "/" + task + "/" + slice
				for _, av := range atts {
					a, _ := av.(map[string]any)
					n := toInt(a["n"])
					if n == 0 {
						continue
					}
					model := runModel
					if tm, ok := am[task].(map[string]any); ok {
						if rec, ok := tm[strconv.Itoa(n)].(map[string]any); ok {
							if m, _ := rec["model"].(string); m != "" {
								model = m
							}
						}
					}
					k := key{model, tname}
					r := acc[k]
					if r == nil {
						r = &ModelRow{Model: model, Target: tname, FailedChecks: map[string]int{}}
						acc[k], items[k], passed[k] = r, map[string]bool{}, map[string]bool{}
					}
					r.Attempts++
					items[k][itemKey] = true
					if a["result"] == "pass" || a["state"] == "passed" {
						passed[k][itemKey] = true
						if n == 1 {
							r.FirstAttemptPasses++
						}
					}
					if sp, ok := a["spend"].(map[string]any); ok {
						r.Tokens += toInt(sp["tokens"])
						if c, ok := sp["cost_usd"].(float64); ok {
							if r.CostUSD == nil {
								r.CostUSD = new(float64)
							}
							*r.CostUSD += c
						}
					}
					mins := times[fmt.Sprintf("%s-%d", task, n)]
					r.Minutes += mins
					if a["result"] == "pass" || a["state"] == "passed" {
						r.PassingAttempts++
						r.MaxPassMinutes = max(r.MaxPassMinutes, mins)
						if sp, ok := a["spend"].(map[string]any); ok {
							if c, ok := sp["cost_usd"].(float64); ok {
								r.MaxPassSpendUSD = max(r.MaxPassSpendUSD, c)
							}
						}
					}
					for _, id := range failedChecks(filepath.Join(d, "attempts", fmt.Sprintf("%s-%d", task, n), "grade.json")) {
						r.FailedChecks[id]++
					}
				}
			}
		}
	}
	for k, r := range acc {
		r.Items, r.ItemsPassed = len(items[k]), len(passed[k])
		r.Minutes = float64(int(r.Minutes*10+0.5)) / 10
		if r.CostUSD != nil {
			v := float64(int(*r.CostUSD*1e4+0.5)) / 1e4
			r.CostUSD = &v
		}
		rows = append(rows, *r)
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Target != rows[j].Target {
			return rows[i].Target < rows[j].Target
		}
		return rows[i].Model < rows[j].Model
	})
	return rows, read, skipped
}

// failedChecks are the ids of grade.json's failed checks (names only, never their detail).
func failedChecks(path string) []string {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var g struct {
		Checks []struct {
			ID     string `json:"id"`
			Result string `json:"result"`
		} `json:"checks"`
	}
	if json.Unmarshal(raw, &g) != nil {
		return nil
	}
	var out []string
	for _, c := range g.Checks {
		if c.Result == "fail" {
			id := c.ID
			if i := strings.Index(id, "_"); i > 0 {
				id = id[:i]
			}
			out = append(out, id)
		}
	}
	return out
}

// attemptTimes are each attempt's minutes, from attempt_running to its last attempt event.
func attemptTimes(d string) map[string]float64 {
	out := map[string]float64{}
	raw, err := os.ReadFile(filepath.Join(d, "events.jsonl"))
	if err != nil {
		return out
	}
	start, end := map[string]time.Time{}, map[string]time.Time{}
	for _, line := range strings.Split(string(raw), "\n") {
		var e map[string]any
		if json.Unmarshal([]byte(line), &e) != nil || e["stage"] != "attempt" {
			continue
		}
		task, _ := e["task"].(string)
		k := fmt.Sprintf("%s-%d", task, toInt(e["attempt"]))
		at, err := time.Parse(time.RFC3339, fmt.Sprint(e["at"]))
		if err != nil {
			continue
		}
		if e["event"] == "attempt_running" {
			start[k] = at
		}
		end[k] = at
	}
	for k, s := range start {
		out[k] = end[k].Sub(s).Minutes()
	}
	return out
}

func printResults(out io.Writer, rows []ModelRow, read, skipped int, asJSON bool) error {
	if asJSON {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		return enc.Encode(map[string]any{"runs_read": read, "runs_skipped": skipped, "models": rows})
	}
	fmt.Fprintf(out, "runs read: %d (skipped %d)\n", read, skipped)
	if len(rows) == 0 {
		fmt.Fprintln(out, "no attempts")
		return nil
	}
	for _, r := range rows {
		var fc []string
		for id, n := range r.FailedChecks {
			fc = append(fc, fmt.Sprintf("%s×%d", id, n))
		}
		sort.Strings(fc)
		cost := "unknown"
		if r.CostUSD != nil {
			cost = fmt.Sprintf("$%.2f", *r.CostUSD)
		}
		fmt.Fprintf(out, "%s on %s: attempts %d, items %d (passed %d, %d on the first attempt), failed checks %s, %.1f min, %d tokens, cost %s\n",
			r.Model, r.Target, r.Attempts, r.Items, r.ItemsPassed, r.FirstAttemptPasses, orDash(strings.Join(fc, " ")), r.Minutes, r.Tokens, cost)
	}
	fmt.Fprintln(out, "facts only: no ranking; compare like with like (the same target and kind of item)")
	return nil
}

// runRecommend is `forge models --recommend --target <t> --item <NNN>` (059): read-only; it
// never writes the line, the human pastes it in planning.
func runRecommend(cmd *cobra.Command, l paths.Layout, cfg *config.Config, asJSON bool) error {
	item, _ := cmd.Flags().GetString("item")
	name, _ := cmd.Flags().GetString("target")
	if item == "" || name == "" {
		return Exit(ExitError, "--recommend needs --target <name> and --item NNN")
	}
	t, err := cfg.LoadTarget(name, "")
	if err != nil {
		return Exit(ExitError, "%v", err)
	}
	rm, err := targetRoadmap(t)
	if err != nil {
		return Exit(ExitError, "reading %s's roadmap: %v", name, err)
	}
	rc := readiness.ParseRunChoices(rm, item)
	from, _ := cmd.Flags().GetStringSlice("from")
	private := map[string]bool{}
	if t.Private == "on" {
		private[name] = true
	}
	rows, _, _ := modelResults(append([]string{l.EvidenceRoot()}, from...), name, "", private)
	r, code, why := recommend(cfg.Models(t), rc, isFreeFunc(cmd.Context(), cfg), t, rows)
	if code != "" {
		return Exit(ExitGateRefusal, "%s: %s", code, why)
	}
	out := cmd.OutOrStdout()
	if asJSON {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		return enc.Encode(r)
	}
	fmt.Fprintln(out, recommendLine(r))
	return nil
}
