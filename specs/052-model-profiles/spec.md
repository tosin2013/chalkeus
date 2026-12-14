# Feature Specification: Model profiles

**Feature Branch**: `052-model-profiles`

**Created**: 2026-12-14

**Status**: Draft

**Input**: Roadmap item 052 (`.specify/memory/roadmap.md`, 1.55.0): a model list per target, a
model per attempt, the choice at each retry; doctor checks the listed models against OpenCode's
catalogue; `forge models` lists the providers' models and keeps a results record per model.

## Background

Every run of every target uses one model (`FORGE_MODEL` in forge.env). On 2026-12-14 the owner
wanted to try an OpenCode Go model for documcp 007 US2, after US1 passed on
`deepseek/deepseek-v4-pro` (run `20261214T202817Z`) following two failed attempts on the same
model. Doing that today means switching every target, the private one included, and replacing
the provider setup by hand. The owner also wants free models for cheap testing of forge itself,
a way to see which models a provider offers, and a record of how each model did, for research
when new models come out.

This is the part of roadmap 020 that needs no budget work; 020 keeps prices, allowances and
budgets.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Choose the model per target (Priority: P1) 🎯 MVP

The owner sets `FORGE_MODELS=opencode-go/glm-5.4,opencode-go/kimi-k3.1-pro` in documcp's target
profile. documcp's runs use those models; every other target keeps forge.env's `FORGE_MODEL`.
The mode the owner approves shows attempt 1's model.

**Why this priority**: without it, trying a model on one target changes every target.

**Independent Test**: two targets, one with a list and one without; start a run on each; the
mode of each names its own model, and each worker's config holds only that model's provider.

**Acceptance Scenarios**:

1. **Given** a target with `FORGE_MODELS`, **When** a run starts, **Then** the mode shows the
   list's first model as attempt 1's model and the evidence records it.
2. **Given** a target without a list, **Then** it uses `FORGE_MODEL` exactly as today.
3. **Given** a listed model whose provider isn't configured (no key or model host), **Then** the
   run is refused before any worker starts, with the provider named.
4. **Given** forge.env's provider is DeepSeek and documcp lists OpenCode Go models, **Then**
   documcp's worker gets only OpenCode Go's key and config, and another target's worker gets only
   DeepSeek's.

---

### User Story 2 - Pick the model at each retry (Priority: P1)

At the retry pause, next to 051's failure summary, forge shows the model the retry will use (the
next one in the target's list, or the same model when the list has one). The owner approves as
is or names another model from the list, in the terminal, through the harness, or on GitHub.

**Why this priority**: the moment a model fails is when the owner wants to switch.

**Independent Test**: a run whose attempt 1 fails; the pause shows the next model; approve the
retry with another listed model; attempt 2's evidence and worker config use that model; a model
not in the list is refused.

**Acceptance Scenarios**:

1. **Given** a failed attempt and a two-model list, **Then** the pause says "The retry will use
   <second model>".
2. **Given** `approve retry --model <listed model>` (or `/approve retry model=<listed>` on
   GitHub), **Then** the retry uses it and the approval records it.
3. **Given** a model that isn't in the target's list, **Then** the approval is refused and the
   run stays paused.
4. **Given** a completed run, **Then** the audit shows every attempt used a model of its
   target's list.

---

### User Story 3 - Know what can be used (Priority: P2)

`./chalkeus forge models --available [--provider <p>] [--new]` lists each configured provider's
models from OpenCode's public catalogue: tool calls, context size, free or contributor, release
date, deprecated, whether the worker's OpenCode knows it, which targets list it. `--new` shows
models released or first seen since the last listing. `forge doctor --target <t>` checks each
listed model the same way.

**Why this priority**: the owner needs to know what exists before choosing; models change often.

**Independent Test**: with a saved catalogue file, the listing shows the expected flags; a
deprecated or no-tool-call model listed by a target makes doctor warn or fail; `--new` after a
listing shows only models added since.

**Acceptance Scenarios**:

1. **Given** a listed model without tool calls, **Then** doctor fails for that target.
2. **Given** a listed deprecated model, **Then** doctor warns.
3. **Given** a listed model the catalogue doesn't have, **Then** doctor fails, naming it.
4. **Given** a listed model the worker's OpenCode doesn't know but the catalogue has, **Then**
   doctor passes and says forge will write its entry for the worker.
5. **Given** no network, **Then** listing and doctor say the catalogue couldn't be fetched and
   use the last saved copy if there is one, saying how old it is.

---

### User Story 4 - Free models for testing (Priority: P2)

On the fixture or a public target, the owner lists a free model (`opencode-go/…-free`) with
`FORGE_ALLOW_FREE_MODELS=on`, and runs forge cheaply. The worker's OpenCode doesn't know the
model, so forge writes its entry from the catalogue into the attempt's config.

**Why this priority**: cheap test runs of forge itself; the owner asked for it.

**Independent Test**: a target listing a free model without the opt-in is refused; with it,
the attempt's config carries the model's entry from the catalogue copy the run saved.

**Acceptance Scenarios**:

1. **Given** a free or contributor model and no opt-in, **Then** the run is refused (and doctor
   fails) for that target.
2. **Given** the opt-in, **Then** the run starts and the mode says the model is free and may
   train on requests.
