# Feature Specification: Per-item budget and deadline

**Feature Branch**: `059-budget-spec`
**Created**: 2026-12-20
**Status**: Draft
**Input**: Roadmap item 059 — Per-item run choices: targets set limits, items choose within them in
planning (`.specify/memory/roadmap.md` "### 059"). Part 1, model choice, is merged
(`specs/059-per-item-model`, #344). This spec is **part 2: budget** (per attempt spend and
deadline). The remaining choices (slicing, reference and tests auto or manual, security level,
change type) are later parts of the same item.

## Context

Every build attempt has two limits today: a spend cap (forge.env's `FORGE_SPEND_CAP_USD`, $1.00 by
default, the same for every target) and a deadline (the toolchain's budget, or the target's
`FORGE_WORKER_DEADLINE_S`). Each is at once the default and the only value. When an attempt runs out
of money or time, the retry diagnosis (033) recommends "raise the budget in the target profile,
then a new run": raising it for one large item raises it for every item of the target, and
lowering it for a small item is not possible at all.

Owner decision (2026-12-20): the current values stay the defaults; a target may declare
**maximums**; an item may choose its own budget and deadline in planning, up to those maximums.
Without a maximum, an item may only lower. The lines go under the item's roadmap entry's Notes, as
part 1 established (a new field line would make `spec status` refuse the whole roadmap):

```markdown
- **Notes:** …
  - Budget: $3
  - Deadline: 60m
  - Budget recommended: $2.50, 50m — the 3 passing attempts on this target spent at most $1.90 and 41 min
```

## User Scenarios & Testing *(mandatory)*

### User Story 1 - An item sets its own budget and deadline, within the target's limits (Priority: P1)

The owner plans a large item. In planning they add `Budget: $3` and `Deadline: 60m` under its
Notes. The target allows up to $5 and 90 minutes. Every build attempt of that item runs with a $3
spend cap and a 60-minute deadline; other items of the target keep the defaults. A small item may
set `Budget: $0.50` to spend less, with or without any maximum declared.

**Why this priority**: it is the whole point: the budget is chosen per item, not per target.

**Independent Test**: on a target with maximums, give one item both lines and leave another
without; start both runs and read the mode: the first shows the item's values with their source,
the second the defaults. The worker of each attempt runs with the values its mode showed.

**Acceptance Scenarios**:

1. **Given** a target with maximums $5 and 90 minutes and an item with `Budget: $3` and
   `Deadline: 60m`, **When** a run of the item starts, **Then** the mode shows `spend cap $3.00
   per attempt (from the item's entry)` and `deadline 60 min per attempt (from the item's entry)`,
   and every attempt runs with those limits.
2. **Given** an item without the lines, **When** a run starts, **Then** the mode and every attempt
   use the defaults, exactly as before this feature, with the source `default`.
3. **Given** an item with only `Deadline: 60m`, **When** a run starts, **Then** the deadline comes
   from the item and the spend cap from the default.
4. **Given** a target with **no** maximums and an item with `Budget: $0.50` (below the default),
   **When** a run starts, **Then** the run uses $0.50.
5. **Given** a target with no maximums and an item with `Budget: $3` (above the $1.00 default),
   **When** the item is checked or a run starts, **Then** it is refused with `ITEM_BUDGET_OVER_MAX`
   naming the limit ($1.00, the default, because no maximum is declared) and how to declare one;
   no worker starts.
6. **Given** a target with maximum $5 and an item with `Budget: $8`, **When** checked, **Then**
   `ITEM_BUDGET_OVER_MAX` names $5.
7. **Given** an item with `Budget: three dollars`, two `Budget:` lines, or `Deadline: 0m`, **When**
   checked, **Then** it is refused with `ITEM_BUDGET_INVALID` naming the line.
8. **Given** any of the above, **When** the human runs the item check without a cluster, **Then** it
   shows the budget and deadline the run would use and their source, or the refusal.

---

### User Story 2 - "Raise the budget" becomes a planning choice for that item (Priority: P1)

An attempt runs out of time. The retry question's diagnosis recommends raising the budget. Today it
points at the target profile. With this feature it tells the human the item's current values, the
target's maximums, and the exact Notes line to add or change for this item, and that the change
applies to a new run (a run keeps the budget it started with).

