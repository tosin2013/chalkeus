# Feature Specification: Informed retries

**Feature Branch**: `051-informed-retries`

**Created**: 2026-12-14

**Status**: Draft

**Input**: Roadmap item 051 (`.specify/memory/roadmap.md`, 1.54.0): when the human approves a
retry, the next build worker's prompt gets a labelled "Previous attempt" section with a safe
failure summary; the same text is shown at the retry pause and kept in the attempt's evidence.
Never anything from G5, the hidden tests or the companion reference. Each attempt still starts
from the base. No automatic retries.

## Background

A retry today starts from exactly the same prompt as the attempt before it. Forge's diagnosis
(033) goes to the human at the pause, in the terminal and on the tracking issue, but never to the
next worker. A retry is a fresh draw: it can repeat the same mistake at the same cost.

That happened on documcp item 007, slice US1 (run `20261214T165152Z`): attempt 1 ran 34 minutes,
cost $1.64 and passed 92 of 93 test suites. The one failure was a test the worker wrote itself:
it started a child process with a timeout too short for the grader's 2 CPUs, and the process was
killed (exit status `null`). Forge recommended a retry, but attempt 2 would have had no way to
know why attempt 1 failed.

The test author (018, 024) already retries with feedback: its next draft sees why the last
check failed. This feature brings the same idea to build workers, within the hidden-test rules
(C-14): a worker never sees anything from the hidden tests or the reference.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - A retry learns why the last attempt failed grading (Priority: P1) 🎯 MVP

An owner's attempt fails a grading check the worker can act on: the project's own tests (G4),
paths outside the allowed paths (G2), unticked tasks (G3), or a change that doesn't apply (G1).
The owner approves a retry. The next worker's prompt has a "Previous attempt" section saying
which checks failed, which paths were outside the allowed paths, and the end of the project's
own test output, so it can fix the cause instead of guessing.

**Why this priority**: this is the case that wasted documcp 007 US1's attempt: a cheap,
specific failure the next attempt could have fixed in minutes.

**Independent Test**: run an item whose attempt 1 fails G4 (a test that fails on the change),
approve the retry, and check attempt 2's `prompt.md`: it has the "Previous attempt" section
with the failed check names and the end of the visible test output, and nothing else from
grading.

**Acceptance Scenarios**:

1. **Given** attempt 1 failed G4, **When** the owner approves a retry, **Then** attempt 2's
   prompt has a "Previous attempt" section naming G4 as failed and holding the last part of
   the project's own test output (at most the size limit, FR-004).
2. **Given** attempt 1 failed G2, **When** the owner approves a retry, **Then** the section
   names G2 and lists the paths that were outside the allowed paths (and any fixed manifest
   files that changed, 029), from G2's own result.
3. **Given** attempt 1 failed only G5 (the hidden tests), **When** the owner approves a retry,
   **Then** the section says the attempt passed the project's own checks and failed the item's
   acceptance tests, with no output, file name, test name or count from them.
4. **Given** attempt 2 also fails, **When** the owner approves a third attempt, **Then** its
   section describes attempt 2 (the most recent attempt), not attempt 1.

---

### User Story 2 - A retry learns how the last attempt ended (Priority: P1)

An attempt doesn't reach grading: the worker hits its deadline, its spend or token cap, or is
killed for memory. The next worker's prompt says how the last attempt ended and what that
means for its work (finish sooner, run the full suite less often, use less memory), taken from
the same wording forge's diagnosis (033) already shows the human.

**Why this priority**: two of documcp 007's three attempts so far stopped at a cap or the
deadline; the next worker needs to know to spend its budget differently.

**Independent Test**: from an attempt record that ended at the deadline (no grade), build the
next prompt and check the section says the attempt stopped at the deadline with the
deadline's value, and holds no grading output.

**Acceptance Scenarios**:

1. **Given** attempt 1 stopped at the worker deadline, **When** the owner approves a retry,
   **Then** the section says so, with the deadline, and the 033 signals that are safe (for
   example the allowance: how many full test runs fit in one attempt).
2. **Given** attempt 1 stopped at the spend or token cap, **Then** the section says which cap
   and its value.
3. **Given** attempt 1 was killed for memory, **Then** the section says so, with the worker's
   memory budget.

---

### User Story 3 - The owner sees exactly what the next worker will be told (Priority: P1)

At the retry pause (terminal and tracking issue), the owner sees the summary the next worker
will get, next to forge's diagnosis, before approving. The same text is kept in the attempt's
evidence, so the audit can check that the prompt holds exactly what the owner saw.

**Why this priority**: the human decides every retry (C-12); they must see what the worker
will be told, and the audit must be able to prove nothing else was added.

**Independent Test**: pause a run for a retry; the pause output shows the summary; approve
it; the next attempt's `prompt.md` contains the identical text, and the evidence has a copy
with its hash.

**Acceptance Scenarios**:

1. **Given** a run paused for a retry, **When** the owner reads the pause (terminal or
   tracking issue), **Then** it shows the "Previous attempt" summary the next worker will get.
2. **Given** the owner approved the retry, **When** the next attempt starts, **Then** its prompt
   contains the summary byte for byte, and the evidence keeps the summary and its SHA-256.
3. **Given** the owner chose `replan` instead, **Then** no further attempt runs and no prompt is
   written.

---

### User Story 4 - Nothing hidden ever reaches the worker (Priority: P1)

