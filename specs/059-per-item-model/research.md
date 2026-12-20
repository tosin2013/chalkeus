# Research: Per-item model choice (059, part 1)

## R1 — Where the item's choices are written (owner decision 2026-12-20)

- **Finding:** `spec status` (0.6.1) refuses the whole roadmap when an item carries a field line it
  doesn't know: `- **Model:** x` gives `SS_ITEM_MALFORMED` (fatal). Readiness runs `spec status`
  on the target, so one such line would stop every item of that target. Tested in a scratch
  roadmap: the field line is fatal; the same text as an indented list under `Notes` passes.
  058's plan writes `- **Approval:**` the same way and has the same gap.
- **Decision:** run choices are an indented list under the entry's `Notes` field:
  ```
  - **Notes:** …
    - Model: deepseek/deepseek-v4-pro
    - Risk: high
    - Model recommended: deepseek/deepseek-v4-pro — high risk: free models excluded; 2 of 2 first-attempt passes on this target
  ```
  Forge reads these from the raw roadmap text of the item's entry (as readiness already does for
  open questions). Keys are case-sensitive, one per line, `- <Key>: <value>`, two-space indent.
  058 adopts the same rule for `Approval:` and `Review:` (its plan is updated when it is built).
- **Alternatives:** a `run.md` file in the spec folder (moves the choice out of the roadmap entry);
  extending spec-status to accept the fields (another repository; every target would need the new
  `spec` first). Either can come later; forge's reader is one function.

## R2 — Where the choice is applied

- **Decision:** readiness parses the item's run choices into its result (`RunChoices`), and records
  them in the gate record. `checkModels` (052, before the mode and before any worker) applies them:
  it keeps today's checks on the whole list, then validates the item's `Model:` against the list,
  the free-model rules and `Risk:`, and stores the run's **effective order**: the item's model
  first (if any), then the rest of the target's list, minus free models for a `Risk: high` item
  without its own free `Model:`. `nextModel` and `retryModelLine` read the effective order, so
  retries follow it with no other change. A retry's `--model` / `model=` choice is validated
  against the effective order (`ITEM_MODEL_FREE_HIGH_RISK` for an excluded free model).
- **Rationale:** one place decides; 052's retry machinery and AU15 already read the run's list.

## R3 — The recommendation

- **Decision:** a read-only command computes it, so it is the same for any planning session:
  `./chalkeus forge models --recommend --target <t> --item <NNN>` prints one
  `  - Model recommended: <model> — <reasons>` line (and `--json`). Rule: eligible models are the
  target's list minus free models when the item is `Risk: high` (or the target is private); pick
  the eligible model with the best first-attempt pass rate on this target from 052's model
  results (at least 2 attempts), ties and no history fall back to list order. Reasons name the
  facts used (risk, free or paid, task count from the item's tasks.md, the pass record).
- **Why not the Spec Kit plan/tasks skills:** planning for a target happens in the target's own
  repository with its own skills, which Chalkeus doesn't ship. The forge skill and docs tell the
  planning agent to run the command and write its line; the agent never writes `Model:` or
  `Risk:`. (Spec FR-008 is reworded accordingly.)
- The command is read-only and classified as such in the command audit (no harness prompt).

## R4 — Codes and the audit

- New readiness codes: `ITEM_MODEL_INVALID`, `ITEM_MODEL_NOT_LISTED`,
  `ITEM_MODEL_FREE_NOT_ALLOWED`, `ITEM_NO_ALLOWED_MODEL`; at the retry, `ITEM_MODEL_FREE_HIGH_RISK`.
  A private target keeps 052's `MODEL_FREE_PRIVATE`.
- AU15 gains two conditions when the run recorded choices: attempt 1 used the item's `Model:`;
  no attempt of a `Risk: high` item without its own free `Model:` used a free model. Runs without
  recorded choices are checked as today.

## R5 — Slices and changes during a run

- The choices are read when each run starts (whole item or slice), recorded in `run.json`, and
  never re-read during the run. A later planning merge affects only later runs.
