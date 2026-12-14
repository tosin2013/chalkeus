package cli

import (
	"context"
	"fmt"
	"strings"

	"github.com/tosin2013/chalkeus/internal/catalog"
	"github.com/tosin2013/chalkeus/internal/config"
	"github.com/tosin2013/chalkeus/internal/doctor"
)

// doctorCatalog loads the catalogue for doctor and `forge models` (replaced in tests).
var doctorCatalog = func(ctx context.Context, cfg *config.Config) (*catalog.Catalog, string, error) {
	return catalog.Load(ctx, cfg, true)
}

// doctorModels checks every model target t may use (052 FR-007): its provider is configured,
// OpenCode's catalogue has it with tool calls (a deprecated one warns), a free or contributor
// model is allowed only with the opt-in and never for a private target, and the provider accepts
// the key for it.
func doctorModels(ctx context.Context, r *doctor.Report, cfg *config.Config, t config.Target) {
	models := cfg.Models(t)
	if len(t.Models) == 0 {
		r.Add("models", "model list", doctor.Info, fmt.Sprintf("no FORGE_MODELS: every attempt uses forge.env's %s", strings.Join(models, "")))
	} else {
		r.Add("models", "model list", doctor.Info, fmt.Sprintf("attempt 1 uses %s; retries may use %s", models[0], strings.Join(models, ", ")))
	}
	cat, warn, err := doctorCatalog(ctx, cfg)
	switch {
	case err != nil:
		r.Add("models", "catalogue", doctor.Warn, fmt.Sprintf("%v: models can't be checked against OpenCode's catalogue", err))
	case warn != "":
		r.Add("models", "catalogue", doctor.Warn, warn)
	default:
		r.Add("models", "catalogue", doctor.Pass, "OpenCode's model catalogue fetched ("+catalog.URL+")")
	}
	worker := cfg.Get("PILOT_MODEL")
	for _, m := range models {
		check := "model " + m
		if why := cfg.ProviderProblem(m); why != "" {
			r.Add("models", check, doctor.Fail, why)
			continue
		}
		e, inCat := cat.Lookup(m)
		free := config.IsFreeName(m) || (inCat && e.Free())
		prov, _, _ := strings.Cut(m, "/")
		switch {
		case free && t.Private == "on":
			r.Add("models", check, doctor.Fail, "a free or contributor model (it may train on requests); this target is private (FORGE_PRIVATE=on)")
			continue
		case free && t.FreeModels != "on":
			r.Add("models", check, doctor.Fail, "a free or contributor model (it may train on requests); set FORGE_ALLOW_FREE_MODELS=on to allow it")
			continue
		case cat != nil && !inCat && len(cat.Provider(prov)) > 0:
			r.Add("models", check, doctor.Fail, fmt.Sprintf("not in OpenCode's catalogue for %s: check the name with `./chalkeus forge models --available --provider %s`", prov, prov))
			continue
		case inCat && !e.ToolCall:
			r.Add("models", check, doctor.Fail, "can't call tools (OpenCode's catalogue); a worker needs tool calls")
			continue
		}
		var notes []string
		if inCat {
			notes = append(notes, fmt.Sprintf("tools, context %d, released %s", e.Context, orDash(e.ReleaseDate)))
			if e.Deprecated() {
				r.Add("models", check+" status", doctor.Warn, "deprecated in OpenCode's catalogue: pick a newer model")
			}
		} else {
			notes = append(notes, "provider not in OpenCode's catalogue: the worker's config gets no model entry")
		}
		if free {
			notes = append(notes, "free: may train on requests")
		}
		status, detail := doctor.Pass, "the provider accepts the key for it"
		if m != worker {
			probe, perr := cfg.ProbeModelAs(ctx, m)
			switch {
			case perr != nil:
				status, detail = doctor.Fail, perr.Error()
			case probe.Status == 401 || probe.Status == 403 || probe.Status == 404:
				status, detail = doctor.Fail, fmt.Sprintf("the provider refused it (%d): %s", probe.Status, probe.Message)
			case probe.Status < 200 || probe.Status >= 300:
				status, detail = doctor.Warn, fmt.Sprintf("couldn't confirm: the provider answered %d to a one-token test request", probe.Status)
			}
		} else {
			detail = "the worker's model (key checked above)"
		}
		r.Add("models", check, status, detail+"; "+strings.Join(notes, "; "))
	}
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}
