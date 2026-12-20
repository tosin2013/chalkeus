# Feature Specification: Automatic reference change

**Feature Branch**: `057-auto-reference`
**Created**: 2026-12-17
**Status**: Draft
**Input**: Roadmap item 057 — Automatic reference change: forge writes the reference when an item
needs one (`.specify/memory/roadmap.md` "### 057").

## Context

041 proves an item's hidden tests against a **reference change**: a correct implementation of the
item or slice, kept in the private companion and staged only to the grader. Today a person writes
it (or the planner, or it comes from a branch). In documcp 007 that was among the costliest manual
steps: US1's reference needed two fixes, US2's took its own session, and US3's took a separate
session that could not commit, a pasted handoff report, a second session opening companion PR #33,
and an owner review of three design choices made by guessing what unseen hidden tests check. Only
that review needed the owner's judgement; the rest was carrying text between sessions.

A reference is what a build worker produces anyway. Forge can produce it the same way, provided it
is never judged by the hidden tests it will later prove (that would prove the tests against code
built to pass them).

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Forge writes the missing reference and offers it for review (Priority: P1)

An owner has an item (or slice) with hidden tests merged in the companion but no reference. They
ask forge for a reference. Forge builds one in the same sandbox a worker uses, from the item's
spec, plan and tasks, with a model other than the workers' first model; checks it with the
project's own tests only; and opens it on the companion as a pull request. The owner reviews and
merges it, then runs `author prove` as today.

**Why this priority**: it removes the handoffs that made up most of the reference work in documcp
007 (a separate session, a pasted report, a second session opening the PR).

**Independent Test**: on a test target (not the fixture, which has no companion), an item with hidden tests and no reference gets a
reference pull request on the companion without a person writing code, and `author prove` then
passes against it.

**Acceptance Scenarios**:

1. **Given** an item with hidden tests, no reference and no `reference: none`, **When** the owner
   asks forge for a reference, **Then** a sandboxed reference Job builds one, the project's own
   tests pass on it, and a reference pull request is opened on the companion naming the model, the
   item's spec hash and the checks it passed.
2. **Given** that pull request merged, **When** the owner runs `author prove`, **Then** the proof
   runs against it exactly as against a hand-written reference.
3. **Given** an item that already has a reference, or is marked `reference: none`, **When** the
   owner asks for a reference, **Then** forge refuses with a code saying why and starts nothing
   (replacing an existing reference needs an explicit flag).

---

### User Story 2 - The reference never sees, and is never judged by, the hidden tests (Priority: P1)

The reference must stay an independent witness: built from the spec alone, and kept away from
the workers.

**Why this priority**: without it the proof is circular and the hidden tests' guarantee (C-14)
is lost; this is a safety property, not a convenience.

**Independent Test**: inspect what the reference Job receives and what grades it; inspect what a
later worker attempt receives.

**Acceptance Scenarios**:

1. **Given** a reference Job, **When** it is staged, **Then** no hidden test file, test name,
   acceptance map or companion content reaches it (the same check as for a worker).
2. **Given** a reference Job's result, **When** it is graded, **Then** only the project's own
   checks run (allowed paths, build, the project's tests, earlier slices' tests), never the hidden
   tests.
3. **Given** a merged reference, **When** a worker attempt for that item is staged, **Then** the
   reference does not reach the worker (the existing reference-absence check).

---

### User Story 3 - A reference that can't be built warns early (Priority: P2)

When no reference passing the project's own tests can be built, the item's spec, plan or tasks
probably aren't buildable yet. Forge says so before any graded worker attempt is spent.

**Why this priority**: documcp 007 US1 learned this only after two failed worker attempts and a
planning change.

**Independent Test**: on a test target, an item whose tasks contradict its spec produces no
reference pull request and a message pointing at the spec and plan.

**Acceptance Scenarios**:

1. **Given** a reference Job whose result fails the project's own checks, **When** it ends,
   **Then** no pull request is opened and forge reports `REFERENCE_NOT_BUILT` with the failed
   check names and the visible test output (as 051 gives a worker), saying the spec or plan may not
   be buildable yet.
2. **Given** that failure, **When** the owner asks again, **Then** one more Job may run only on
   the owner's confirmation (no automatic retries beyond one).

---

### User Story 4 - Automatic drafting asks for a reference when one is needed (Priority: P3)

