# Quickstart: validating the roadmap-release loop (058)

Validation scenarios for after implementation. They map to the roadmap's acceptance (a)–(l).
Unit tests cover each decision with fakes; scenarios 2–9 also run as one integration test on kind
with Calico (025), a fixture target, `fakegh` and the fixture worker (no model spend).

## Prerequisites

- `./chalkeus forge up` done; a fixture target profile with `FORGE_LOOP=on`,
  `FORGE_LOOP_WINDOW=always`, the approvers list containing the test approver, and the publisher
  identity configured as today.
- Unit and docs checks: `go vet ./... && go test ./...`.

## Scenarios

1. **Off is unchanged (k):** with `FORGE_LOOP=off`, merge a planning change: nothing starts until
   the issue is labelled, as today. Existing step-mode tests pass unchanged.
2. **Release by planning merge (a):** an approver merges a planning PR preparing items A and B →
   `release: #N merged by <approver> released A, B`; A starts with no label and no mode question;
   A's run.json has a `release` block; `audit` passes AU16.
3. **Not by an approver (b):** the same merge by a non-approver or the publisher →
   `RELEASE_NOT_BY_APPROVER`; nothing starts.
4. **Not prepared (c):** an item missing tasks or with an open question → skipped with its
   readiness reason.
5. **Dependency and batch (d, e):** B depends on A; after A's PR merges, A goes to
   `awaiting-status-batch`; one status PR proposes A (and any other merged item); B starts only
   after an approver merges it. A status PR merged by the publisher is refused.
6. **Window and cap (f):** a window excluding now → `OUTSIDE_RUN_WINDOW` with the next opening;
   `FORGE_LOOP_MAX_ITEMS=1` → a second item waits with `WINDOW_ITEM_CAP` until the next window.
7. **Budget (g):** with 009's check replaced by a double that says "used up" →
   `PERIOD_BUDGET_EXHAUSTED`.
8. **Issues (h, i):** threshold 2, three open issues outside the roadmap (one mentioned only as
   lowercase `issue #N`, one with a back-pointer) → `UNLINKED_ISSUES_OVER_THRESHOLD` naming all
   three; one planning PR links two with `Issue #N` and records one under Scope (out) → count 0,
   the loop resumes. An unreadable or truncated list → `ISSUE_LIST_UNAVAILABLE`.
9. **Per-run and high risk:** an item with `Risk: high` and no `Approval:` line released beside an
   `Approval: release` one → a comment asks for `/approve mode`; the release item starts; the
   high-risk one starts after an approver's `/approve mode`, with `--mode-comment` in its evidence.
9a. **High risk by release, with review:** mark the high-risk item `Approval: release`, with
   `FORGE_REVIEWERS=bot:<fake>` → it starts without a question; its draft PR gets the review request
   and trigger comment; it waits `REVIEW_PENDING`; a `CHANGES_REQUESTED` review →
   `REVIEW_CHANGES_REQUESTED`; an approving review on the graded head → it joins the status batch.
   With no `FORGE_REVIEWERS` → refused at release with `REVIEW_NOT_CONFIGURED`.
9b. **Recommendation:** an entry recommending `per-run` with `Approval: release` merged → the run's
   `release` block records `matched: false`; nothing else changes.
9c. **Switching:** turn the loop off with one run going and one at `awaiting-status-batch` → the
   first finishes, the second opens its own status PR; turn it on again → the first pass lists the
   released, unstarted items and starts nothing.
10. **Restart (j):** kill `step` between items and start it again → no second run, no second PR.
11. **Pause and adopt:** `step pause` → nothing new starts, logged with who; `step resume` → the
    next item starts. Items prepared before the loop was switched on show `NOT_RELEASED` until
    `step adopt --item NNN`.
12. **Audit (l):** every loop-started run passes the audit; removing a run's `release` block makes
    AU16 fail; P01–P11r unchanged (no worker or publisher gains a credential).

## Live check (after the fixture)

On documcp, with 055's baseline recorded: switch the loop on with a night window, merge one
planning PR preparing two items, and log the owner's interactions until both draft PRs exist and
the batched status PR merges (055 re-run, SC-001, SC-006).
