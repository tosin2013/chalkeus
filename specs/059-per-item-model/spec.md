# Feature Specification: Per-item model choice

**Feature Branch**: `059-per-item-model`
**Created**: 2026-12-20
**Status**: Draft
**Input**: Roadmap item 059 — Per-item run choices: targets set limits, items choose within them in
planning (`.specify/memory/roadmap.md` "### 059"). This spec covers the first part the roadmap
names, **model choice**; the other choices (budget, slicing, reference and tests auto or manual,
security level, change type) are later specs of the same item.

## Context

052 lets each target list the models it may use (`FORGE_MODELS`, first is the default) and lets the
human pick one at the mode approval and at each retry. Every item of a target still starts on the
same default, and whether free models may be used is decided once per target
(`FORGE_ALLOW_FREE_MODELS`).

On 2026-12-20 the documcp 007 US3 run, a security-relevant refactor of the server's path checks,
started on a free model that may train on requests, because documcp allows free models for every
item. A small docs item and a security item should not have to share that choice. The owner decided
(roadmap 2.1.0) that such choices belong to the item, made in planning, recommended by the planning
agent and decided by the human's merge, with the target setting only the limits.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - An item names its model in planning (Priority: P1)

The owner plans an item and writes `- Model: <provider>/<model>` in its roadmap entry (an indented line under the entry's Notes, see FR-001). After the
planning change is merged, every run of that item starts its first attempt on that model, as long as
the target's list allows it.

**Why this priority**: it is the whole point: the model is chosen per item, not per target.

**Independent Test**: on a target whose list has two models, give one item a `Model:` line naming the
second model; run the item; the mode and the evidence show attempt 1 on the second model, and an item
without the line still starts on the first.

**Acceptance Scenarios**:

1. **Given** a target listing models A, B and an item whose entry says `Model: B`, **When** the item
   runs, **Then** the mode names B as attempt 1's model and says it comes from the item's entry, and
   the evidence records B for attempt 1.
2. **Given** the same target and an item with no `Model:` line, **When** it runs, **Then** attempt 1
   uses A (the target's default), as today, and the mode says the target default applies.
3. **Given** an item whose `Model:` line names a model not in the target's list, **When** readiness is
   checked, **Then** the run is refused before any worker starts with `ITEM_MODEL_NOT_LISTED`, naming
   the model and the target's list.
4. **Given** an item whose `Model:` line names a free model and a target that doesn't allow free
   models, **When** readiness is checked, **Then** the run is refused with
   `ITEM_MODEL_FREE_NOT_ALLOWED`.
5. **Given** `Model: B` on an item, **When** attempt 1 fails and the retry pause shows the next model,
   **Then** the proposed retry model follows the target's list after B, and the human may still pick
   any listed model as in 052.

---

### User Story 2 - High-risk items stay off free models unless the human chose one (Priority: P1)

An item marked `Risk: high` in planning never runs on a free or contributor model unless its
own `Model:` line names that model. Without such a line, forge skips free models when it picks the
starting model and when it proposes or accepts retry models.

**Why this priority**: it fixes the gap seen on 2026-12-20 without requiring the owner to remember a
model line on every security item.

**Independent Test**: on a target whose list starts with a free model, run an item marked
`Risk: high` with no `Model:` line; attempt 1 uses the first non-free listed model, and a retry
cannot pick the free one.

**Acceptance Scenarios**:

1. **Given** a target listing free model F then paid model P, and an item marked `Risk: high` with no
   `Model:` line, **When** it runs, **Then** attempt 1 uses P and the mode says F was skipped because
   the item is high risk.
2. **Given** the same item, **When** the human tries to choose F at a retry, **Then** the choice is
   refused with `ITEM_MODEL_FREE_HIGH_RISK`, and P (or another non-free listed model) is offered.
3. **Given** a target listing only free models and a `Risk: high` item with no `Model:` line, **When**
   readiness is checked, **Then** the run is refused with `ITEM_NO_ALLOWED_MODEL`.
4. **Given** a `Risk: high` item whose entry says `Model: F` (a free model) on a target that allows
   free models, **When** it runs, **Then** attempt 1 uses F, and the mode states plainly that a free
   model that may train on requests was chosen in planning for a high-risk item.
5. **Given** a private target, **When** any item names a free model, **Then** the run is refused, as
   today; no item line can change that.

---

### User Story 3 - Planning recommends a model; the run records whether it was followed (Priority: P2)

When the owner plans an item, the planning agent runs `forge models --recommend` and writes its
`- Model recommended: <provider>/<model> — <reasons>` line under the item's Notes, from facts it can check:
the item's risk, whether each listed model is free, the size of the item (its task count), and the
target's model results record (052 `forge models`: earlier attempts and first-attempt passes per
model). The recommendation is advice only. The run reads only `Model:` and records whether it
matched the recommendation.

**Why this priority**: it makes the choice easy for the human without letting an agent decide it.

**Independent Test**: plan an item with the planning skills on a target with a model list; the entry
gets a `Model recommended:` line with reasons; run it with a different `Model:`; the mode and the
evidence show both and `matched: false`.

**Acceptance Scenarios**:

1. **Given** a planned item, **When** the planning agent runs `forge models --recommend`, **Then**
   it gets one `Model recommended:` line naming a model from the target's list with at least one
   stated reason, writes it under the item's Notes, and never writes or changes the `Model:` line.
2. **Given** a `Model recommended:` line and no `Model:` line, **When** the item runs, **Then** the
   recommendation is **not** used; the target default applies (subject to User Story 2), and the mode
   says no model was chosen in planning.
3. **Given** both lines, **When** the item runs, **Then** the mode shows the chosen model, the
   recommended one and whether they match, and the evidence records the same.
4. **Given** a recommendation that names a model the target no longer lists, **When** the item runs,
   **Then** the run is not refused for it (it is advice); the mode notes the stale recommendation.

---

### Edge Cases

- A `Model:` line with an empty or malformed value (no `provider/model` form): refused at readiness
  with `ITEM_MODEL_INVALID`.
- Two `Model:` lines on one entry: refused with `ITEM_MODEL_INVALID` (ambiguous).
- A sliced item (026): the item's line applies to every slice; per-slice model lines are out of
  scope.
- The `Model:` line changes between slices (a new planning merge): each slice run uses the line as it
  is on the default branch when that run starts, and records it.
- The target's list changes after planning so the item's model is no longer listed: refused with
  `ITEM_MODEL_NOT_LISTED`; the owner fixes it in planning or in the target profile.
- A run already started keeps its recorded model choice even if the roadmap changes during it.
- `Risk:` values other than `high` (or none) do not change model selection.
- A target with no `FORGE_MODELS` list (only forge.env's default): a `Model:` line naming anything
  other than that default is refused with `ITEM_MODEL_NOT_LISTED`.
- The reference build (057), the test author (041) and the Chalkeus reviewer (044, 058) keep their
  own model settings; an item's `Model:` line doesn't change them.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: An item's roadmap entry on the target MAY carry run-choice lines as an indented list
  under its `Notes` field (`  - Model: <provider>/<model>`, `  - Risk: high`,
  `  - Model recommended: …`), so the roadmap stays valid for `spec status` (research R1). Forge
  MUST read them from the default branch when a run starts and record them in the run's evidence.
- **FR-002**: When the line is present and valid, attempt 1 MUST use that model; retry proposals MUST
  follow the target's list order after it (wrapping to the start, skipping models User Story 2
  excludes). When absent, today's behaviour applies (the target's first listed model), subject to
  FR-005.
