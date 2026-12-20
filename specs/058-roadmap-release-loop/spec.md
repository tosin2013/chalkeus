# Feature Specification: Roadmap-release loop

**Feature Branch**: `058-roadmap-release-loop`
**Created**: 2026-12-20
**Status**: Draft
**Input**: Roadmap item 058 — Roadmap-release loop: the planning merge releases items, and a
scheduled loop builds them (`.specify/memory/roadmap.md` "### 058", roadmap 2.0.0, C-12 amended
2026-12-20).

## Context

Today the owner and the controller plan and spec every item together and merge that planning
change, and then release each item again by hand: an approver adds the `chalkeus:proposed` label,
answers the mode question, and later merges a separate status change for each item. With a single
harness, that per-item release is the bottleneck: the owner cannot walk away and trust that what
was planned and specced gets built.

The C-12 amendment (2026-12-20) makes the human's merge of the planning change the release. This
feature adds the loop that acts on it: on the owner's laptop, it notices the merged planning
change and builds the released, ready items one after another in dependency order, inside the
owner's run window and budget, until a blocker stops it, and says why it stopped. It never plans,
approves or merges. Humans still merge every item's pull request and approve every status change,
now batched.

055 (the delivery experiment) measures today's step mode as its baseline. Under the owner's
option C this feature is specified now and built when 055 reports, unless the owner lifts the wait;
055's Chalkeus tasks are then re-run with the loop.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Merging the planning change starts the build (Priority: P1)

The owner has the loop switched on for a target. They merge a planning change that leaves two
items prepared. On its next poll the loop lists both as released, picks the first that is ready,
and starts its run: no label, and for a low-risk item no mode question. The run ends in a draft
pull request as today; the owner reviews and merges it.

**Why this priority**: this is the whole point: the planning merge replaces the per-item release,
so the owner's work ends at planning and review.

**Independent Test**: on a fixture target with a fake GitHub and a stub model, merge a planning
change (by a listed approver) that prepares two items; the loop starts the first ready item with no
label and no mode approval, and its evidence records the merge commit and who merged it.

**Acceptance Scenarios**:

1. **Given** the loop is on and a listed approver merges a planning change that leaves items A and
   B prepared, **When** the loop next polls, **Then** it lists A and B as released and starts the
   first ready one in roadmap order, with no `chalkeus:proposed` label and no `/approve mode`, and
   the run's evidence records the release merge commit and the merger.
2. **Given** a planning change merged by an account that is not a listed approver, or by the
   publisher identity, **When** the loop polls, **Then** it releases nothing and records
   `RELEASE_NOT_BY_APPROVER`.
3. **Given** an item whose spec or task list is missing, or that still has an open question,
   **When** the loop considers it, **Then** it does not start it and lists it with its readiness
   reason.
4. **Given** the loop is off for the target, **When** a planning change merges, **Then** nothing
   starts: an item starts only after its per-item release, exactly as today.
5. **Given** a planning merge releases a `per-run` item H (for example high-risk) and an
   independent `release` item L, **When** the loop polls, **Then** it posts H's mode question at
   once, starts L, and records `AWAITING_MODE_APPROVAL` for H; after a listed approver answers
   `/approve mode` for H, H starts at the next opportunity inside the window.
6. **Given** the owner, about to walk away, marks high-risk item H `Approval: release` in a planning
   change, **When** that change merges, **Then** H starts without a mode question; when its draft
   pull request opens, the publisher requests a review from the target's reviewer, and H is not
   proposed in a status change until that review completes without requested changes
   (`REVIEW_PENDING` until then).
7. **Given** planning recommended `per-run` for an item and the owner merged `release`, **When** the
   item runs, **Then** it starts by release and its evidence records that the merged line differed
   from the recommendation.

---

### User Story 2 - Dependency order and one batched status change (Priority: P1)

Item B depends on item A. The loop builds A; the owner merges A's pull request. Instead of a
status change per item, the loop collects every merged item whose reconcile checks pass into one
status pull request. Once a listed approver merges it, A is `verified` and B becomes ready.

