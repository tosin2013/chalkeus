# Data model: Roadmap-release loop (058)

Files only; no database. Paths are under the active evidence root.

## Target settings (profile, `FORGE_*` → `PILOT_*` internally)

| Setting | Values | Default | Rule |
|---|---|---|---|
| `FORGE_LOOP` | `on`, `off` | `off` | off: step mode exactly as today (FR-001) |
| `FORGE_LOOP_WINDOW` | `always`, or comma-separated `days hh:mm-hh:mm` ranges | none | required when the loop is on (`LOOP_WINDOW_MISSING`); days `mon`…`sun`, ranges `mon-fri`; end may be `24:00`; a range past midnight belongs to its start day |
| `FORGE_LOOP_TZ` | IANA zone name | none | required unless the window is `always` |
| `FORGE_LOOP_MAX_ITEMS` | integer ≥ 1 | 1 | items started per window occurrence, until 009 (FR-014) |
| `FORGE_LOOP_ISSUE_THRESHOLD` | integer ≥ 0 | 0 | open issues outside the roadmap allowed (FR-012) |
| `FORGE_REVIEWERS` | comma-separated `user:<login>[:approve]`, `team:<org/slug>[:approve]`, `bot:<login>:approve\|no-open-findings`, `chalkeus` | none | required for items that need a review (FR-006d), else `REVIEW_NOT_CONFIGURED`; high-risk by release needs an `approve` reviewer or `chalkeus`, else `REVIEW_TOO_WEAK` |
| `FORGE_REVIEW_SPEND_CAP_USD` | number > 0 | 1.00 | the Chalkeus reviewer's cap per review (R15) |
| `FORGE_REVIEW_TRIGGER` | a comment body (≤ 200 characters) | none | posted on the draft PR to start a review bot |

Existing settings still apply: `FORGE_STEP_INTERVAL_S` (poll), the approvers list, the run mode's
caps (`FORGE_SPEND_CAP_USD`, `FORGE_TOKEN_CAP`, retry limit, deadline), which are the bounds a
loop-started run is approved under.

## Roadmap entry fields (read at the release commit; forge never writes them)

- `- **Risk:** high` marks the item high-risk (FR-006a). Any other value, or none, is not.
- `- **Approval:** release | per-run`: the human's choice (FR-006). Missing means `per-run`.
- `- **Approval recommended:** release | per-run — <reasons>`: written by planning (FR-006c);
  advice only.
- `- **Review:** required`: the item needs a code review before its status change (FR-006d).
  Forced for `Risk: high` + `Approval: release`.

## Loop state — `step/<target>/loop.json`

```json
{
  "version": 1,
  "target": "documcp",
  "switched_on_at": "2026-12-21T02:00:00Z",
  "paused": {"by": "tosin2013", "at": "…", "channel": "terminal|github"} ,
  "last_commit": "<default-branch sha seen last>",
  "releases": {
    "007": {"commit": "<sha>", "pr": 412, "merged_by": "tosin2013", "merged_at": "…",
             "adopted_by": null, "spec_sha256": "…"}
  },
  "mode_approvals": {"009": {"release": "<sha>", "comment_id": 123, "approver": "tosin2013", "at": "…"}},
  "batches": [{"id": "b-20261221T040000Z", "pr": 418, "base": "<sha>", "items": ["007", "008"],
               "runs": ["20261221T020000Z", "…"], "state": "open|merged|refused"}],
  "window": {"opened_at": "…", "started": 1}
}
```

