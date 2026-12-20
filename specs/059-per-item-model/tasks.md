# Tasks: Per-item model choice (059, part 1)

**Input**: `specs/059-per-item-model/` (spec.md, plan.md, research.md, data-model.md,
contracts/cli.md, quickstart.md)
**Tests**: included; each quickstart scenario is a Go test (quickstart.md). Check with
`go vet ./... && go test ./...`.

## Phase 1: Setup

- [X] T001 Add test helper that writes a scratch target roadmap entry with run-choice lines under Notes (two-space indented `- Key: value`) in internal/readiness/runchoices_test.go

## Phase 2: Foundational (blocks all stories)

- [X] T002 Write failing parser tests in internal/readiness/runchoices_test.go: entry with `  - Model: p/m`, `  - Risk: high`, `  - Model recommended: p/m — why`; no lines; duplicate `Model` → `ITEM_MODEL_INVALID`; value without exactly one `/` → `ITEM_MODEL_INVALID`; keys case-sensitive; lines outside the item's entry or outside Notes ignored; `Risk` other than `high` = none
- [X] T003 Implement `RunChoices{Model, Risk, Recommended, RecommendedReasons, Problem}` and `ParseRunChoices(roadmapText, item string)` reading only the item's entry's Notes list, in internal/readiness/runchoices.go (research R1)
- [X] T004 Add `RunChoices` to readiness `Result`, fill it in `Check`, refuse with its `Problem` code (`ITEM_MODEL_INVALID`) and write it to the gate record, in internal/readiness/readiness.go
- [X] T005 Add a test that a roadmap carrying the Notes lines passes `spec status` with no new error (skip when the `spec` binary is absent) in internal/readiness/runchoices_test.go (quickstart 9)

## Phase 3: User Story 1 — An item names its model in planning (P1) 🎯 MVP

**Goal**: attempt 1 uses the item's `Model:`; unlisted or disallowed choices refuse before any worker.
**Independent test**: quickstart 1–3; an item without lines behaves as today.

