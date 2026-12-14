# Tasks: Informed retries

**Input**: Design documents from `specs/051-informed-retries/` (spec, plan, research, data-model,
contracts/previous-attempt.md, quickstart)

**Tests**: required by the spec (FR-010, SC-002): every story has tests, written first.

**Format**: `- [ ] [ID] [P?] [Story] Description with file path`

## Phase 1: Setup

- [X] T001 Create package `internal/retryfeedback` with a package comment (051: the safe summary of the previous attempt for a retry's prompt) in `internal/retryfeedback/feedback.go`
- [X] T002 [P] Add recorded fixtures (built per test in temporary folders by `internal/retryfeedback/feedback_test.go` rather than `testdata/`, one per case, with `grade.json` and `diagnosis.json` shaped like real evidence, plus a `companion.json` and a readiness `state.json` listing one hidden file `tests/fooAcceptanceTests.test.ts` and one reference path and SHA-256): `g4-fail` (G4 output ending in a jest failure), `g2-fail` (detail `MANIFEST_CHANGED: package.json changed=[...] disallowed=['docs/x.md']`), `g1-fail`, `g5-only` (G1–G4 pass, G5 fail with output that must never appear), `g8-fail` (G8 fail with hidden output), `deadline` (no grade; `ended` deadline, `deadline_s` 3600, allowance signal), `oom` (no grade; oom_killed signal), `leak` (G4 output with lines naming the hidden file's full path, its base name, the reference path, the reference SHA-256, ANSI colour codes and a ``` fence)

## Phase 2: Foundational (blocks every story)

- [X] T003 Define `type Summary struct` with the data model's fields (`Version int`, `Task string`, `Attempt int`, `Ended string` one of `graded|deadline|spend_cap|token_cap|oom|worker_error`, `Limit string`, `Checks []Check{ID, Result}`, `G1Reason string` "≤ 300 chars, first line", `G2Paths []string`, `G4Tail string` "≤ 4,000 chars, cleaned, filtered, redacted", `G5Failed bool`, `Signals []string`, `WithheldLines int`, `Text string`, `SHA256 string`) with JSON tags matching `data-model.md`, in `internal/retryfeedback/feedback.go`
- [X] T004 Add `type Filter struct{ HiddenPaths, RefMarkers []string }` and `LoadFilter(runDir string, state map[string]any) (Filter, error)` reading hidden paths from `companion.json` (as `checks.HiddenTestsAbsent` does) and reference path and sha256 from `state["readiness"]["references"]` (as `checks.ReferenceAbsent`); an unreadable or empty `companion.json` on an item run returns an error (fail closed, plan Principle II), in `internal/retryfeedback/filter.go`
- [X] T005 Add `FORGE_RETRY_FEEDBACK` (`on|off`, default `on`; any other value is a profile error naming the key) to the target profile as `RetryFeedback string` in `internal/config/targets.go`, with a parse test in `internal/config/targets_test.go`
- [X] T006 Add `retryFeedback(run) bool` to `internal/pipeline/item.go`, read once per run from the target and kept in `run.State["retry_feedback"]` (`"on"`/`"off"`), like `freeModels`; the fixture pilot (no target) is on

**Checkpoint**: package, fixtures, filter and switch exist; no behaviour change yet.

## Phase 3: User Story 1 - A retry learns why the last attempt failed grading (P1) 🎯 MVP

**Goal**: attempt n's prompt has a `# Previous attempt` section built from attempt n-1's grade.

**Independent Test**: `go test ./internal/retryfeedback/ ./internal/prompt/` with the `g4-fail`, `g2-fail`, `g1-fail`, `g5-only` and `g8-fail` fixtures gives the contract's text; attempt 2's `prompt.md` ends with it.

- [X] T007 [P] [US1] Write table tests in `internal/retryfeedback/feedback_test.go`: for each grading fixture, `Build` returns text that matches `contracts/previous-attempt.md` (fixed headings, `Grading checks: G1 pass, …` in grade order, G2's disallowed and manifest paths, G4's tail in a ```text block, the G5 sentence "The item's acceptance tests also failed; their output is not shown."), and for `g5-only` and `g8-fail` the text contains none of the G5/G8 detail
- [X] T008 [P] [US1] Write tests in `internal/prompt/prompt_test.go`: `BuildItem` with `PreviousAttempt` set appends it after the task list and after the slice section; with it empty the prompt is byte-identical to today's; `audit.specSection` of the new prompt still equals the spec (AU11 unchanged)
- [X] T009 [US1] Implement `Build(attemptDir string, f Filter) (Summary, error)` in `internal/retryfeedback/feedback.go`: read `grade.json` checks (ids and results only; details only from G1 first line ≤ 300 chars, G2's `disallowed=` and `MANIFEST_CHANGED:` lists, G4's detail), never read G5's or G8's detail, then render `Text` per the contract and set `SHA256`
- [X] T010 [US1] Add `PreviousAttempt string` to `prompt.Item` and append it after the task list and slice section in `BuildItem`, and the same for the fixture's `Build`, in `internal/prompt/prompt.go` (done as one helper, `prompt.WithPreviousAttempt`, used by both builders)
- [X] T011 [US1] Add `WriteFiles(attemptDir string, s Summary) error` writing `retry-feedback.md` (Text) and `retry-feedback.json` (all fields) and `ReadFiles(attemptDir) (Summary, bool)` checking the stored SHA-256 against Text, in `internal/retryfeedback/files.go`
- [X] T012 [US1] In `MakeItemInputs` and `MakeInputs` (`internal/worker/worker.go`), for n > 1 read attempt n-1's `retry-feedback.*` with `ReadFiles` and pass its Text as `PreviousAttempt`; no file (feedback off or withheld) means no section

**Checkpoint**: a recorded summary reaches the next prompt.

## Phase 4: User Story 2 - A retry learns how the last attempt ended (P1)

**Goal**: attempts without a grade (deadline, caps, OOM, worker error) still give a summary.

**Independent Test**: the `deadline` and `oom` fixtures give text with the ending and limit and no output block.

- [X] T013 [P] [US2] Add tests for `deadline` and `oom` (and a spend-cap case built inline) in `internal/retryfeedback/feedback_test.go`: `Ended`, `Limit` (`3600 s`, `$3.00`, `4Gi`), the allowance signal, no `Grading checks` line when there is no grade
- [X] T014 [US2] In `Build`, read `diagnosis.json` (`diagnose.Read`) for `Ended`, `DeadlineS` and signals; keep only signal kinds `allowance`, `repeated_deadline`, `egress_refused`, `oom_killed`, `install_error` (their `Detail`); map the attempt record's spend/token cap and memory to `Limit`, in `internal/retryfeedback/feedback.go`

**Checkpoint**: every way an attempt can end gives a summary.

## Phase 5: User Story 4 - Nothing hidden ever reaches the worker (P1)

(Before US3, because the pause must only ever show filtered text.)

**Goal**: filtering, cleaning, size limits and redaction, checked by the doctor's own leak checks.

**Independent Test**: the `leak` fixture gives text with no hidden path, base name, reference path or hash, no ANSI codes and no raw fence, `WithheldLines` = the number of dropped lines, and `checks.HiddenTestsAbsent` / `checks.ReferenceAbsent` pass on a prompt built with it.

- [X] T015 [P] [US4] Add tests in `internal/retryfeedback/feedback_test.go` for the `leak` fixture (as above), for a G4 detail over 4,000 characters (keeps the end, cut at a line boundary), for `Text` ≤ 6,000 characters, for a registered secret (`verbose.Register…`) replaced by `***`, and for an unreadable `companion.json` on an item run (Build returns an error, no files written)
- [X] T016 [US4] Implement the cleaning in `Build`: strip ANSI escapes and control characters except `\n` and `\t`; drop every line containing a hidden path, its base name, a reference path or a reference SHA-256 and count them in `WithheldLines` (shown as "(N lines withheld)"); replace ``` in output with `'''`; keep the last 4,000 characters at a line boundary; `verbose.Redact`; cap `Text` at 6,000 characters, in `internal/retryfeedback/feedback.go`
- [X] T017 [US4] After rendering, check `Text` against the filter's markers (`Filter.Leaks`: the same path and reference markers P11 and P11r use); on a leak return `ErrLeak` and no summary, in `internal/retryfeedback/feedback.go`; the tests also run `checks.HiddenTestsAbsent` and `checks.ReferenceAbsent` themselves on a prompt carrying the summary
- [X] T018 [US4] Add a test that an attempt-2 prompt built from the `leak` fixture passes `checks.HiddenTestsAbsent` and `checks.ReferenceAbsent` (in `internal/retryfeedback/feedback_test.go` `TestBuildFiltersLeaks`; `internal/pipeline/retryfeedback_test.go` checks `worker.PreviousAttempt` returns exactly the recorded text)

**Checkpoint**: no fixture can put hidden or reference text in a prompt.

## Phase 6: User Story 3 - The owner sees exactly what the next worker will be told (P1)

**Goal**: the pause shows the summary; the evidence keeps it; the audit proves the prompt matches.

**Independent Test**: a pipeline test pauses for a retry and shows "The next attempt will be told:" with the summary; after approval, attempt 2's prompt ends with the same text (same SHA-256); the audit row passes, and fails on a tampered prompt.

- [X] T019 [P] [US3] Add tests in `internal/pipeline/` (next to the existing `confirmRetry` tests) that a retry pause with feedback on prints the summary after the diagnosis and puts it in `run.State["decision_note"]`; with feedback off prints "Retry feedback is off for this target (FORGE_RETRY_FEEDBACK=off)"; with a build error prints "Retry feedback withheld: <reason>" and writes no files
- [X] T020 [P] [US3] Add tests in `internal/audit/audit_test.go` for the new row: passes when every attempt n>1 with feedback on ends with the text whose hash is in attempt n-1's `retry-feedback.json`; fails when the prompt differs, when attempt 1 has a section, or when a recorded file's hash doesn't match its text
- [X] T021 [US3] In `confirmRetry` (`internal/pipeline/pipeline.go`), when `retryFeedback(run)` is on and n > 1: `LoadFilter`, `Build` from attempt n-1's folder, `WriteFiles`, and append "\n\nThe next attempt will be told:\n\n" + Text to the note shown and stored in `decision_note` (the tracking issue's decision note already posts it); a resumed run reuses existing files (`ReadFiles`) instead of rebuilding
- [X] T022 [US3] Add the audit row (`AU14`: AU13 is 026's slice order; "every retry prompt carries exactly the recorded previous-attempt summary (051)") for item runs and the fixture audit in `internal/audit/audit.go`, and list it wherever audit rows are documented (`docs/operator-guide.md` or `docs/troubleshooting.md`)

**Checkpoint**: owner sees, worker gets, audit proves the same text.

## Phase 7: Polish and close-out

- [X] T023 [P] Document informed retries in `docs/strategies.md` (the retry section: what the next attempt is told, what is never shown, how to turn it off) and `FORGE_RETRY_FEEDBACK` in `docs/targets.md`; keep `internal/cli/docs_test.go` passing
- [X] T024 [P] Add a line to `docs/release-notes.md` for 051
- [X] T025 Run `go vet ./... && go test ./...` and the image tests if any image script changed (`pilot/images/tests/`); fix failures
- [X] T026 Run quickstart §1–§2 and record the output in `specs/051-informed-retries/evidence/` (no hidden-test output)
- [ ] T027 **Owner** Live retry (SC-004): the next item attempt that fails grading (documcp 007 US1 after its replan) shows the summary at the pause and in attempt 2's prompt, and the run's audit passes; record run id and audit result (no test output) in `specs/051-informed-retries/evidence/`
- [ ] T028 Run `speckit-roadmap-debrief` for 051 and propose the status change to the owner

## Dependencies & Execution Order

- Phase 1 → Phase 2 → US1 (Phase 3) → US2 (Phase 4) and US4 (Phase 5) → US3 (Phase 6) → Polish.
- US2 and US4 both extend `Build` in the same file: do them one after the other.
- US3 needs US4 so the pause never shows unfiltered text.
- T027 needs the merged change and a real failing attempt.

## Parallel Opportunities

- T002 with T001; T005 with T003–T004.
- Test tasks marked [P] (T007, T008, T013, T015, T019, T020) can be written while the previous phase is implemented.
- T023 and T024 together.

## Implementation Strategy

1. **MVP**: Phases 1–3 plus Phase 5 (US1 with the filter): a G4 failure reaches the next prompt safely.
2. Add US2 (endings without a grade), then US3 (pause, evidence, audit).
3. Polish, then the owner's live retry (T027) and the debrief (T028).