**Why this priority**: it is the case that motivated the owner's decision: one large item should not
force a profile change for every item.

**Independent Test**: make an attempt fail on its deadline with a small test allowance; read the
retry question: the recommendation names the item's Notes line and the maximum, not the profile.

**Acceptance Scenarios**:

1. **Given** an attempt that stopped at its deadline and a diagnosis that recommends raising the
   budget, **When** the retry question is shown, **Then** it says `raise the budget: add
   "  - Deadline: <suggested>" under item NNN's Notes (target maximum: <max>), then start a new
   run`, with a suggested value no higher than the maximum.
2. **Given** the item is already at the target's maximum, **When** the diagnosis recommends raising
   the budget, **Then** it says the item is at the target's maximum and that only a change to the
   target's maximum (by its owner) would allow more; it never suggests a value above the maximum.
3. **Given** a running run, **When** the item's Notes lines change on the default branch, **Then**
   the running run keeps the budget it started with; retries of that run use the same limits.

---

### User Story 3 - Planning recommends a budget; the run records whether it was followed (Priority: P2)

While planning an item, the planning agent may suggest a budget from the target's past runs, as a
`Budget recommended:` line with reasons. It never writes `Budget:` or `Deadline:`; the human does,
or accepts the defaults. The run records the recommendation and whether the chosen values match.

**Why this priority**: it makes the choice easy without letting an agent spend the owner's money.

**Independent Test**: on a target with past runs, ask for a recommendation for an item; the answer is
a paste-ready line within the target's maximums, with reasons from those runs.

**Acceptance Scenarios**:

1. **Given** a target with at least 2 passing attempts in past runs, **When** a budget
   recommendation is requested for an item, **Then** it returns a spend cap and deadline that cover
   the most any passing attempt on that target needed, with headroom, capped at the target's
   maximums, and reasons that cite those runs (counts, highest spend, longest minutes).
2. **Given** fewer than 2 passing attempts on the target, **When** requested, **Then** it returns
   the defaults with the reason "too little history on this target".
3. **Given** the item is `Risk: high` (part 1), **When** requested, **Then** the reasons say so; the
   recommendation itself is not changed by risk.
4. **Given** an item with `Budget recommended:` and its own `Budget:`, **When** a run starts,
   **Then** the run records the recommendation and whether the chosen values match it
   (`matches`, `differs`, or `none`); the recommendation never sets a limit.
5. **Given** a recommendation above the target's current maximum (the maximum was lowered since),
   **When** a run starts, **Then** the run notes it and is not refused.

---

### Edge Cases

- Values are written as `Budget: $3`, `Budget: $2.50` or `Budget: 2.5` (dollars) and `Deadline:
  60m`, `Deadline: 90 min` or `Deadline: 1h30m`. Anything else is `ITEM_BUDGET_INVALID`.
- A deadline shorter than the worker's stop margin plus a minimum useful time (see Assumptions) is
  `ITEM_BUDGET_INVALID`: the worker would stop before the agent could do anything.
- A target maximum lower than the default is a profile error reported by the profile check, not a
  run-time refusal.
- A maximum and an item value apply per attempt, as the defaults do today; the whole run's spend is
  at most the per-attempt value times the attempts the retry limit allows, and the mode says so.
- Fixture runs (no item, no roadmap entry) are unchanged.
- An item that is `Risk: high` and sets a budget: nothing special; risk affects the model, not the
  budget.
- A run started before this feature, or a run of an item with no lines, is audited as before.
- The token cap that accompanies the spend cap today is not chosen per item (see Out of Scope).

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: An item's roadmap entry MAY carry, under its Notes, a `Budget:` line (spend cap per
  build attempt, in US dollars) and a `Deadline:` line (time per build attempt), in the same
  indented-list form as part 1's lines. Lines elsewhere in the entry are ignored.
- **FR-002**: A target profile MAY declare a maximum spend cap per attempt and a maximum deadline
  per attempt. When it does not, the default is the maximum.
