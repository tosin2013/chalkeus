# Tasks: Per-item budget and deadline (059, part 2)

**Input**: `specs/059-per-item-budget/` (spec.md, plan.md, research.md, data-model.md,
contracts/cli.md, quickstart.md)
**Tests**: included; each quickstart scenario that needs no cluster is a Go test. Check with
`go vet ./... && go test ./...` (includes the docs check, `internal/cli/docs_test.go`).

## Format: `[ID] [P?] [Story] Description`

- **[P]**: can run in parallel (different files, no dependency on an unfinished task)
- **[Story]**: US1, US2, US3 (spec.md)

## Phase 1: Setup

- [X] T001 Extend part 1's scratch-roadmap test helper so an entry can carry `  - Budget:`, `  - Deadline:` and `  - Budget recommended:` lines under Notes, in internal/readiness/runchoices_test.go

## Phase 2: Foundational (blocks all stories)

- [X] T002 Write failing parser tests in internal/readiness/runchoices_test.go: `Budget: $3`, `$2.50`, `2.5` → 3.00 / 2.50 / 2.50; `Deadline: 60m`, `90 min`, `1h30m`, `2h` → 3600 / 5400 / 5400 / 7200 s; `Budget recommended: $2.50, 50m — why` → 2.50, 3000 s, reasons; `Budget: three dollars`, `Budget: $0`, `Budget: $1.234`, two `Budget:` lines, `Deadline: 3m` (below the 7-minute floor), `Deadline: 0m` → `ITEM_BUDGET_INVALID` naming the line; lines outside the item's entry or outside Notes ignored; an entry with only part 1's lines → Budget 0, DeadlineS 0 (research R4)
- [X] T003 Add `Budget float64` ("0 = none"), `DeadlineS int` ("0 = none"), `BudgetRecommended float64`, `DeadlineRecommendedS int`, `BudgetRecommendedReasons string` to `RunChoices` and parse them in `ParseRunChoices`; floor = `SoftMarginS` (120 s) + 300 s; money "> 0, at most 2 decimals"; any problem sets `Problem = "ITEM_BUDGET_INVALID"` with `Detail` naming the line, in internal/readiness/runchoices.go
- [X] T004 Make readiness refuse with `ITEM_BUDGET_INVALID` from `RunChoices.Problem` (same path as `ITEM_MODEL_INVALID`) and write the budget fields to the gate record, in internal/readiness/readiness.go
- [X] T005 [P] Add `MaxSpendCapUSD float64` ("0 = the default is the maximum") and `MaxWorkerDeadlineS int` ("same") to `config.Target`, read from profile keys `FORGE_MAX_SPEND_CAP_USD` and `FORGE_MAX_WORKER_DEADLINE_S` beside `WorkerDeadlineS`, in internal/config/targets.go
- [X] T006 [P] (built: the deadline maximum is checked in `images.CheckTarget`, which knows the catalog default; the spend maximum is checked where the item's values are applied, `images.ApplyItem` → `TARGET_INVALID`, because its default lives in forge.env) `CheckTarget` reports a profile error when a declared maximum is below its default (spend: forge.env `PILOT_SPEND_CAP_USD`, default 1.00; deadline: the target's resolved worker deadline), with tests in internal/config/targets_test.go (research R2)
- [X] T007 Add a test that a roadmap carrying all three new Notes lines passes `spec status` with no new error or warning (skip when the `spec` binary is absent), in internal/readiness/runchoices_test.go (quickstart 9, FR-014)

**Checkpoint**: lines parse and malformed ones refuse; targets can declare maximums.

## Phase 3: User Story 1 — An item sets its own budget and deadline (P1) 🎯 MVP

**Goal**: every attempt of the item runs with the item's values, within the maximums; fixed at run start.
**Independent test**: quickstart 1–6; an item without lines behaves as before (FR-013).

