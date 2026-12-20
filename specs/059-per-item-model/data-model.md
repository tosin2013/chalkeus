# Data model: Per-item model choice (059, part 1)

## Roadmap entry (target repository)

Under the item's `- **Notes:**` field, two-space indented, one per line (R1):

| Key | Value | Written by | Read by forge |
|-----|-------|-----------|---------------|
| `Model` | `<provider>/<model>` | the human, in planning | yes: attempt 1, effective order |
| `Risk` | `high` (anything else = none) | the human, in planning | yes: free-model rules |
| `Model recommended` | `<provider>/<model> — <reasons>` | planning agent (from `forge models --recommend`) | recorded only |

Duplicate `Model` keys or a value without one `/` → `ITEM_MODEL_INVALID`.

## Readiness result

`RunChoices { Model string; Risk string; Recommended string; RecommendedReasons string; Problem code }`,
also written to the gate record.

## run.json `state`

- `models`: unchanged (the target's list, 052).
- `run_choices`: `{model, model_source: item|target-default|target-default-free-skipped, risk,
  recommended, recommended_listed: bool, matched: true|false|none}`.
- `effective_models`: the order attempts and retries use (R2).
- `attempt_models`: unchanged; `chosen_by` gains `item` for attempt 1 when `Model:` was set.

## Codes

| Code | When | Where |
|------|------|-------|
| `ITEM_MODEL_INVALID` | malformed or duplicated `Model:` | readiness / gate |
| `ITEM_MODEL_NOT_LISTED` | `Model:` not in the target's list | readiness / gate |
| `ITEM_MODEL_FREE_NOT_ALLOWED` | free `Model:`, target doesn't allow free models | readiness / gate |
| `ITEM_NO_ALLOWED_MODEL` | `Risk: high`, no `Model:`, only free models listed | readiness / gate |
| `ITEM_MODEL_FREE_HIGH_RISK` | retry choice of an excluded free model | retry approval |
