# Research: Informed retries

## R1. Where the summary is built and when

- **Decision**: build it in `pipeline.confirmRetry`, before the pause is shown, from attempt
  `n-1`'s evidence folder; write `retry-feedback.md` and `retry-feedback.json` (text, SHA-256,
  sources) into that folder; `worker.MakeItemInputs` for attempt `n` reads the file and passes
  the text to `prompt.BuildItem`.
- **Rationale**: the pause and the prompt then use the same bytes (SC-003); a resumed run reads
  the file instead of rebuilding, and rebuilding gives the same text (pure function).
- **Alternatives**: building inside `MakeItemInputs` (the owner would not see it first:
  violates US3); keeping it only in `run.State` (lost detail, harder to audit).

## R2. Sources, and why each is safe

| Part | Source | Why safe |
|---|---|---|
| ending, limits | `diagnosis.json` `ended`, `deadline_s`; attempt record's caps | forge's own numbers |
| signals | `diagnosis.json` signals of kinds `allowance`, `repeated_deadline`, `egress_refused`, `oom_killed`, `install_error` | 033 wording, already shown to the human and on GitHub |
| check results | `grade.json` `checks[].id/result` for G1–G8 | names and results only |
| G1 reason | `grade.json` G1 `detail`, first line, ≤ 300 chars | git apply output on the worker's own change |
| G2 paths | `grade.json` G2 `detail`'s `disallowed=` and `MANIFEST_CHANGED:` lists | the worker's own paths |
| G4 tail | `grade.json` G4 `detail` | the project's own suite: `visible_and_hidden` (`pilot/images/tools/grade.py:322`) runs G4 before any overlay; the grader already keeps only the last 4,000 characters |
| G5, G8 | only their `result`; fixed sentence | G5 runs with this item's hidden tests, G8 with earlier slices' hidden tests (`grade.py:187`): their details are never read |
| G6, G7 | only their `result` | existing-tests checks; result is enough |

- **Never read**: G5's and G8's `detail`, `prefetch` logs (their `log_tail` can carry hidden-test output,
  035), `companion.json` contents beyond the paths used for filtering, anything from readiness's
  `references` beyond path and hash markers.

## R3. Filtering hidden paths and the reference

- **Decision**: drop every output line containing a hidden file's path **or its base name**
  (from `companion.json`), or a reference path or SHA-256 (from readiness, as P11r); count the
  dropped lines and say "N lines withheld". After building, run `checks.HiddenTestsAbsent` and
  `checks.ReferenceAbsent` on the summary itself; if either fails, record no summary (fail
  closed, Principle II) and say so at the pause.
- **Rationale**: P11 checks full paths only; base names catch jest's short file labels. Checking
  the result with the same functions doctor uses keeps one definition of "leak".

## R4. Size, cleaning, redaction

- **Decision**: strip ANSI escapes and control characters (except newline and tab), keep the
  **last** 4,000 characters of the G4 tail at a line boundary, then `verbose.Redact`; the
  section is fenced (```text) with any ``` in the output replaced, so it cannot open a new
  prompt heading.

## R5. Prompt placement and the existing audit

- **Decision**: append `# Previous attempt` after the task list (and after the slice section).
  `audit.specSection` cuts the spec at `# Plan` / `# Task list (`, so AU11's spec hash is
  unaffected. A new audit row checks, for each attempt n>1 with feedback on, that `prompt.md`
  ends with the exact text recorded in attempt n-1's `retry-feedback.json` (hash match), and
  that attempt 1 has none.

## R6. Turning it off

- **Decision**: `FORGE_RETRY_FEEDBACK=off` in the target profile; read once per run and kept in
  `run.json` (like `free_models`), so a resumed run keeps its setting. The fixture pilot uses
  the global default (on).
