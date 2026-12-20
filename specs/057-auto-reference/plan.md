# Implementation Plan: Automatic reference change

**Branch**: `057-auto-reference` | **Date**: 2026-12-17 | **Spec**: [spec.md](spec.md)
**Input**: Feature specification from `/specs/057-auto-reference/spec.md`

## Summary

Forge builds an item's (or slice's) reference change itself: a **run-less worker attempt**
(the worker's own sandbox, proxy, prompt and P01–P11r checks, in its own evidence folder, the
pattern `author check` uses for the grader) with a model other than the workers' first, graded by
the attempt checks **without the hidden tests** (a grader `candidate` flag; the overlay is never
staged), and published as a companion pull request by the test author's identity. A new command,
`./chalkeus forge author reference`, starts it; `author watch` may start it under a separate opt-in.

## Technical Context

**Language/Version**: Go 1.26 (`cmd/chalkeus`, `internal/`); Python 3.13 in the grader image (`pilot/images/tools/grade.py`)
**Primary Dependencies**: existing packages only: `pipeline`, `worker`, `grader`, `author`, `checks`, `config`, `prompt`, `readiness`, `slice`, `evidence`; cobra
**Storage**: files: build evidence under the author state root; the reference in the private companion
**Testing**: `go vet ./... && go test ./...` (includes the docs check); `pytest pilot/images/tests`
**Target Platform**: kind (laptops) and OpenShift restricted SCC; no new manifests
**Project Type**: CLI + Kubernetes Jobs
**Performance Goals**: one build ≤ one worker attempt's caps and deadline (SC-005)
**Constraints**: hidden tests never reach the build or its grading (C-14, SC-002); the reference never reaches a worker (P11r); no new credentials (C-04); never merges (C-05)
**Scale/Scope**: one build per command; at most one automatic build per item, slice and spec hash

## Constitution Check

| Principle | How 057 complies | Gate |
|---|---|---|
| I. Roadmap is the source of truth | Builds only for items readiness accepts (`spec status`); no scheduling from elsewhere | pass |
| II. Gates fail closed | Every need rule and isolation check refuses before any Job (`REFERENCE_*` exit 10); an unevaluable check refuses | pass |
| III. Evidence, not CI | `reference.json` records inputs, model, isolation rows, grader checks, spend; the proof (041) still decides | pass |
| IV. Least privilege | The worker's own sandbox (no SCM credential, model key only, proxy egress); the hidden tests are not staged to the build's grader; publishing is host-side with the existing companion identity | pass |
| V. Humans approve, humans merge | The command is `ClassAsk`; PRs are opened, never merged; automatic builds need the owner's `FORGE_REFERENCE_AUTO=on` (R8) | pass |
| VI. Build on | Reuses `worker.RunAttempt`, `itemCheck`'s preparation, grade.py's attempt flow, `author.openPR` | pass |
| VII. Repeatable and portable | No new images, manifests or controllers; the grader image changes (candidate flag) and is re-pinned through the pilot-images workflow | pass |

Post-design re-check: unchanged; no violations, Complexity Tracking empty.

## Project Structure

### Documentation (this feature)

```text
specs/057-auto-reference/
├── plan.md, research.md, data-model.md, quickstart.md
├── contracts/cli.md
├── checklists/requirements.md
└── tasks.md            # /speckit-tasks
```

### Source Code (repository root)

```text
internal/config/
├── targets.go          # + ReferenceModel, ReferenceMinTasks, ReferenceAuto (profile keys)
└── models.go           # + ReferenceModel(t), ReferenceModelProblem(t)
internal/author/
├── refneed.go          # new: ReferenceNeed, preamble parse/write, staleness
├── refbuild.go         # new: Build (orchestrates need → build → patch → PR), codes, record
├── submit.go           # openPR reused for the reference PR (branch reference/…)
└── watch.go            # + a reference pass under FORGE_REFERENCE_AUTO
internal/pipeline/
└── reference.go        # new: P.BuildReference (itemCheck preparation + worker.RunAttempt + candidate grading)
internal/grader/item.go # candidate grading: no overlay staged; meta "candidate": true
internal/checks/
└── reference.go        # + R01 (build inputs hold no companion file), R02 (grader inputs hold no hidden test)
internal/cli/
├── author.go           # + `author reference`
├── doctor_author.go    # + reference model and need rows
└── command_audit.go    # subcommand listed (author stays ClassAsk)
pilot/images/tools/grade.py         # candidate flag: G5 skipped, never reads the overlay
pilot/images/tests/test_grade_candidate.py
docs/ (operator-guide, targets, release-notes)
```

**Structure Decision**: single Go module, as every earlier item; the build lives in `pipeline`
(it needs `P`'s cluster, images and runner), the policy (need, codes, PR) in `author`.

## Design notes

1. **Build flow** (`author.Build`): load target and readiness (slice-aware) → `ReferenceNeed`
   (refuse unless needed, or `--replace`) → `ReferenceModelProblem` → `P.BuildReference(dir, id,
   item, res, model)`: prepare as `itemCheck` (baseline must pass its G4: else
   `REFERENCE_BASE_FAILS`), run `worker.RunAttempt` with `run.State` attempt model = reference model,
   run P01–P11r and R01 on the build namespace as live worker checks (as for every attempt;
   any fail → `REFERENCE_ISOLATION`: the build is discarded before grading or publishing), grade with `ItemGrading.Candidate = true`, run R02 on
   the grader's staged inputs → `git diff base graded` host-side in a temp clone → prepend the
   preamble → delete bundle and inputs → open the companion PR → write `reference.json`.
2. **Grader candidate flag**: `grade.py` attempt flow; in `visible_and_hidden`, when
   `meta["candidate"]`, return after G4/G8 and add `G5_hidden_tests: skipped`; `expected` drops G5
   from the must-pass set. `grader/item.go` refuses to stage `overlay.tar` when `Candidate` is set
   (a programming error, not a runtime choice).
3. **Not built**: the failed checks go through 051's `retryfeedback` summary (check names, cap,
   visible test tail; nothing from G5, which never ran) for the terminal and `reference.json`.
4. **Stale reference**: `ReferenceNeed` parses the preamble of the companion's file; a different
   `Spec-SHA256` → `stale` → needed. Readiness and `author prove` are unchanged: a stale reference
   simply fails or is replaced.
5. **Watch**: after drafting, for each candidate item with `ReferenceNeed.needed` and
   `FORGE_REFERENCE_AUTO=on`, start one build unless `reference.json` for that item, slice and spec
   hash exists (any result) — no automatic retry.
6. **Privacy**: the patch is held in memory, written only to the companion commit; evidence and
   output carry hash, size and file count.

## Complexity Tracking

None.
