# Feature Specification: Lessons loop

**Feature Branch**: `047-lessons-loop`

**Created**: 2026-12-14

**Status**: Draft

**Input**: Roadmap item 047 (`.specify/memory/roadmap.md`, 1.54.1): repeated failures become
proposed doc, config and planning changes that a human approves. `forge lessons` reads run
folders, finds patterns by fixed rules, names where the fix would go, and keeps a ledger of the
owner's decisions. Forge edits nothing.

## Background

The loop from "this failed on documcp" to "the docs and the planning rules changed" is run by
hand. One friction log and a handful of documcp runs produced the whole of `docs/strategies.md`
and roadmap items 029, 030, 033, 036, 040 and 041. That worked because the owner and agents sat
in the same chat; nothing makes the same pass happen for the next target.

It happened again on 2026-12-14 with documcp 007 US1:

- run `20261209T193754Z` stopped at its spend cap; run `20261214T154705Z` stopped at its
  deadline; run `20261214T165152Z` failed G4 in both attempts, each time on the worker's own
  server test whose child process was killed;
- attempt 2 had been told why attempt 1 failed (051's retry summary) and still repeated it;
- the fix was a planning change (documcp PR #259: start the child once, allow 240 s), found by
  reading the evidence by hand.

Two failures of the same check on the same item, one after the other, is exactly the pattern a
fixed rule can find. 051 informs the next attempt inside one run; this feature looks across runs
and tells the **owner** where a lasting fix belongs.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - See what keeps going wrong on a target (Priority: P1) 🎯 MVP

After a few runs, the owner runs `./chalkeus forge lessons --target documcp` and sees a short
list: each pattern seen in at least two runs (or attempts), with its evidence (run ids, attempt
numbers, counts), where the fix would go, and the suggested action in wording forge already uses.

**Why this priority**: this is the half of the loop that is mechanical today and done by hand.

**Independent Test**: on the committed 033 test data copied under three run ids, the report shows
the OOM pattern once, with three evidence entries, destination "target configuration: worker
memory", and 033's existing action text (roadmap acceptance (a)).

**Acceptance Scenarios**:

1. **Given** three runs whose attempts were killed for memory, **When** the owner runs
   `forge lessons --target <t>`, **Then** one lesson is printed with three evidence entries and
   the destination "target configuration: worker memory".
2. **Given** the pattern in one run only, **Then** it is printed as an "observation", not a
   lesson (acceptance (b)).
3. **Given** two runs with an egress refusal for the same host, **Then** one lesson names the host
   with the destination "target configuration: egress hosts, a human edit" and never allows the
   host (acceptance (c)).
4. **Given** two attempts of the same item (or slice) that failed the same grading check, in one
   run or across runs, **Then** one lesson names the item, slice and check, with the destination
   "this target's planning: tasks" (the documcp 007 US1 case).
5. **Given** the same pattern on two targets, **Then** one lesson per target, each with a
   "seen on 2 targets" note (acceptance (d)).

---

### User Story 2 - Record what the owner decided (Priority: P1)

The owner decides each lesson: `forge lessons decide <id> accepted|declined|deferred [--note …]`.
The decision goes in a local ledger. A declined lesson is not shown again unless its count grows
by N more runs; a deferred one shows with its age.

**Why this priority**: without a record, the same finding is rediscovered every time, and the
owner can't see what was already handled.

**Independent Test**: decide a lesson `declined`; the next report hides it; add N more matching
runs; it shows again with its history.

**Acceptance Scenarios**:

1. **Given** a lesson id, **When** the owner runs `decide <id> declined` through the harness or a
   terminal, **Then** one ledger line is written (id, decision, channel, note, time) and nothing
   else (acceptance (g)).
2. **Given** no approval channel (no terminal, not approved in the harness), **Then** `decide` is
   refused and writes nothing.
3. **Given** a declined lesson whose count later grows by N runs, **Then** it is shown again,
   marked "declined before".

---

### User Story 3 - Chalkeus's own defects become issue drafts (Priority: P2)

When a run fails because of Chalkeus itself (`bad_frame`, `no_result`, `grader_error`, or a
diagnosis `unknown_reason`), the report shows it after one run with the destination "Chalkeus
defect", a safe issue draft and the `gh issue create` command to run. Forge never files it.

**Why this priority**: defects block every target; one sighting is worth reporting. It is P2
because it is rarer than target patterns.

**Independent Test**: a run folder with a `bad_frame` failure gives a defect lesson whose draft
holds the failure code, step, Chalkeus version and commit and counts, and no target name, test
name or file content.

**Acceptance Scenarios**:

1. **Given** one run with `bad_frame`, **Then** a "Chalkeus defect" lesson with an issue draft
   and the command is shown.
2. **Given** a private target, **Then** the draft never names it.

---

### User Story 4 - The report is safe, repeatable and writes nothing else (Priority: P1)

The report holds ids, counts, reasons and times only. Running it twice on the same folders gives
the same bytes. It makes no network or model call and writes only the ledger.

**Why this priority**: lessons are read beside evidence that can carry hidden-test output; the
report must never become a leak, and C-16 requires deterministic, human-owned rules.

**Independent Test**: scan the report for each run's known hidden-test names (from
`companion.json`): none appear (acceptance (e)); `--json` twice is byte-identical (f); a test
lists every path the command can write and finds only the ledger (h, i).

**Acceptance Scenarios**:

1. **Given** run folders whose evidence holds hidden-test output, **Then** the report contains no
   hidden-test path, name or output, no diff or log line and no file content.
2. **Given** the same input, **Then** `--json` is byte-identical.
3. **Given** any run, **Then** the command writes no file in the repository, a target or the
   roadmap, and opens no network connection.

### Edge Cases

- **No runs, or none for the target**: "no runs found" and exit 0.
- **A run folder that can't be read** (partial, older format): skipped and counted ("2 run folders
  skipped"), never a crash.
- **Runs older than `--since`**: ignored.
- **`--from` several folders** (several evidence roots): read together; the same run id twice is
  counted once.
- **A run ended by `replan`**: still read; "ended for planning" is itself a signal.
- **The same failure in two attempts of one run** counts as two sightings of that item's pattern,
  but the "seen in N runs" line says one run.
- **An unknown signal kind** in newer evidence: ignored, counted under "unrecognised signals".

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: `./chalkeus forge lessons [--target <t>] [--since <date>] [--from <dir>…] [--json]`
  MUST read run folders (by default the operator's evidence folder) and print candidate lessons.
- **FR-002**: Lessons MUST come only from a fixed rule table in code (signal or check, threshold,
  destination, action text), one test per rule. No model, no free-text mining.
- **FR-003**: Rules MUST cover at least 033's diagnosis signals (`failed_checks`, `outside_paths`,
  `manifest_outside_paths`, `egress_refused`, `install_error`, `oom_killed`,
  `repeated_deadline`, `allowance`, `unknown_reason`), the same failing grading check on the same
  item or slice, replans, and stops at a spend, token or deadline cap.
- **FR-004**: A lesson MUST need at least N sightings for one target (default 2); fewer is an
  observation. Chalkeus-defect rules need one.
- **FR-005**: Each lesson MUST have a stable id (hash of rule and subject), a one-sentence pattern,
  evidence (run ids, attempt numbers, counts, times), a destination from the fixed list (this
  target's planning: spec or tasks; target configuration: allowed paths, egress hosts, budgets,
  toolchain; docs: `docs/strategies.md`, `docs/targets.md`, `docs/troubleshooting.md`; roadmap: a
  new item; constitution: only for a rule; Chalkeus defect), and a suggested action taken from
  033's existing wording.
- **FR-006**: The report MUST NOT contain diff lines, log lines, hidden-test paths or names, tokens
  or file contents; a test MUST scan it for the runs' hidden-test names.
- **FR-007**: The same input MUST give byte-identical `--json`.
- **FR-008**: `forge lessons decide <id> accepted|declined|deferred [--note …]` MUST be classed Ask
  in the command audit (027), be refused without an approval channel, and write only one line to
  the ledger (`lessons.jsonl` beside the operator's run folders, never in a repository).
- **FR-009**: A declined lesson MUST be hidden until its count grows by N; a deferred lesson MUST
  show with its age.
- **FR-010**: A Chalkeus-defect lesson MUST print an issue draft (failure code, step, Chalkeus
  version and commit, counts) and the `gh issue create` command, never naming the target, and
  forge MUST NOT file it.
- **FR-011**: The command MUST make no network or model call and MUST write no file except the
  ledger; a test MUST list every path it can write.
- **FR-012**: `forge status` MAY show "N candidate lessons for this target" (a count only).
- **FR-013**: The run-folder reader MUST be one shared function, so 046 can reuse it. 052's
  `forge models` results already read run folders (`internal/cli/models.go`); 047 MUST share that
  reader rather than add a third.
- **FR-014**: A lesson's evidence MUST name each attempt's model when the run recorded one (052),
  so "the same check failed twice" can be told apart from "it failed on two different models".

### Key Entities

- **Sighting**: one run or attempt's fact a rule matched: target, item, slice, run id, attempt,
  rule, subject (for example the host or the check), time.
- **Lesson**: rule, subject, target, sightings, count of runs, destination, action, stable id,
  observation or lesson, ledger state.
- **Ledger entry**: id, decision, channel, approver if known, note, time, count at decision.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: On the documcp 007 US1 evidence of 2026-12-14, the report shows one lesson for the
  repeated G4 failure with destination "this target's planning: tasks", without anyone reading
  the logs.
- **SC-002**: All nine roadmap acceptance cases (a)–(i) pass as tests.
- **SC-003**: 0 hidden-test names, log lines or file contents appear in reports over the test data.
- **SC-004**: The report over 50 run folders prints in under 5 seconds on a laptop.
- **SC-005**: Every lesson an owner declines stays hidden until the evidence grows by N runs.

## Assumptions

- The optional operator-side skill that drafts the doc or planning diff (roadmap "open question 3")
  is left out of this spec; it can follow once the report exists.
- 046 isn't built, so 047 carries the shared run-folder reader (the roadmap allows this).
- 043's usage-gap and 045's rework signals are added as rules when those items record them.
- 052 (model profiles) gives each attempt a recorded model; a lesson's destination may then be
  "this target's configuration: model list" (for example, a model that failed the same check on
  every item), still as a label only.
- N defaults to 2 and can be set with `--min-runs`.
- Implementation waits until 033 and 036 are recorded verified (C-12); this spec, its plan and
  tasks can be written now.