- **FR-003**: A run MUST use, for every build attempt, the item's `Budget:` and `Deadline:` when
  present, otherwise the defaults (today's values). The values are fixed when the run starts and
  kept for every attempt and retry of that run.
- **FR-004**: A malformed, duplicated or too-small value MUST refuse the item with
  `ITEM_BUDGET_INVALID`, and a value above the target's maximum with `ITEM_BUDGET_OVER_MAX`, at the
  item check and at run start, before any worker starts. The refusal names the line, the limit and
  where the limit comes from.
- **FR-005**: The run's mode MUST show the spend cap and deadline per attempt with their source
  (`from the item's entry`, `default`), the target's maximums when declared, and the most the run
  can spend in total (per attempt times the attempts the retry limit allows).
- **FR-006**: The item check without a cluster MUST show the same values and source, or the refusal.
- **FR-007**: Each attempt's worker MUST run with the run's chosen spend cap and deadline, and the
  run's evidence MUST record the chosen values, their source and the target's maximums.
- **FR-008**: The evidence audit MUST fail when an attempt ran with a spend cap or deadline other
  than the run's recorded values, or when a recorded value exceeds the recorded maximum.
- **FR-009**: When the retry diagnosis recommends raising the budget, it MUST name the item's Notes
  line to add or change, a suggested value no higher than the target's maximum, and that the change
  applies to a new run; at the maximum, it MUST say so and suggest no higher value.
- **FR-010**: A read-only budget recommendation for an item MUST be available, returning a
  paste-ready `Budget recommended:` line with reasons drawn from the target's past runs, within the
  target's maximums. It MUST NOT write any file.
- **FR-011**: A run MUST record the `Budget recommended:` line, and whether the chosen values match
  it (`matches`, `differs`, `none`); a recommendation MUST NOT set a limit, and one above the
  current maximum MUST be noted, not refused.
- **FR-012**: Planning guidance MUST tell agents to write only the `Budget recommended:` line, never
  `Budget:` or `Deadline:`, which are the human's choices.
- **FR-013**: An item with none of these lines MUST behave exactly as before this feature: same
  limits, same mode, same audit rows.
- **FR-014**: The new lines MUST keep the roadmap valid for `spec status` (no new error or warning).

### Key Entities

- **Item budget choice**: the item's optional `Budget:` (dollars per attempt) and `Deadline:`
  (minutes per attempt), from its Notes; and an optional `Budget recommended:` with reasons.
- **Target budget limits**: the target's optional maximum spend cap and maximum deadline per
  attempt; without them, the defaults are the maximums.
- **Run budget record**: the values the run uses, their source, the target's maximums, the
  recommendation and whether it matched; fixed at run start.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: For an item with its own lines, 100% of its build attempts run with the item's spend
  cap and deadline, and the audit confirms it.
- **SC-002**: For an item without lines, runs are indistinguishable from runs before this feature
  (limits, mode text, audit rows).
- **SC-003**: No item can run an attempt with more than its target's maximum spend cap or deadline;
  every such attempt to configure it is refused before any worker starts.
- **SC-004**: When an attempt runs out of time or money and the diagnosis recommends more budget,
  the human can act on it by changing one line of the item's entry, without editing the target's
  profile, in under a minute.
- **SC-005**: A budget recommendation is returned in under 10 seconds from local run history and
  never exceeds the target's maximums.

## Assumptions

- The spend cap and deadline are **per build attempt**, as today; a per-run total is shown, not
  enforced separately.
- The default spend cap stays forge.env's `FORGE_SPEND_CAP_USD`; the default deadline stays the
  toolchain's budget or the target's `FORGE_WORKER_DEADLINE_S`.
- The smallest valid deadline is the worker's stop margin (2 minutes) plus 5 minutes; the smallest
  valid budget is more than $0.
- "Headroom" in a recommendation is 25% above the highest passing attempt, rounded up to a whole
  minute and to $0.25, and capped at the maximum.
- The item's budget applies to build attempts only; the reference build, the test author and
  reviewers keep their own limits (as part 1 did for the model).
- A target's maximums are set by its owner in the profile, as other limits are; changing them is
  not part of planning.

## Out of Scope

- The token cap (`FORGE_TOKEN_CAP`) per item; it stays as configured.
- A separately enforced per-run total spend.
- Changing the retry limit per item.
- Budgets for the reference build, the test author or reviewers.
- The remaining 059 choices (slicing, reference and tests auto or manual, security level, change
  type).
