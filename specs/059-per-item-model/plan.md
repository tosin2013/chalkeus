# Implementation Plan: Per-item model choice

**Branch**: `059-per-item-model` | **Date**: 2026-12-20 | **Spec**: [spec.md](spec.md)
**Input**: Feature specification from `specs/059-per-item-model/spec.md` (059, part 1)

## Summary

Each item may name its model, declare `Risk: high`, and carry an advisory recommendation, as an
indented list under its roadmap entry's Notes (R1: a new field line would make `spec status`
fatal). Readiness parses the lines; 052's `checkModels` validates them against the target's
limits and stores an effective model order that attempts and retries already follow. High-risk
items skip free models unless they name one. A read-only `forge models --recommend` writes the
recommendation line for any planning session. The mode, `forge gate`, the evidence and AU15 show
and check the choice. No new target setting.

## Technical Context

**Language/Version**: Go (module `github.com/tosin2013/chalkeus`), as the rest of forge
**Primary Dependencies**: existing packages only: `internal/readiness`, `internal/pipeline`
(models.go, item.go, pipeline.go retry), `internal/audit` (models.go), `internal/cli` (gate.go,
models.go, command_audit.go), `internal/catalog`, `internal/config`
**Storage**: run folder files (`run.json` state, gate record); target roadmap read-only
**Testing**: `go vet ./... && go test ./...`, including the docs check; scratch roadmaps checked
with `spec status` in tests where the binary is present (skipped otherwise)
**Target Platform**: operator laptop (macOS/Linux) driving the local cluster; no image change
**Project Type**: CLI (forge)
**Performance Goals**: no measurable change to readiness (one extra pass over the roadmap text)
**Constraints**: fail closed on any doubt (a malformed line refuses); recommendation never used to
choose; no write to the target's roadmap; private targets never use free models
**Scale/Scope**: ~6 Go files changed, 1 new subcommand flag, docs (targets.md, troubleshooting.md,
operator-guide.md, forge skill)

## Constitution Check

- **I. Roadmap is the source of truth:** PASS. The choices live in the item's roadmap entry and
  take effect only from the default branch.
- **II. Gates fail closed:** PASS. Malformed, unlisted or disallowed choices refuse before any
  worker; a high-risk item with no eligible model refuses.
- **III. Evidence defines done:** PASS. The choice, its source, the recommendation and the match
  are recorded; AU15 checks them.
- **IV. Least privilege:** PASS. No new credential or writer; the worker still gets only its
  model's provider (052).
- **V. Humans approve, humans merge:** PASS. The human chooses in planning and merges; the agent
  only recommends; retries still need the human's approval.
- **VI. Build on, don't rebuild:** PASS. Reuses 052's list, retry order and AU15; reuses readiness's
  raw-roadmap reading.
- **VII. Repeatable and portable:** PASS. Works with today's `spec` release; no new setting.

Post-design re-check: unchanged, all PASS.

## Project Structure

### Documentation (this feature)

```text
specs/059-per-item-model/
├── spec.md
├── plan.md            # this file
├── research.md        # R1–R5
├── data-model.md
├── quickstart.md
├── contracts/cli.md
└── checklists/requirements.md
```

### Source Code (repository root)

```text
internal/readiness/runchoices.go      # new: parse the item's Notes run-choice lines (R1)
internal/readiness/readiness.go       # Result.RunChoices; gate record
internal/pipeline/models.go           # apply choices: validate, effective order, mode line
internal/pipeline/pipeline.go         # retry --model validated against the effective order
internal/audit/models.go              # AU15 extra conditions (R4)
internal/cli/gate.go                  # model line in gate output
internal/cli/models.go                # --recommend (R3)
internal/cli/command_audit.go         # classify --recommend read-only (models already listed)
docs/targets.md, docs/troubleshooting.md, docs/operator-guide.md, .claude/skills/forge/SKILL.md
```

**Structure Decision**: extend the existing forge packages; one new file for the parser.

## Complexity Tracking

None. The only departure from the spec's first wording (lines under Notes instead of field lines,
and a forge command instead of the Spec Kit skills writing the recommendation) is recorded in
research R1 and R3 and reflected in the spec.