**Why this priority**: without it the loop either stops after the first item or breaks the rule
that every unblock passes through an approved status change (C-12).

**Independent Test**: on the fixture, with B depending on A, the loop builds A, waits while A is
unverified, proposes A (and any other merged item) in one status pull request, and starts B only
after that pull request is merged by an approver.

**Acceptance Scenarios**:

1. **Given** B depends on A and A is not `verified`, **When** the loop picks the next item,
   **Then** it does not start B and lists it as waiting on A.
2. **Given** two items whose pull requests were merged and whose reconcile checks pass, **When**
   the loop prepares status changes, **Then** it opens one status pull request proposing both.
3. **Given** a status pull request merged by the publisher or by a non-approver, **When** the loop
   reads it, **Then** the change is refused as today and nothing is unblocked.
4. **Given** the batched status pull request is merged by a listed approver, **When** the loop next
   polls, **Then** the items it proposed are `verified` and items that depended only on them become
   ready.

---

### User Story 3 - The loop stops for blockers and says why (Priority: P1)

Before starting each item the loop checks for blockers. Some stop the whole loop (too many open
issues outside the roadmap, the budget, a failed `doctor`, an issue list it cannot read); others
only skip one item (not ready, hidden tests unproven, retries used up, work sent back to planning,
a crashed run). Each stop or skip is recorded with a reason code and shown to the owner.

**Why this priority**: an unattended loop is only safe if it fails closed and explains itself
(constitution II).

**Independent Test**: on the fixture, with a threshold of 2 and three open issues outside the
roadmap on the fake GitHub, the loop starts nothing, records `UNLINKED_ISSUES_OVER_THRESHOLD`
naming the three issues, and resumes after one planning pull request links two of them and records
the third as out of scope.

**Acceptance Scenarios**:

1. **Given** more open issues outside the roadmap than the threshold, **When** the loop is about to
   start an item, **Then** it starts nothing, records `UNLINKED_ISSUES_OVER_THRESHOLD`, and posts
   the count and the issue numbers on the target.
2. **Given** an issue mentioned only as lowercase `issue #N`, a bare `#N` or a back-pointer such as
   "Tracked in roadmap item NNN", **When** the loop counts, **Then** that issue still counts as
   outside the roadmap.
3. **Given** a planning pull request that links two of the counted issues with `Issue #N` and
   records the third under an item's Scope (out), **When** it merges and the loop re-counts,
   **Then** the count is 0 and the loop resumes.
4. **Given** the issue list cannot be read, or may be incomplete, **When** the loop checks,
   **Then** it starts nothing and records `ISSUE_LIST_UNAVAILABLE`.
