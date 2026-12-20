# Contract: CLI and GitHub surface (058)

All commands are subcommands of existing ones. `step` and `run` are already `ClassAsk` in the
command audit (027), so the harness asks the human before each; no new class is needed.

## `./chalkeus forge step --target <t>` (existing; loop on)

With `FORGE_LOOP=on` the start banner adds one line:

```text
step: target documcp, every 120 s; the roadmap-release loop is on: window mon-fri 22:00-06:00 America/New_York, up to 1 item per window, issue threshold 0
```

Each pass prints only changes, one line per item or loop-wide decision, with its code:

```text
release: #412 merged by tosin2013 released 007, 008
release: #413 merged by someone-else released nothing (RELEASE_NOT_BY_APPROVER)
loop: paused (OUTSIDE_RUN_WINDOW): opens Mon 22:00 America/New_York
loop: paused (UNLINKED_ISSUES_OVER_THRESHOLD): 3 open issues outside the roadmap (#31, #40, #52); threshold 0
009: skip (AWAITING_MODE_APPROVAL): approval per-run; reply /approve mode on #77
011: high-risk, released by #412 (Approval: release; recommended per-run): review required from bot:<login>
007: doctor --baseline, then the run (released by #412)
status: one status-change PR for 007, 008: https://github.com/…/pull/418
```

A loop on without a valid window: exit 2, `LOOP_WINDOW_MISSING: set FORGE_LOOP_WINDOW (always, or days and hours) and FORGE_LOOP_TZ`.

## `./chalkeus forge step pause|resume --target <t>`

Records `{by, at, channel: terminal}` in `loop.json`; prints `loop: paused by <login>` /
`loop: resumed by <login>`. The login is the operator's GitHub login, which must be a listed
approver (else exit 10, `NOT_AN_APPROVER`). A running item finishes; nothing new starts while paused.

## `./chalkeus forge step adopt --target <t> --item NNN | --all`

Releases items that were already prepared on the default branch when the loop was switched on
(FR-016): records the current default-branch commit as their release with `adopted_by`. Lists the
items adopted; refuses items not prepared (with the readiness reason) and non-approvers (exit 10).

## `./chalkeus forge run --target <t> --item NNN [--slice USn] --release <sha> [--mode-comment <id>]`

Used by the loop; a human may type it too. Before staging anything, `run` verifies:

| Check | Refusal (exit 10, nothing started) |
|---|---|
| the target has `FORGE_LOOP=on` | `RELEASE_LOOP_OFF` |
| `<sha>` is on the default branch and an ancestor of the run's base | `RELEASE_NOT_ON_DEFAULT` |
| its pull request changed the roadmap or `specs/` and was merged by a listed approver, not the publisher (or the release is an `adopt` record by an approver) | `RELEASE_NOT_BY_APPROVER` |
| the merged entry says `Approval: release`, or `--mode-comment` names an `/approve mode` comment by a listed approver on the item's issue, after the release | `RELEASE_MODE_APPROVAL_MISSING` |

On success the mode is recorded as approved on the `release` channel and the run continues as
today with no mode question. Without `--release`, `run` behaves exactly as today.

## GitHub

- **Control issue** per target, title `Chalkeus loop: <target>`, body marker `<!-- chalkeus:loop -->`,
  opened by the publisher on first use. Listed approvers comment `/loop pause` or `/loop resume`;
  others are ignored and logged. The loop posts pauses there (once per distinct reason and facts).
- **Per-run items:** on release, one comment on the item's mirror issue asking for
  `/approve mode` with the bounds; the first `/approve mode` from a listed approver after the
  release is the item's approval.
- **Code review:** for an item that needs one, when its draft PR opens the publisher requests
  reviews from `FORGE_REVIEWERS`' users and teams, posts `FORGE_REVIEW_TRIGGER` if set, starts the
  Chalkeus reviewer if listed (its findings come back as one PR review), labels the PR
  `chalkeus:review-pending` and says so at the top of its body. Example setting:
  `FORGE_REVIEWERS=bot:coderabbitai[bot]:approve,bot:copilot-pull-request-reviewer[bot]:no-open-findings,chalkeus`
  (Copilot's exact login to be confirmed on a live PR before the docs name it). The step
  log shows `007: waiting for review (REVIEW_PENDING) from bot:<login>` until a listed reviewer's
  review on the graded head completes without requested changes.
- **Switching:** change an item's `Approval:` line in a planning PR. Pause the whole loop with
  `forge step pause` or `/loop pause`. After the loop is turned back on, the first pass lists the
  released, unstarted items and starts nothing.
- **Batched status PR:** opened by the publisher, title `Status: verify 007, 008`, changing only
  `.specify/memory/roadmap.md` with exactly those items' status edits. Merged by a listed approver
  → every item in it becomes `verified`; merged by the publisher or a non-approver → refused as
  today.

## Audit

`./chalkeus forge audit --run <id>` gains **AU16** for runs approved on the `release` channel (see
data-model.md). Runs with any other channel are unaffected.
