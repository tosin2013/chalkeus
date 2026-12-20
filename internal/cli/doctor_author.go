package cli

import (
	"context"
	"fmt"

	"github.com/tosin2013/chalkeus/internal/config"
	"github.com/tosin2013/chalkeus/internal/doctor"
	"github.com/tosin2013/chalkeus/internal/readiness"
)

// doctorAuthorModel reports the test author's model (041 US1): which model drafts hidden tests,
// that it shares the worker's provider, and that the provider accepts the key for it.
func doctorAuthorModel(ctx context.Context, r *doctor.Report, cfg *config.Config, t config.Target) {
	am, wm := cfg.AuthorModel(t), cfg.Get("PILOT_MODEL")
	if am == wm {
		r.Add("cluster", "author model", doctor.Info, fmt.Sprintf("drafts use the worker's model %s (set FORGE_AUTHOR_MODEL to draft hidden tests with a stronger one)", wm))
		return
	}
	if why := cfg.AuthorModelProblem(t); why != "" {
		r.Add("cluster", "author model", doctor.Fail, why)
		return
	}
	probe, err := cfg.ProbeModelAs(ctx, am)
	switch {
	case err != nil:
		r.Add("cluster", "author model", doctor.Fail, fmt.Sprintf("%s: %v", am, err))
	case probe.Status >= 200 && probe.Status < 300:
		r.Add("cluster", "author model", doctor.Pass, fmt.Sprintf("%s drafts hidden tests (worker: %s); the provider accepts the key for it", am, wm))
	case probe.Status == 401 || probe.Status == 403 || probe.Status == 404:
		r.Add("cluster", "author model", doctor.Fail, fmt.Sprintf("the provider refused %s (%d): %s", am, probe.Status, probe.Message))
	default:
		r.Add("cluster", "author model", doctor.Warn, fmt.Sprintf("couldn't confirm %s: the provider answered %d to a one-token test request", am, probe.Status))
	}
}

// doctorReferenceModel reports the model that builds references (057): never the workers' first
// model, from the target's provider, and whether the watcher builds them on its own.
func doctorReferenceModel(r *doctor.Report, cfg *config.Config, t config.Target) {
	m := cfg.ReferenceModel(t)
	if code, why := cfg.ReferenceModelProblem(t); code != "" {
		st := doctor.Info // only `author reference` needs it
		if t.ReferenceAuto == "on" {
			st = doctor.Fail
		}
		r.Add("cluster", "reference model", st, fmt.Sprintf("%s: %s", code, why))
		return
	}
	auto := "built by `author reference` only (FORGE_REFERENCE_AUTO=off)"
	if t.ReferenceAuto == "on" {
		auto = fmt.Sprintf("`author watch` builds them for items with at least %d tasks (FORGE_REFERENCE_AUTO=on)", t.ReferenceMinTasks)
	}
	r.Add("cluster", "reference model", doctor.Pass, fmt.Sprintf("%s builds reference changes; %s", m, auto))
}

// doctorReferenceNeed is the item's reference row (057), from readiness alone: whether hidden
// tests are merged, and whether a proven reference or `reference: none` exists. `author
// reference` gives the full answer (it also reads the companion's unproven reference and open PRs).
func doctorReferenceNeed(r *doctor.Report, res readiness.Result, tasks, minTasks int) {
	switch {
	case res.ProofNone:
		r.Add("item", "reference", doctor.Info, "the owner recorded `reference: none`; forge builds none")
	case len(res.References) > 0:
		r.Add("item", "reference", doctor.Pass, "a proven reference change exists")
	case res.HiddenFiles == 0:
		r.Add("item", "reference", doctor.Info, "no hidden tests merged yet; a reference can be built once they are (or their PR is open)")
	case tasks > 0 && tasks < minTasks:
		r.Add("item", "reference", doctor.Info, fmt.Sprintf("%d tasks, under FORGE_REFERENCE_MIN_TASKS=%d: write the reference by hand, or run `author reference`", tasks, minTasks))
	default:
		r.Add("item", "reference", doctor.Info, "hidden tests are merged and no proven reference exists: `./chalkeus forge author reference` can build one")
	}
}
