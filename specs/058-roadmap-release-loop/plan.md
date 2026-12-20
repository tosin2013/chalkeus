# Implementation Plan: Roadmap-release loop

**Branch**: `058-roadmap-release-loop` | **Date**: 2026-12-20 | **Spec**: [spec.md](spec.md)
**Input**: Feature specification from `specs/058-roadmap-release-loop/spec.md`

## Summary

Step mode (021) becomes the roadmap-release loop when a target sets `FORGE_LOOP=on`. An item counts
as proposed when a **release merge** released it: a pull request changing the roadmap or `specs/`,
merged to the default branch by a listed approver (not the publisher), after which the item is
prepared. The loop keeps step mode's one-item-at-a-time plan and adds gates before each start
(owner pause, run window, per-window item cap, unlinked-issue threshold, budget), a `release`
approval channel that `forge run` verifies itself, a per-item `Approval: release | per-run` line
the human sets in planning (with planning's recommendation as advice), one `/approve mode` per
`per-run` item asked at release, a code review from the target's reviewer for high-risk items
released without one, and one batched status-change pull request opened by the publisher. With the loop off,
nothing changes. Implementation waits for 055 (option C) and for the constitution V amendment (R0).

## Technical Context

**Language/Version**: Go 1.26 (`cmd/chalkeus`, `internal/`)
**Primary Dependencies**: existing packages only: `step`, `pipeline`, `ghloop`, `reconcile`, `decisions`, `audit`, `config`, `readiness`, `watcher`, `fakegh`; go-github v85; cobra
**Storage**: files: `<evidence root>/step/<target>/loop.json` and `log.jsonl`; a `release` block in each loop-started run's `run.json`
**Testing**: `go vet ./... && go test ./...` (includes the docs check); integration on kind with Calico (025) against `fakegh` and the fixture worker
**Target Platform**: the operator's laptop (macOS, Ubuntu) driving kind; cluster mode (011) later
**Project Type**: CLI
**Performance Goals**: a new release merge is noticed within one poll (`FORGE_STEP_INTERVAL_S`); a gate decision adds a few GitHub API calls per pass
**Constraints**: off by default; no new credential holder (only the publisher writes); never merges, never edits the roadmap; every gate fails closed
**Scale/Scope**: one target per `step` process, one item in flight, up to a few hundred open issues (an incomplete list fails closed)

## Constitution Check

*GATE: must pass before Phase 0 research; re-checked after Phase 1 design.*

| Principle | How 058 complies | Gate |
|---|---|---|
| I. Roadmap is the source of truth | Items come only from `spec status` and the roadmap text; issues never schedule work, they only block it (FR-003, FR-011) | pass |
| II. Gates fail closed | Every loop-wide gate pauses on doubt: no window, incomplete issue list, unreadable budget, unverifiable release (R3, R5, R7) | pass |
| III. Evidence defines done | Runs keep the full ladder; `verified` only through the approved batched status change; AU16 audits the release (R10) | pass |
| IV. Least privilege | The loop reads with the operator's token as step mode does today; only the publisher pushes the batched status commit and posts on the control issue (R4, R8) | pass |
| V. Humans approve, humans merge | Humans merge every pull request, approve status changes and choose each item's approval line; agents only recommend; high-risk items released without a per-run answer need a code review (R12, R13). **Release-approved runs start without a per-run mode confirmation, which principle V 1.1.0 forbids as written** | **passes once constitution 2.0.0 (PR #339, R0) is merged; until then, owner decision pending** |
| VI. Build on | Extends step mode, the watcher, reconcile and the approval reader; no new service | pass |
| VII. Repeatable and portable | Laptop first (kind); cluster mode is 011's; settings are per-target profile values; zones by IANA name | pass |

**Post-design re-check**: unchanged; V is the only open gate. `/speckit-tasks` may proceed;
`/speckit-implement` must not start until V is amended, and until 055 has reported or the owner
lifts the wait.

## Project Structure

### Documentation (this feature)

```text
specs/058-roadmap-release-loop/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/cli.md
├── checklists/requirements.md
└── tasks.md            # /speckit-tasks
```

### Source Code (repository root)

```text
internal/config/targets.go         # FORGE_LOOP, _WINDOW, _TZ, _MAX_ITEMS, _ISSUE_THRESHOLD, FORGE_REVIEWERS, _REVIEW_TRIGGER
internal/readiness/                # read Risk, Approval, Approval recommended, Review entry fields
.claude/skills/speckit-plan, speckit-tasks  # write the Approval recommended line (R12)
internal/step/
├── review.go                      # new: review requests and the review gate (R13)
├── loop.go                        # new: loop.json, release detection, gates, adopt, pause/resume
├── window.go                      # new: run-window parsing and next-opening maths
├── issues.go                      # new: the issues skill's link rule and the unlinked count
├── batch.go                       # new: collect awaiting-status-batch runs; the batch commit
├── gather.go, next.go, manager.go # Proposed from releases when the loop is on; gates before Doctor
internal/ghloop/api.go             # OpenIssues (complete or flagged), PRsForCommit, control issue
internal/pipeline/pipeline.go      # run --release / --mode-comment; confirmMode's release channel
internal/pipeline/github.go        # awaiting-status-batch instead of a per-run status PR (loop on)
internal/reconcile/reconcile.go    # CheckBatchStatusPR
internal/decisions/decisions.go    # the release channel
internal/audit/audit.go            # AU16
internal/cli/step.go               # step pause | resume | adopt; loop settings at start
internal/cli/run.go                # --release, --mode-comment
docs/github-loop.md, docs/operator-guide.md, docs/targets.md, README.md, docs/release-notes.md
```

**Structure Decision**: one Go module, as today. The loop is step mode plus new files in
`internal/step`; the pipeline gains one approval channel and one pause state.

## Complexity Tracking

| Violation | Why needed | Simpler alternative rejected because |
|---|---|---|
| Principle V as written (1.1.0): release-approved runs start without a per-run mode confirmation | The owner's C-12 amendment (roadmap 2.0.0): the planning merge is the release; per-item confirmation was the bottleneck | Keeping a per-run `/approve mode` removes the feature's purpose; resolved by amending V (R0), not by a standing exception |
| A new run state, `paused(awaiting-status-batch)` | One status pull request for several runs (SC-002) | Per-run status PRs merged together still cost N approvals |