- `mode_approvals` holds `per-run` items' approvals. `paused` is null when running. `releases` keeps one record per item: the latest release merge
  (FR-016's adoption sets `adopted_by` and uses the commit current at adoption).
- A release record is valid only while the item is prepared at the default branch head; an item
  removed by a later merge drops out of the candidates (spec edge case "reverted").
- `mode_approvals` is keyed by item and bound to the release commit: a new release of a high-risk
  item needs a new approval.

## Log — `step/<target>/log.jsonl` (existing, new entries)

`{"at": "…", "item": "009", "action": "skip", "code": "AWAITING_MODE_APPROVAL", "reason": "…"}`.
Loop-wide entries use `item: ""`. Reason codes:

| Code | Kind | Meaning |
|---|---|---|
| `RELEASE_NOT_BY_APPROVER` | release | a roadmap/specs merge by a non-approver or the publisher released nothing |
| `LOOP_PAUSED` | pause | paused by an approver |
| `LOOP_WINDOW_MISSING` | refuse | the loop is on without a valid window or zone |
| `OUTSIDE_RUN_WINDOW` | pause | not inside the window; records the next opening |
| `WINDOW_ITEM_CAP` | pause | `FORGE_LOOP_MAX_ITEMS` reached for this window |
| `ISSUE_LIST_UNAVAILABLE` | pause | issues unreadable or possibly incomplete |
| `UNLINKED_ISSUES_OVER_THRESHOLD` | pause | names the issues counted |
| `PERIOD_BUDGET_EXHAUSTED` | pause | 009's check (once built) said no or couldn't evaluate |
| `NOT_RELEASED` | skip | prepared, but no release record (switched on before; needs adopt or a merge) |
| `AWAITING_MODE_APPROVAL` | skip | `per-run` item without its `/approve mode` |
| `REVIEW_PENDING` | wait | review requested, not completed on the graded head |
| `REVIEW_CHANGES_REQUESTED` | wait | the reviewer asked for changes; the owner decides |
| `REVIEW_NOT_CONFIGURED` | refuse | an item needs a review and the target names no reviewer |
| `REVIEW_HOST_UNSUPPORTED` | refuse | the host can't take review requests yet |
| `REVIEW_TOO_WEAK` | refuse | high-risk by release with only `no-open-findings` bots |
| `REVIEW_FAILED` | wait | the Chalkeus reviewer timed out, ran out of budget or gave unreadable output |
| `WAITING_ON_DEPENDENCY` | skip | a dependency isn't `verified` |
| `HIDDEN_TESTS_UNVERIFIED`, readiness codes | skip | from readiness, unchanged |
| `SENT_TO_PLANNING`, `RUN_FAILED`, `AWAITING_RETRY` | skip | 033, retries used up, 042 crash |

## Run evidence — `run.json` `release` block (loop-started runs)

```json
"release": {"commit": "<sha>", "pr": 412, "merged_by": "tosin2013", "merged_at": "…",
            "adopted_by": null, "risk": "low|high", "approval": "release|per-run",
            "recommended": "release|per-run|null", "matched": true, "mode_comment": null,
            "review": {"required": true, "reviewers": ["bot:coderabbitai[bot]:approve", "chalkeus"],
                       "requested_at": "…", "head": "<sha>",
                       "results": [{"reviewer": "…", "rule": "approve|no-open-findings|chalkeus",
                                    "outcome": "passed|changes|pending|failed", "at": "…",
                                    "findings": {"blocking": 0, "advisory": 2}}]},
            "window": "mon-fri 22:00-06:00 America/New_York", "window_started": 1,
            "budget": "not_built|ok", "unlinked_issues": 0, "threshold": 0}
```

The mode `approval_channel` event reads `step=mode approved=true channel=release approver=<merged_by
or adopted_by> release=<sha> pr=<n>` (plus `comment=<id>` for high-risk items).

## Run states

- New: `paused(awaiting-status-batch)`: reconcile passed, waiting for the loop to include the item
  in a batch. Leaves to `paused(awaiting-merge)` with `status_pr` and `status_batch` set once the
  batch pull request is open; then as today (merged by an approver → verified; refused → today's
  codes).

- New: `paused(awaiting-review)`: the draft PR is open and a required review hasn't completed on
  the graded head. Leaves to `awaiting-merge` (and then the status batch) once it completes.

## Audit — AU16

For each run whose mode approval channel is `release`: a `release` block exists; `merged_by` (or
`adopted_by`) is among the run's recorded approvers and is not the publisher; for `risk: high`, a
`mode_comment` whose approver is listed, unless `approval` is `release`; and when `review.required`,
a completed review on the graded head recorded before the item's status PR. Otherwise fail.
