# Implementation Plan: Per-item budget and deadline

**Branch**: `059-budget-plan` | **Date**: 2026-12-20 | **Spec**: [spec.md](spec.md)
**Input**: Feature specification from `specs/059-per-item-budget/spec.md` (059, part 2)

## Summary

An item may set its own per-attempt spend cap and deadline (`Budget:`, `Deadline:`) and carry an
advisory `Budget recommended:` line, under its roadmap entry's Notes, as part 1's lines are. A
target may declare maximums (`FORGE_MAX_SPEND_CAP_USD`, `FORGE_MAX_WORKER_DEADLINE_S`); without
them, today's defaults are the maximums, so an item may only lower. Readiness parses and validates
the lines (part 1's parser, extended). The run budget that 030 already stores in `run.json` gains
the spend cap, so every attempt and retry uses the value fixed at run start (this also stops a
forge.env edit mid-run from changing later attempts). The mode, `forge gate` and the retry
diagnosis show the values and their source; a new audit row AU16 checks every attempt's manifest
against them. A new read-only `forge budget --recommend` prints the recommendation line from the
target's past runs.

## Technical Context

**Language/Version**: Go (module `github.com/tosin2013/chalkeus`), as the rest of forge
**Primary Dependencies**: existing packages only: `internal/readiness` (runchoices.go),
`internal/config` (targets.go, maximums and their checks), `internal/images` (budget.go),
`internal/pipeline` (pipeline.go `ModeOf`/`runBudget`, item.go), `internal/worker` (worker.go
spend cap source), `internal/diagnose` (raise-the-budget text), `internal/audit` (new AU16),
`internal/cli` (gate.go, new budget.go, command_audit.go)
**Storage**: run folder files (`run.json` `budget` and `run_choices`, attempts' `manifests.yaml`);
target roadmap read-only
**Testing**: `go vet ./... && go test ./...`, including the docs check; the `spec status` check on
a scratch roadmap (skipped without the binary)
**Target Platform**: operator laptop driving the local cluster; no image change (the watchdog
already reads `PILOT_SPEND_CAP_USD`)
**Project Type**: CLI (forge)
**Performance Goals**: no measurable change to readiness; the recommendation reads local run
folders only (SC-005: under 10 s)
**Constraints**: fail closed (malformed or over-maximum refuses before any worker); a
recommendation never sets a limit; no write to the target's roadmap; fixture runs unchanged
**Scale/Scope**: ~9 Go files changed, 1 new read-only command, 1 new audit row, docs (targets.md,
troubleshooting.md, operator-guide.md, forge skill)

## Constitution Check

- **I. Roadmap is the source of truth:** PASS. The choices live in the item's entry and take effect
  only from the default branch; a running run keeps what it started with.
- **II. Gates fail closed:** PASS. `ITEM_BUDGET_INVALID` and `ITEM_BUDGET_OVER_MAX` refuse before
  any worker; a maximum below the default is a profile error.
- **III. Evidence defines done:** PASS. The values, sources, maximums, recommendation and match are
  recorded; AU16 checks every attempt's manifest against them.
- **IV. Least privilege:** PASS. No new credential, writer or network access.
- **V. Humans approve, humans merge:** PASS. The human writes `Budget:`/`Deadline:` in planning and
  approves the mode that shows them; agents only recommend; maximums are the target owner's.
- **VI. Build on, don't rebuild:** PASS. Extends part 1's parser, 030's stored run budget, 033's
  diagnosis and 052's results reader.
- **VII. Repeatable and portable:** PASS. Works with today's `spec` release; two optional settings.

Post-design re-check: unchanged, all PASS.

## Project Structure

### Documentation (this feature)

```text
specs/059-per-item-budget/
├── spec.md
├── plan.md            # this file
├── research.md        # R1–R7
├── data-model.md
├── quickstart.md      # 9 scenarios
├── contracts/cli.md
└── checklists/requirements.md
```

### Source Code (repository root)

```text
internal/readiness/runchoices.go      # Budget, Deadline, Budget recommended; ITEM_BUDGET_INVALID
internal/config/targets.go            # FORGE_MAX_SPEND_CAP_USD, FORGE_MAX_WORKER_DEADLINE_S
internal/images/budget.go             # Budget gains SpendCapUSD and sources; ApplyItem
internal/pipeline/pipeline.go         # ModeOf and runBudget use the stored run budget
internal/pipeline/item.go             # pass RunChoices; ITEM_BUDGET_OVER_MAX before the mode
internal/worker/worker.go             # SPEND_CAP from the run budget, not forge.env
internal/diagnose/diagnose.go         # raise-the-budget names the item's Notes line and maximum
internal/audit/budget.go              # AU16
internal/cli/gate.go, budget.go       # gate line; `forge budget --recommend`
internal/cli/command_audit.go         # `budget`: ClassFree
docs/…, .claude/skills/forge/SKILL.md
```

**Structure Decision**: no new package; each change sits beside the code it extends.

## Owner decisions used

- 2026-12-20: an item may raise its budget up to new optional target maximums; without them,
  lower only (spec).
- Plan questions left open by the owner, decided by default as proposed in the reviewed draft:
  a separate `forge budget --recommend` (not a flag on `forge models`), and maximums in the target
  profile only (no operator-wide forge.env ceiling). Either can be changed before tasks.

## Complexity Tracking

None.
