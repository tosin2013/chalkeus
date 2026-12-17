package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"
	"github.com/tosin2013/chalkeus/internal/author"
	"github.com/tosin2013/chalkeus/internal/pipeline"
	"github.com/tosin2013/chalkeus/internal/readiness"
)

// authorReferenceRun is `./chalkeus forge author reference` (057, contracts/cli.md): build an
// item's reference change in a worker's sandbox, judged without the hidden tests, and open it on
// the companion for the owner to merge. It prints codes, check ids, hashes and the PR link only.
func authorReferenceRun(cmd *cobra.Command, e author.Env, item string) error {
	p, err := pipelineFor(cmd)
	if err != nil {
		return err
	}
	sl, _ := cmd.Flags().GetString("slice")
	replace, _ := cmd.Flags().GetBool("replace")
	asJSON, _ := cmd.Flags().GetBool("json")
	re := referenceEnv(e, p)
	out := cmd.OutOrStdout()
	if !asJSON {
		first := ""
		if ms := p.Cfg.Models(e.Target); len(ms) > 0 {
			first = ms[0]
		}
		label := strings.TrimSpace(item + " " + sl)
		_, _ = fmt.Fprintf(out, "reference %s (%s): model %s (workers start with %s)\n", label, e.Target.Name, re.Model, first)
	}
	rec, err := author.Build(context.Background(), re, item, normalizeSlice(sl), replace, "command")
	if asJSON && rec != nil {
		raw, _ := json.MarshalIndent(rec, "", "  ")
		_, _ = fmt.Fprintln(out, string(raw))
		return err
	}
	if rec != nil {
		printReference(out, rec, item, sl)
	}
	return err
}

// referenceEnv connects author.Build to the pipeline's reference build.
func referenceEnv(e author.Env, p *pipeline.P) author.RefEnv {
	t := e.Target
	return author.RefEnv{Env: e, Model: p.Cfg.ReferenceModel(t),
		Problem: func() (string, string) { return p.Cfg.ReferenceModelProblem(t) },
		Status:  targetStatus(t),
		Build: func(dir, id, item string, res readiness.Result, model string) (author.BuildOutcome, error) {
			b, err := p.BuildReference(dir, id, item, res, model)
			return author.BuildOutcome{Outcome: b.Outcome, Base: b.Base, Patch: b.Patch, PatchFiles: b.PatchFiles,
				Attempt: b.Attempt, Checks: b.Checks, Isolation: b.Isolation, DurationS: b.DurationS,
				Detail: b.Detail, Feedback: b.Feedback}, err
		}}
}

// printReference is the terminal output of contracts/cli.md.
func printReference(w io.Writer, rec *author.ReferenceRecord, item, sl string) {
	n := rec.Need
	if n.Reason != "" {
		_, _ = fmt.Fprintf(w, "  need: %s\n", n.Reason)
	}
	if len(rec.Isolation) > 0 {
		var ids []string
		mark := "PASS"
		for _, r := range rec.Isolation {
			ids = append(ids, fmt.Sprint(r["id"]))
			if r["result"] != "pass" {
				mark = "FAIL"
			}
		}
		_, _ = fmt.Fprintf(w, "  %s %s (isolation)\n", mark, strings.Join(ids, " "))
	}
	if sp := rec.Spend; sp != nil {
		_, _ = fmt.Fprintf(w, "  attempt: %ds, %v tokens, $%v\n", rec.DurationS, sp["tokens"], sp["cost_usd"])
	}
	if len(rec.Checks) > 0 {
		var parts []string
		for _, c := range rec.Checks {
			id := strings.SplitN(fmt.Sprint(c["id"]), "_", 2)[0]
			r := fmt.Sprint(c["result"])
			if id == "G5" && r == "skipped" {
				r = "skipped (not used)"
			}
			parts = append(parts, id+" "+r)
		}
		_, _ = fmt.Fprintf(w, "  checks: %s\n", strings.Join(parts, " · "))
	}
	switch rec.Code {
	case author.CodeReferenceBuilt:
		_, _ = fmt.Fprintf(w, "%s: patch %d bytes, %d files, sha256 %s\n", rec.Code, rec.Patch.Bytes, rec.Patch.Files, rec.Patch.SHA256)
		_, _ = fmt.Fprintf(w, "opened %s — review and merge it, then run:\n  ./chalkeus forge author prove --target %s --item %s", rec.PRURL, rec.Target, item)
		if sl != "" {
			_, _ = fmt.Fprintf(w, " --slice %s", sl)
		}
		_, _ = fmt.Fprintln(w)
	case author.CodeReferenceNotBuilt, author.CodeReferenceCapped:
		if rec.Feedback != "" {
			_, _ = fmt.Fprintf(w, "%s\n", strings.TrimRight(rec.Feedback, "\n"))
		}
	}
}

func normalizeSlice(s string) string { return strings.ToUpper(strings.TrimSpace(s)) }
