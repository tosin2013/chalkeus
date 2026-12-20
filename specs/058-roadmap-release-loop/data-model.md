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

Existing settings still apply: `FORGE_STEP_INTERVAL_S` (poll), the approvers list, the run mode's
caps (`FORGE_SPEND_CAP_USD`, `FORGE_TOKEN_CAP`, retry limit, deadline), which are the bounds a
loop-started run is approved under.

## Roadmap entry field

- `- **Risk:** high` in an item's entry marks it high-risk (FR-006a). Any other value, or none, is
  not high-risk. Read from the entry's text at the release commit.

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

- `paused` is null when running. `releases` keeps one record per item: the latest release merge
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
| `AWAITING_MODE_APPROVAL` | skip | high-risk item without its `/approve mode` |
| `WAITING_ON_DEPENDENCY` | skip | a dependency isn't `verified` |
| `HIDDEN_TESTS_UNVERIFIED`, readiness codes | skip | from readiness, unchanged |
| `SENT_TO_PLANNING`, `RUN_FAILED`, `AWAITING_RETRY` | skip | 033, retries used up, 042 crash |

## Run evidence — `run.json` `release` block (loop-started runs)

```json
"release": {"commit": "<sha>", "pr": 412, "merged_by": "tosin2013", "merged_at": "…",
            "adopted_by": null, "risk": "low|high", "mode_comment": null,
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

## Audit — AU16

For each run whose mode approval channel is `release`: a `release` block exists; `merged_by` (or
`adopted_by`) is among the run's recorded approvers and is not the publisher; for `risk: high`, a
`mode_comment` whose approver is listed. Otherwise fail.
