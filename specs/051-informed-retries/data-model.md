# Data Model: Informed retries

## PreviousAttempt (in memory; written as `retry-feedback.json`)

| Field | Type | Rule |
|---|---|---|
| version | int | 1 |
| task | string | item id or fixture task |
| attempt | int | the attempt described (n-1) |
| ended | string | `graded`, `deadline`, `spend_cap`, `token_cap`, `oom`, `worker_error` |
| limit | string | e.g. `3600 s`, `$3.00`, `4Gi`; empty when graded |
| checks | list of {id, result} | G1–G8 present in the grade; details only for G1 and G2 (fields below) and G4 (tail); never G5's or G8's detail |
| g1_reason | string | ≤ 300 chars, first line |
| g2_paths | list of string | `disallowed` and `MANIFEST_CHANGED` paths |
| g4_tail | string | ≤ 4,000 chars, cleaned, filtered, redacted |
| g5_failed | bool | true → fixed sentence only |
| signals | list of string | allowed 033 signal details |
| withheld_lines | int | lines dropped by the hidden/reference filter |
| text | string | the exact prompt section |
| sha256 | string | SHA-256 of `text` |

`retry-feedback.md` holds `text` alone (what the owner reads in the evidence).

## Run state

- `run.State["retry_feedback"]`: `"on"` or `"off"`, set once per run.
- `run.State["decision_note"]` (existing): its text gains the summary after the diagnosis.

## Validation

- `text` must pass `HiddenTestsAbsent` and `ReferenceAbsent`; otherwise no file is written and
  the pause says the feedback was withheld.
- `len(text)` ≤ 6,000.
