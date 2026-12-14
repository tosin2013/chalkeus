# Implementation Plan: Informed retries

**Branch**: `051-informed-retries` | **Date**: 2026-12-14 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/051-informed-retries/spec.md`

## Summary

When a run pauses for a retry, forge builds a **previous-attempt summary** from the last
attempt's own evidence (its grade's G1–G4 results, G2's paths, G4's output tail, and the 033
diagnosis's ending and safe signals), filters it against the run's hidden-test paths and the
reference, redacts it, and writes it to that attempt's evidence with its SHA-256. The pause
shows it (terminal and tracking issue, through the existing decision note). When the owner
approves, the next attempt's prompt gets it as a `# Previous attempt` section after the task
list. An audit row checks that each retry prompt carries exactly the recorded summary.

## Technical Context

**Language/Version**: Go 1.27 (`cmd/chalkeus`, `internal/`), per C-13

**Primary Dependencies**: standard library only; existing packages `internal/prompt`,
`internal/worker`, `internal/pipeline`, `internal/diagnose`, `internal/checks`,
`internal/audit`, `internal/verbose` (redaction), `internal/config` (target keys)

**Storage**: files in the run's evidence folder (`attempts/<task>-<n>/`)

**Testing**: `go test ./...` (table tests with recorded grade and diagnosis fixtures, as in
`internal/diagnose/testdata/`), `go vet ./...`, the docs check

**Target Platform**: the Chalkeus CLI on Linux and macOS (laptop mode)

**Project Type**: CLI

**Performance Goals**: building the summary reads a few small JSON files; no measurable cost

**Constraints**: nothing from G5, the hidden tests or the reference reaches the worker (C-14);
the summary is identical at the pause and in the prompt (SC-003); retries stay human-approved
(C-12); output tail ≤ 4,000 characters, whole section ≤ about 6,000 (FR-004, SC-005)

**Scale/Scope**: one new file in `internal/prompt` (or a small new package), changes in
`worker`, `pipeline`, `audit`, `config`; docs in `docs/strategies.md` or the operator guide

## Constitution Check

| Principle | Gate | Status |
|---|---|---|
| I. Roadmap is the source of truth | Roadmap 051 (1.54.0) exists, owner-approved; no scope beyond it (model switching stays in 020) | PASS |
| II. Gates fail closed | If the summary can't be built safely (companion paths unreadable, filter error), the retry prompt gets **no** feedback section and the pause says so; it never falls back to unfiltered text | PASS |
| III. Evidence defines done | Summary and its hash are kept in the evidence; a new audit check proves the prompt holds exactly it | PASS |
| IV. Least privilege | The worker gets more text, not more access; hidden paths and the reference are filtered and checked by P11/P11r on the prompt | PASS |
| V. Humans approve, humans merge | Every retry still needs the owner's yes; the owner sees the exact summary before saying yes | PASS |
| VI. Build on, don't rebuild | Reuses 033's diagnosis, the decision note, P11/P11r, `verbose.Redact`, the target-profile parser | PASS |
| VII. Repeatable and portable | Pure function of evidence files: a resumed run rebuilds the same text and hash | PASS |

No violations; Complexity Tracking is empty.

## Project Structure

### Documentation (this feature)

```text
specs/051-informed-retries/
├── spec.md
├── plan.md              # this file
├── research.md          # Phase 0
├── data-model.md        # Phase 1
├── quickstart.md        # Phase 1
├── contracts/
│   └── previous-attempt.md   # the prompt section and evidence file formats
├── checklists/requirements.md
└── tasks.md             # /speckit-tasks
```

### Source Code (repository root)

```text
internal/
├── retryfeedback/            # NEW: Build(attemptDir, hiddenPaths, refMarkers) -> Summary
│   ├── feedback.go
│   ├── feedback_test.go
│   └── testdata/             # recorded grade.json / diagnosis.json fixtures (G4 fail, G2 fail,
│                             #   G5 only, deadline, OOM, output naming a hidden file)
├── prompt/prompt.go          # Item.PreviousAttempt; Build(...) gains the same for the fixture
├── worker/worker.go          # MakeItemInputs / MakeInputs read the recorded summary for n>1
├── pipeline/pipeline.go      # confirmRetry builds, records and shows the summary
├── pipeline/item.go          # target switch read once per run (like freeModels)
├── config/targets.go         # FORGE_RETRY_FEEDBACK (on|off, default on)
├── audit/audit.go            # AU13-style row: retry prompts carry exactly the recorded summary
└── checks/checks.go          # unchanged; P11/P11r already scan prompt.md
docs/                         # operator-facing note on retries (strategies/troubleshooting)
```

**Structure Decision**: one new small package `internal/retryfeedback` holds the pure summary
builder, so it is tested on recorded evidence without a cluster; the pipeline and worker only
call it and pass its text along.

## Complexity Tracking

None.