- [X] T008 [P] [US1] (built: `ApplyItem(b Budget, spend float64, deadlineS int, t config.Target, defaultSpend float64)`, plain values to avoid an import cycle) Write failing tests in internal/images/budget_test.go for `ApplyItem(b Budget, rc readiness.RunChoices, t config.Target, defaultSpend float64) (Budget, code, detail string)`: no lines → unchanged, sources `default`; `Deadline: 60m` only → deadline 3600 `item`, spend default; with maximums $5/5400 s, `Budget: $3` → 3.00 `item`; no maximum and `Budget: $0.50` → 0.50; no maximum and `Budget: $3` → `ITEM_BUDGET_OVER_MAX` naming "$1.00 (the default; no maximum declared: set FORGE_MAX_SPEND_CAP_USD in the target profile)"; maximum $5 and `Budget: $8` → `ITEM_BUDGET_OVER_MAX` naming "$5.00 (target maximum)"; same for the deadline
- [X] T009 [US1] Add to `images.Budget`: `SpendCapUSD`, `SpendSource` (`item` | `default`), `DeadlineSource` (`item` | `default`), `MaxSpendCapUSD`, `MaxDeadlineS` (JSON `spend_cap_usd`, `spend_source`, `deadline_source`, `max_spend_cap_usd`, `max_deadline_s`), and implement `ApplyItem` per T008, in internal/images/budget.go (data-model "Run budget")
- [X] T010 [US1] In `runBudget` apply `ApplyItem` with the run's `RunChoices` and store the result in `run.json` `budget` at run start; on resume and retries read it back unchanged, in internal/pipeline/pipeline.go (research R3)
- [X] T011 [US1] Refuse `ITEM_BUDGET_OVER_MAX` at run start before the mode and before any worker, beside `checkModelsFor`, failing the run as part 1's refusals do, in internal/pipeline/item.go
- [X] T012 [US1] `ModeOf` shows spend cap and deadline from the stored run budget with their source (`from the item's entry` | `default`), the maximums when declared, and the run total (per attempt × (1 + retry limit)) per contracts/cli.md "Mode"; a fixture run (no item) prints as before, in internal/pipeline/pipeline.go
- [X] T013 [US1] Stage workers with `SPEND_CAP` from the run's stored `budget.spend_cap_usd`, falling back to forge.env `PILOT_SPEND_CAP_USD` when absent (runs from before this feature), in internal/worker/worker.go (line ~374), with a test that a forge.env change after run start does not change the staged value (quickstart 3)
- [X] T014 [P] [US1] `forge gate` prints the budget line per contracts/cli.md (`budget: $3.00 per attempt (from the item's entry), deadline 60 min (…); max $5.00 / 90 min; run at most $9.00`, or `max: the defaults`), or the refusal code with exit 10, in internal/cli/gate.go, with tests in internal/cli/runchoices_test.go (FR-006)
- [X] T015 [P] [US1] (built: the row appears only when the item chose a Budget or Deadline, so items without lines keep today's audit rows, FR-013) New AU16 in internal/audit/budget.go, registered after AU15 in internal/audit/audit.go: present only when `run.json` `budget` has `spend_cap_usd`; fails when any staged attempt's `manifests.yaml` has `activeDeadlineSeconds` ≠ `budget.worker.deadline_s` or `PILOT_SPEND_CAP_USD` ≠ `budget.spend_cap_usd`, or a recorded value exceeds its recorded maximum; tests (pass, edited manifest, value above maximum, older run → row absent) in internal/audit/budget_test.go (research R7)
- [X] T016 [US1] Test that an item without lines gives the same mode map, worker values and audit rows as before (FR-013), and that a fixture run has no AU16 row, in internal/pipeline/runchoices_test.go

**Checkpoint**: US1 works alone: per-item limits used, shown, audited.

## Phase 4: User Story 2 — "Raise the budget" names the item's Notes line (P1)

**Goal**: the retry diagnosis tells the human which Notes line to add, within the maximum.
**Independent test**: quickstart 7 as a unit test on a deadline-stop and spend-stop diagnosis.

- [X] T017 [P] [US2] Write failing tests in internal/diagnose/diagnose_test.go: deadline stop on an item run at 40 min with maximum 90 min → `raise the budget: add "  - Deadline: 60m" under item NNN's Notes (target maximum 90 min), then a new run (a run keeps the budget it started with)`; suggestion = current + 50%, rounded up to a whole minute (or $0.25), capped at the maximum; at the maximum → `item NNN is at the target's maximum (90 min); only the target's owner can raise FORGE_MAX_WORKER_DEADLINE_S` and no value; spend stop → `Budget:` line likewise; memory stop → existing `FORGE_WORKER_MEMORY` profile text unchanged; fixture run → existing text unchanged (research R6)
- [X] T018 [US2] Implement T017 in the RaiseBudget text (internal/diagnose/diagnose.go ~line 397), reading the item, current values and maximums from the run's stored `budget`
- [X] T019 [US2] Test that a retry of a running run keeps the stored budget after the item's Notes change on the target (US2 AS3), in internal/pipeline/runchoices_test.go

**Checkpoint**: US1 + US2 complete the P1 scope.

## Phase 5: User Story 3 — Planning recommends a budget; the run records the match (P2)

**Goal**: a read-only, paste-ready recommendation; the run records whether it was followed.
**Independent test**: quickstart 8; `run_choices` budget fields after a run start.

- [X] T020 [P] [US3] Write failing tests in internal/cli/budget_test.go for the recommendation from result rows: ≥2 passing attempts with highest spend $1.90 and longest 41 min → `$2.50, 52m` (+25%, rounded up to $0.25 and a whole minute), capped at the maximums; <2 → the defaults with "too little history on this target"; `Risk: high` noted in reasons, values unchanged; `--json` shape `{budget_usd, deadline_s, reasons, history:{passing, max_spend_usd, max_minutes}, maximums}` (contracts/cli.md)
- [X] T021 [US3] Implement `forge budget --recommend --target <t> --item <NNN> [--json]` in internal/cli/budget.go, reading past attempts with the same results reader as `forge models --recommend` (internal/cli/runchoices.go `recommend`), writing no file; register it in the CLI
- [X] T022 [US3] Classify `"budget": ClassFree` in internal/cli/command_audit.go so `TestCommandAudit` passes
- [X] T023 [US3] Record `budget_recommended`, `deadline_recommended_s`, `budget_matched` (`matches` | `differs` | `none`) and `budget_recommended_over_max` in `run.json` `run_choices` at run start; a recommendation never sets a limit and over-maximum is noted, not refused, in internal/pipeline/models.go (`runChoices`), with tests in internal/pipeline/runchoices_test.go (FR-011)

**Checkpoint**: all stories work.

## Phase 6: Polish & cross-cutting

- [X] T024 [P] docs/targets.md: an "An item's own budget" bullet beside "An item's own model" (lines, formats, floor, maximums and the lower-only rule)
- [X] T025 [P] docs/troubleshooting.md: `#item-budget-refused` entry for `ITEM_BUDGET_INVALID` and `ITEM_BUDGET_OVER_MAX` (and the maximum-below-default profile error), plus an index row
- [X] T026 [P] docs/operator-guide.md: 059 part 2 row and the `forge budget --recommend` command; .claude/skills/forge/SKILL.md: command row and "Never write an item's `Budget:` or `Deadline:` line yourself; only `Budget recommended:` from the command" (FR-012)
- [X] T027 Run `go vet ./... && go test ./...`; fix any failure
- [ ] T028 Live check (needs the cluster and the owner): quickstart 1–3 and 7 on a documcp item; record the result in this file

Built note: the pipeline tests of T013, T016, T019 and T023 are in internal/pipeline/itembudget_test.go.

## Dependencies

- Phase 2 blocks all stories. T003 → T004; T005 → T006.
- US1: T008 → T009 → T010 → T011, T012, T013; T014 and T015 need T009 only; T016 last.
- US2 needs T010 (stored budget with sources and maximums).
- US3: T020 → T021 → T022; T023 needs T003 and T010.
- Polish after the stories it documents; T027 before T028.

## Parallel examples

- Phase 2: T005 + T006 (config) alongside T002–T004 (readiness).
- US1: after T009, T014 (cli/gate) and T015 (audit) alongside T010–T013 (pipeline, worker).
- US2 T017 and US3 T020 can start once T010 is done.
- Polish: T024, T025, T026 together.

## Implementation strategy

MVP is US1 (T001–T016): per-item limits are used, shown, fixed at run start and audited. US2 adds
the planning-facing retry advice, completing the P1 scope; US3 (recommendation and match record)
can ship in the same PR or a follow-up. T028 is the owner's live walk after merge.
