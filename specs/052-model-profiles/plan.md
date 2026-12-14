# Implementation Plan: Model profiles

**Branch**: `052-model-profiles` | **Date**: 2026-12-14 | **Spec**: [spec.md](spec.md)

## Summary

A target lists the models it may use (`FORGE_MODELS`); each attempt's worker gets a config with
only its model's provider and key, plus the model's catalogue entry; the mode and retry pause
show the attempt's model and the retry approval may pick another listed model; doctor checks the
list against OpenCode's catalogue; `forge models` lists available models and prints per-model
results. Design decisions: [research.md](research.md).

## Technical Context

**Language/Version**: Go 1.25 (`cmd/chalkeus`, `internal/`)
**Primary Dependencies**: standard library; existing `internal/config`, `worker`, `pipeline`,
`decisions`, `ghloop`, `audit`, `cli`, `doctor`
**Storage**: operator config folder (`opencode/`, `catalog/`), run evidence folders
**Testing**: `go vet ./... && go test ./...` (includes the docs check)
**Target Platform**: macOS/Linux operator machine; Kubernetes worker Jobs (unchanged image)
**Constraints**: no secret or model host printed or written to evidence; worker never fetches
the catalogue; one provider per worker

## Constitution Check

- C-02/C-12 (human decides): the model of each attempt is shown before it runs; a retry's model
  is the human's choice from the list. PASS
- C-07 (owner lists what may run): only listed models; nothing added from the catalogue. PASS
- C-14 (no hidden-test content): the results record reads counts and check names only. PASS
- C-16 (no model judging): facts only, no ranking. PASS
- Secrets (AGENTS.md): key files never copied into evidence; the per-attempt folder is temporary
  and 0700. PASS

## Project Structure

```text
internal/config/models.go        # FORGE_MODELS per target, provider lookup, attempt config folder
internal/config/import.go        # --add: merge a provider, add its host
internal/catalog/catalog.go      # fetch, cache, lookup, free/deprecated flags
internal/worker/worker.go        # Secret from the attempt's folder; PILOT_MODEL = attempt model
internal/author/job.go, cli/author.go  # author model from any configured provider
internal/pipeline/models.go      # run's list, attempt model, mode line, retry default
internal/pipeline/pipeline.go    # confirmRetry shows the retry's model
internal/decisions/decisions.go  # approval carries an optional model
internal/ghloop/approve.go       # /approve retry model=<m>
internal/cli/models.go           # forge models (--available, --new, results)
internal/cli/doctor_models.go    # per-model checks
internal/audit/models.go         # AU15
docs: targets.md, providers.md, operator-guide.md, release-notes.md
```

## Phases

1. Config and catalogue (FR-001, FR-002, R2, R3).
2. Per-attempt worker config (FR-003, FR-008, R1, R4) — MVP with 3.
3. Mode, retry choice, approvals, audit (FR-004–FR-006, FR-011, R5, R6).
4. Doctor and `forge models --available` (FR-007, FR-009).
5. Results record (FR-010, R7).
6. Docs (FR-012).
