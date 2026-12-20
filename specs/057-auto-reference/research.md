# Research: Automatic reference change (057)

## R1 — Where the reference is built

- **Decision:** a *run-less worker attempt*. `pipeline.P.BuildReference` prepares the item exactly as
  `itemCheck` does for `author check` (snapshot, grading namespace, toolchain probe, target proxies,
  prefetch, baseline) in the build's own evidence folder, then calls `worker.RunAttempt` once with
  the reference model. The worker namespace, manifests, proxy (model host + the target's declared
  registries) and prompt (`prompt.BuildItem`) are the worker's own.
- **Rationale:** FR-002 asks for the worker's isolation *and* inputs. Reusing `worker.RunAttempt`
  gets both, plus the existing P01–P11r checks, with no new manifests (C-06 portability: the worker
  manifests already pass under OpenShift's restricted SCC).
- **Alternatives:** the test author's Job (`author.RunJob`, checks A01–A05). Rejected: its egress
  is the model host only (no registries, so it can't install dependencies), its prompt and
  workspace are the test author's, and a third Job kind would need its own isolation checks. A
  full `forge run` in a "reference" mode was rejected: it would need mode approval, target
  publishing and audit rows that don't apply.

## R2 — How the reference is judged without the hidden tests

- **Decision:** a grader **candidate** flag on the attempt mode. Meta `"candidate": true` runs
  G1–G4 and G8 exactly as for an attempt and records G5 as `skipped` ("candidate reference: hidden
  tests not used"); G5 is removed from the checks that must pass. Host side, no `overlay.tar` is
  written for the build, and a new check (R02) asserts the grader's staged inputs hold no hidden
  test file (`HiddenTestsAbsent` over the grading namespace's ConfigMaps and staged list).
- **Rationale:** FR-005 and SC-002. Not staging the overlay is stronger than ignoring it.
- **Alternatives:** a new grader mode with its own flow (duplicates G1–G4/G8); running G5 and
  discarding the result (the hidden tests would touch the candidate, which the spec forbids).

## R3 — The reference model

- **Decision:** `Config.ReferenceModel(t)`: the profile's `FORGE_REFERENCE_MODEL`, then forge.env's,
  then the **second** model of the target's list (052 `Models(t)`). `ReferenceModelProblem` refuses
  `REFERENCE_MODEL_SAME` when it equals `Models(t)[0]` or none exists, and reuses
  `AuthorModelProblem`'s free/private rules (a private target never uses a free or contributor
  model).
- **Rationale:** FR-003; documcp's list already has four models, so no new setting is needed there.

## R4 — What "needs a reference" means

- **Decision:** `author.ReferenceNeed(t, item, slice)` → `{Needed bool, Reason string}`. Needed
  when: hidden tests are merged (the overlay folder is on the companion's default branch; an open
  author PR alone is refused, because the isolation checks P11 and R01 need the merged tests'
  paths: PR review, 2026-12-17), no reference file at `CompanionReferencePath`, no `reference: none`, and the item
  or slice has at least `FORGE_REFERENCE_MIN_TASKS` tasks (default 5). A forge-built reference whose
  recorded spec hash differs from today's counts as missing (stale).
- **Rationale:** FR-001, FR-011, edge case "spec changed". The task count comes from the slice's
  phases (026) or the whole `tasks.md`, already parsed by readiness.

## R5 — Recording provenance inside the patch

- **Decision:** the patch starts with a preamble that `git apply` ignores:
  `Chalkeus-Reference: v1`, `Model:`, `Spec-SHA256:`, `Base:`, `Checks: G1 G2 G3 G4 G8`. Hand-written
  references have no preamble and are never treated as stale.
- **Rationale:** the companion stays one file per reference (041 layout); no sidecar to keep in
  step. Verified behaviour: `git apply` skips text before the first `diff --git` line.

## R6 — Publishing

- **Decision:** reuse `author.openPR`/`commitAndOpen` with the test author's GitHub identity
  (`author.Identity`), branch `reference/<target>-<item>[-<slice>]-<short spec sha>`, one file at
  `CompanionReferencePath`. Forge never merges (C-05). The PR body carries model, spec hash, base
  commit, checks passed, tokens, cost and duration; never test names.
- **Rationale:** the identity already writes to the companion for `author submit`; no new
  credential (C-04).

## R7 — Privacy of the reference (FR-009)

- **Decision:** the build's evidence folder lives under the author state root (like `author check`
  evidence, outside `specs/*/evidence`). It keeps `reference.json` (hash, size, model, result,
  spend, checks) and the worker's report, and **deletes** the worker's change bundle and the
  inputs folder after the patch is produced. The patch exists only in memory until it is committed
  to the companion branch. Terminal output prints the hash and size only.

## R8 — Automatic starts (FR-012) and Constitution V

- **Decision:** `author watch` starts a reference build only when the target also has
  `FORGE_REFERENCE_AUTO=on` (default off), at most once per item, slice and spec hash (recorded like
  `AutoDrafted`). No automatic retry.
- **Rationale:** Constitution V forbids starting loops on the system's own initiative unless the
  owner granted it per decision; 024 set the precedent with `FORGE_AUTHOR_AUTO`. A separate opt-in
  keeps spending on references a distinct owner decision.

## R9 — Command and harness

- **Decision:** `./chalkeus forge author reference --target T --item NNN [--slice USn] [--replace]`.
  It is under `author`, already `ClassAsk` in the command audit, so the harness asks first (FR-013);
  the audit table gains no new top-level entry, but `TestCommandAudit`'s subcommand list is updated.
- **Session rule:** the command never reads or prints hidden tests, so it may run from the driving
  session or the test author's; its output is codes, hashes and check names only.

## R10 — Caps

- **Decision:** the build uses the target's worker limits (spend cap, token cap, deadline) for one
  attempt (SC-005), recorded in `reference.json`. 055 compares them with manual reference time
  (FR-014).

## R11 — The two new isolation rows

- **R01**: the build's staged inputs and prompt hold no companion file: no hidden test path or
  content hash from the item's overlay or earlier slices, no acceptance map, no proof, no
  reference (P11 and P11r already cover the item's own overlay and reference; R01 extends the list
  to the whole companion item folder).
- **R02**: the build's grading namespace holds no hidden-test file in its ConfigMaps or staged
  inputs (`HiddenTestsAbsent` pointed at the grader instead of the worker).