- **FR-003**: Readiness MUST refuse, before any worker starts: a model not in the target's list
  (`ITEM_MODEL_NOT_LISTED`); a free or contributor model on a target that doesn't allow them
  (`ITEM_MODEL_FREE_NOT_ALLOWED`); a malformed or duplicated line (`ITEM_MODEL_INVALID`). A private
  target MUST refuse any free model, whatever the item says.
- **FR-004**: An item MAY carry `Risk: high` (FR-001 format). Forge MUST read it from the same entry. (058 reads
  the same line for its own rules; this item introduces it.)
- **FR-005**: For a `Risk: high` item without a `Model:` line, forge MUST skip free and contributor
  models when choosing attempt 1's model and when proposing a retry model, and MUST refuse a human's
  retry choice of such a model (`ITEM_MODEL_FREE_HIGH_RISK`). If no listed model remains, readiness
  MUST refuse with `ITEM_NO_ALLOWED_MODEL`.
- **FR-006**: For a `Risk: high` item whose `Model:` line names a free model (on a target that allows
  them), forge MUST use it and MUST state in the mode that a free model that may train on requests
  was chosen in planning for a high-risk item.
- **FR-007**: The mode MUST show attempt 1's model and its source (`item`, `target default`, or
  `target default, free models skipped (Risk: high)`), the recommended model if any, and whether it
  matches.