5. **Given** the period budget is used up (009's check, or a stand-in until 009 is built),
   **When** the loop is about to start an item, **Then** it starts nothing and records
   `PERIOD_BUDGET_EXHAUSTED`.
6. **Given** an item whose hidden tests are missing or unproven, **When** the loop considers it,
   **Then** it skips that item with `HIDDEN_TESTS_UNVERIFIED` and goes on to the next independent
   ready item.

---

### User Story 4 - Run windows (Priority: P2)

The owner sets when the loop may start items for a target, for example weeknights in their time
zone, so model spend happens when they choose. Outside the window the loop starts nothing new; a run
already going finishes under its own deadline. A target on a self-hosted model may use an
always-on window.

**Why this priority**: it bounds spend and keeps the laptop's work predictable, but the loop is
useful without it (an always-on window).

**Independent Test**: on the fixture, with a window that excludes "now", the loop starts nothing
and records `OUTSIDE_RUN_WINDOW`; moving the window to include "now" starts the next item; an
always-on window starts items whenever they are ready.

**Acceptance Scenarios**:

1. **Given** the current time is outside the target's run window, **When** an item is ready,
   **Then** the loop starts nothing and records `OUTSIDE_RUN_WINDOW` with the next window start.
2. **Given** a run is in progress when the window ends, **When** the window closes, **Then** the
   run finishes under its own deadline and no new item starts.
3. **Given** the laptop slept through part of a window, **When** it wakes inside the window,
   **Then** the loop carries on; when it wakes outside it, the loop waits.

---

### User Story 5 - Pause, resume and audit (Priority: P2)

The owner can pause and resume the loop from the terminal or on GitHub; each pause and resume is
recorded with who did it. Every loop-started run records why it counted as released, the window,
the budget state and the issue count at its start, and the audit refuses a loop-started run that
lacks a release merge by an approver.

**Why this priority**: the owner must be able to stop an unattended loop at once, and evidence
must show the loop never started work on its own authority.

**Independent Test**: pause the loop on the fixture; it starts nothing and records who paused it;
resume it; the next item starts; the audit passes for the run and fails for a doctored run whose
release record is removed.

**Acceptance Scenarios**:

1. **Given** the loop is running, **When** a listed approver pauses it (terminal or GitHub),
   **Then** it starts no new item, records who paused it and when, and an item already running
   finishes.
2. **Given** a paused loop, **When** a listed approver resumes it, **Then** the next ready item
   starts at the next poll inside the window.
3. **Given** a pause or resume from an account that is not a listed approver, **When** the loop
   reads it, **Then** it ignores it and records the refusal.
4. **Given** a loop-started run, **When** the audit runs, **Then** it requires the recorded release
   merge commit and an approver as merger, and fails when either is missing.
5. **Given** the loop process is stopped between items and started again, **When** it resumes,
   **Then** it neither starts a second run of an item nor opens a second pull request.

---

### Edge Cases

- A planning merge prepares an item whose dependency is not yet `verified`: the item is released
  but waits; it is never started early.
- Two planning merges land between polls: the loop handles both, in merge order, and records each
  release merge.
- A planning change is reverted after the loop started an item: the running item finishes (its
  release was valid when it started); the loop starts nothing more for items the revert removed.
- An item is released and then its spec changes in a later planning merge: the later merge is its
  release record from then on; a run already started keeps the spec it started from.
- The loop reaches the end of the ready items: it idles and polls; it does not search for other
  work (no TODOs, gaps or unlinked issues, 028).
- `doctor` fails between items (for example the cluster is down): the loop pauses with the failed
  check's reason and resumes on the next poll that passes.
- An item's run is sent back to planning (033) or crashes (042): that item is skipped with the
  reason and its dependents wait; independent ready items continue.
- The owner switches the loop on while items are already prepared on the default branch: those
  items are not treated as released until the owner releases them (FR-016).
- An item's draft pull request waits for review or rework (045): independent items continue; its
  dependents wait because it is not `verified`.

## Requirements *(mandatory)*

### Functional Requirements

**Release**

- **FR-001**: The loop MUST be off by default for every target and switched on per target by the
  owner, once. While it is off, every behaviour stays as today, including the per-item
  `chalkeus:proposed` release, the mode question and the per-item status change. Day-to-day
  switching between per-run and release approval happens per item in planning (FR-006), and the
  whole loop is paused and resumed with a command or comment (FR-017), not by editing settings.
- **FR-002**: With the loop on, an item MUST count as released only when a merge to the default
  branch, made by a listed approver and not by the publisher identity, leaves it on the default
  branch, prepared (spec and task list present, no open question) and in a status that allows
  work. A merge by anyone else releases nothing and records `RELEASE_NOT_BY_APPROVER`.
- **FR-003**: The loop MUST poll the default branch for new merges that change the roadmap or an
  item's spec folder and re-read readiness when one lands. Readiness comes only from `spec status`
  and forge's existing ready gate (C-01, C-02); the loop adds no readiness rule of its own.
- **FR-004**: The loop MUST NOT write or change specs, tasks or the roadmap, file, close or label
  issues, approve any step, or merge any pull request.

**Order and runs**

- **FR-005**: The loop MUST start one item at a time: the first released, ready item in roadmap
  order whose dependencies are `verified`. Items with unverified dependencies wait.
- **FR-006**: Each released item MUST carry an approval choice in its roadmap entry: a
  `- **Approval:** release` or `- **Approval:** per-run` line (owner, 2026-12-20). An item marked
  `release` MUST start under the run mode the owner set once for the target (spend cap, deadline,
  retry limit), with no per-item mode question; the release merge is its approval
  (constitution 2.0.0, V). An item marked `per-run`, or with no approval line, MUST need one
  `/approve mode` from a listed approver before its run starts. Switching an item between the two
  is an edit to that line in a planning change; no environment variable or profile edit is needed.
- **FR-006a**: An item's risk MUST be declared in planning, in its roadmap entry (a `Risk: high`
  line); an item with no risk line is not high-risk; medium is treated as low. Forge MUST NOT rate
  risk itself. A high-risk item is `per-run` unless a human marked that specific item `release`.
