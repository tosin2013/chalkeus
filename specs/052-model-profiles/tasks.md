# Tasks: Model profiles (052)

**Input**: [spec.md](spec.md), [plan.md](plan.md), [research.md](research.md),
[data-model.md](data-model.md), [contracts/cli.md](contracts/cli.md)

## Phase 1: Setup

- [X] T001 Target profile keys `FORGE_MODELS` (`PILOT_MODELS`) and `FORGE_PRIVATE` (`PILOT_PRIVATE`, on|off, default off) in internal/config/targets.go, with validation (each entry `<provider>/<model>`); test in internal/config/targets_test.go

## Phase 2: Foundational

- [X] T002 internal/config/models.go: `(*Config).Models(t Target) []string` (list, else `[FORGE_MODEL]`), `Providers()` (ids with baseURL and key file in opencode.json), `ProviderOf(model)`, `IsFree(model, entry)`; tests in internal/config/models_test.go
- [X] T003 internal/catalog/catalog.go: fetch `https://models.opencode.ai/api.json` into `<config>/catalog/api.json` (timeout, size cap), `Load()` from cache with age, `Lookup(provider, model)` → Entry{Name, ToolCall, Context, Output, Status, ReleaseDate, Free}; tests with a small testdata catalogue in internal/catalog/catalog_test.go
- [X] T004 internal/config/models.go: `AttemptModelDir(model, entry, dst)` writes `opencode.json` with only that provider (settings kept, `"model"` set, the model's entry from the catalogue) and copies only its key file (0600, dir 0700); test that the folder holds exactly one provider and one key file and no other key

## Phase 3: User Story 1 — Choose the model per target (P1) 🎯 MVP

- [X] T005 [US1] internal/pipeline/models.go: the run's model list stored in `run.State["models"]` at start (kept on resume); `attemptModel(run, task, n)` and `setAttemptModel` (`state.attempt_models`, event `attempt_model`); tests in internal/pipeline/models_test.go
- [X] T006 [US1] Refuse an item run before any worker when a listed model's provider isn't configured, or it is free/contributor without the opt-in (always for `FORGE_PRIVATE=on`), or has no catalogue entry; in internal/pipeline/item.go; tests
- [X] T007 [US1] internal/worker/worker.go: the Secret `model-key` from the attempt's folder (T004), `PILOT_MODEL` = the attempt's model; the run's evidence gets `catalog.json` with the entries used; test with the fake cluster that the Secret files hold one provider
- [X] T008 [US1] Mode line for item runs: `model: <m> (list: a, b)` in internal/pipeline/item.go `modeExtra` and the GitHub mode text; test
- [X] T009 [US1] internal/config/import.go (+ import_login.go): `--add` merges a provider into the existing opencode.json and copies its key file; refuses an existing provider without `--force` (which replaces that provider only); adds the host to `FORGE_MODEL_EGRESS_HOSTS` without duplicates; flag in internal/cli/commands.go; tests

## Phase 4: User Story 2 — Pick the model at each retry (P1)

- [X] T010 [US2] internal/decisions/decisions.go: `RecordWithModel` (approval record carries `model`; refused with exit 2 when not in the run's list); `forge approve … retry --model <m>` flag in internal/cli; tests
- [X] T011 [US2] internal/pipeline/pipeline.go `confirmRetry`: add "The retry will use <m> (list: …; change with `--model`)" to the note; after approval, set attempt n's model from the approval's `model` or the default (next listed, else last); tests
- [X] T012 [US2] internal/ghloop/approve.go: `/approve retry model=<m>` accepted as the retry answer with a model; unlisted → `model_not_listed`; the found approval carries the model into the record; vectors in specs/004-github-loop/contracts/vectors/approvals.json stay passing; new tests
- [X] T013 [US2] internal/audit/models.go: AU15 "every attempt used a model of its target's list" (row only when run.json has `models`); hooked in internal/audit/audit.go; tests

## Phase 5: User Story 3 — Know what can be used (P2)

- [X] T014 [US3] internal/cli/doctor_models.go: per listed model: provider configured, catalogue entry (fail missing / no tool calls, warn deprecated), free without opt-in fails, key probe (`ProbeModelAs` for any configured provider); called from internal/cli/doctor.go; tests
- [X] T015 [US3] internal/config: `ProbeModelAs` and `AuthorModelProblem` accept any configured provider (041 relaxed); author Job uses the attempt-folder files for its model (internal/cli/author.go, internal/author/job.go); tests updated
- [X] T016 [US3] internal/cli/models.go: `forge models --available [--provider] [--new] [--json]` (fields per contracts/cli.md; `seen.json` for `--new`); classified Free in internal/cli/command_audit.go; tests

## Phase 6: User Story 4 — Free models for testing (P2)

- [X] T017 [US4] Mode line says "free model: may train on requests" for free/contributor models; test (covered with T006 refusals)

## Phase 7: User Story 5 — Results record (P3)

- [X] T018 [US5] internal/cli/models.go: `forge models [--target] [--since] [--from] [--json]` reading run folders (attempt models, grade check results, spend, times); older runs use the run's recorded model, else "unknown"; private targets only by name; byte-identical `--json`; test on testdata run folders including a hidden-test-name scan

## Phase 8: Polish

- [X] T019 [P] Docs: docs/targets.md (`FORGE_MODELS`, `FORGE_PRIVATE`), docs/providers.md (several providers, `--add`, catalogue), docs/operator-guide.md (retry `--model`, `forge models`, AU15 row), docs/release-notes.md
- [X] T020 `go vet ./... && go test ./...` pass; `spec status` shows no new error diagnostics
- [ ] T021 Live: documcp 007 US2 on an OpenCode Go model with DeepSeek kept for other targets; record safe evidence in specs/052-model-profiles/evidence/ (owner run)
- [ ] T022 Debrief against roadmap 052 (`/speckit.roadmap.debrief`)

## Dependencies

T001 → T002 → T004 → T005–T009 (US1) → T010–T013 (US2). T003 before T004, T006, T014, T016.
US3–US5 after US1. MVP for the documcp US2 run: Phases 1–4.