The summary is built only from safe sources. Whatever the grader or the worker logs, the next
prompt never holds hidden-test output, hidden test paths or names, or anything from the
companion's reference.

**Why this priority**: C-14 is a hard rule: hidden tests stay out of every build worker's
reach. A leak would make every later grade worthless.

**Independent Test**: build a summary from a grade whose visible test output (deliberately)
contains a hidden test path and a reference marker; the summary is refused or that text is
removed, and the existing `HiddenTestsAbsent` and `ReferenceAbsent` checks pass on the
resulting prompt.

**Acceptance Scenarios**:

1. **Given** any grade, **When** the summary is built, **Then** nothing from G5 is read.
2. **Given** the visible test output contains a hidden test file's path or name, **When** the
   summary is built, **Then** the line holding it is dropped and the summary says lines were
   withheld (never which).
3. **Given** the prompt for attempt 2 or later, **When** the existing doctor checks for hidden
   tests and the reference run on it, **Then** they pass.

### Edge Cases

- **No grade** (the worker failed before grading: deadline, cap, OOM, crash): the section has
  only how the attempt ended.
- **G1 failed** (the change doesn't apply): the section names G1 and its short reason, no test
  output.
- **The visible test output is empty or very long**: empty gives no output block; long is cut to
  the limit, keeping the end (where failures and summaries are).
- **Output with terminal colour codes or control characters**: removed before it is shown or
  added to the prompt.
- **Secrets in the output** (tokens, keys): the summary goes through the same redaction as the
  evidence before it is shown or used.
- **A run resumed after a crash** (042): the summary is rebuilt from the evidence, giving the
  same text and hash.
- **Feedback turned off for a target**: retries get today's prompt and the pause says so.
- **The fixture pilot** (the stub tasks, not a target item): the same rules apply to its
  retries.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: For attempt 2 and later of the same item (or slice), forge MUST add a section
  headed "Previous attempt" to the worker's prompt, after the task list, describing the most
  recent attempt.
- **FR-002**: The summary MUST hold only: the attempt number; how it ended (graded, deadline,
  spend cap, token cap, out of memory, worker error) with the limit's value; the result of each
  grading check in the grade (G1–G8: pass, fail, skipped) by name; for a failed G1, its short reason; for a
  failed G2, the paths outside the allowed paths and any fixed manifest files that changed; for
  a failed G4, the end of the project's own test output; for a failed G5, the fixed sentence
  that the item's acceptance tests failed; and safe 033 diagnosis signals (allowance,
  repeated deadline, egress refused host).
- **FR-003**: The summary MUST NOT include anything from the output of G5 or G8 (both run with
  hidden tests: this item's, or earlier slices'), a hidden test file's
  path or name, a hidden test count, or any text from the companion's reference. Lines of the
  visible output that name a hidden test file MUST be dropped, and the summary MUST say that
  lines were withheld.
- **FR-004**: The visible test output in the summary MUST be cut to at most 4,000 characters
  (keeping the end), with colour codes and control characters removed, and redacted like the
  evidence.
- **FR-005**: The retry pause (terminal and the tracking issue's decision note) MUST show the
  exact summary the next worker will get.
- **FR-006**: The attempt's evidence MUST keep the summary and its SHA-256; the audit MUST check
  that the prompt contains that summary unchanged and nothing else beyond today's prompt.
- **FR-007**: Each attempt MUST still start from the base revision; the previous attempt's change
  MUST NOT be given to the worker.
- **FR-008**: Retries MUST still need the human's approval each time; nothing in this feature
  starts an attempt by itself.
- **FR-009**: A target MUST be able to turn the feedback off (`FORGE_RETRY_FEEDBACK=off` in its
  profile); it is on by default. When off, retry prompts are as today and the pause says the
  feedback is off.
- **FR-010**: The existing hidden-test and reference checks on `prompt.md` MUST pass for every
  attempt; a test MUST cover a grade whose visible output names a hidden test file.

### Key Entities

- **Previous-attempt summary**: attempt number, ending (kind and limit), per-check results
  G1–G4, G1 reason, G2 paths, G4 output tail, G5 sentence, safe signals, withheld-lines flag,
  SHA-256.
- **Attempt evidence**: gains the summary file used for the next attempt's prompt.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: In a retry after a G4 failure, the next worker's prompt names the failed check and
  holds the failing test's output, in 100% of cases.
- **SC-002**: Across the test suite's fixtures (including outputs that deliberately name hidden
  tests), 0 prompts contain a hidden test path, hidden test output or reference text.
- **SC-003**: The summary the owner sees at the pause and the one in the next prompt are
  identical in 100% of retries (same SHA-256).
- **SC-004**: A live retry on a real target (documcp 007 or the next item that fails grading)
  shows the summary at the pause and in the next prompt, and its audit passes.
- **SC-005**: The summary adds at most about 6,000 characters to the prompt.

## Assumptions

- The summary goes on the tracking issue like today's diagnosis (inside the decision note):
  the tracking issue lives in the target's own repository, so the visible test output is no
  more exposed than the code that produced it.
- 4,000 characters of test output is enough to show a typical failure (the failing test's name,
  assertion and the summary lines); it can be raised later per target if needed.
- The previous attempt's grade, diagnosis and report are already in the run's evidence (033,
  043); this feature only reads them.
- Model switching on retry is 020's (the roadmap moved it there); when 020 exists, the same
  pause also shows the retry's model.
- Feedback for the test author is unchanged (024 already has it).
