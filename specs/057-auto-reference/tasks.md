# Tasks: Automatic reference change (057)

**Input**: [spec.md](spec.md), [plan.md](plan.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/cli.md](contracts/cli.md), [quickstart.md](quickstart.md)
**Tests**: included — the spec's isolation guarantees (SC-002) are only met when a test proves them.

## Phase 1: Setup

- [X] T001 Add profile and forge.env keys `FORGE_REFERENCE_MODEL`, `FORGE_REFERENCE_MIN_TASKS` (default 5) and `FORGE_REFERENCE_AUTO` (`on`|`off`, default `off`) to `Target` and its parser in internal/config/targets.go, with parse tests in internal/config/targets_test.go
- [X] T002 [P] Add the reference codes of data-model.md (`REFERENCE_EXISTS`, `REFERENCE_NONE_RECORDED`, `REFERENCE_NO_HIDDEN_TESTS`, `REFERENCE_MODEL_SAME`, `REFERENCE_BASE_FAILS`, `REFERENCE_ISOLATION`, `REFERENCE_CAPPED`, `REFERENCE_NOT_BUILT`, `REFERENCE_BUILT`) with their one-line explanations in internal/author/refcodes.go

## Phase 2: Foundational (blocks every story)

- [X] T003 Implement `Config.ReferenceModel(t)` (profile `FORGE_REFERENCE_MODEL`, then forge.env's, then the second model of `Models(t)`) and `ReferenceModelProblem(t)` (`REFERENCE_MODEL_SAME` when it equals `Models(t)[0]` or none exists; free or contributor models refused for private targets, as `AuthorModelProblem`) in internal/config/models.go, with tests in internal/config/models_test.go
- [X] T004 [P] Implement the reference preamble in internal/author/refneed.go: `WritePreamble(model, specSHA, base string, checks []string) []byte` producing the five lines of data-model.md (`Chalkeus-Reference: v1`, `Model:`, `Spec-SHA256:`, `Base:`, `Checks:`) and a blank line, and `ParsePreamble([]byte) (Preamble, bool)` (false for a hand-written reference); test in internal/author/refneed_test.go that `git apply --check` accepts a patch with the preamble (R5)
- [X] T005 Implement `ReferenceNeed(t, item, slice, specSHA, tasks int, hidden HiddenState, ref []byte, noneRecorded bool) Need` in internal/author/refneed.go with fields `needed`, `reason`, `hidden_tests` (`merged`·`draft_open`·`none`), `reference` (`none_file`·`present`·`stale`·`none_recorded`), `tasks`, `min_tasks`; a forge-built reference with a different `Spec-SHA256` is `stale` and counts as missing; table tests for every rule in internal/author/refneed_test.go
- [X] T006 Add the loader for `ReferenceNeed`'s inputs in internal/author/refneed.go: companion overlay folder present (merged), an open author PR for the item or slice (`OpenAuthorPRs`), the file at `CompanionReferencePath`, `reference: none` from internal/readiness/proof.go, and the item's or slice's task count from readiness

## Phase 3: User Story 1 — Forge writes the missing reference and offers it for review (P1) 🎯 MVP

**Goal**: one command builds a reference in the worker's sandbox and opens a companion PR.
**Independent test**: quickstart step 3 on a test target: exit 0, `REFERENCE_BUILT`, a companion PR whose file starts with the preamble; `author prove` passes after merge.

- [X] T007 [P] [US1] Add the grader `candidate` flag in pilot/images/tools/grade.py: in the attempt flow, when `meta["candidate"]`, `visible_and_hidden` returns after G4 and the earlier-slice check (G8) and adds `G5_hidden_tests: skipped` ("candidate reference: hidden tests not used"); `expected` keeps G5 but `passed` ignores a skipped G5 only in candidate mode; never open `/grading/overlay*` in candidate mode
- [X] T008 [P] [US1] Grader tests in pilot/images/tests/test_grade_candidate.py: a passing candidate is `pass` with G5 `skipped`; a failing G4 is `fail`; the candidate flow never reads an overlay (a poisoned `/grading/overlay.tar` that would fail if opened)
- [X] T009 [US1] Add `Candidate bool` to `grader.ItemGrading` in internal/grader/item.go: meta `"candidate": true`; refuse (error) to stage `overlay.tar` or `earlier-*.tar` hidden content other than earlier slices' when `Candidate` is set; test in internal/grader/item_test.go
- [X] T010 [US1] Implement `P.BuildReference(dir, id, item string, res readiness.Result, model string) (BuildResult, error)` in internal/pipeline/reference.go: the `itemCheck` preparation without an overlay (baseline G4 must pass, else `REFERENCE_BASE_FAILS`), the attempt model set to `model` in run state, one `worker.RunAttempt`, then `grader.GradeItem` with `Candidate: true`; returns the report, spend, outcome and the path of the worker's change bundle
- [X] T011 [US1] Produce the patch host-side in internal/pipeline/reference.go: clone the base bundle to a temp dir, fetch the change bundle, `git diff <base> <graded>`, prepend `WritePreamble`; delete the change bundle, the inputs folder and the temp clone before returning; the patch is returned in memory only (R7)
- [X] T012 [US1] Implement the reference PR in internal/author/refbuild.go reusing `openPR`/`commitAndOpen` from internal/author/submit.go: branch `reference/<target>-<item>[-<slice>]-<short spec sha>`, one file at `CompanionReferencePath`, title `reference(<item>): <target> [<slice>] reference change (forge-built)`, body with model, spec hash, base commit, checks passed, tokens, cost and duration, and the next command (`author prove`); never merges
- [X] T013 [US1] Implement `author.Build(ctx, e Env, item, slice string, replace bool, startedBy string) (*ReferenceBuild, error)` in internal/author/refbuild.go: need → model problem → `BuildReference` → PR → write `reference.json` (the `ReferenceBuild` record of data-model.md: `result` one of `built`·`not_built`·`capped`·`refused`·`harness_error`; `patch` holds `{sha256, bytes, files}` only) under `<author state>/references/<target>/<id>/`
- [X] T014 [US1] Add `./chalkeus forge author reference --target --item [--slice] [--replace] [--json]` in internal/cli/author.go with the exit codes and terminal output of contracts/cli.md (codes, check ids, hashes, sizes, model, spend, PR link; never patch text or test names)
- [X] T015 [US1] Add `reference` to the `author` subcommands checked by `TestCommandAudit` in internal/cli/command_audit.go (stays `ClassAsk`) and the matching `.claude/settings.json` rule if the test requires one
- [X] T016 [US1] Flow test with fakes in internal/author/refbuild_test.go: refusals for each need rule and for `REFERENCE_MODEL_SAME` start no Job; a passing build opens one PR with the preamble; `--replace` replaces an existing reference

## Phase 4: User Story 2 — The reference never sees, and is never judged by, the hidden tests (P1)

**Goal**: the build and its grading are provably free of hidden tests; workers never get the reference.
**Independent test**: quickstart step 4: P11, P11r, R01 and R02 pass in `reference.json`; the grader inputs hold no `overlay.tar`; the evidence folder holds no patch or bundle.

- [X] T017 [P] [US2] Implement R01 in internal/checks/reference.go: the build namespace's ConfigMaps, staged inputs and prompt hold no path or content hash of any file in the item's companion folder (overlay, acceptance map, proofs, references, earlier slices); tests in internal/checks/reference_test.go
- [X] T018 [P] [US2] Implement R02 in internal/checks/reference.go: `HiddenTestsAbsent` applied to the build's grading namespace (ConfigMaps and staged list); tests in internal/checks/reference_test.go
- [X] T019 [US2] Run R01 with P01–P11r on the build namespace (the live worker checks: after inputs are staged, while the worker runs, as for every attempt) and R02 on the grading inputs before the grader starts, in internal/pipeline/reference.go; any fail discards the build before grading or publishing and returns `REFERENCE_ISOLATION`; record every row in `reference.json`
- [X] T020 [US2] Test in internal/pipeline/reference_test.go that a forced R01 or R02 failure starts no worker or grader and returns `REFERENCE_ISOLATION`, and that the evidence folder holds no `*.bundle`, `*.patch` or inputs folder after a build
- [X] T021 [US2] Test in internal/checks/reference_test.go that a forge-built reference merged to the companion is caught by P11r if it ever reached a worker's inputs (the existing check, exercised with a preamble-bearing patch)

## Phase 5: User Story 3 — A reference that can't be built warns early (P2)

**Goal**: an unbuildable item is reported before any graded worker attempt.
**Independent test**: quickstart step 5: exit 1, `REFERENCE_NOT_BUILT` with failed check ids and the hint; no PR.

- [X] T022 [US3] On a failed or capped build, in internal/author/refbuild.go, return `REFERENCE_NOT_BUILT` or `REFERENCE_CAPPED` with 051's safe summary from internal/retryfeedback (failed check ids, cap, visible test tail; nothing from G5) and the hint "no reference passing the project's own checks could be built; the spec, plan or tasks may not be buildable yet"; open no PR; exit 1 in internal/cli/author.go
- [X] T023 [P] [US3] Cover the unbuildable case without a fixture item (revised: `author` refuses the fixture target, whose runs grade with a built-in hidden test, not a companion): pilot/images/tests/test_grade_candidate.py `test_a_candidate_breaking_the_projects_tests_fails` and internal/author/refbuild_test.go `TestBuildNotBuilt`; the live check is quickstart step 5 on a real target item
- [X] T024 [US3] Test in internal/author/refbuild_test.go that a not-built result opens no PR, writes `reference.json` with `result: not_built`, and that a second command run for the same spec hash is allowed (owner-driven)

## Phase 6: User Story 4 — Automatic drafting asks for a reference when one is needed (P3)

**Goal**: `author watch` starts reference builds by itself under the owner's opt-in.
**Independent test**: quickstart step 6: one pass opens both PRs; a second pass starts no second build.

- [X] T025 [US4] Add a reference pass to `Pass` in internal/author/watch.go: for each candidate item (and current slice) with `ReferenceNeed.needed` and the target's `FORGE_REFERENCE_AUTO=on`, call `Build` with `startedBy: watch` unless a `reference.json` exists for that item, slice and spec hash (any result); no automatic retry (R8)
- [X] T026 [US4] Tests in internal/author/watch_reference_test.go: off by default; on → one build; second pass → none; below `FORGE_REFERENCE_MIN_TASKS` → none
- [X] T027 [P] [US4] Add `doctor` rows `reference model` and, with `--item`, `reference` (from readiness alone: proven, `reference: none`, no hidden tests, or buildable; `author reference` gives the full answer) in internal/cli/doctor_author.go, with tests in internal/cli/doctor_author_test.go

## Phase 7: Polish & cross-cutting

- [X] T028 [P] Document the command, settings, codes and privacy rules in docs/operator-guide.md and docs/targets.md; add a release-notes entry in docs/release-notes.md (the docs check in internal/cli/docs_test.go must pass)
- [X] T029 [P] Update .claude/skills/test-author/SKILL.md and .claude/skills/forge/SKILL.md: when an item has no reference, the owner may run `author reference`; the test author still never sees it
- [ ] T030 Re-pin the grader image after T007 through the pilot-images workflow (images.lock PR) and run `./chalkeus forge up`
- [X] T031 Run `go vet ./... && go test ./...` and the grader tests (`python3 -m unittest` in pilot/images/tests); run quickstart steps 1–6 on a test target (unit and grader tests done; the live steps are T032)
- [ ] T032 Live check (FR-014, SC-001, SC-005): build a reference for the next documcp item or slice that needs one; record interactions, spend and duration in 055's log against 007 US3's seven hand-offs

## Dependencies

- Setup (T001–T002) → Foundational (T003–T006) → US1.
- US1 (T007–T016) is the MVP. US2 (T017–T021) hardens US1 and must be done before any live build (T032). US3 (T022–T024) needs T013. US4 (T025–T027) needs US1–US3.
- T030 needs T007; T032 needs T030 and US2.

## Parallel opportunities

- T002 with T001; T004 with T003.
- In US1: T007, T008 (grader, Python) alongside T009–T012 (Go).
- In US2: T017 and T018.
- T023 alongside T022; T027 alongside T025–T026; T028 and T029 any time after US1.

## Implementation strategy

1. MVP = Phases 1–3 plus Phase 4 (isolation is part of the minimum: a build without R01/R02 must not run on a real target).
2. Then US3 (early warning), then US4 (automatic), then polish and the live check.