- **FR-006b**: When a planning merge releases a `per-run` item, the loop MUST post its mode
  question at once (on GitHub and in the terminal, as step mode does), so the owner can answer
  before the loop reaches it. While it waits, the loop MUST go on with other ready, independent
  items; only that item and its dependents wait, and the loop records `AWAITING_MODE_APPROVAL` for
  them. One approval covers that item's run within its bounds; retries still need their own
  approval (FR-007).
- **FR-006c**: Planning (`/speckit-plan` or `/speckit-tasks`) MAY write a recommendation for the
  approval line with its reasons, drawn from checkable facts: readiness, hidden tests proven, the
  declared risk, the size of the task list, open dependencies. The recommendation MUST be marked as
  a recommendation in the entry and MUST NOT count as approval: only the line the human merges
  decides. Forge MUST record whether the merged line matched the recommendation.
- **FR-006d**: An item MAY carry `- **Review:** required`; a high-risk item marked `release` MUST be
  treated as `Review: required` whatever its line says. For such an item, when the draft pull
  request opens, the publisher MUST request a review from the reviewers the target names (a GitHub
  user or team, a review app such as CodeRabbit or GitHub Copilot code review, or Chalkeus's own
  reviewer from 044's review skill), each with a pass rule (an approving review, or a finished
  review with no open findings), and MUST label the pull request as waiting for review. The item
  MUST NOT be proposed in a status change until every listed reviewer's rule passes on the graded
  head. A high-risk item released this way MUST have at least one reviewer that approves or
  Chalkeus's reviewer; comment-only bots alone are refused (`REVIEW_TOO_WEAK`). Until then the item waits with `REVIEW_PENDING`; requested changes give
  `REVIEW_CHANGES_REQUESTED` and the owner decides (a rework under 045, a new run, or closing it).
  Independent items go on. A target that requires reviews but names no reviewer, or a host whose
  review requests forge can't make, MUST refuse to release such items (`REVIEW_NOT_CONFIGURED`,
  `REVIEW_HOST_UNSUPPORTED`). The reviewer sees only the public draft pull request, never hidden
  tests or the reference.
- **FR-007**: Each run MUST end as today: a draft pull request that a human merges (C-04). Retries
  still need a human's approval; the loop does not answer the retry question.