With automatic drafting on (024's `author watch`), forge starts a reference Job by itself for an
item that needs one, so the reference is ready when the hidden tests are.

**Why this priority**: removes the last manual trigger; depends on Stories 1–3 working by hand.

**Independent Test**: with automatic drafting on, a newly ready item above the size threshold gets
both a hidden-tests pull request and a reference pull request without a command.

**Acceptance Scenarios**:

1. **Given** automatic drafting on and an item that needs a reference, **When** the watcher sees
   it, **Then** it starts one reference Job (at most one per item and spec hash).
2. **Given** an item below the size threshold, **When** the watcher sees it, **Then** it starts
   no reference Job and `doctor` shows why.

### Edge Cases

- **Only one model configured**, or the reference model equals the workers' first model: forge
  refuses (`REFERENCE_MODEL_SAME`) and names the setting to change.
- **The item's spec changed** after the reference was built: the reference pull request records
  the spec hash; `author prove` and readiness treat a reference for an older spec as missing.
- **A sliced item:** the reference for slice N is built on the base with slices before N merged,
  and must keep their tests passing (G8), like a worker.
- **The Job hits its deadline, spend or token cap:** no pull request; the cap is reported like a
  worker's.
- **The base's own tests already fail:** forge refuses (`REFERENCE_BASE_FAILS`), as a run's
  baseline would.
- **The reference pull request is closed unmerged:** nothing changes; the item still needs a
  reference and the owner may write one by hand or ask again.
- **Private targets:** free or contributor models are refused for the reference model, as for any
  role on a private target.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: Forge MUST offer an owner command that builds a reference for one item or slice of
  a target, and refuse with a distinct code when the item already has a reference, is marked
  `reference: none`, has no hidden tests merged on the companion (tests still in an open draft
  pull request are refused with the same code: the build records the hidden tests' paths for
  P11 and R01 from the companion's default branch, so it can't run before they are there; PR
  review, 2026-12-17), is on a Git host other than GitHub (`REFERENCE_HOST_UNSUPPORTED`, refused
  before any build), or fails readiness.
- **FR-002**: The reference MUST be built in a sandboxed Job with the same isolation as a build
  worker (no SCM credential, egress only to the model host and declared registries, its own caps
  and deadline) and the same inputs a worker gets (spec, plan, tasks, base).
- **FR-003**: The reference Job MUST use a reference model that differs from the workers' first
  model: a per-target setting, else the next model of the target's model list (052); with none
  available, forge MUST refuse.
- **FR-004**: No hidden test, test name, acceptance map, companion file or earlier reference MUST
  reach the reference Job; forge MUST check this before the Job starts, as it does for workers.
- **FR-005**: The reference Job's result MUST be graded only by the project's own checks (allowed
  paths, build and lint, the project's tests, earlier slices' tests), never by the item's hidden
  tests.
- **FR-006**: When it passes, forge MUST open a pull request on the private companion adding the
  reference at the item's reference path, naming the model, the spec hash, the base commit and the
  checks passed; forge MUST NOT merge it.
- **FR-007**: When it fails, forge MUST open no pull request and report `REFERENCE_NOT_BUILT`
  with the failed check names and visible test output only, plus the hint that the spec or plan
  may not be buildable yet.
- **FR-008**: Forge MUST NOT retry a reference Job on its own more than once per item and spec
  hash; any further Job needs the owner's command.
- **FR-009**: The reference's content MUST stay private: it is kept in the companion pull request
  only; evidence and terminal output record its hash, size, model and result, never its diff.
- **FR-010**: Worker attempts MUST continue to never receive the reference (P11r), whether it was
  written by forge or by hand.
- **FR-011**: A per-target size threshold MUST decide when an item needs a reference, with a
  default; `doctor` MUST show the threshold and, for each prepared item, whether it needs one.
- **FR-012**: With automatic drafting on, the watcher MUST start a reference Job for an item that
  needs one, at most once per item and spec hash.
- **FR-013**: The new command MUST be classified in the command audit as one the harness asks
  before running (it spends model budget and opens a pull request).
- **FR-014**: The reference Job's cost, tokens and duration MUST be recorded so 055 can compare
  them with the manual reference work they replace.

### Key Entities

- **Reference Job**: one sandboxed build of a reference for an item or slice; has a model, caps,
  base commit, spec hash, result (passed, not built, capped, refused) and cost.
- **Reference pull request**: a companion pull request adding one reference; records model, spec
  hash, base commit and checks passed; merged only by a person.
- **Reference need**: per item, whether a reference is needed (hidden tests present, no reference,
  not `reference: none`, above the threshold) and why.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Getting a reference for an item takes the owner at most two interactions (ask for
  it, review and merge the pull request), down from seven hand-offs for documcp 007 US3.
- **SC-002**: In 100% of reference Jobs, no hidden test content reaches the Job and the hidden
  tests take no part in grading it (checked on every Job, not sampled).
- **SC-003**: On a test target, a forge-written reference lets `author prove` pass for an item
  whose hidden tests are correct, on the first proof.
- **SC-004**: An item whose plan cannot satisfy its spec is reported before any graded worker
  attempt is spent.
- **SC-005**: A reference costs no more than one worker attempt's caps.

## Assumptions

- The reference is built from the same inputs as a worker and never reads the hidden tests, but it
  runs only once they are merged: the isolation checks need their paths. Building while the tests
  are still a draft (reading the draft PR's file list as the inventory) is a possible follow-up.
- Default size threshold: an item or slice with 5 or more tasks needs a reference; smaller ones may
  still ask for one by command. The owner can change it per target.
- The reference Job's caps default to one worker attempt's caps for the target.
- Opening the companion pull request reuses the publisher path the test author already uses.
- Whether forge-written references pay for themselves is measured by 055, not assumed here.

## Out of Scope

- The reference deciding what the hidden tests assert; the test author never sees it.
- Using a worker attempt as the reference after the fact (it was graded by the hidden tests).
- More than one automatic retry of a reference Job.
- References for items without hidden tests.
- Judging the reference by the project's CI; that comes with 056 when the target opts in.