- [X] T006 [P] [US1] Write failing tests in internal/pipeline/models_test.go: `Model: P` on list F,P → `effective_models` = [P, F], attempt 1 = P with `chosen_by=item`, `run_choices.model_source=item`; no line → [F, P], `target-default`; `Model: X` → `ITEM_MODEL_NOT_LISTED`; free `Model:` on a target without `FORGE_ALLOW_FREE_MODELS` → `ITEM_MODEL_FREE_NOT_ALLOWED`; no `FORGE_MODELS` list and `Model:` other than forge.env's default → `ITEM_MODEL_NOT_LISTED`
- [X] T007 [US1] In `checkModels` (after 052's list checks) apply the readiness `RunChoices`: validate `Model:` against the target list and free rules, store `state.run_choices` and `state.effective_models` (item model first, then the rest of the list in order), in internal/pipeline/models.go
- [X] T008 [US1] Make `runModels` users that pick attempt and retry models (`nextModel`, `listed`, `retryModelLine`, `attemptModel`) read `effective_models` when present, falling back to `models`, and record `chosen_by=item` for attempt 1 when `Model:` was set, in internal/pipeline/models.go
- [X] T009 [US1] Pass the readiness result's `RunChoices` to `checkModels` (it runs after readiness, before the mode) in internal/pipeline/item.go
- [X] T010 [US1] Extend `modelLine` with the source (`from the item's entry` | `target default`) per contracts/cli.md "Mode", in internal/pipeline/models.go
- [X] T011 [P] [US1] Add the model line and refusal codes to `forge gate` output (exit 10 on refusal) per contracts/cli.md, in internal/cli/gate.go, with a test in internal/cli/gate_root_test.go
- [X] T012 [P] [US1] AU15: when `run_choices.model` is recorded, fail unless attempt 1's model equals it, in internal/audit/models.go, with tests in internal/audit/models_test.go (create if absent)

## Phase 4: User Story 2 — High-risk items stay off free models (P1)

**Goal**: `Risk: high` without its own free `Model:` never uses a free or contributor model.
**Independent test**: quickstart 4–7.

- [X] T013 [P] [US2] Write failing tests in internal/pipeline/models_test.go: `Risk: high`, list F,P → effective [P], source `target-default-free-skipped`; retry choice F → `ITEM_MODEL_FREE_HIGH_RISK`, run still paused; list F only → `ITEM_NO_ALLOWED_MODEL` before any worker; `Risk: high` + `Model: F` on a target allowing free models → effective [F, P] and the mode warning; private target + free `Model:` → `MODEL_FREE_PRIVATE` unchanged
- [X] T014 [US2] In `checkModels`, drop free/contributor models (052 classification: `config.IsFreeName` or catalogue `Free()`) from `effective_models` for `Risk: high` items without a free `Model:`; refuse `ITEM_NO_ALLOWED_MODEL` when none remain, in internal/pipeline/models.go
- [X] T015 [US2] Validate a retry's chosen model (`run.LastApproval["model"]`) against `effective_models`; refuse an excluded free model with `ITEM_MODEL_FREE_HIGH_RISK` and keep the pause, in internal/pipeline/pipeline.go
- [X] T016 [US2] Mode line for `Risk: high`: `free models skipped (Risk: high)` and, for a named free model, `chosen in planning for a high-risk item; a free model may train on requests`, in internal/pipeline/models.go
- [X] T017 [P] [US2] AU15: fail when an attempt of a `Risk: high` run without a free `Model:` used a free model (read `catalog.json` as `isFreeInRun` does), with a tamper test, in internal/audit/models.go and internal/audit/models_test.go (quickstart 10)

## Phase 5: User Story 3 — Planning recommends; the run records the match (P2)

**Goal**: `forge models --recommend` prints the line; the run records it and whether it matched.
**Independent test**: quickstart 8.

- [X] T018 [P] [US3] Write failing tests in internal/cli/models_test.go for `forge models --recommend --target <t> --item <NNN> [--json]`: `Risk: high` excludes free models; best first-attempt pass rate on the target (≥2 attempts) wins; ties and no history → list order; reasons name risk, free or paid, task count, pass record; nothing eligible → exit 10 `ITEM_NO_ALLOWED_MODEL`; writes no file
- [X] T019 [US3] Implement `--recommend` (and `--json` shape from contracts/cli.md) reusing 052's model results reader and readiness's `ParseRunChoices` for `Risk:`, counting tasks from the item's tasks.md, in internal/cli/models.go
- [X] T020 [US3] Confirm `models` stays `ClassFree` (read-only) and add a test that `--recommend` writes nothing, in internal/cli/command_audit.go and internal/cli/command_audit_test.go
- [X] T021 [US3] Record `run_choices.recommended`, `recommended_listed` and `matched` (true | false | none); never use the recommendation to choose; note an unlisted recommendation in the mode without refusing, in internal/pipeline/models.go with tests in internal/pipeline/models_test.go
- [X] T022 [US3] Show `recommended: <r> (matches | differs | none)` in the mode and gate lines, in internal/pipeline/models.go and internal/cli/gate.go

## Phase 6: Polish & cross-cutting

- [X] T023 [P] Document the Notes run-choice lines, `Model`, `Risk`, `Model recommended`, their relation to `FORGE_MODELS` and `FORGE_ALLOW_FREE_MODELS`, and `forge models --recommend`, in docs/targets.md
- [X] T024 [P] Add troubleshooting entries for `ITEM_MODEL_INVALID`, `ITEM_MODEL_NOT_LISTED`, `ITEM_MODEL_FREE_NOT_ALLOWED`, `ITEM_NO_ALLOWED_MODEL`, `ITEM_MODEL_FREE_HIGH_RISK` in docs/troubleshooting.md
- [X] T025 [P] Mention the model source and recommendation in the mode and retry sections of docs/operator-guide.md
- [X] T026 [P] Tell the planning agent to run `./chalkeus forge models --recommend` and write only the `Model recommended:` line (never `Model:` or `Risk:`) in .claude/skills/forge/SKILL.md
- [ ] T027 Run `go vet ./... && go test ./...` (docs check included) and walk quickstart.md scenarios 1–10; record results in specs/059-per-item-model/quickstart.md

## Dependencies

- T001 → T002 → T003 → T004 (parser and readiness result) block every story; T005 any time after T003.
- US1 (T006–T012) before US2 (T013–T017): US2 builds on `effective_models`.
- US3 (T018–T022) needs only Phase 2; T021–T022 touch files US1/US2 change, so do them after.
- Polish after the stories it documents.

## Parallel examples

- US1: T011 (gate.go) and T012 (audit) beside T007–T010 (models.go).
- US2: T017 (audit) beside T014–T016.
- US3: T018–T020 (cli) beside US1/US2 work in internal/pipeline.
- Polish: T023–T026 together.

## Implementation strategy

MVP = Phases 1–3 (an item's own model, refusals, gate, audit). Then US2 (the safety rule that
motivated the item), then US3 (recommendation). Each phase passes `go test ./...` on its own.