- **FR-008**: Stopping and restarting the loop process MUST NOT start a second run of an item or
  open a second pull request (040's one run per item).

**Status changes**

- **FR-009**: After item pull requests are merged and reconcile's checks pass, the loop MUST
  propose the `verified` change for all such items in one status pull request, which only a listed
  approver may merge; a merge by the publisher or a non-approver is refused as today. An item whose
  spec lists acceptance checks still needs its `/approve acceptance` before it is proposed.
- **FR-010**: A dependent item MUST become ready only through the approved status change of its
  dependency: it waits until a listed approver merges the batched status pull request that records
  its dependency `verified` (C-12 as written; owner, 2026-12-20). Starting a dependent once its
  dependency's pull request merged and passed reconcile, with the status recorded later, is out of
  scope; it would need its own roadmap decision.

**Blockers**

- **FR-011**: Before each item the loop MUST check for blockers. Loop-wide blockers pause the whole
  loop: the unlinked-issue threshold, the period budget, a failed `doctor`, and an issue list it
  cannot read or that may be incomplete. Item-level blockers skip only that item and its
  dependents: not ready, hidden tests missing or unproven (`HIDDEN_TESTS_UNVERIFIED`), retries used
  up, work sent back to planning (033), and a crashed run awaiting a human (042). Every pause and
  skip records a reason code and is shown to the owner.
- **FR-012**: The loop MUST count the target's open issues outside the roadmap with the rule of the
  spec-status issues skill: an issue is linked only when an item names it with capital-I `Issue #N`,
  and recorded out of scope only when an item's Scope (out) records `Issue #N`; lowercase mentions,
  back-pointers and bare `#N` do not count. Above the owner's threshold it MUST pause with
  `UNLINKED_ISSUES_OVER_THRESHOLD` and post the count and the issue numbers on the target. The
  threshold is a count of open issues, default 0 (as 044's onboarding hard stop), which the owner
  may raise per target. Pull requests and Chalkeus's own issues (mirror issues and
  `chalkeus-finding` issues) are not counted (owner, 2026-12-20).
- **FR-013**: When the issue list cannot be read or may be incomplete, the loop MUST start nothing
  and record `ISSUE_LIST_UNAVAILABLE` (fail closed). After a planning merge that links or records
  the counted issues, the loop MUST re-count and resume when the count is within the threshold.
- **FR-014**: Until 009 (period budget) is built, the loop MUST be bounded by the run window, the
  standing approval's spend cap and deadline, the per-attempt caps, and a maximum number of items
  started per window that the owner sets. Once 009 is built, its period budget MUST be checked
  before each item, and the loop pauses with `PERIOD_BUDGET_EXHAUSTED` when the budget is used or
  cannot be evaluated.

**Run windows**

- **FR-015**: Each target with the loop on MUST have a run window (days and hours in a named time
  zone, or always on). Outside it the loop starts nothing and records `OUTSIDE_RUN_WINDOW` with the
  next start; a run in progress finishes under its own deadline. A loop switched on without a
  window does not start (no silent default).

**Switching on and control**

- **FR-016**: Items already prepared on the default branch when the loop is switched on MUST NOT be
  treated as released until the owner releases them, either through a later planning merge that
  touches them or through a one-time adoption command run by a listed approver and recorded with
  who ran it.
- **FR-017**: A listed approver MUST be able to pause and resume the loop from the terminal and on
  GitHub; each pause and resume is recorded with who did it and when. Requests from anyone else are
  ignored and recorded.

**Evidence and audit**

- **FR-018**: Each loop-started run MUST record why the item counted as released (the merge commit
  and the merger), the run window, the budget state and the unlinked-issue count at its start. Each
  pause and skip MUST record its reason code. Evidence never includes secrets, hidden test content
  or model host details.
- **FR-019**: The audit MUST fail a loop-started run that lacks a recorded release merge by a listed
  approver. Loop-started runs keep every existing isolation and audit check; no worker or publisher
  gains a credential.
- **FR-021**: Switching MUST be safe for work in progress. Pausing the loop or turning it off lets
  a run already started finish under the approval it recorded, and starts nothing new by release.
  Finished runs waiting for a batched status change fall back to their own status pull request when
  the loop is off. Items released but not started wait for the per-run route. When the loop is
  turned on again, earlier release records stay valid, and the loop lists them before it starts
  anything, so nothing runs that the owner has forgotten about.
- **FR-020**: The docs (`docs/github-loop.md`, `docs/operator-guide.md`, and the README's "What
  stays yours" list) MUST describe the loop, its settings, its reason codes and what still needs a
  human.

### Key Entities

- **Release**: the fact that a merge to the default branch released an item: the merge commit, the
  merger, the time, and the items it released.
- **Loop state (per target)**: on or off, running or paused (with who and when), the last default
  branch commit seen, the items released and waiting, and the item running.
- **Risk**: an item's declared risk from its roadmap entry (`Risk: high`, or none).
- **Approval choice**: an item's `Approval: release | per-run` line as merged, the planning
  recommendation and its reasons, whether they matched, and for a `per-run` item its mode
  approval: who approved and when.
- **Code review**: for an item that requires one, the reviewer requested, the request time, and
  the completed review (reviewer, head commit, outcome).
- **Run window**: the days and hours in a named time zone, or always on, during which the loop may
  start items; plus the maximum items started per window until 009.
- **Blocker**: a reason the loop paused (loop-wide) or skipped an item (item-level), with its code
  and the facts behind it (for example the unlinked issues' numbers).
- **Batched status change**: one status pull request proposing `verified` for every merged item
  whose reconcile checks pass, and its merge by an approver.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: After merging one planning change that prepares N ready, independent items of which
  P are marked `per-run`, the owner's interactions until their draft pull requests exist are P (one
  mode answer per `per-run` item, no labels), against 2N today (a label and a mode answer per
  item). With every item marked `release`, it is zero.
- **SC-002**: For those N items, status changes take one approval instead of N.
- **SC-003**: In every acceptance case where a blocker stands, the loop starts no item; each stop
  is recorded with its reason code (100% of cases (a)–(l) in the roadmap's acceptance list).
- **SC-004**: Every loop-started run passes the audit, and no run starts without a recorded release
  merge by a listed approver (0 exceptions).
- **SC-005**: With the loop off, existing step-mode and GitHub-loop tests pass unchanged.
- **SC-006**: In 055's re-run with the loop, the owner's interactions per Chalkeus task are lower
  than the step-mode baseline, with every remaining interaction being a decision only a human
  should make (review, merge, approve).

## Assumptions

- **Blocker classes** are as FR-011 lists them (from the roadmap's scope); open question 3 is
  answered that way unless the owner changes it.
- **Batched status pull request** is a separate pull request, as forge's status change is today,
  not lines in the owner's next planning pull request (open question 5).
- **Run-window settings** are per target, off until set; a window has days, hours and a named time
  zone, or the value "always"; a running item finishes when the window ends (open question 6).
- **Work sent back to planning (033)** skips that item and its dependents; the loop carries on
  with independent items (open question 7).
- **A crashed run (042)** waits for a human's retry approval; the loop does not resume it on its
  own (open question 8).
- **A draft pull request awaiting review or rework (045)** does not stop independent items (open
  question 9).
- **Lessons (047)**: pauses and skips are recorded as evidence; they don't feed 047 and no lesson
  pauses the loop in this version (open question 10).
- **The per-item `chalkeus:proposed` release** stays for targets with the loop off (open
  question 11).
- **Items already on main at switch-on** need the owner's release (FR-016; open question 12).
- **Before 009**: a per-window item cap set by the owner stands in for the period budget (open
  question 14); the owner may still decide 009 must land before the loop runs more than one item.
- The loop runs only while the laptop is awake; it is the existing step-mode manager and GitHub
  watcher extended, not a new background service. Cluster mode (011) and signed webhooks (010) are
  out of scope.
- Hidden tests are reviewed and merged during planning; the loop never waits on a hidden-tests pull
  request after release, and never drafts or changes tests itself.
- Acceptance runs on kind with Calico in CI, a fixture target with a fake GitHub, and a stub model,
  so no model spend.

## Dependencies

- 021 (step mode, verified) and 004 (GitHub loop and its watcher, verified).
- 009 (period budget, planned): phased in when built (FR-014).
- 044 (onboarding audit, planned): shares the issue link rule; 058 carries its own small issue count
  and reuses 044's if 044 lands first.
- 055 (delivery experiment): this feature is built after 055 reports unless the owner lifts the
  wait (option C).
