# Research: Per-item budget and deadline (059 part 2)

## R1. Where the lines live and how they are read
- **Decision**: under the entry's Notes, read by part 1's `ParseRunChoices`, extended with
  `Budget`, `Deadline` and `Budget recommended`.
- **Rationale**: part 1 established that a new field line makes `spec status` 0.6.1 fatal
  (`SS_ITEM_MALFORMED`); one parser keeps one format rule.
- **Alternatives**: a separate parser (duplicates the entry and Notes scoping); new fields (fatal).

## R2. Where the maximums live
- **Decision**: two optional target profile settings, `FORGE_MAX_SPEND_CAP_USD` and
  `FORGE_MAX_WORKER_DEADLINE_S`. Absent, the maximum is the default. A maximum below the default
  is refused by the profile check (`CheckTarget`), so a run never starts with an impossible limit.
- **Rationale**: the owner's decision names target limits; targets already hold the deadline
  override. Operator-wide ceilings were not asked for.
- **Owner decision** (2026-12-20, plan review): target profile only.
- **Alternatives**: forge.env ceiling too (declined by the owner); no maximum (owner
  rejected: an item could raise freely).

## R3. Fixing the spend cap per run
- **Decision**: the stored run budget (030, `run.json` `budget`) gains `spend_cap_usd` and the
  sources; `worker.go` reads `SPEND_CAP` from it instead of forge.env each time it stages.
- **Rationale**: FR-003 says the values are fixed at run start. Today the deadline is (030), the
  spend cap is not: a forge.env edit mid-run changes later attempts. A run started before this
  feature has no stored spend cap and falls back to forge.env, as today.
- **Alternatives**: store it only in `run_choices` (two sources of truth for the worker).

## R4. Values and floors
- **Decision**: `Budget:` accepts `$3`, `$2.50`, `2.5` (US dollars, > 0, at most 2 decimals).
  `Deadline:` accepts `60m`, `90 min`, `1h30m`, `2h`; the floor is the worker's stop margin
  (`SoftMarginS`, 120 s) plus 300 s, so 7 minutes. Duplicates or other forms: `ITEM_BUDGET_INVALID`.
- **Rationale**: a deadline under the stop margin would stop the agent before it starts (spec edge
  case); human-friendly forms match how the owner writes them.

## R5. The recommendation
- **Decision**: a new read-only `forge budget --recommend --target <t> --item <NNN> [--json]`
  reads 052's results reader for the target's passing attempts; with at least 2, it takes the
  highest spend and the longest minutes, adds 25%, rounds up to $0.25 and a whole minute, and caps
  at the maximums; otherwise the defaults with "too little history on this target". Reasons cite
  the counts and the highest values; `Risk: high` is noted, not used.
- **Rationale**: owner decision (2026-12-20, plan review): a separate command; keeping
  `forge models` about models keeps each answer short.
- **Alternatives**: `forge models --recommend --budget` (one command, mixed answers).
- **Classification**: `budget` is ClassFree in `command_audit.go` (reads only), with the test that
  keeps the audit complete.

## R6. The retry diagnosis
- **Decision**: when 033 recommends raising the budget on a deadline or spend stop, it names the
  item's Notes line with a suggested value (the current value plus 50%, capped at the maximum) and
  the maximum; at the maximum it says so and suggests nothing. A memory stop keeps the existing
  `FORGE_WORKER_MEMORY` profile advice (memory is not an item choice).
- **Rationale**: FR-009; one line the human can paste.

## R7. The audit row
- **Decision**: new AU16, present only when the run recorded a budget with a spend cap: every
  staged attempt's `manifests.yaml` has `activeDeadlineSeconds` equal to the run's deadline and
  `PILOT_SPEND_CAP_USD` equal to the run's spend cap, and neither recorded value exceeds its
  recorded maximum. Tamper test: edit the manifest or raise the recorded value above the maximum.
- **Rationale**: FR-008; the manifest is what the cluster ran. AU15 stays about models.
- **Token cap**: out of scope; it stays forge.env's and the mode shows it unchanged.