- **FR-008**: A read-only command (`forge models --recommend --target <t> --item <NNN>`) MUST print
  one `Model recommended: <provider>/<model> — <reasons>` line, naming only an eligible model in
  the target's list, with reasons drawn from checkable facts (risk, free or paid, task count, the
  target's model results record). The forge skill and docs MUST tell the planning agent to run it
  and write the line under the item's Notes; the agent MUST NOT write or change `Model:` or
  `Risk:` (research R3).
- **FR-009**: Forge MUST NOT use `Model recommended:` to choose a model. It MUST record the
  recommendation and `matched: true|false|none` in the evidence, and note a recommendation that names
  an unlisted model without refusing.
- **FR-010**: The audit's model check (AU15) MUST also check that attempt 1 used the item's `Model:`
  when one was recorded, and that no attempt of a `Risk: high` item without a `Model:` line used a
  free or contributor model.
- **FR-011**: `forge gate --target <t> --item <NNN>` MUST report the item's model choice, its source
  and any refusal code, without a cluster.
- **FR-012**: Docs MUST describe the `Model:`, `Model recommended:` and `Risk:` lines and where they go, the refusal
  codes with troubleshooting entries, and how they relate to `FORGE_MODELS` and
  `FORGE_ALLOW_FREE_MODELS` (target limits) — no new target setting is added.

### Key Entities

- **Model choice**: the item's `Model:` value (or none), read from the default branch at run start;
  recorded with its source.
- **Model recommendation**: the planning agent's suggested model and reasons; advice only; recorded
  with whether the choice matched.
- **Risk**: the item's declared risk (`high` or none), set by the human in planning.
- **Target model limits**: the target's model list, whether free models are allowed, and whether the
  target is private (unchanged from 052).

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Two items of the same target can start on different models in consecutive runs with no
  change to the target's profile.
- **SC-002**: Across every test target and scenario, zero attempts of a `Risk: high` item without a
  `Model:` line run on a free or contributor model.
- **SC-003**: Every refused model choice is refused before any worker starts, with one of the five
  codes above, and `forge gate` shows the same code without a cluster.
- **SC-004**: 100% of runs record the chosen model, its source, the recommendation (if any) and
  whether it matched, and the audit checks them.
- **SC-005**: Choosing a model for an item takes the owner one roadmap line in planning, with a
  recommendation already written next to it.

## Assumptions

- Item lines live in the target's roadmap entry, which the human merges; the merge is the decision
  (C-12, constitution 2.0.0 principle V).
- "Free or contributor" uses 052's existing classification from OpenCode's catalogue.
- `Risk: high` is declared by the human in planning; nothing infers it. Security-relevant items are
  expected to be marked; this spec does not detect them.
- A retry still needs the human's approval (unchanged); this item only limits which models may be
  proposed or chosen.
- The model results record (052 `forge models`) exists or is empty; a recommendation without history
  still states the reasons it has (risk, free or paid, size).

## Out of Scope

- The other per-item choices of 059 (budget, slicing, reference and tests auto or manual, security
  level, change type): later specs.
- Per-slice model lines.
- Models for the reference build, the test author and the Chalkeus reviewer.
- Inferring risk from the code or the spec.
- Any change to who approves the mode or a retry.
