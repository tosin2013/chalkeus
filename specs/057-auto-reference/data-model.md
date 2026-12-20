# Data model: Automatic reference change (057)

## ReferenceNeed (computed, not stored)

| Field | Type | Rule |
|---|---|---|
| item, slice | string | the item and optional slice |
| needed | bool | true only if every rule below holds |
| reason | string | first failing rule, or "needed" |
| hidden_tests | enum `merged` · `draft_open` · `none` | `none` → not needed (`REFERENCE_NO_HIDDEN_TESTS`) |
| reference | enum `none_file` · `present` · `stale` · `none_recorded` | `present` → `REFERENCE_EXISTS`; `none_recorded` → `REFERENCE_NONE_RECORDED`; `stale` counts as missing |
| tasks | int | below `min_tasks` → not needed by watch; the command may still build one |
| min_tasks | int | `FORGE_REFERENCE_MIN_TASKS`, default 5 |

## ReferenceBuild (evidence: `<author state>/references/<target>/<id>/reference.json`)

| Field | Type | Notes |
|---|---|---|
| id | string | `ref-<UTC timestamp>` |
| target, item, slice | string | |
| spec_sha256 | string | of the item's spec at the base |
| base_commit | string | the snapshot commit the build started from |
| model | string | the reference model; never the workers' first model |
| started_by | enum `command` · `watch` | |
| limits | object | spend cap, token cap, deadline (one worker attempt's) |
| spend | object | cost_usd, tokens, stopped_by_cap, stopped_by_deadline |
| duration_s | int | |
| isolation | list of {id, result, detail} | P01–P11r on the build namespace, R01–R02 |
| checks | list of {id, result} | G1–G4, G8; G5 always `skipped` |
| result | enum `built` · `not_built` · `capped` · `refused` · `harness_error` | |
| code | string | `REFERENCE_*` code when not `built` |
| patch | {sha256, bytes, files} | never the content |
| pr_url | string | the companion PR, when `built` |

State transitions: `refused` (before any Job) · start → (`capped` | `not_built` | `harness_error` | `built` → PR opened).

## Reference patch preamble (in the companion file)

```
Chalkeus-Reference: v1
Model: <provider/model>
Spec-SHA256: <hex>
Base: <commit>
Checks: G1 G2 G3 G4 G8

diff --git ...
```

## Codes

| Code | When |
|---|---|
| `REFERENCE_EXISTS` | a current reference is already on the companion (use `--replace`) |
| `REFERENCE_NONE_RECORDED` | the owner recorded `reference: none` |
| `REFERENCE_NO_HIDDEN_TESTS` | no merged hidden tests (tests only in an open draft PR count as none) |
| `REFERENCE_HOST_UNSUPPORTED` | the target is on a Git host other than GitHub (refused before any build) |
| `REFERENCE_MODEL_SAME` | no reference model distinct from the workers' first model |
| `REFERENCE_BASE_FAILS` | the base's own tests fail (as a run's baseline) |
| `REFERENCE_ISOLATION` | a pre-start isolation check failed; nothing ran |
| `REFERENCE_CAPPED` | the Job hit its spend cap, token cap or deadline |
| `REFERENCE_NOT_BUILT` | the result failed G1–G4 or G8 |
| `REFERENCE_BUILT` | passed; companion PR opened |