3. **Given** a model the worker's OpenCode doesn't know, **Then** the attempt's config holds its
   entry and the run keeps the catalogue copy it used in its evidence.

---

### User Story 5 - A results record per model (Priority: P3)

`./chalkeus forge models [--target <t>] [--since <date>] [--json]` prints, per model (and per
target and kind of item), facts from the run folders: attempts, items passed, passes on the
first attempt, which grading checks failed and how often, minutes, tokens and, where reported,
cost. No score, no ranking.

**Why this priority**: research when new models come out; useful only once runs use several
models.

**Independent Test**: on committed test run folders with two models, the report shows each
model's counts; `--json` twice gives the same bytes; the report contains no hidden-test name.

**Acceptance Scenarios**:

1. **Given** runs on two models, **Then** each model has its own rows with the right counts.
2. **Given** runs from before this feature (no per-attempt model), **Then** the run's model
   from its record is used, or "unknown" when there is none.
3. **Given** a private target, **Then** its rows appear only when it is asked for by name.
4. **Given** the same folders, **Then** `--json` is byte-identical.

### Edge Cases

- **Both `FORGE_MODEL` in a target profile and `FORGE_MODELS`**: the list wins; doctor warns.
- **A one-model list**: the retry uses the same model; the pause says so.
- **The list's last model failed**: the default for the next retry is the last model again.
- **The test author's model** (`FORGE_AUTHOR_MODEL`) may come from any configured provider;
  refused only when that provider isn't configured.
- **A provider added by import whose model host is already listed**: no duplicate host.
- **Importing a provider that already exists**: refused unless `--force`, which replaces only
  that provider.
- **Catalogue entry changed between doctor and the run**: the run uses the copy it saved at
  start; the evidence keeps it.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: A target profile MAY set `FORGE_MODELS`, a comma-separated ordered list of
  `<provider>/<model>`; the first is the default. Without it, `FORGE_MODEL` applies as today.
- **FR-002**: The operator's OpenCode config MUST be able to hold several providers;
  `forge import-opencode` MUST add a provider (its config and key file) next to the existing
  ones, and its model host MUST join `FORGE_MODEL_EGRESS_HOSTS`.
- **FR-003**: Each attempt's worker MUST receive only its model's provider in its config and
  only that provider's key; the existing credential check (P04) MUST still pass.
- **FR-004**: The mode MUST show attempt 1's model; the evidence MUST record each attempt's
  model.
- **FR-005**: The retry pause MUST show the retry's model (the next listed model, else the last)
  next to 051's summary; the retry approval MUST accept an optional model from the target's
  list (terminal, harness, GitHub) and refuse any other.
- **FR-006**: A run MUST be refused before any worker starts when a model it would use has no
  configured provider, or is free or contributor without the target's opt-in.
- **FR-007**: `forge doctor --target <t>` MUST check each listed model against OpenCode's public
  catalogue: fail when missing or without tool calls, warn when deprecated, and report whether
  the worker's OpenCode knows it.
- **FR-008**: When the worker's OpenCode doesn't know a listed model, forge MUST write the
  model's entry (base URL, model ID, limits) from the catalogue copy into the attempt's config,
  and the run MUST keep that copy in its evidence. The worker never fetches the catalogue.
- **FR-009**: `forge models --available [--provider <p>] [--new]` MUST list configured
  providers' models with the fields of US3, and MUST change no target's list.
- **FR-010**: `forge models [--target <t>] [--since <date>] [--json]` MUST print per-model facts
  from run folders (US5), with no score or ranking, no code, test names or hidden-test output,
  and private targets only by name; it writes nothing and makes no network call.
- **FR-011**: The audit MUST check every attempt used a model of its target's list (or the
  default when there is none).
- **FR-012**: Docs MUST describe `FORGE_MODELS`, the retry model choice, `forge models` and adding
  a provider (docs/targets.md, docs/providers.md, docs/operator-guide.md).

### Key Entities

- **Model list**: target, ordered models, free opt-in.
- **Attempt model**: run, attempt, model, chosen by (default, operator at mode, operator at retry).
- **Catalogue copy**: fetched time, source, the entries forge used.
- **Model results row**: model, target, item kind, attempts, passes, first-attempt passes,
  failed checks by name, minutes, tokens, cost when reported.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: documcp runs on an OpenCode Go model while every other target keeps its model, with
  no change to forge.env's `FORGE_MODEL`.
- **SC-002**: A retry can switch to another listed model in one approval, and a model outside
  the list is refused 100% of the time.
- **SC-003**: A worker's config and secrets hold exactly one provider in every attempt.
- **SC-004**: A free model the worker's OpenCode doesn't know runs on the fixture target.
- **SC-005**: After runs on two models, `forge models` shows each model's attempts and passes
  correctly, with no hidden-test name in its output.
- **SC-006**: `forge models --available --new` lists only models first seen since the previous
  listing.

## Assumptions

- The catalogue is `https://models.opencode.ai` (public, about 13 MB); forge fetches it on the
  operator's machine and keeps the last copy under the operator's config folder.
- Providers stay OpenAI-compatible endpoints OpenCode supports; subscription logins (039) are out.
- Prices in the catalogue are shown in listings only as facts; caps and budgets stay 020's.
- `/approve retry` on GitHub gains an optional `model=` argument; the approval is still the
  owner's (027 command audit is unchanged: `approve` is already Ask).
