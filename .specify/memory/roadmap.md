<!--
SYNC IMPACT REPORT
==================
Version change: 2.4.0 → 2.4.1 (this revision)
Bump rationale: PATCH — a status change: 026 in-progress → verified (owner, 2026-12-20). Tasks
  50/50; live item documcp 007 built as three slices (runs 20261214T202817Z, 20261215T050408Z,
  20261220T175839Z; documcp PRs #260, #261, #263, merged by the owner); the last run audits 13/13
  after `down`; debrief specs/026-slice-runs/roadmap-reviews/debrief-20261221T003442Z.md: PROCEED,
  0 must-address. Owner resolutions (2026-12-20): F2, AU13 now names an earlier slice run that
  published its PR and failed only its own audit; F3, 026's SC-008 live check is left to 058's first
  live run (058's Notes). No scope or dependency changed.
Specs affected: 026, 058
Open questions added/resolved: none

Prior: Version change: 2.3.0 → 2.4.0
Bump rationale: MINOR — four new planned specs. 064: the laptop gate, GitHub sync and reconcile
  evaluate spec status with the spec-status library (Issue #44; split out of 011 by the owner,
  2026-12-20, because the library shipped in v0.4.0). And three from open issues outside the roadmap (owner,
  2026-12-20, spec-status issues reconciliation, one PR): 061 a failed isolation check stops the
  attempt (Issue #309); 062 prepare refreshes the network plugin first, and a pod that never
  starts is not a toolchain failure (Issue #314); 063 the worker agent's grep tool works
  (Issue #312). Links: 033 notes name Issue #307 (the partial baseline time, already in 033's
  scope); 059 notes name Issue #313 (per-target spend cap; part 2 covers it with a target
  maximum and per-item budgets). Wording: 011's note says tosin2013/spec-status#65 shipped in
  spec-status v0.4.0 (`pkg/status`, closed 2026-11-22), so only the Chalkeus side remains
  (Issue #44). Tracking issues opened for items with none (owner, 2026-12-20) and linked from
  each item's Notes: 019 Issue #353, 032 Issue #354, 039 Issue #355, 051 Issue #356,
  052 Issue #357, 053 Issue #358, 054 Issue #359, 055 Issue #360, 056 Issue #361,
  057 Issue #362, 058 Issue #363, 059 Issue #364. No status, dependency or other scope changed.
Specs affected: 011, 019, 032, 033, 039, 051-059, 061, 062, 063, 064
Open questions added/resolved: none
Superseded draft of this revision (2.3.1, the 033 link alone):
Bump rationale: PATCH — a link only: 033's notes now name Issue #307 (the baseline's test-command
  time taken as a full run when the command stopped early, seen again on documcp 004's dependency
  baseline, 2026-12-07); 033's scope already covers it. Owner decision 2026-12-20, spec-status
  issues reconciliation. No status, scope or dependency changed.
Specs affected: 033
Open questions added/resolved: none

Prior: Version change: 2.2.0 → 2.3.0
Bump rationale: MINOR — a new planned spec (060): forge's approved status change also bumps the
  target roadmap's PATCH version, Last Amended date and Sync Impact Report (Issue #306). Added by
  the owner (2026-12-20) during the spec-status issues reconciliation; no other changes.
Specs affected: 060
Open questions added/resolved: none

Prior: Version change: 2.1.3 → 2.2.0
Bump rationale: MINOR — material scope additions to 041 and 058 (owner, 2026-12-20): the run's
  `events.jsonl` becomes the shared, safe interface between tools: a versioned event schema, a
  test that only allowed detail shapes are written (never test or reference content), and readers
  built on it (058's release loop first, then 046, the GitHub watcher, the test-author session).
  All saved runs checked that day: details are codes, hashes, links, counts or mode settings.
Specs affected: 041, 058
Open questions added/resolved: none

Prior: Version change: 2.1.2 → 2.1.3
Bump rationale: PATCH — status transition: 059 specced → in-progress. Part 1 (per-item model
  choice) is merged (#344): the Notes lines `Model:`, `Risk: high` and `Model recommended:`, the
  gate's model line, `forge models --recommend`, and AU15's two new checks. Still open: part 1's
  live check (tasks T027) and the remaining choices (budget, slices, reference, tests, security
  level, change type).
Specs affected: 059
Open questions added/resolved: none

Prior: Version change: 2.1.1 → 2.1.2
Bump rationale: PATCH — clarification: run-choice lines (058, 059) are written under an entry's
  Notes, because a new field line makes `spec status` fatal (owner decision 2026-12-20, 059 plan).
Specs affected: 058, 059
Open questions added/resolved: none

Prior: Version change: 2.1.0 → 2.1.1
Bump rationale: PATCH — status transition: 059 planned → specced (specs/059-per-item-model, part 1:
  per-item model choice, `Risk: high` keeps items off free models unless the item names one, and an
  advisory `Model recommended:` line from planning).
Specs affected: 059
Open questions added/resolved: 059 question 3 answered for part 1 (the item's model line covers
  build attempts only; the reference build, test author and reviewer keep their own models).

Prior: Version change: 2.0.1 → 2.1.0
Bump rationale: MINOR — a new planned spec (059) and material scope changes to 058, 045 and 044
  (owner decisions 2026-12-20, after the 058 plan and the documcp 007 US3 run).
Changes this revision (owner, 2026-12-20, Tosin Akinosho):
  - 058 amended: per-item `Approval: release | per-run` line chosen in planning, with an advisory
    `Approval recommended:` line; a high-risk item may go by release only when a human marks that
    item, and then needs a code review (reviewers user/team/bot/chalkeus, pass rules approve or
    no-open-findings; comment-only bots alone are too weak for it); review-pending label; review
    findings get a recommended route each (rework, replan, follow-up, dismiss) that the human
    answers, or an item pre-decides `On findings: rework` in planning; switching is per item, not
    by settings. Constitution 2.0.0 (principle V) allows this. Live Copilot result recorded.
  - 045 amended: a rework instruction may come from a listed reviewer's findings.
  - 044: its Chalkeus review skill is shared with 058's draft-PR reviews.
  - 059 added [planned]: per-item run choices (target settings become limits; items choose within
    them in planning; model choice first).
Specs affected: 058 (scope), 045 (scope), 044 (note), 059 (new)
Open questions added/resolved: 058 open question 9 partly answered (a draft PR waiting on review
  findings waits for the human's route; other items go on). 059 open questions 1-3 added.

Prior: Version change: 2.0.0 → 2.0.1
Bump rationale: PATCH — status transition: 058 planned → specced (specs/058-roadmap-release-loop),
  and three of its open questions answered by the owner (1, 2, 4; clarifications).
Specs affected: 058
Open questions added/resolved: 058's questions 1 (threshold: a count, default 0), 2 (high risk:
  one `/approve mode` per high-risk item, risk declared in planning) and 4 (chains wait for the
  approved batched status change) resolved; the spec answers 3, 5-12 and 14 with defaults for the
  owner's review.

Prior: Version change: 1.58.1 → 2.0.0
Bump rationale: MAJOR — C-12 is redefined: the merge of a planning change to the default branch
  is an item's release, and a scheduled loop may pick up released, ready items without a
  per-item human release (owner decision 2026-12-20). A new planned spec, 058.
Changes this revision (owner decision 2026-12-20, Tosin Akinosho):
  - C-12 amended: the planning merge is the release. Humans and the controller still plan;
    humans still merge every PR (C-04) and approve every status change, which may be batched.
    The loop never writes specs, edits the roadmap, approves or merges.
  - 058 added [planned; priority]: roadmap-release loop on the laptop (step mode, 021, and the
    GitHub-loop watcher), with run windows, the period budget (009, phased), a pause when open
    issues outside the roadmap pass a threshold, and batched status changes. Cluster mode (011)
    runs the same loop later.
  - 055: option C recorded (owner decision 2026-12-20): 055 runs now on today's step mode as the
    baseline; 058 is specced while it runs and built when 055 reports, or sooner if the owner
    lifts the wait; then 055's Chalkeus tasks are re-run with 058.
  - C-04, C-11 and C-14 unchanged.
Specs affected: C-12 (amended), 058 (new), 055 (note)
Open questions added/resolved: 058 open questions 3-12 added; 13 (priority against 055) resolved
  as option C. The threshold default and high-risk handling were recorded as accepted as drafted
  (owner, 2026-12-20), but the draft states no default value and no high-risk rule, so both stay
  open for the owner to state. Whether 009 must land before the loop runs more than one item
  stays open (owner: "we can determine").

Prior: Version change: 1.58.0 → 1.58.1
Bump rationale: PATCH — status transition: 057 planned → specced (specs/057-auto-reference).
Specs affected: 057
Open questions added/resolved: none

Prior: Version change: 1.57.0 → 1.58.0
Bump rationale: MINOR — a new planned spec, 057 (automatic reference change), owner decision.
Changes this revision (owner decision 2026-12-17):
  - 057 added [planned; owner first put it on hold until 055 reports, then lifted the hold the same
    day to spec it while documcp 007 US3 is proven]: when an item needs a reference change and has
    none, forge writes one in a sandboxed Job with a model other than the workers', checks it with
    the project's own tests and CI (never the hidden tests), and opens it on the companion for a
    human to merge. Today 041's reference is written by the planner, a human or a branch.
Specs affected: 057
Open questions added/resolved: none

Prior: Version change: 1.56.1 → 1.57.0
Bump rationale: MINOR — a new planned spec, 056 (grader parity), from documcp 007 US1 and US2.
Changes this revision (owner decision 2026-12-15):
  - 056 added [planned, on hold until 055 reports]: when the project's own tests fail in the
    grader, forge tells a grader failure (out of memory, killed, timed out, fails on the base too)
    from a code failure by itself, can confirm with the project's own CI, and calibrates each
    target's grader against its CI. Evidence: US2's REFERENCE_BROKEN was the grader's 2Gi memory
    limit (jest workers OOM-killed); documcp's CI passed the same change in 49 s.
Specs affected: 056
Open questions added/resolved: none

Prior: Version change: 1.56.0 → 1.56.1
Bump rationale: PATCH — clarification of 055 (owner, 2026-12-15): OpenCode on its own is the
  comparison arm; the primary measure is how often the owner interacts; every interaction is
  logged by kind, and the mechanical ones become an automation list.
Specs affected: 055
Open questions added/resolved: none

Prior: Version change: 1.55.2 → 1.56.0
Bump rationale: MINOR — three new planned specs (053, 054, 055) and a material scope change to
  046, from an outside review of Chalkeus's claims (2026-12-15).
Changes this revision (owner decision 2026-12-15):
  - 053 added [planned]: a mutation check for hidden tests. Deliberately wrong variants of the
    reference change must fail the tests; the share they reject is the tests' kill score. Moves
    "mutation testing" out of 041's Scope (out) (annotated there, not deleted).
  - 054 added [planned]: benchmark mode. Replays a frozen item (snapshot, spec, hidden tests,
    budget, retry policy, worker image) across several models, repeated N times, so 052's
    results become comparable; facts only, no ranking (C-16).
  - 046 scope (in) widened: human effort next to machine spend, so the report can give the
    total cost per accepted change (counted human decisions; owner-declared minutes, optional).
  - 055 added [planned]: the delivery experiment (Chalkeus against a normal coding agent on
    comparable documcp tasks, measured by the owner's hands-on time). Owner decision: the next
    milestone is this experiment, not another feature; 053 and 054 are held until it reports.
Specs affected: 041 (annotation), 046, 053, 054, 055
Open questions added/resolved: none

Prior: Version change: 1.55.1 → 1.55.2
Bump rationale: PATCH — status transition: 047 planned → specced, with its Spec dir.
Changes this revision (owner go-ahead 2026-12-14):
  - 047 → specced: spec in specs/047-lessons-loop (plan and tasks to follow). Implementation
    still waits for 033 and 036 to be recorded verified (C-12).
Specs affected: 047
Open questions added/resolved: none

Prior: Version change: 1.55.0 → 1.55.1
Bump rationale: PATCH — status transition: 052 planned → in-progress, with its Spec dir.
Changes this revision (owner go-ahead 2026-12-14):
  - 052 → in-progress: spec, plan and tasks in specs/052-model-profiles; implementation in
    PR #323 (20 of 22 tasks); open: T021 live run (documcp 007 US2 on an OpenCode Go model) and
    T022 debrief.
Specs affected: 052
Open questions added/resolved: none

Prior: Version change: 1.54.1 → 1.55.0
Bump rationale: MINOR — a new planned spec, 052 (model profiles per target and per attempt),
  split out of 020, and a scope change to 020.
Changes this revision (owner decision 2026-12-14):
  - 052 added [planned]: a target lists the models it may use (FORGE_MODELS), from one or
    more providers; the mode names the model of each attempt; the retry approval shows the next
    model and the human can pick another from the list; doctor checks each listed model
    against OpenCode's public catalogue (tool calls, deprecated, missing, the worker's OpenCode).
    The worker gets only its model's provider key. `forge models` prints each model's results
    across runs (facts only, no ranking) for the owner's research; `forge models --available`
    lists the configured providers' models from the catalogue (`--new` for new ones). No
    dependency.
  - 020: the per-target list, the per-attempt model, the retry choice and the catalogue checks
    move to 052; 020 keeps prices, usage by model, subscription allowances as budgets and the
    pause before work it can't finish (with 009 and 043). Writing a catalogue model's entry
    into the attempt's opencode.json also moves to 052 (free models for testing need it).
Specs affected: 052 (new), 020
Open questions added/resolved: none

Prior: Version change: 1.54.0 → 1.54.1
Bump rationale: PATCH — status transition: 051 planned → in-progress, with its Spec dir.
Changes this revision (owner go-ahead 2026-12-14):
  - 051 → in-progress: spec, plan and tasks in specs/051-informed-retries; implementation merged
    (PR #320; 26 of 28 tasks); open: T027 live retry (owner) and T028 debrief.
Specs affected: 051
Open questions added/resolved: none

Prior: Version change: 1.53.0 → 1.54.0
Bump rationale: MINOR — a new planned spec, 051 (informed retries), and a scope line in 020.
Changes this revision (owner go-ahead 2026-12-14):
  - 051 added [planned]: a retry's prompt gets a safe failure summary (failed check names, how
    the attempt ended, paths outside the allowed paths, visible-test output; never hidden-test
    output or the reference), shown at the retry approval. No dependency.
  - 020: Scope (in) adds that the retry approval shows the retry's model, next to 051's
    summary, and the human can change it.
Specs affected: 051 (new), 020
Open questions added/resolved: none

Prior: Version change: 1.52.0 → 1.53.0
Bump rationale: MINOR — material scope change to 020 (model catalogue awareness); 050, added in
  1.52.0, is recorded abandoned (folded into 020).
Changes this revision (owner go-ahead 2026-12-14):
  - 020: Scope (in) adds the model catalogue (a per-target list of profiles, checks and
    prices in doctor and the mode, a snapshot per run, the chosen model written into the
    attempt's opencode.json, OpenCode Go allowance); Scope (out) adds what the catalogue may
    not do; Depends on adds 030 and 043; Governed by adds C-03, C-07, C-12, C-16; Notes
    record the findings.
  - 050: abandoned, folded into 020 (020 already covers a model per attempt and subscription
    limits); its full 1.52.0 entry stays as the record.
Specs affected: 020, 050
Open questions added/resolved: none

Prior: Version change: 1.51.2 → 1.52.0
Bump rationale: MINOR — a new planned spec, 050 (model catalogue awareness).
Changes this revision (owner go-ahead 2026-12-14):
  - 050 added [planned]: owner-approved model lists per target, checked and priced against
    models.opencode.ai, a model per attempt, and OpenCode Go allowance read-out.
    (Superseded in 1.53.0: folded into 020, 050 abandoned.)
Specs affected: 050 (new)
Open questions added/resolved: none

Prior: Version change: 1.51.1 → 1.51.2
Bump rationale: PATCH — notes only: 041 and 011 record the safe item-event schema (JSONL in
  laptop mode, conditions and Kubernetes Events in cluster mode).
Changes this revision (owner go-ahead 2026-12-07):
  - 041: Notes: the cause line and "fix in" field form a safe item-event schema, also appended
    to a local JSONL log.
  - 011: Notes: in cluster mode those events are the resource's conditions and Kubernetes
    Events, with RBAC keeping the author independent.
Specs affected: 041, 011
Open questions added/resolved: none

Prior: Version change: 1.51.0 → 1.51.1
Bump rationale: PATCH — wording in 041 from CodeRabbit's review of PR #304.
Changes this revision (owner go-ahead 2026-12-06):
  - 041: the safe cause line is safe for the owner's terminal and 007's events; committed
    evidence leaves out the hidden file's path (035).
  - 041: the pre-check adds a load check, since a compile check doesn't catch failures while
    imported modules load.
Specs affected: 041
Open questions added/resolved: none

Prior: Version change: 1.50.4 → 1.51.0
Bump rationale: MINOR — scope added to 041 (a does_not_load result, a safe cause line, a
  "fix in" field, a compile pre-check); 007 gains a note on emitting them. No status changed.
Changes this revision (owner go-ahead 2026-12-06):
  - 041: Scope (in) adds why a file failed and where the fix belongs, without showing the test;
    Notes add documcp 004's uncompilable hidden file as the example.
  - 007: Notes: emits 041's per-file result and "fix in" field as events, cause line only.
Specs affected: 041, 007
Open questions added/resolved: none

Prior: Version change: 1.50.3 → 1.50.4
Bump rationale: PATCH — clarification: 044's review also reports the target's CI state
  (forge test command red on the base = blocker; other red checks = known red). No scope or
  status changed.
Changes this revision (owner go-ahead 2026-12-06):
  - 044: the review reports CI state in two parts; Notes add documcp as the example.
Specs affected: 044
Open questions added/resolved: none

Prior: Version change: 1.50.2 → 1.50.3
Bump rationale: PATCH — clarification: 044's code review names what it covers (structure,
  measured sizing, dependencies). No scope or status changed.
Changes this revision (owner go-ahead 2026-12-06):
  - 044: the code-review bullet spells out structure, sizing (one measured test run on the
    grader budget: time, peak memory, output, worker count, missing tools) and dependencies.
    Notes add documcp's hand review as the worked example.
Specs affected: 044
Open questions added/resolved: none

Prior: Version change: 1.50.1 → 1.50.2
Bump rationale: PATCH — wording: 044's walkthrough order names the code review step added in
  1.49.0. No scope or status changed.
Changes this revision (owner go-ahead 2026-12-06):
  - 044: the docs bullet's walkthrough order adds "code review" between `onboard` and approving
    finding issues. docs/targets.md gains a by-hand "Review the code before you plan" step
    until 044 is built.
Specs affected: 044
Open questions added/resolved: none

Prior: Version change: 1.50.0 → 1.50.1
Bump rationale: PATCH — wording: 041's notes link two new bug issues. No scope or status changed.
Changes this revision (owner go-ahead 2026-12-06):
  - 041: notes link Issue #298 (an oversize grader result is reported as bad_frame) and
    Issue #299 (a large suite's reference-check result exceeds the 512 KiB frame limit), both
    found proving documcp 004.
Specs affected: 041
Open questions added/resolved: none

Prior: Version change: 1.49.0 → 1.50.0
Bump rationale: MINOR — material scope change: 047 gains a "Chalkeus defect" destination. No
  status changed.
Changes this revision (owner go-ahead 2026-12-06):
  - 047: Scope (in) adds a "Chalkeus defect" destination for Chalkeus's own failure codes
    (bad_frame, no_result, grader_error) and unknown_reason, shown after one run; forge prints a
    safe-text issue draft for the Chalkeus repository and the gh command and never files it; the
    operator checks for duplicates and files after approval. Notes record why (documcp 004's
    prove failed with bad_frame).
Specs affected: 047
Open questions added/resolved: none

Prior: Version change: 1.48.2 → 1.49.0
Bump rationale: MINOR — material scope change: 044 requires a code review before a brownfield
  target's first run. No status changed.
Changes this revision (owner go-ahead 2026-12-06):
  - 044: Scope (in) adds "code review before the first run (required for a brownfield target)":
    a GitHub review tool the repository already uses first, else a Chalkeus review skill run by an
    OpenCode agent after owner approval and a spend cap; findings go through the hard-stop rule;
    the reviewer never sees hidden tests; advisory only. Notes record why, and the first live
    check (documcp, compared with its hand onboarding).
Specs affected: 044
Open questions added/resolved: none

Prior: Version change: 1.48.1 → 1.48.2
Bump rationale: PATCH — wording: tracking-issue links on items that had none. No scope or status changed.
Changes this revision (owner go-ahead 2026-12-04, from /speckit.spec-status.issues track planned,in-progress):
  - 005: notes link Issue #267, its new tracking issue (M4 OpenShift and remote clusters).
  - 007: notes link Issue #268, its new tracking issue (Operator observability).
  - 008: notes link Issue #269, its new tracking issue (More harnesses (Claude Code, Codex)).
  - 009: notes link Issue #270, its new tracking issue (Period spend budget at the gate).
  - 010: notes link Issue #271, its new tracking issue (Event-proposed runs).
  - 013: notes link Issue #272, its new tracking issue (Installable pilot release).
  - 015: notes link Issue #273, its new tracking issue (Released waves).
  - 020: notes link Issue #274, its new tracking issue (Model profiles and usage).
  - 022: notes link Issue #275, its new tracking issue (Operator-supplied toolchain images).
  - 023: notes link Issue #276, its new tracking issue (Quarkus reference project on OpenShift).
  - 028: notes link Issue #277, its new tracking issue (Work governance: approved work only, TODOs as proposals, stop at the bar).
  - 029: notes link Issue #278, its new tracking issue (Brownfield intake: tech-debt triage and dependency items).
  - 030: notes link Issue #279, its new tracking issue (Resource budgets and capacity checks).
  - 033: notes link Issue #280, its new tracking issue (Research before build: route unknown work back to planning).
  - 034: notes link Issue #281, its new tracking issue (Community validation of the macOS path).
  - 035: notes link Issue #282, its new tracking issue (Keep hidden-test output out of committed evidence).
  - 036: notes link Issue #283, its new tracking issue (Measure a target before building: `doctor --measure` and a CI review).
  - 040: notes link Issue #284, its new tracking issue (Watching drafts and runs: progress, safe logs, one watcher per target).
  - 041: notes link Issue #285, its new tracking issue (Proven hidden tests: a reference check, a per-test vote and a test plan).
  - 042: notes link Issue #286, its new tracking issue (Crash recovery: no duplicate PRs after a retry, resume a crashed run).
  - 043: notes link Issue #287, its new tracking issue (Attempt usage that survives every exit, and a dollar cap that works).
  - 044: notes link Issue #288, its new tracking issue (Brownfield onboarding audit: find the gaps before the first run, link them as issues, hard-stop on anything unknown).
  - 045: notes link Issue #289, its new tracking issue (Rework from review: one approved, isolated attempt that answers the owner's review of a draft PR).
  - 046: notes link Issue #290, its new tracking issue (Outcome report: cost per verified item, attempts to first pass, time to verified).
  - 047: notes link Issue #291, its new tracking issue (Lessons loop: repeated failures become proposed doc, config and planning changes that a human approves).
Specs affected: 005, 007, 008, 009, 010, 013, 015, 020, 022, 023, 028, 029, 030, 033, 034, 035, 036, 040, 041, 042, 043, 044, 045, 046, 047
Open questions added/resolved: none

Prior: Version change: 1.48.0 → 1.48.1
Bump rationale: PATCH — wording: 011's notes link Issue #25. No scope or status changed.
Changes this revision (owner go-ahead 2026-12-04, from /speckit.spec-status.issues):
  - 011: notes link Issue #25 (watch in the cluster), the part of it 004's notes assign to
    the operator. 004 keeps its link; the issue stays open until 011 delivers.
Specs affected: 011
Open questions added/resolved: none

Prior: Version change: 1.47.3 → 1.48.0
Bump rationale: MINOR — one new planned item, 049. No existing item changed.
Changes this revision (owner go-ahead 2026-12-03, from /speckit.spec-status.issues):
  - 049 (new, planned): Gitea and Forgejo as a Git host behind 037's interface, plus an
    in-cluster Gitea for air-gapped runs and tests. Links Issue #145, which was outside the
    roadmap. Depends on 037; not part of 013.
Specs affected: 049 (new)
Open questions added/resolved: none

Prior: Version change: 1.47.2 → 1.47.3
Bump rationale: PATCH — wording: 037 and 038 link Issue #144. No scope or status changed.
Changes this revision (owner go-ahead 2026-12-03, from /speckit.spec-status.issues):
  - 037, 038: the Addresses field names Issue #144 (pluggable SCM, phases 1 and 2) in the
    linked form.
Specs affected: 037, 038
Open questions added/resolved: none

Prior: Version change: 1.47.1 → 1.47.2
Bump rationale: PATCH — wording: 026's notes link Issue #142. No scope or status changed.
Changes this revision (owner go-ahead 2026-12-03, from /speckit.spec-status.issues):
  - 026: "from issue #142" rewritten as "from Issue #142", so the roadmap links the issue
    the item came from.
Specs affected: 026
Open questions added/resolved: none

Prior: Version change: 1.47.0 → 1.47.1
Bump rationale: PATCH — wording: 011's notes link Issue #44. No scope or status changed.
Changes this revision (owner go-ahead 2026-12-03, from /speckit.spec-status.issues):
  - 011: the spec-status library note names Issue #44 (the gate's switch to the library),
    which was outside the roadmap.
Specs affected: 011
Open questions added/resolved: none

Prior: Version change: 1.46.1 → 1.47.0
Bump rationale: MINOR — one new planned item, 048. No existing item changed.
Changes this revision (owner go-ahead 2026-12-03, from /speckit.spec-status.issues):
  - 048 (new, planned): reset-fixture reopens fixture item issues that an earlier run's PRs
    closed. Links Issue #43, which was outside the roadmap.
Specs affected: 048 (new)
Open questions added/resolved: none

Prior: Version change: 1.46.0 → 1.46.1
Bump rationale: PATCH — a fix recorded under verified item 004; no new item or open question.
Changes this revision (owner go-ahead 2026-12-04, Tosin Akinosho):
  - 004 gains a sync fix from animspec-tv (issue #264): an item the roadmap abandons or
    supersedes keeps its issue in step (status label, body with a "no longer on the roadmap"
    note) instead of freezing at its last active state; sync still creates no issue for it and
    never closes one; drift reports `historical_item_open` while it is open.
Specs affected: 004 (scope wording)
Open questions added/resolved: none

Prior: Version change: 1.45.3 → 1.46.0
Bump rationale: MINOR — six new planned items, 042–047. No existing item changed.
Changes this revision (owner go-ahead 2026-12-03, Tosin Akinosho):
  - 042 (new, planned): crash recovery. No duplicate PRs after a retry, and resume a crashed run.
  - 043 (new, planned): usage and cost capture. Attempt usage that survives every exit, and a
    dollar cap that uses declared model prices.
  - 044 (new, planned): brownfield onboarding audit with a hard stop on unknown findings, in
    front of the spec-status issues-to-roadmap loop. Clearing is batched, not one planning PR
    per issue: Chalkeus shows the draft issue text for every unknown finding; the owner approves
    each issue (one approval per issue, the publisher writes each); one planning PR, merged by
    the owner, records all the new `Issue #N` links and any Scope (out) records through
    `/speckit.roadmap.write`; onboarding then re-runs and must reach zero unknown findings. A
    GitHub write is never bundled with a roadmap edit in one proposal.
  - 045 (new, planned): rework from PR review. One approved, isolated attempt that answers the
    owner's review of a draft PR.
  - 046 (new, planned): outcome report. Cost per verified item, attempts to first pass, time
    to verified.
  - 047 (new, planned): lessons loop. Repeated failures become proposed doc, config and
    planning changes that a human approves.
  - Deferred, not this revision: a one-time rewrite of lowercase `issue #N` links to capital-I
    `Issue #N` is a separate proposal. Follow-ups: none beyond that.
Specs affected: 042, 043, 044, 045, 046, 047 (new)
Open questions added/resolved: none

Prior: Version change: 1.45.2 → 1.45.3
Bump rationale: PATCH — status transition: 041 in-progress (US1, the test-author model, built).
Changes this revision (owner go-ahead 2026-11-28, Tosin Akinosho):
  - 041 → in-progress: US1 adds FORGE_AUTHOR_MODEL (any model of the worker's provider, free or
    paid; another provider refused for now, owner decision 2026-11-28).
Specs affected: 041
Open questions added/resolved: none

Prior: Version change: 1.45.1 → 1.45.2
Bump rationale: PATCH — status transition: 041 specced.
Changes this revision (owner go-ahead 2026-11-28, Tosin Akinosho):
  - 041 → specced, spec dir specs/041-proven-hidden-tests/ (five stories: test-author model,
    author eval set, reference check, per-test vote, test plan).
Specs affected: 041
Open questions added/resolved: none

Prior: Version change: 1.45.0 → 1.45.1
Bump rationale: PATCH — status transitions and clarifications; no new item or open question.
Changes this revision (owner go-ahead 2026-11-28, Tosin Akinosho):
  - 026, 029, 030, 033, 037 → in-progress: each was recorded specced with most tasks done
    (47/50, 24/27, 13/37, 41/42, 24/67); none is implemented or verified yet.
  - 033 gains two diagnosis fixes from documcp 004: skipped checks shown as skipped, and the
    baseline's test time not taken as a full run when an `&&` test command stopped early.
  - 036 gains one CI-review fix: a CI step the test command already runs under another name
    (documcp's build = tsc = typecheck) counts as run.
  - 035 and 040 cross-reference each other: the owner-only hidden-test output stays out of
    committed evidence.
Specs affected: 026, 029, 030, 033, 037 (status); 033, 036 (scope wording); 035, 040 (notes)
Open questions added/resolved: none

Prior: Version change: 1.44.0 → 1.45.0
Bump rationale: MINOR — a new planned spec, 041, and scope added to 040.
Changes this revision (owner go-ahead 2026-11-28, Tosin Akinosho):
  - New 041 — Proven hidden tests: a reference check (fail on the baseline, pass on a reference
    patch kept in the companion), a per-test vote against the spec, a test plan in the spec, a
    test-author model separate from the worker's, and an author eval set. From three G1–G4
    pass / G5 fail attempts on documcp; sources SWE-bench Verified, SWT-bench, Anthropic's
    code-review and multi-agent articles, Paradigm 3's swarms study.
  - 040 gains one active run per item and hidden-test failure output for the owner (human-only).
Specs affected: 040 (scope), 041 (new)
Open questions added/resolved: none

Prior: Version change: 1.43.1 → 1.44.0
Bump rationale: MINOR — a new planned spec, 040.
Changes this revision (owner go-ahead 2026-11-28, Tosin Akinosho):
  - New 040 — Watching drafts and runs: progress, safe logs, one watcher per target. A log
    audit first; safe per-event summaries from watchdog.py; a progress line; one watcher per
    target with namespaces owned by draft id; fail fast when a pod vanishes; full agent output
    only for a human, behind a flag the agent harness denies. From documcp item 004's author
    draft (two watchers deleting each other's pods; silent pod logs).
Specs affected: 040 (new)
Open questions added/resolved: none

Prior: Version change: 1.43.0 → 1.43.1
Bump rationale: PATCH — status transition: 036 in-progress (US1, the CI review, built).
Changes this revision (owner go-ahead 2026-11-27, Tosin Akinosho):
  - 036 → in-progress, spec dir specs/036-measure-and-ci-review/; US1 (doctor's CI review) is
    built; US2 (`--measure`) is still to be specced.
Specs affected: 036
Open questions added/resolved: none

Prior: Version change: 1.42.1 → 1.43.0
Bump rationale: MINOR — material scope change to 036: a CI review (GitHub first).
Changes this revision (owner decision 2026-11-27, Tosin Akinosho):
  - 036 gains a CI review in `doctor --target` (read-only, no cluster, detected automatically
    from the target's CI configuration, no flag): default-branch CI health
    with each red job's failed step and first error line; the profile's test command compared
    with CI's test step; CI-only checks grading never runs; CI's runtime version against the
    toolchain image. The report shows CI's exact commands next to forge's. GitHub first, behind
    a CI-reader interface that 037's SCM hosts can implement later.
  - Motivation (documcp): the coverage gate (001 US1), `--forceExit` hiding open handles, and
    the Security Audit job red on `main` (zod advisory, documcp item 004) were all found late.
Specs affected: 036
Open questions added/resolved: none

Prior: Version change: 1.42.0 → 1.42.1
Bump rationale: PATCH — clarifications to 039 from the review of #235; no scope or status change.
Changes this revision (owner go-ahead 2026-11-27, Tosin Akinosho; review of #235):
  - Q-039a and Q-039b renamed Q15 and Q16, continuing the numbering (the old names are kept in
    brackets).
  - 039 is governed by C-07 too: the refresher design puts a credential that can mint tokens in
    the attempt's network path (the model egress proxy), which C-07 keeps allowlist-only. Q16
    names it beside the constitution IV review.
  - 039's dependency on 030 gets its reason: the per-attempt token design caps the attempt
    deadline, which 030's budgets set.
  - Q5's 2026-11-18 amendment ("never a subscription OAuth login") is marked as reopened by 039
    (Q15, Q16); 039's notes point back to it.
Specs affected: 039 (wording only)
Open questions added/resolved: none (Q-039a, Q-039b renamed Q15, Q16)

Prior: Version change: 1.41.3 → 1.42.0
Bump rationale: MINOR — a new item (039, needs-info) and two new open questions (Q-039a, Q-039b).
Changes this revision (owner decision 2026-11-26, Tosin Akinosho):
  - 039 (new, needs-info): subscription (OAuth) logins for the worker's model, e.g. OpenCode's
    ChatGPT login, without a long-lived credential in the worker. Blocked on Q-039a (provider
    terms) and Q-039b (token design).
Specs affected: 039
Open questions added/resolved: Q-039a, Q-039b added

Prior: Version change: 1.41.2 → 1.41.3
Bump rationale: PATCH — wording only: the product name in current text.
Changes this revision (owner request 2026-11-26, Tosin Akinosho; review of #228 and #232):
  - 037 note: the commit trailer that carries over is `Chalkeus-Run:` (it has been since 027;
    release notes). The note said `Specfoundry-Run:`.
  - Current text names the product Chalkeus: the title and intro, C-09's image path, C-11,
    C-15, C-16, 011's title and 019's description. Dated decisions, resolved questions,
    verified items' notes and issue links keep the old name (history; GitHub redirects).
Specs affected: 011, 019, 037 (wording only)
Open questions added/resolved: none

Prior: Version change: 1.41.1 → 1.41.2
Bump rationale: PATCH — an open question resolved (Q14), from 037's planning.
Changes this revision (owner decisions 2026-11-26, Tosin Akinosho, /speckit-plan for 037):
  - Q14 resolved: Bitbucket Cloud's API opens native draft pull requests (research R3); the
    self-managed GitLab proof uses a throwaway GitLab CE container with a self-signed CA.
  - 037 note: on gitlab.com's Free plan (no project access tokens) a personal token of a
    dedicated bot account is accepted when it reaches only the one project (research R4).
  - 037 order: Bitbucket Cloud first, then gitlab.com, then self-managed GitLab (owner
    decision 2026-11-26; a Bitbucket target is waiting). Was GitLab first.
Specs affected: 037
Open questions added/resolved: Q14 resolved

Prior: Version change: 1.41.0 → 1.41.1
Bump rationale: PATCH — a status transition (037 planned → specced) and its Spec dir.
Changes this revision (owner request 2026-11-26, Tosin Akinosho, /speckit-specify for 037):
  - 037 planned → specced: spec in specs/037-pluggable-scm/. Spec dir added.
Specs affected: 037
Open questions added/resolved: none

Prior: Version change: 1.40.0 → 1.41.0
Bump rationale: MINOR — two new planned items (037, 038), a new open question (Q14), and a new
dependency of 013 on 037. Nothing verified is invalidated.
Changes this revision (owner decision 2026-11-26, Tosin Akinosho; issue #144, PRD F11):
  - 037 (new, planned): pluggable SCM phase 1. One host interface; GitLab (gitlab.com and
    self-managed) first, then Bitbucket Cloud in the same item, for the publisher, reconcile,
    the status-change PR and the companion PR; terminal and harness approvals only.
  - 038 (new, planned): pluggable SCM phase 2. GitLab loop parity, Bitbucket approvals,
    optional Jira link. Depends on 037; not part of the laptop release.
  - 013: depends on 037 (phase 1 ships with the laptop release; 038 does not).
  - 004: scope (out) "Bitbucket and other SCMs" annotated as now covered by 037 and 038.
Specs affected: 004, 013, 037, 038
Open questions added/resolved: Q14 added (Bitbucket Cloud draft PRs; the self-managed GitLab
used for the proof)

Prior: Version change: 1.39.0 → 1.40.0
Bump rationale: MINOR — a new planned item (036). Nothing verified is invalidated.
Changes this revision (owner decision 2026-11-26, Tosin Akinosho):
  - 036 (new, planned): `doctor --measure`. Measure a target's test suite before building (time,
    peak memory, clean exit in one process and with workers, flakiness over three runs, the CI
    command match), keep the numbers per target, recommend budgets, test command and research
    tasks, and report misses against owner-set goals as goals for the project (refactor, change
    libraries), never as forge failures. From documcp's 001 US1 runs.
Specs affected: 036
Open questions added/resolved: none

Prior: Version change: 1.38.0 → 1.39.0
Bump rationale: MINOR — a new planned item (035) and 031's scope wording amended, with a status
transition (031 specced → verified). Nothing verified is invalidated.
Changes this revision (owner decision 2026-11-25, Tosin Akinosho, from 031's debrief
specs/031-macos-multiarch/roadmap-reviews/debrief-20261125T230000Z.md):
  - 031 specced → verified: the outcome is met by evidence (isolation suite 37/37, Mac fixture
    run 20261125T191440Z and Mac target run 20261125T220507Z each with the audit at 11/11, Linux
    T013 unchanged, every image an amd64 + arm64 index). Scope (in): the Docker Desktop memory
    refusal comes with 030's capacity check (031 T019 follows 030). FR-009 is met by the host
    proof (T024).
  - 035 added (planned): keep hidden-test output out of committed evidence.
Specs affected: 031, 035
Open questions added/resolved: none

Prior: Version change: 1.37.1 → 1.38.0
Bump rationale: MINOR — a new planned item (034); 031's acceptance amended. Nothing verified is
invalidated.
Changes this revision (owner decision 2026-11-25, Tosin Akinosho):
  - 034 added (planned): community validation of the macOS path — a fresh-Mac walkthrough
    (031's SC-005) and an Intel Mac run, open to community contributors.
  - 031: the fresh-Mac walkthrough moves from 031's acceptance to 034. A scripted check of the
    guide's macOS install steps in a throwaway home passed (evidence/fresh-mac.md).
Specs affected: 031, 034
Open questions added/resolved: none

Prior: Version change: 1.37.0 → 1.37.1
Bump rationale: PATCH — a status transition (033 planned → specced) and its Spec dir.
Changes this revision (owner decision 2026-11-25, Tosin Akinosho):
  - 033 planned → specced: spec in specs/033-research-before-build/. Spec dir added.
Specs affected: 033
Open questions added/resolved: none

Prior: Version change: 1.36.0 → 1.37.0
Bump rationale: MINOR — a new planned item (033). Nothing verified is invalidated.
Changes this revision (owner decision 2026-11-25, Tosin Akinosho):
  - 033 (new, planned): research before build. Doctor warns about research-style tasks, a
    deadline that affords too few test runs, and environment changes a slice needs; after an
    attempt fails for an uncatalogued reason or an environment need, the retry question shows
    the evidence and offers retry, a bigger budget, or back to planning. Greenfield and
    brownfield. From documcp's US1 run 20261125T163307Z.
Specs affected: 033
Open questions added/resolved: none

Prior: Version change: 1.35.2 → 1.36.0
Bump rationale: MINOR — a new item (032), specced. Nothing verified is invalidated.
Changes this revision (owner decision 2026-11-24, Tosin Akinosho):
  - 032 (new, specced): task runs within a slice. A slice is built one task (or a small group)
    per attempt on one slice branch, automatically after one mode approval, with only the
    failing task retried; the slice is graded in full with its hidden tests once at the end and
    published as one PR. From documcp's US1 run 20261124T152325Z (two attempts timed out with
    nothing kept).
Specs affected: 032
Open questions added/resolved: none (Q12, parallel tasks, stays open)

Prior: Version change: 1.35.1 → 1.35.2
Bump rationale: PATCH — a status transition (031 planned → specced) and its Spec dir.
Changes this revision (owner decision 2026-11-24, Tosin Akinosho):
  - 031 planned → specced: spec in specs/031-macos-multiarch/. Spec dir added.
Specs affected: 031
Open questions added/resolved: none

Prior: Version change: 1.35.0 → 1.35.1
Bump rationale: PATCH — a status transition (030 planned → specced) and its Spec dir.
Changes this revision (owner decision 2026-11-24, Tosin Akinosho):
  - 030 planned → specced: spec in specs/030-resource-budgets/. Spec dir added.
Specs affected: 030
Open questions added/resolved: none

Prior: Version change: 1.34.0 → 1.35.0
Bump rationale: MINOR — a new planned item (031) and two new dependencies on it. Nothing
verified is invalidated.
Changes this revision (owner decision 2026-11-23, Tosin Akinosho):
  - 031 (new, planned): macOS, multi-arch images and kind on Docker Desktop, from issue
    #143. Every pilot and toolchain image built for linux/amd64 and linux/arm64 with
    per-architecture pinned checksums; `up` on Docker Desktop; the same isolation, fixture
    and audit proof as on Linux.
  - 013 depends on 031 (013's outcome promises macOS binaries; the cluster side must run
    there too).
  - 005 depends on 031 (its macOS-host acceptance needs the multi-arch images).
Specs affected: 031 (new), 013, 005
Open questions added/resolved: none

Prior: Version change: 1.33.3 → 1.34.0
Bump rationale: MINOR — a new planned item (030). Nothing verified is invalidated.
Changes this revision (owner decision 2026-11-24, Tosin Akinosho):
  - 030 (new, planned): resource budgets per target (raise-only CPU, memory and time for the
    prefetch, worker, grader and author pods) and capacity checks that say, before a run,
    whether the cluster (a laptop's or a remote one) can schedule them. From documcp's
    `author check` timeout during 026's live slice run.
Specs affected: 030
Open questions added/resolved: none

Prior: Version change: 1.33.2 → 1.33.3
Bump rationale: PATCH — a status transition (029 planned → specced) and its Spec dir.
Changes this revision (owner decision 2026-11-24, Tosin Akinosho):
  - 029 planned → specced: spec in specs/029-brownfield-intake/ (triage report, dependency
    items, baseline flags, docs). The report reads with the target's existing GitHub
    credential, read calls only (clarification 2026-11-24). Spec dir added.
Specs affected: 029
Open questions added/resolved: none

Prior: Version change: 1.33.1 → 1.33.2
Bump rationale: PATCH — a status transition (027 specced → verified) and Q1 marked carried
out. Nothing verified is invalidated.
Changes this revision (owner decision 2026-11-23, Tosin Akinosho):
  - 027 specced → verified: 23/23 tasks; fixture run 20261123T160836Z on the owner's setup
    upgraded in place (SC-001); go, image and integration workflows green on the renamed
    repository (SC-005); debrief ⚠️ proceed with updates, its one 🎯 finding (F1, SC-004
    command output) closed by #180.
  - Q1: carried out by 027 (repository renamed to tosin2013/chalkeus; the old address
    redirects).
  - Footer version corrected (1.33.1 had left it at 1.33.0).
Specs affected: 027
Open questions added/resolved: Q1 resolved

Prior: Version change: 1.33.0 → 1.33.1
Bump rationale: PATCH — a new dependency for 013. Nothing verified is invalidated.
Changes this revision (owner decision 2026-11-23, Tosin Akinosho):
  - 013 depends on 029 (brownfield intake, including failed Dependabot PRs, ships with
    the laptop release).
Specs affected: 013, 029
Open questions added/resolved: none

Prior: Version change: 1.32.0 → 1.33.0
Bump rationale: MINOR — a new planned item (029). Nothing verified is invalidated.
Changes this revision (owner decision 2026-11-23, Tosin Akinosho):
  - 029 (new, planned): brownfield intake, a read-only tech-debt triage report and dependency
    items (an owner-approved manifest change built and graded like any item). From the documcp
    onboarding for 026's live run.
Specs affected: 029 (new)
Open questions added/resolved: none

Prior: Version change: 1.31.1 → 1.32.0
Bump rationale: MINOR — a new planned item (028). Nothing verified is invalidated.
Changes this revision (owner decision 2026-11-23, Tosin Akinosho):
  - 028 (new, planned): work governance. Bring repo-governor's core rules into Chalkeus:
    start only from an approved roadmap item or spec; treat TODOs as proposals, not
    permission; stop when the item's finish line is met. A separate repo-governor is no
    longer needed.
Specs affected: 028 (new)
Open questions added/resolved: none

Prior: Version change: 1.31.0 → 1.31.1
Bump rationale: PATCH — a status transition (027 planned → specced) and its Spec dir.
Changes this revision (owner decision 2026-11-23, Tosin Akinosho):
  - 027 planned → specced: spec merged (#161; hard switch, command audit first, FORGE_*
    settings); plan, research, contracts and tasks in this revision. Spec dir added.
Specs affected: 027
Open questions added/resolved: none

Prior: Version change: 1.30.1 → 1.31.0
Bump rationale: MINOR — 005 scope, title and acceptance change (remote clusters,
community validation, macOS host check). Nothing verified is invalidated.
Changes this revision (owner decision 2026-11-22, Tosin Akinosho):
  - 005 title: M4 OpenShift and remote clusters (laptop mode). Status stays planned.
  - 005 description, outcome, scope: Chalkeus targets any conformant Kubernetes by
    design; OpenShift is the maintainer-validated target; other distributions have a
    documented community validation path; docs list validation status.
  - 005 acceptance (macOS host), recorded in Notes (Acceptance is not a roadmap field
    spec-status parses): a macOS arm64 host running the darwin binary drives a remote
    cluster and passes the same full audit (AU01-AU11); depends on multi-arch images
    from issue #143, built before release.
  - 013 notes: issue #143 also covers local macOS (multi-arch images and kind on Docker
    Desktop), built before the laptop release. No scope or status change to 013.
Specs affected: 005, 013
Open questions added/resolved: none

Prior: Version change: 1.30.0 → 1.30.1
Bump rationale: PATCH — a status transition.
Changes this revision (owner decision 2026-11-22, Tosin Akinosho):
  - 026 planned → specced: spec, plan, design and tasks merged (#151, #156); implementation starts.
Specs affected: 026
Open questions added/resolved: none

Prior: Version change: 1.29.2 → 1.30.0
Bump rationale: MINOR — a new planned item (027) and a new dependency for 013. Nothing verified
is invalidated.
Changes this revision (owner decision 2026-11-22, Tosin Akinosho):
  - 027 (new, planned): rename to Chalkeus. Carries out Q7 and Q1's planned change as an item:
    the Go module path, the `pilot` → `forge` command, the label default, docs and the
    repository rename, with a migration decision for image names, Kubernetes labels, the
    config folder and cluster names.
  - 013 depends on 027 (the release ships under the new name).
Specs affected: 013, 027 (new)
Open questions added/resolved: Q1's planned change becomes item 027

Prior: Version change: 1.29.1 → 1.29.2
Bump rationale: PATCH — a status transition (025 specced → verified) and notes. No scope,
dependency or constraint changes.
Changes this revision (owner decision 2026-11-22, Tosin Akinosho):
  - 025 Integration tests in CI: verified, after the debrief (PROCEED WITH UPDATES, no
    must-address) and its follow-ups (F1 fixed, F2 asserted, F3 kept as policy). Notes record
    what was delivered beyond the outcome's wording, SC-001/002/004 and the pilot fixes the
    scenarios found.
Specs affected: 025
Open questions added/resolved: none

Prior: Version change: 1.29.0 → 1.29.1
Bump rationale: PATCH — a note update. Nothing changes in scope, status or dependencies.
Changes this revision (2026-11-22):
  - 026 note: spec-status 0.4.0 shipped per-phase task counts (spec-status#66); PR #154 pins it in
    `pilot/pins.env`. 026's external dependency is met, and its plan and tasks are written.
Specs affected: 026
Open questions added/resolved: none

Prior: Version change: 1.28.0 → 1.29.0
Bump rationale: MINOR — a new planned item (026) and a new dependency for 013. Nothing verified
is invalidated.
Changes this revision (owner decisions 2026-11-21, Tosin Akinosho; issue #142):
  - 026 (new, planned): slice runs. A run builds one phase of an item's approved `tasks.md`
    (by default the whole item). The item stays the unit that is verified and that unblocks
    dependents, and `verified` is proposed once, after the last slice merges. Per-slice tick
    state comes from spec-status per-phase counts (a future release), so C-01 is unchanged.
  - 013 (the laptop release) depends on 026.
  - spec-status pin bumped to 0.3.0 (`pilot/pins.env`); 0.3.0 has no per-phase counts yet.
Specs affected: 013, 026 (new)
Open questions added/resolved: Q4 decided (one run per slice, verified per item); Q12 notes
026 (slices are sequential; parallel `[P]` tasks stay open)

Prior: Version change: 1.27.0 → 1.28.0
Bump rationale: MINOR — Q7 re-resolved (brand and binary become Chalkeus / `chalkeus`, and
`pilot` is renamed to `forge`), a scope change to 013 (alias and brand story), the 021
label default, a planned repo rename, and a Q8 command-path note. Nothing verified is
invalidated.
Changes this revision (owner decision 2026-11-21, Tosin Akinosho):
  - Q7 re-resolved, superseding 1.27.0: the brand and installed binary are `chalkeus`
    (Greek χαλκεύς, "smith"); `pilot` is renamed to `forge` to fit the smith theme
    (`chalkeus forge …`). 1.27.0 had chosen SpecFoundry / `specfoundry` and the `sfy`
    alias. Name check: no US trademark and
    no npm, PyPI, crates, Go, Homebrew, Docker Hub or Artifact Hub clash; chalkeus.com has
    been parked since 2015; a Polish metalworking firm trades as Chalkeus; EU and WIPO were
    unchecked. The owner accepts that risk and will revisit if the project gets very popular.
    The short alias is `chk`, offered by the installer, not a second binary. `chk` is not a
    common Unix command and is not an exact Debian, Ubuntu or Homebrew-core package, and
    the npm package `chk` has no bin; the uses found (a small third-party Homebrew kubectl
    version switcher, and a Windows GUI hash tool) were small and unrelated.
  - 013 scope: the opt-in alias becomes `chk` in place of `sfy`; tab completion stays. The
    README and install docs include the smith brand story: the spec is the raw metal, the
    worker build is the forging, the grader is the testing and tempering, and the draft PR
    is the proven piece a human inspects.
  - 021: the proposal label's default becomes `chalkeus:proposed` (still a profile setting).
  - Q8 notes that harness rules match `chalkeus forge …`.
  - Q1 planned: after 1.28.0 merges, a single follow-up change updates the Go module path,
    imports, docs, CI badges and GitHub App references, then the GitHub repo is renamed to
    tosin2013/chalkeus in settings (the owner does that, or gives an explicit go-ahead).
    Both happen before 013 ships. GitHub redirects the old URLs. This revision does not
    rename the repo or change the code. The chalkeus.dev domain stays a separate, undecided
    money call.
Specs affected: 013, 021
Open questions added/resolved: Q7 re-resolved; Q1 planned (repo rename to tosin2013/chalkeus);
chalkeus.dev still open (money call)

Prior: Version change: 1.25.0 → 1.26.0
Bump rationale: MINOR — status transitions (021, 024 verified) and a scope addition to 025 from
their debriefs. Nothing verified is invalidated.
Changes this revision (owner decisions 2026-11-21, Tosin Akinosho):
  - 021 → verified: Stockroom 010 carried end to end by step mode with only GitHub answers,
    audit 11/11 after `down` (specs/021-step-mode/evidence/). Outcome wording corrected:
    doctor findings go to the item's issue (the run's tracking issue doesn't exist yet).
    Debrief: specs/021-step-mode/roadmap-reviews/debrief-20261121T144618Z.md.
  - 024 → verified: automatic drafts for Stockroom 009 and 010 in the sandboxed author Job,
    010 verified with them (specs/024-test-author-automation/evidence/). Only the laptop trigger
    is built; the GitHub Actions trigger is later work (operator trigger: 011). Debrief:
    specs/024-test-author-automation/roadmap-reviews/debrief-20261121T144618Z.md.
  - 025 gains the debriefs' gaps: live cases for a non-approver's label and a failing doctor
    (unit-tested only), the A01-A05 rows asserted in CI, and the known limits (a crashed
    in-progress run holding the slot; a changed active feature hiding earlier drafts).
Specs affected: 021, 024, 025
Open questions added/resolved: none

Prior: Version change: 1.24.0 → 1.25.0
Bump rationale: MINOR — a new planned item (025). Nothing existing changes.
Changes this revision (owner decision 2026-11-19, Tosin Akinosho):
  - 025 (new, planned): integration tests in CI on a kind cluster (weekly, and on PRs that touch
    the pilot), after the seam audit of 021
    and 024 (specs/021-step-mode/audit-20261119.md): six bugs found one live step at a time
    were all in the glue that unit tests with fakes can't see.
Specs affected: 025 (new)
Open questions added/resolved: none

Prior: Version change: 1.23.0 → 1.24.0
Bump rationale: MINOR — material scope changes to 010 and 021, and a new dependency for 013.
Nothing verified is invalidated.
Changes this revision (owner decisions 2026-11-19, Tosin Akinosho):
  - 021 becomes the laptop **manager loop**: a reconcile loop that reads the roadmap, item
    labels and PRs, and hands each item to the drafting loop (024) and the run loop, waiting at
    every human gate. It takes 010's label half (a proposal label, honoured only from an
    approver) and polls GitHub; it no longer depends on 010. No standing mode approval in its
    first version.
  - 010 keeps signed webhooks, for cluster mode: the operator (011) receives them, with TLS
    from cert-manager. It now depends on 011.
  - 013 (the laptop release) ships with 021 as well as 024.
  - The proposal label's name follows the product name (Q7, still open); until then it is a
    profile setting with a placeholder default.
Specs affected: 010, 013, 021
Open questions added/resolved: Q7 gains the label name

Prior: Version change: 1.22.0 → 1.23.0
Bump rationale: MINOR — a new planned item (024) split from 018, and status transitions (014,
017 and 018 verified). Nothing verified is invalidated.
Changes this revision (owner decisions 2026-11-19, Tosin Akinosho):
  - 014 → verified. Debrief: specs/014-any-project/roadmap-reviews/debrief-20261119T171222Z.md
    (proceed). Every success criterion met except SC-008 (moved to 022); fixture 11/11 after
    `down` (20261119T164920Z); readiness refusals proven live.
  - 017 → verified (Stockroom, 8 of 8 items). Its "Runs anywhere" OpenShift part moves to 023.
    Debrief: specs/017-greenfield/roadmap-reviews/debrief-20261119T172429Z.md.
  - 018 → verified on its spec'd scope. The two scope lines added 2026-11-18 (opt-in auto-draft,
    the test author as its own Job on laptop clusters) move to 024. Debrief:
    specs/018-test-author/roadmap-reviews/debrief-20261119T172429Z.md.
  - 024 (new, planned): test-author automation. 021 now depends on 024 (it uses auto-draft).
  - 013: the laptop release ships with auto-draft, so it depends on 024 (owner, 2026-11-19).
Specs affected: 013, 014, 017, 018, 021, 024 (new)
Open questions added/resolved: none

Prior: Version change: 1.21.0 → 1.22.0
Bump rationale: MINOR — a new planned item (023) taking 014's OpenShift EAP validation, and
014 scope and dependency corrections from its debrief. Nothing verified is invalidated.
Changes this revision (owner decisions 2026-11-19, Tosin Akinosho):
  - 023 (new, planned): a Quarkus reference project built from an empty repository like
    Stockroom, run by the operator on OpenShift with models served in the cluster (OpenShift
    AI); depends on 011. The legacy Java EE → JBoss EAP upgrade is its stretch goal.
  - 014: the OpenShift EAP validation moves to 023, and 005 leaves Depends on. The toolchain
    scope line is corrected: the repository declares nothing; built-in images plus operator
    profiles (own images in 022). Debrief:
    specs/014-any-project/roadmap-reviews/debrief-20261119T143806Z.md.
  - 011: a note that its cluster resource takes the target profile fields (014 FR-004b).
Specs affected: 011, 014, 023 (new)
Open questions added/resolved: none

Prior: Version change: 1.20.0 → 1.21.0
Bump rationale: MINOR — a new planned item (022) taking 014's operator-supplied toolchain
images, and owner decisions that change 014's and 017's validation. Nothing verified is
invalidated.
Changes this revision (owner decisions 2026-11-18, Tosin Akinosho):
  - 014: Stockroom replaces greeting-service as the Java/Maven validation (T052–T054).
    Operator-supplied toolchain images (T042, T043, T055, SC-008) move to 022, so 014 closes on
    the four built-in toolchains.
  - 017: the Node.js greenfield is dropped; Stockroom (7 of 7 items verified) is the reference.
    SC-005 is reworded: the run that `down` follows audits 11/11 (met).
  - 022 (new, planned): operator-supplied toolchain images.
  - Footer corrected: the 1.20.0 revision below left it at 1.19.1.
Specs affected: 014, 017, 022 (new)
Open questions added/resolved: none

Prior: Version change: 1.19.1 → 1.20.0
Bump rationale: MINOR — a scope addition to 018 (opt-in auto-draft, the test author as its own
Job on kind and minikube), a note on 010, and a new planned item (021 Step mode). Nothing
existing is invalidated: humans still review and merge every hidden-tests PR and approve every
run, and build-worker isolation is unchanged.
Changes this revision (owner discussion 2026-11-18, Tosin Akinosho):
  - 018: auto-draft, opt-in and off by default (`PILOT_AUTHOR_AUTO`). When an item becomes
    ready (its spec and tasks are merged and its companion folder is empty), the test author
    is started automatically instead of by hand. Only drafting is automatic: the companion PR
    is still reviewed and merged by a human, and runs are still approved by a human. This
    replaces the 018 spec assumption "drafting is never triggered automatically" for targets
    that opt in.
  - 018: the test author may run as its own Job in its own namespace on kind and minikube in
    laptop mode, not only in cluster mode (011). It shares no storage with workers (C-08) and
    has its own egress role (C-07). The separate headless session stays as the no-cluster
    option.
  - 010: note that a merged spec-and-tasks PR is a natural event to start auto-draft.
  - 021 (new, planned): step mode. The pilot works through an item's automatic steps on its
    own and waits at each human gate (tests PR merge, mode approval, item PR merge, status PR
    merge), so the owner can step away and answer from GitHub. It runs `doctor --baseline` and
    posts the result to the tracking issue before asking for the mode.
  - 021: an opt-in standing mode approval per target (attempts, retries, spend cap, deadline
    within set limits). When set, a clean `doctor` result starts the run without a
    `/approve mode` comment. This amends "a human approves every run" for targets that opt in;
    the three merges stay human (C-04).
Specs affected: 018 (scope), 010 (note), 021 (new)
Open questions added/resolved: none

Prior: Version change: 1.19.0 → 1.19.1
Bump rationale: PATCH — a status transition and a Spec dir link.
Changes this revision (2026-11-18):
  - 017: planned → specced; Spec dir specs/017-greenfield/ (written guide-first, after
    docs/greenfield.md and Stockroom's first run, 20261118T161914Z: item 001 verified).
Specs affected: 017
Open questions added/resolved: none

Prior: Version change: 1.18.2 → 1.19.0
Bump rationale: MINOR — Q13 resolved (specs half: the controller plans with the human), a new
decision (C-16, deterministic grading only), and a material scope change to 017 (Java/Maven
first, Node later).
Changes this revision (owner decisions 2026-11-18):
  - Q13: humans and the controller (the agent/harness driving the work) plan together; the
    human approves and merges. Build workers never plan; the test author stays separate.
  - C-16 (new): specfoundry grades deterministically; evaluating live model behaviour is not
    its lane (AI apps are graded on the code around the model, with a fake model).
  - 017: the first greenfield validation is a new Java/Maven repository (a small Spring Boot
    REST service: 001 scaffold, 002 a real endpoint); Node.js follows. Spec-first: the
    planning PR (constitution, roadmap, specs, the approved pom.xml and CI) comes before any
    build; workers never change .github/.
Specs affected: 017 (scope)
Open questions added/resolved: Q13 resolved (specs half)

Prior: Version change: 1.18.1 → 1.18.2 (this revision)
Bump rationale: PATCH — status transitions and a missing Spec dir link, after the first real
item run succeeded (run 20261118T030513Z, cli-schema-mcp item 006).
Changes this revision (owner, 2026-11-18):
  - 014: planned → in-progress, and its Spec dir (specs/014-any-project/) linked so spec status
    reads its tasks; the Python path is validated on a real target, the Java/Maven path and the
    remaining US3 tasks are not.
  - 018: specced → implemented (25/25 tasks; first use on cli-schema-mcp 006). `verified` is the
    owner's call after a debrief.
  - 011 note: the spec-status Go library (tosin2013/spec-status#65) is worked on first when 011
    starts; `pilot doctor` and the CLI gate move to it afterwards.
Specs affected: 011 (note), 014 (status, spec dir), 018 (status)

Prior: Version change: 1.18.0 → 1.18.1 (this revision)
Bump rationale: PATCH — a backlog note on 020 (token use ideas); no scope or status change.
Specs affected: 020 (note)

Prior: Version change: 1.17.1 → 1.18.0 (this revision)
Bump rationale: MINOR — a new planned spec (020 Model profiles and usage), a scope addition to
008 (each harness's login import), and Q5 partly amended (OpenCode's own services may be named
as the quick start).
Changes this revision (owner decisions 2026-11-18, after the first cli-schema-mcp run's model
key was blocked by the provider for heavy use):
  - Q5: OpenCode's own services (for example OpenCode Go) may be named in the docs as the quick
    start; other providers stay operator configuration.
  - 008: scope gains `import-<harness>` for each harness's login (Claude Code, Codex), API keys
    first; subscription logins only where the vendor's terms allow automated use.
  - Delivered now (no new entry): `import-opencode --from-login` and a `model key` check in
    `pilot doctor` (one tiny request with the worker's key and model).
  - 020 (new): Model profiles and usage, planned.
Specs affected: 008 (scope), 020 (new)
Open questions added/resolved: Q5 partly amended

Prior: Version change: 1.17.0 → 1.17.1
Bump rationale: PATCH — a clarification of 014's scope: a read-only preflight (`pilot doctor`)
that reports every readiness problem at once. No decision or entry changes.
Specs affected: 014 (note)
Open questions added/resolved: none

Prior: Version change: 1.16.1 → 1.17.0 (this revision)
Bump rationale: MINOR — a new decision (C-15 developer mode), a new planned spec (019), and
material scope changes to C-14 (security levels) and 018 (skill, laptop session). Nothing
existing is invalidated: build workers' isolation is unchanged at every level and in dev mode.

Changes this revision (owner decisions 2026-11-17):
  - C-14: three security levels for the test author and publisher (minimal, the laptop default;
    recommended; strict, the cluster default), with the reasoning: the one realistic way a build
    worker could learn hidden tests is if they land in the target repository, so the levels
    differ in who can write the target and who can read the companion. Build-worker isolation is
    the same at every level.
  - C-15 (new): developer mode, an explicit flag for developing specfoundry itself. It may relax
    test authoring, the companion and approvals, never build-worker isolation; it is stamped
    everywhere and can never change a roadmap status.
  - 018: status specced; the test author is a skill; on a laptop it runs as a separate agent
    session (not the session that drives runs), in cluster mode as its own Job; its identity
    follows the C-14 level.
  - 019 (new): Developer mode, specced.
  - 011: cluster mode defaults to the strict level.

Specs affected: 011 (note), 018 (status, scope), 019 (new)
Open questions added/resolved: none

Prior: Version change: 1.16.0 → 1.16.1 (this revision)
Bump rationale: PATCH — C-14 wording: humans may write hidden tests too (as C-12 and 014 say);
the test author's write access is limited to the companion. Grader evidence now withholds
hidden-test output (014 contract grading.md), so C-14's "never expose test contents" holds.

Prior: Version change: 1.15.0 → 1.16.0
Bump rationale: MINOR — a new planned spec (018) and amendments to C-07, C-12 and C-14. No
existing entry is invalidated: humans still plan and approve, and build workers still never
see hidden tests.

Changes this revision (owner decision 2026-11-17, Tosin Akinosho):
  - C-12: humans still plan and approve. A separate test-author agent may write hidden
    acceptance tests; a human reviews and merges them into the private companion repository.
    Build workers never write or see them.
  - C-14: hidden tests stay out of reach of every build worker, controller-launched worker
    session and publisher. Only the test-author identity may write, and only the companion
    repository (`PILOT_COMPANION_REPO` / `PILOT_COMPANION_PATH`). The test author never
    launches, steers or reviews workers. Worker and grader evidence never expose test contents.
  - C-07: a test-author egress role reaches model hosts and the companion repository's SCM
    host only. It has no route to the worker or publisher proxies, and workers cannot reach it.
  - New entry: 018 Test author (planned, not started); depends on 014.
  - 011, 014 and 017: C-14 added to Governed by. 014's "written by a human" scope line marked
    as no longer the only path.
  - Q13: the tests half is resolved (agents may draft hidden tests only via the test-author
    role; a human merges). The specs and tasks half stays open.

Specs affected: 011, 014, 017 (governed by); 018 (new)
Open questions added/resolved: Q13 partly resolved (tests half)

Prior: Version change: 1.14.0 → 1.15.0
Bump rationale: MINOR — a new decision (hidden tests across contexts) and a scope change on
014 (one companion for many targets); 011 gains a matching scope note. No entry is invalidated.

Changes this revision (owner decisions 2026-11-17):
  - New decision C-14: hidden acceptance tests come from a private git repository the agent's
    side can't read, in every context (laptop, server, team, cluster); each run records the
    repository, commit and folder.
  - 014: one companion repository may serve many targets in any languages
    (`PILOT_COMPANION_PATH`); the companion is storage only, never built as a whole.
  - 011: the operator reads the companion read-only (GitHub App token for that repository only);
    graders still hold no SCM credential.
  - 014 note: the first real target is tosin2013/cli-schema-mcp (Python 3.13), item 006.

Prior: Version change: 1.13.1 → 1.14.0
Bump rationale: MINOR — a constraint gains an exception (C-09: operator-supplied toolchain
images); it doesn't invalidate existing entries. Plus a material scope clarification on 014.

Changes this revision (owner decisions 2026-11-17, during 014's implementation):
  - C-09: exception for a target's toolchain image, which may be operator-supplied: pinned by
    digest, checked by the toolchain contract probe, shown at the mode approval and recorded
    as operator-supplied. A GitHub build attestation is verified when present but not
    required. The worker image and the grader/publisher tools image always stay
    specfoundry-built.
  - 014 note: "any repo" means any programming language. specfoundry builds JDK 21 + Maven,
    Node.js 24 + npm, Python 3.13 and Go first, replacing the JDK 17 plan. Other languages use
    an own toolchain image from a template (UBI base for Red Hat/OpenShift, any base
    elsewhere) or the request form. Target settings live in operator-side profiles
    (targets/<name>.env), which become a cluster resource in 011.

Specs affected: 014 (scope), 011 (note via 014), 017 (Node.js 24 toolchain available)
Open questions added/resolved: none

Previous revision 1.13.1 (2026-11-17):
Version change: 1.13.0 → 1.13.1
Bump rationale: PATCH — two status transitions, an outcome clarification and notes; no new
entry, constraint or open question.

Changes this revision (owner decisions 2026-11-17, after the 016 and 004 debriefs):
  - 016: planned → verified; spec dir linked; notes: the spec-status library is deferred to
    tosin2013/spec-status#65 (the exec gate meets FR-015), approval replies (FR-019) added on
    the owner's request, App mode first proven end to end on the Go pilot
  - 004: planned → verified (SC-007, the App setup time, was not measured; the owner accepted
    that); outcome clarified: one issue per roadmap item with its task checklist, as the spec
    decided; notes: validated on the Go pilot (016 T047), refusal cases partly in CI by owner
    decision, approval replies and the walk-away watcher delivered with 016
  - Unblocked: 013 (depends on 016); 010 and 014 (depend on 004; 014 also on 016)

Specs affected: 004, 016 (status); 010, 013, 014 (dependencies now satisfied)
Open questions added/resolved: none

Previous revision 1.13.0 (2026-11-16):
Version change: 1.12.0 → 1.13.0
Bump rationale: MINOR — a material change to 014's validation, and notes on 014, 015 and 017.

Changes this revision (owner direction 2026-11-16, proposed):
  - 014: the brownfield validation changes from a Quarkus repository to a legacy Java EE
    upgrade on OpenShift (older EAP/WildFly app to EAP 8 or Quarkus), using Red Hat's migration
    tools inside the process, with an in-cluster model; graded as behaviour unchanged
  - 014 note: toolchain images are UBI-based on OpenShift and built on demand elsewhere
  - 017 note: the greenfield validation runs on every cluster profile
  - 015 note: waves scale the same way on kind, OpenShift and plain Kubernetes; only capacity
    (the concurrency limit) differs
  - 015 note: unblocked tasks inside an item may run in parallel; the pilot owns the schedule
  - New Q12: parallel tasks inside an item
  - New Q13: how planning scales
  - Delivery order (owner direction 2026-11-16): laptop first, end to end (016, 014 on kind,
    017, 009, 015, then the 013 release), then OpenShift (005, then 014's EAP validation); see
    Cross-Cutting Notes
  - 015 note: scaling is in the first release, with a small default concurrency limit on
    laptops (for example 2)
  - 014 note: kind and plain-Kubernetes users can ask for a new language toolchain image by
    opening a GitHub issue

Specs affected: 014, 015, 017
Open questions added/resolved: Q12, Q13 added

Previous revision 1.12.0 (2026-11-15):
Version change: 1.11.0 → 1.12.0
Bump rationale: MINOR — a new planned spec (017) and a material change to 014's validation.
Q11 is resolved by 017.

Changes this revision (owner decisions 2026-11-15, after the Go pilot's first fixture run):
  - 014: validated on a real Quarkus (Java) brownfield repository, chosen when 014 is specified;
    the fixture stays the regression test
  - New entry: 017 Greenfield bootstrap, validated on a new Node.js repository whose first
    roadmap item is a human-specified scaffold; depends on 014
  - Q11 resolved: greenfield is supported through 017, after 014

Specs affected: 014, 017 (new)
Open questions added/resolved: Q11 resolved

Previous revision 1.11.0 (2026-11-15):
Version change: 1.10.0 → 1.11.0
Bump rationale: MINOR — a material scope change to 014 and a new Open Question (Q11). 016 gets
a note only; no constraint is reversed.

Changes this revision (owner decisions 2026-11-15, after the 016 US2 merge):
  - 014 scope (in): per-repo worker and grader toolchains; an egress allowlist for the repo's
    package registries; hidden acceptance tests written by a human, with the repo's own test
    suite as a visible check. Note: 014 targets brownfield repos (existing code and tests)
  - New Q11: greenfield bootstrap (an empty repo has nothing to grade against yet)
  - 016 note: stderr diagnostics (-v, -vv, -vvv) are allowed as a debugging aid outside parity

Specs affected: 014, 016
Open questions added/resolved: Q11 added

Previous revision 1.10.0 (2026-11-15):
Version change: 1.9.0 → 1.10.0
Bump rationale: MINOR — a new constraint (C-13), a new planned spec (016), dependency
rewiring (011, 013, 014), 013 moved from needs-info to planned, and notes on 004 and Q9.
No existing constraint is reversed (the roadmap never mandated Python).

Changes this revision (owner decision 2026-11-15, prompted by issue #25 and the Go operator):
  - New C-13: one implementation language, Go, for the CLI and the operator, in one Go module;
    the Python pilot is the reference implementation until the Go CLI reaches parity
  - New entry: 016 Go pilot at parity
  - 013: form decided (one Go binary per platform); status needs-info → planned; depends on 016
  - 014 depends on 004 and 016; 011 depends on 004, 005 and 016
  - 004: spec dir linked; note that the Python implementation is the reference, its validation
    was stopped, and it is validated on the Go pilot in 016
  - Q9: operator language decided (Go, same module); split question narrowed
  - Cross-cutting: the CLI/operator split rule and the operator inventory (from issue #25)

Specs affected: 004, 011, 013, 014, 016 (new)
Open questions added/resolved: Q9 partly resolved (language)

Previous revision 1.9.0 (2026-11-15):
Version change: 1.8.0 → 1.9.0
Bump rationale: MINOR — a new constraint (C-12) and two new planned specs (014, 015).

Changes this revision (owner decisions 2026-11-15):
  - New C-12: humans plan, agents build. Humans write, research, unblock and release roadmap
    items; agents implement only items a human prepared (spec + tasks) and released; every
    unblock passes through a human merge and an approved status change
  - New entry: 014 Any project, any item (run a chosen, prepared item of a real repo)
  - New entry: 015 Released waves (a human releases a set of ready items; the pilot runs them
    in parallel in dependency order; blocked items wait until their dependencies are verified)
  - 010 and 011 notes: proposals still need a human release; cluster mode reuses the wave
    scheduler

Specs affected: 010, 011, 014 (new), 015 (new)
Open questions added/resolved: none (PRD F6 "who launches workers" answered for now: the human)

Previous revision 1.8.0 (2026-11-15):
Version change: 1.7.2 → 1.8.0
Bump rationale: MINOR — a new planned spec (013), new open questions (Q8–Q10), a status
transition, scope/notes corrections on 012, and material scope changes to 005 and 011.

Changes this revision (owner approval 2026-11-15, 012 debrief
specs/012-agent-approvals/roadmap-reviews/debrief-20261115.md):
  - Status: 012 planned → verified (runs 20261114T225256Z and 20261115T020750Z in OpenCode,
    terminal run 20261115T023426Z, all audit 11/11; 7 refusal cases; Claude Code harness
    check; T022 privacy check; no must-address findings); spec dir linked
  - 012 scope: the OpenCode ask rule moves from a committed opencode.json to each operator's
    own OpenCode config (owner decision 2026-11-15; old text struck through)
  - 012 notes: the harness channel also depends on the permission mode (auto/bypass skip the
    prompt); the approvals/ deny rule exists in Claude Code only
  - New entry: 013 Installable pilot release (needs-info)
  - New Q8: using the pilot across projects; harness rules per user; agents that run in a
    real terminal; deny rules beyond Claude Code
  - 005 scope and title: in-cluster planning moves to 011; 005 is the OpenShift target in laptop mode
    (old text struck through)
  - 011: develop on kind, then OpenShift as the release check; lives in operator/ in this
    repo until Q9's split trigger; takes in-cluster planning from 005
  - New Q9: when the operator moves to its own repo
  - New Q10: distribution channels and timing (CLI releases, images, Helm chart on Artifact
    Hub, operator on OperatorHub.io)

Specs affected: 005, 011, 012, 013 (new)
Open questions added/resolved: Q8, Q9, Q10 added

Previous revision 1.7.2 (2026-11-14):
Version change: 1.7.1 → 1.7.2
Bump rationale: PATCH — status transition.

Changes this revision (owner approval 2026-11-14):
  - Status: 006 planned → verified (fresh-machine run 20261114T160532Z: audit 11/11,
    teardown 3/3, 0 outside lookups, ~44 min hands-on; troubleshooting spot checks 5/5;
    tasks 32/32; debrief specs/006-operator-guide/roadmap-reviews/debrief-20261114.md with no
    must-address findings; closes issue #12)

Specs affected: 006
Open questions added/resolved: none

Previous revision 1.7.1 (2026-11-14):
Version change: 1.7.0 → 1.7.1
Bump rationale: PATCH — wording corrections and a spec dir link on 006 (issue #12).

Changes this revision (006 debrief 2026-11-14, issue #12):
  - 006 scope: stale "003 (Kelos)" wording struck through and corrected
  - 006 notes: stale worked-example run id struck through; validation runs recorded
  - 006: spec dir linked (specs/006-operator-guide)

Specs affected: 006
Open questions added/resolved: none

Previous revision 1.7.0 (2026-11-14):
Version change: 1.6.0 → 1.7.0
Bump rationale: MINOR — a new planned spec (012) and a note on 004.

Changes this revision (owner decision 2026-11-14, 006 validation finding F4):
  - New entry: 012 Working with an agent: pilot skill and harness approvals. A first cut
    landed early (branch pilot-agent-approvals) so the 006 validation could continue with an
    agent; status stays planned until a spec formalises the audit-contract change
  - 004: GitHub approvals reuse 012's pending-step approval and channel record

Specs affected: 004, 012 (new)
Open questions added/resolved: none

Previous revision 1.6.0 (2026-11-14):
Version change: 1.5.0 → 1.6.0
Bump rationale: MINOR — a new planned spec (011), a new constraint (C-11), a new open
question (Q7), and material scope changes to 004 and 005.

Changes this revision (owner decisions 2026-11-14, from the 006 fresh-machine validation
discussion):
  - New C-11: two modes, one set of guarantees. Laptop mode (operator off): the CLI
    orchestrates. Cluster mode (operator on): the CLI is a client of an in-cluster operator.
    Human approvals can be given on GitHub in both modes; publisher credentials may be a
    fine-grained token or a GitHub App in either mode
  - New entry: 011 Cluster mode: specfoundry Kubernetes operator
  - 004: GitHub approvals for the human decisions (both modes) added to scope; the publisher
    credential note changes from "replace the token with a GitHub App" to "support both,
    chosen per install" (old text struck through)
  - 005: note that a remote OpenShift cluster is first driven by the laptop CLI (configurable
    kube context, preflight instead of cluster creation, namespace permissions); in-cluster
    orchestration is 011
  - New Q7: product name and CLI interface ("pilot" is a prototype name)
  - Cross-cutting: 007, 009 and 010 run in the operator in cluster mode

Specs affected: 004, 005, 011 (new); 007, 009, 010 (note only)
Open questions added/resolved: Q7 added

Previous revision 1.5.0 (2026-11-13):
Version change: 1.4.0 → 1.5.0
Bump rationale: MINOR — four new planned specs (007–010) and an open question resolved,
plus a status transition (003 → verified) and wording updates.

Changes this revision (from debrief specs/003-m2-kelos-backend/roadmap-reviews/
debrief-20261113T182000Z.md; owner decisions 2026-11-13):
  - Status: 003 planned → verified (validation run 20261113T180203Z on GHCR images: checks
    32/32, audit 11/11, teardown 3/3; CI and enterprise evidence; evidence merged to main via
    PR #3); spec dir linked
  - 003 scope wording and C-09: digests live in pilot/images.lock (outputs, never a workflow
    trigger); pilot/pins.env holds inputs
  - New entries: 007 Operator observability (closes Q6), 008 More harnesses, 009 Period
    spend budget at the gate, 010 Event-proposed runs
  - Per-run provider keys: revisited in 003 with no change; carried to 005
  - Notes: 004 (GitHub Actions PR permission; public-repo permissions field), 005
    (per-run keys; explicit podFailurePolicy candidate), Q1 (public, Apache-2.0)

Specs affected: 003, 004, 005, 007, 008, 009, 010
Open questions added/resolved: Q6 resolved (→ 007)

Previous revision 1.4.0 (2026-11-13):
Version change: 1.3.0 → 1.4.0
Bump rationale: MINOR — material scope change to 003 (renamed: Kelos runner work dropped),
C-05 reworded, a new constraint (C-10 telemetry), a new end state, and a new open question.

Changes this revision (owner decision 2026-11-13; constitution amended to 1.1.0 the same day):
  - Positioning: Kelos is a competitor and design reference, not a dependency or runner
    (constitution VI). Target environments: laptops and enterprise (constitution VII)
  - C-05 reworded accordingly; Kelos runner adoption removed
  - 003 renamed "M2 hardened images and Kelos competitive review"; scope: GitHub-built
    digest-pinned images (laptop and enterprise ready) plus a factual competitive review
    (security bar comparison and a gap list of Kelos features enterprises expect)
  - New C-10: first-party telemetry is operator observability only; no phone-home
  - New end state: runs on laptops and in enterprise environments
  - New Q6: which spec delivers operator observability (C-10)
  - Cross-cutting: PRD F10 drift noted, then resolved the same day (PRD updated by the owner's approval)

Specs affected: 003 (and 005 via C-10)
Open questions added/resolved: Q6 added

Previous revision 1.3.0 (2026-11-13):
Version change: 1.2.0 → 1.3.0
Bump rationale: MINOR — material scope change to 003, an amended constraint (C-05) and a new
constraint (C-09), plus a note on 005.

Changes this revision (owner decision 2026-11-13, after reading Kelos v0.64.0's source during
003 planning: security first):
  - C-05 amended: wrap Kelos, never fork; if Kelos cannot meet the security bar by
    configuration alone, do not adopt it (plain Jobs stays the runner; Kelos is a reference)
  - New C-09: pilot images built by GitHub Actions from verified upstream sources, published
    to a public registry per target platform (GHCR for kind; possibly Quay variants for
    OpenShift), referenced only by digest
  - Scope changed on 003: assess Kelos against a security bar with a possible `do-not-adopt`
    outcome; forking Kelos is out of scope; GitHub-built images added; outcome reworded
  - Note added on 005: decide OpenShift image variants on Quay vs mirroring the C-09 images

Specs affected: 003, 005
Open questions added/resolved: Q2 resolved (wrap or do not adopt; never fork)

Previous revision 1.2.0 (2026-11-13):
Version change: 1.1.0 → 1.2.0
Bump rationale: MINOR — new constraints (C-07, C-08), a new planned spec (006) and a
material scope change on 003, plus a status transition on 002.

Changes this revision (from debrief specs/002-m1-gated-pilot/roadmap-reviews/
debrief-20261113T032500Z.md, approved by the owner 2026-11-13):
  - Status: 002 planned → verified (pilot run 20261113T030655Z: checks 32/32, audit
    11/11, teardown 3/3, mutation test caught all; spec dir linked)
  - New constraints: C-07 (egress through per-role domain-allowlist proxies), C-08 (no
    worker-writable storage shared with the grader; results via framed logs)
  - Scope changed on 003: adds the Kelos adapter implementing runner/base.py and keeping
    C-07/C-08, and pinning plus checking the Calico manifest sha256
  - Note added on 004: GitHub App with per-run installation tokens for the publisher
  - New entry: 006 Operator guide (planned, depends on 002)
  - Open questions: Q3 decided for M1 (open for M2); Q4 decided for the pilot; Q5 partly
    decided
  - Cross-cutting notes: accepted per-run-key deviation; 002 workarounds for the
    spec-status asks

Specs affected: 002, 003, 004, 006
Open questions added/resolved: Q3 partly resolved (M1), Q4 resolved for M1, Q5 partly resolved

Previous revision 1.1.0 (2026-11-13):
Version change: 1.0.0 → 1.1.0
Bump rationale: MINOR — material scope change (Kelos read-only review moved from 001 to 003)
plus a status transition.

Changes this revision:
  - Status: 001 implemented → verified (rebuilt suite test/isolation/run.sh, 37/37 pass,
    evidence specs/001-m0-isolation-stub/evidence/20261113T014128Z, teardown verified)
  - Scope changed on 001: Kelos read-only review removed (no written review in repo)
  - Scope changed on 003: Kelos read-only review added as a required input to C-05

Specs affected: 001, 003
Open questions added/resolved: none

Notes: the original 2026-11-12 M0 run (32/33) was on another machine and is not
reproducible here; the rebuilt suite replaces it. Owner approved the move on 2026-11-13.

Previous revision 1.0.0 (2026-11-13): initial creation from docs/prd.md, entries 001–005,
decisions C-01 … C-06, open questions Q1–Q5.
-->

# Chalkeus — Spec Roadmap

Living, non-binding map of the specs planned for Chalkeus (formerly specfoundry, renamed by 027). It is **not a
commitment to order or scope** — it captures the spec-specific discussion,
decisions, technology choices, outcomes, and constraints surfaced during the
constitution and grilling phases so they are not lost before the spec that needs
them is written. Specs are scoped and clarified when they are actually started.
Foundations: the project [constitution](constitution.md) and the
[PRD](../../docs/prd.md).

Status legend (lifecycle): **undecided** · **needs-info** · **planned** ·
**specced** · **in-progress** · **implemented** · **verified** · **deferred** ·
**abandoned**.

---

## Vision & End States

- A human-approved Spec Kit roadmap is carried end to end: spec, plan, tasks,
  issues, isolated build, independent verification, draft PR, human merge.
- A roadmap entry becomes `verified` only when the evidence supports it, and that
  is what unblocks the next entry.
- No worker ever starts on a blocked item, and no worker ever holds an SCM
  credential (auditable from evidence records).
- From a fresh kind cluster to the first draft PR in one documented command
  sequence, with verified teardown.
- The same governed pilot runs on a laptop (kind) and in an enterprise environment
  (OpenShift restricted SCC, arbitrary UID, mirrored or air-gapped registries, proxies),
  with a small trust base and audit evidence a security team can review.

## Constraints & Decisions

- **C-01 — Scheduling inputs:** only the roadmap and `spec status` JSON (schema
  1.0) schedule work (PRD F1, constitution I).
- **C-02 — Gate fails closed:** blocked or unevaluable means no start. Until
  spec-status ships a per-item readiness exit code, read `summary.blocked_count`
  and `dependencies[].satisfied` (PRD F4, constitution II).
- **C-03 — Isolation and credentials:** one worker per pod and namespace; only the
  publisher holds SCM write credentials; grader is separate and not writable by
  workers (PRD S1–S6, constitution IV).
- **C-04 — Human merge only:** draft PRs only, one per item or task, never
  auto-merge (PRD F8, constitution V).
- **C-05 — ~~Wrap Kelos, don't fork~~ Kelos is a competitor, not a dependency:**
  ~~fork only if token split, bundle-out or stage retry cannot be worked around (PRD Q2
  default, constitution VI).~~ ~~**Amended 2026-11-13:** never fork. Kelos is adopted as a
  runner only if it meets the security bar (spec 003) through configuration alone.
  Otherwise it is not adopted: plain Jobs remains the runner and Kelos is used as a
  reference only (constitution II, IV, VI).~~ **Amended again 2026-11-13 (constitution
  1.1.0):** Kelos is a competitor and design reference. It is not adopted as a runner or
  forked. Its ideas may be borrowed, with Apache-2.0 licence and NOTICE kept for any copied
  code. Public comparisons stay factual. Plain Jobs is the runner now and OpenShift next.
- **C-06 — Enforcing CNI:** isolation tests run on Calico or Cilium; kind's
  default CNI does not enforce NetworkPolicy (PRD S4).
- **C-07 — Egress through per-role allowlist proxies:** worker and publisher egress
  goes only through a domain-allowlisting proxy for their role (model hosts for
  workers, the SCM for the publisher). NetworkPolicy decides which namespace may reach
  which proxy, because Calico OSS cannot match domain names. A worker can never reach
  the SCM proxy (PRD S2, S4; decided in 002, research R4).
  **Test-author role (owner decision 2026-11-17, Tosin Akinosho):** a test-author egress role
  reaches model hosts and the companion repository's SCM host only. It has no route to the
  worker proxy or the publisher proxy, and workers cannot reach it. NetworkPolicy still decides
  which namespace may reach which proxy.
- **C-08 — No storage shared between worker and grader:** nothing writable is shared
  between a worker and the grader. Worker results leave only as a framed stdout result
  collected by the orchestrator; grading material lives only in grader namespaces (PRD
  S5; decided in 002, research R5).
- **C-09 — Images built in GitHub, pinned by digest:** pilot images are built by GitHub
  Actions from verified upstream sources (never an operator's local binary), contain no
  secrets, are published to a public registry chosen per target platform, and are
  referenced only by digest. Digests live in `pilot/images.lock` (written only by the
  image workflow's PR and never a workflow trigger); build inputs live in `pilot/pins.env`.
  kind and local runs use GHCR (`ghcr.io/tosin2013/
  chalkeus-*`; `specfoundry-pilot-*` before 027, still published). The OpenShift target may use different images published to Quay (for
  example UBI-based variants for OpenShift's arbitrary-UID restricted SCC); 005 decides
  (PRD S6, constitution VII; decided 2026-11-13).
  **Exception (owner decision 2026-11-17, 014):** a target's *toolchain* image, which only
  supplies a language's tools under `/opt/toolchain`, may be operator-supplied. It must be
  pinned by digest and pass the toolchain contract probe. It is shown at the mode approval and
  recorded in the evidence as operator-supplied. A GitHub build attestation is verified when
  present but not required, so enterprise CI and UBI bases work. The worker image and the
  grader/publisher tools image are always built here, under the rule above.
- **C-10 — Telemetry is operator observability only:** no third-party telemetry. First-party
  telemetry means metrics, traces and events (e.g. OpenTelemetry or Prometheus) sent only to
  a collector the operator runs. Nothing leaves the operator's environment unless they
  configure it; no phone-home usage telemetry; never secrets, prompts or source code
  (constitution Security & Isolation Constraints, 1.1.0).
- **C-11 — Two modes, one set of guarantees:** *laptop mode* (operator off): the CLI runs the
  orchestration itself against a local or remote cluster. *Cluster mode* (operator on): the
  CLI is a client of the Chalkeus Kubernetes operator running in the cluster. The CLI
  detects which applies, or the operator chooses it in configuration. Both modes keep C-01
  to C-10, produce the same evidence and pass the same audit; cluster mode adds features and
  never relaxes a guarantee. The human decisions (mode confirmation, retries, merge, approving
  a status change) can be given on GitHub in both modes; terminal prompts stay available in
  laptop mode. The publisher's SCM credential may be a fine-grained token or a GitHub App
  (per-run installation tokens) in either mode; the same checks apply to both (decided
  2026-11-14).
- **C-12 — Humans plan, agents build:** humans write the roadmap, do the research, unblock
  items and release them. Agents may assist a human with planning, but they implement only
  items a human prepared and released:
  - a spec and a task list exist;
  - every dependency is verified, or is in the same release;
  - no open questions remain.

  The pilot never picks up an item by itself, never writes specs, and changes the roadmap only
  through the status change a human approves. Every unblock passes through a human merge and an
  approved status change. In PRD F6 ("who launches workers"), the human launches for now
  (decided 2026-11-15).
  **Amended 2026-11-17 (owner decision, Tosin Akinosho):** humans still plan and approve. A
  separate test-author agent may write the hidden acceptance tests. A human reviews that work
  and merges it into the private companion repository. Build workers never write those tests
  and never see them. The test author does not implement roadmap items, and the pilot still
  never writes specs or picks up an item by itself.
  **Amended 2026-12-20 (owner decision, Tosin Akinosho): the planning merge
  is the release.** Humans and the controller still do all the planning: the roadmap item, its
  spec, plan and tasks, and its hidden tests where they apply. When a human merges a planning
  change to the default branch that leaves an item prepared (a spec and a task list exist, and
  no open questions remain), that merge is the item's release. No separate per-item release
  follows it. After that merge, a scheduled loop (058) may pick up released items that are
  ready, in dependency order, inside the owner's run windows and budget, and starts no item
  while a blocker stands, including more open issues outside the roadmap than the owner's
  threshold. The loop never writes specs, never edits the roadmap, never approves and never
  merges. Every item PR is still merged by a human (C-04), and every unblock still passes
  through a human merge and a status change a human approves, which may cover several items in
  one PR. Without the loop switched on, nothing starts by itself, and the per-item release
  stays as it is today.
- **C-13 — One implementation language, Go:** the CLI and the operator are written in Go, in
  one Go module in this repository (decided 2026-11-15). The Python pilot
  (`pilot/specfoundry_pilot/`) is the reference implementation until the Go CLI reaches
  parity, then it is retired. Parity means all of:
  - the same commands and exit codes;
  - the same evidence format;
  - the same audit results on every committed evidence record (the golden data);
  - a passing fixture run.

  The in-cluster image scripts (grader, publisher, token check, GitHub writes) may stay in
  Python behind their contracts until there is a reason to port them.

- **C-14 — ~~Hidden tests stay out of the agent's reach in every context~~ Hidden tests stay out of every build worker's reach** (owner decision
  2026-11-17; **amended 2026-11-17, Tosin Akinosho**): hidden acceptance tests come from a
  private git repository (the companion) ~~that the agent's side can't read~~. They stay out of
  reach of every build worker, every controller-launched worker session and the publisher,
  whether the pilot runs on a laptop, a server, for a team or in a cluster. Only humans and the
  test-author identity have write access, the test author only to that companion repository
  (`PILOT_COMPANION_REPO` / `PILOT_COMPANION_PATH`). That write is not a credential for the
  target repository: the publisher remains the only identity that may write the target (C-03).
  The test author never launches, steers or reviews workers. Worker evidence and grader
  evidence never expose test contents. ~~Each context reads it with its own credential (your
  git access; a test-authors team on GitHub; the operator's read-only App token), and~~ each
  run records the repository, commit and folder. Humans and the operator still read it with
  their own credentials (your git access; the operator's read-only App token). One companion
  may serve many targets. A local folder is acceptable only as a laptop experiment and must be
  labelled so in the evidence.

  **Security levels (owner decision 2026-11-17).** Why the rules exist: a build worker sees only
  the item's spec and tasks and a snapshot of the target repository, and has no route to GitHub.
  The one realistic way it could learn hidden tests is if they land **in the target
  repository** (an agent copies them there by mistake or through a prompt injection, or a
  publisher bug carries them over); the next run's snapshot would then contain them. So the
  levels differ only in who can write the target and who can read the companion. Build-worker
  isolation is the same at every level.

  | Level | For | Test author's identity | Publisher on the companion | Test author's egress |
  |---|---|---|---|---|
  | **minimal** (laptop default) | a solo developer | the operator's own git access | allowed | not enforced |
  | **recommended** | teams | a token or App that can write **only** the companion | not allowed | not enforced |
  | **strict** (cluster default) | enterprise, cluster mode | a separate App, companion only, its own Job | not allowed | enforced (C-07) |

  At the minimal level the protection is branch protection on the target, human review of
  every PR, the test-author skill's rules, and P11. Separate identities are **recommended**
  for teams and **expected** in enterprise environments, where review alone doesn't scale and
  separation of duties (who wrote the tests vs. who wrote the code) is often required. Evidence
  records the level; the audit reports it and never fails a run for using a lower level.

- **C-16 — Chalkeus grades deterministically; evaluating model behaviour is not its lane**
  (owner decision 2026-11-18): an item is `verified` when its deterministic acceptance tests pass,
  offline. For AI-driven apps that covers everything around the model (prompt construction,
  tool and function wiring, parsing structured output, retries, guardrails), tested with a fake
  model or recorded responses. Judging live model behaviour ("is the answer good?", "does
  retrieval find the right document?", "does the model call the right tool?") is evaluation: it is
  probabilistic and model-dependent, and belongs to the project's own evaluation tools and CI,
  which a human can read before merging. Chalkeus neither runs live-model evaluations nor gives
  graders model access for them.

- **C-15 — Developer mode is a labelled sandbox** (owner decision 2026-11-17): while
  Chalkeus itself is being developed, an explicit flag (`--dev`, never a default) may relax
  steps that exist only to protect real results: hidden tests from a local folder, the same
  agent session drafting them, approvals in the terminal only. It never relaxes build-worker
  isolation (no secrets, model-only egress, no hidden tests in worker inputs). A dev-mode run is
  stamped in its evidence, at its start, in its PR titles (`[dev]`) and in the audit
  ("development run: does not count"), and it can never propose or change a roadmap status.
  The first real run of an item (for example `cli-schema-mcp` 006) uses a real level, not dev
  mode, so that its result counts.

## Planned Specs

### 001 — M0 stub isolation test on kind with Calico  [status: verified]

- **Description:** Stub worker isolation test suite on kind with Calico.
- **Outcome:** All isolation checks pass on kind with Calico, the evidence is
  recorded in the repo, and teardown is verified.
- **Scope (in):** kind cluster with Calico, namespace/NetworkPolicy/ResourceQuota/
  service-account checks for a stub worker.
- **Scope (out):** real harness images, grader, publisher, GitHub integration, Kelos
  review (moved to 003).
- **Depends on:** none
- **Governed by:** C-03, C-06
- **Addresses:** docs/prd.md §9 M0
- **Spec dir:** specs/001-m0-isolation-stub
- **Notes:** First run 2026-11-12 on another machine passed 32 of 33. Rebuilt
  here as test/isolation/run.sh; verified 2026-11-13 with 37 of 37 checks passing
  (including teardown), control probes for every blocked path, and a mutation test.
  Evidence: specs/001-m0-isolation-stub/evidence/20261113T014128Z.

### 002 — M1 pilot: two-task gate on kind with plain Jobs  [status: verified]

- **Description:** Codex's two-task pilot run with plain Kubernetes Jobs.
- **Outcome:** Task A's grade fails so task B stays blocked; A is retried and
  passes, then B runs; exactly one draft PR per task, opened by the publisher.
- **Scope (in):** gate stage using spec status, plain-Jobs runner, isolated worker
  namespace, separate grader, publisher Job, evidence record per run.
- **Scope (out):** Kelos, GitHub issue sync, in-cluster planning, OpenShift.
- **Depends on:** 001
- **Governed by:** C-01, C-02, C-03, C-04
- **Addresses:** docs/prd.md §9 M1, §10 first two metrics
- **Spec dir:** specs/002-m1-gated-pilot
- **Notes:** Proves the "no worker starts on a blocked item" metric. ~~Machine
  choice is open (Q3).~~ Ran on the Ubuntu host (31 GB, 8 CPUs), kind + Calico; one
  worker run per roadmap item (Q4 for M1). Verified 2026-11-13, run
  20261113T030655Z: A/1 failed grading (induced), B stayed refused, A/2 passed, draft
  PR #1 merged by the owner, reconcile approved, B passed, draft PR #2. Checks 32/32,
  audit 11/11, teardown 3/3, mutation test caught all. Evidence:
  specs/002-m1-gated-pilot/evidence/20261113T030655Z. Known limits are in the 002 plan.

### 003 — M2 hardened images and Kelos competitive review  [status: verified]

- **Description:** Build the pilot's images in GitHub so they run on laptops and in
  enterprise environments, and write a factual competitive review of Kelos.
- **Outcome:** GitHub Actions builds the worker (OpenCode from a checksum-verified upstream
  release), tools and egress images, publishes them as public digest-pinned images, and
  `pilot up` pulls them by digest; a plain-Jobs pilot run on those images passes its full
  audit. A written review compares Kelos v0.64.0 with specfoundry against the security bar,
  and lists the Kelos features enterprises expect, as candidate roadmap items.
- **Scope (in):** image workflow (registry as a parameter; GHCR now); arbitrary-UID-friendly,
  non-root, no-sudo images with no secrets; digest PRs to ~~`pilot/pins.env`~~ `pilot/images.lock`; pull-by-digest
  `pilot up` with `--local-build` fallback; Calico manifest hash pinned and checked;
  competitive review (security bar SB-1–SB-8 comparison, enterprise gap list); optional
  Kelos-compatible entrypoint in the worker image so Kelos users can run it.
- **Scope (out):** Kelos runner adapter or install; forking Kelos; other harness images;
  OpenShift (005); operator observability (see Q6).
- **Depends on:** 002
- **Governed by:** C-03, C-05, C-07, C-08, C-09, C-10
- **Addresses:** docs/prd.md §9 M2 (re-scoped), S6, N1, N3
- **Spec dir:** specs/003-m2-kelos-backend
- **Notes:** Renamed from "M2 Kelos backend" on 2026-11-13. Revisit per-run provider keys
  here (see Cross-Cutting Notes): revisited 2026-11-13, no change (Kelos uses a static
  key Secret too); carried to 005. Verified 2026-11-13: validation run 20261113T180203Z on
  the GHCR images (checks 32/32, audit 11/11, teardown 3/3, `image_source: pinned`);
  images public with provenance and SBOM; no rebuild loop; arbitrary-UID and mirror checks
  pass. Evidence: specs/003-m2-kelos-backend/evidence/. Superseded entry text (roadmap 1.3.0), kept for history:
  ~~(former description) ~~Run the M1 pilot through Kelos behind an adapter.~~ Assess Kelos~~
  ~~against the security bar and adopt it as the worker runner only if it meets the bar by~~
  ~~configuration; build the pilot's images in GitHub.~~
  ~~(former outcome) ~~Same pilot result as 002 with Kelos as the runner: namespace,~~
  ~~policies, thin image, gate stage, publisher and separate grader all preserved.~~ A~~
  ~~written review scores Kelos against the security bar and records `wrap`,~~
  ~~`wrap-with-workarounds` or `do-not-adopt`. If adopted, the 002 pilot result is~~
  ~~reproduced with Kelos running the workers (gate, publisher and separate grader~~
  ~~preserved). If not, plain Jobs stays the runner. Either way, the pilot's images are~~
  ~~built by GitHub Actions and pulled by digest (C-09).~~
  ~~(former scope (in)) written read-only Kelos review (security model, token handling,~~
  ~~bundle-out, stage retry) as the input to C-05; Kelos adapter; pinned Kelos version~~
  ~~with telemetry off; thin OpenCode reference image pinned by digest; the Kelos~~
  ~~adapter implements the 002 runner interface (`pilot/specfoundry_pilot/runner/base.py`)~~
  ~~and keeps C-07 and C-08; pin and check the Calico manifest sha256~~
  ~~(`CALICO_SHA256` in `pilot/pins.env`, checked by `pilot up`). Added 2026-11-13: the~~
  ~~security bar (no SCM credential in workers, no sudo, no automatic retries, telemetry off,~~
  ~~digest pins, effective token off, C-07/C-08 kept, controller privileges reviewed and~~
  ~~accepted); the Kelos adapter only if the review adopts; GitHub Actions building~~
  ~~`pilot-worker` (OpenCode from a verified upstream release), `pilot-tools` and~~
  ~~`pilot-egress` to public GHCR, with `pilot up` pulling by digest.~~
  ~~(former scope (out)) other harness images, OpenShift, **forking Kelos** (C-05).~~
  ~~(former dependency) 002~~
  ~~(former governed by) C-03, C-05, C-07, C-08, C-09~~
  ~~(former notes) Revisit per-run provider keys here (see Cross-Cutting Notes).~~
  ~~(former addresses) docs/prd.md §9 M2, F10~~

### 004 — M3 GitHub loop  [status: verified]

- **Description:** Tie roadmap entries, issues and PRs together on GitHub.
- **Outcome:** ~~taskstoissues creates one issue per task,~~ one issue per roadmap item with its
  task checklist *(clarified 2026-11-17: what the spec decided and what was built)*, labels mirror
  spec status state, PRs carry Closes #N, and reconcile after merge shows no drift.
- **Scope (in):** issue creation, label sync, PR linking, post-merge reconcile. Added
  2026-11-14: GitHub approvals for the human decisions (mode, retry, approving a status
  change; merge is already on GitHub), usable in laptop and cluster mode (C-11); GitHub App
  as a second publisher credential beside the fine-grained token, with setup docs and checks.
- **Scope (out):** Bitbucket and other SCMs. *(2026-11-26: GitLab and Bitbucket Cloud are now
  planned in 037 (phase 1) and 038 (phase 2), issue #144.)*
- **Depends on:** 003
- **Governed by:** C-01, C-04, C-11
- **Addresses:** docs/prd.md §9 M3, F3, F11
- **Notes:** ~~Replace the publisher's fine-grained token with a GitHub App that mints a
  1-hour installation token per run, scoped to the target repo, so PRs show
  `<app>[bot]` rather than the owner's account.~~ **Amended 2026-11-14: support both,
  chosen per install.** The fine-grained token stays the default (simplest; PRs show the
  owner's account). The GitHub App mints a 1-hour installation token per run, requested for
  the target repo only with contents and pull-request write, so PRs show `<app>[bot]`; it is
  recommended for teams and cluster mode, not required. In laptop mode the App's private key
  stays on the host and only the short-lived token enters the cluster. Both pass the same
  write probe (fixture writable, canary not) and P09. In 002 the token owner is the operator,
  which weakens PRD §10 metric 2 as seen from GitHub (the evidence audit still shows the
  publisher Job opened every PR). Learned in 003: new repositories block GitHub Actions
  from opening PRs until *Allow GitHub Actions to create and approve pull requests* is
  enabled; on a public repository the `permissions` field of `GET /repos` reports the
  account's rights, not a fine-grained token's (use a write probe instead). GitHub approvals
  reuse 012's pending-step approval and channel record, adding a `github` channel
  (2026-11-14). **2026-11-15:** implemented in the Python pilot (PR #21), which is now the
  reference implementation (C-13). Its owner validation was stopped (owner decision): 016 ports
  the behaviour to Go, and 004's validation (quickstart §2–§5) runs against the Go pilot, which
  also produces the golden evidence for the `github` channel. Status stays `planned` until then. Issue #25 (watching needs a terminal) is
  solved in the Go design: a laptop daemon in 016, and the operator in 011.
  **2026-11-17: verified** on the Go pilot (016 T047; evidence in `specs/004-github-loop/spec.md`
  §Evidence and the debrief). Live: App mode 11/11 with every decision on GitHub, the
  walk-away run, `publisher_identity` and `STATUS_PR_MERGED_BY_PUBLISHER` refusals, and the
  App's write probe (fixture writable, canary not). By owner decision, `wrong_step`, `edited`,
  `withdrawn` and `not_an_approver` are covered in CI rather than live (one maintainer account).
  SC-007 (App setup under 30 minutes) was not timed; the owner accepted that. Delivered with 016:
  approval replies on GitHub (FR-019) and the walk-away watcher (issue #25).
  - **sync fix from animspec-tv (2026-12-04, Issue #264):** an abandoned or superseded item's
    existing issue had its status label and body frozen at the last active state (animspec-tv
    024 stayed `status:planned` after roadmap 1.1.0 abandoned it), because the desired state
    skipped inactive items. They are now kept in step (label, body with a "no longer on the
    roadmap" note), never created and never closed; drift reports `historical_item_open`.
- **Spec dir:** specs/004-github-loop/

### 005 — M4 OpenShift and remote clusters (laptop mode)  [status: planned]

- **Description:** ~~Optional in-cluster planning Job, and OpenShift as a target
  platform.~~ ~~OpenShift as a target platform, driven by the laptop CLI (C-11 laptop mode).~~
  Remote clusters as targets, driven by the laptop CLI. Chalkeus targets any conformant
  Kubernetes cluster by design; OpenShift is the maintainer-validated target.
  *(Amended 2026-11-15: in-cluster planning moved to 011. Amended 2026-11-22: any
  conformant Kubernetes by design; OpenShift is the maintainer-validated target.)*
- **Outcome:** ~~Planning location is configurable per project (local or
  in-cluster) with the same handoff, and the pilot runs on OpenShift.~~ ~~The pilot runs on a
  remote OpenShift cluster from the laptop CLI and passes the same full audit as on kind.~~
  The laptop CLI runs on a remote OpenShift cluster and passes the same full audit as on
  kind (AU01-AU11). The docs list each cluster distribution with its validation status.
- **Scope (in):** ~~planning Job, per-project planning setting, OpenShift runner
  validation.~~ ~~OpenShift runner validation; a configurable kube context; preflight checks
  instead of creating a cluster; namespaces the user may not be able to create; image
  variants or mirrors for OpenShift (Quay).~~ OpenShift runner validation; a configurable
  kube context; preflight checks instead of creating a cluster; namespaces the user may
  not be able to create; image variants or mirrors for OpenShift (Quay); a documented
  community validation path: a contributor adds a target profile and docs for another
  distribution (EKS, GKE, AKS and others), passes the same full audit, and records the
  evidence; a validation status table in the docs (maintainer-validated,
  community-validated, untested).
- **Scope (out):** ~~hosted SaaS or UI.~~ Hosted SaaS or UI; maintainer validation of
  distributions other than OpenShift (left to the community).
- **Depends on:** 003, 031 (2026-11-23: the macOS-host acceptance needs 031's multi-arch
  images)
- **Addresses:** docs/prd.md §9 M4, F2, N1
- **Notes:** Issue #267 (tracking issue). In-cluster planning is optional per the PRD; OpenShift is the
  required part. Decide whether OpenShift needs its own image variants (for example UBI
  base, arbitrary-UID support) published to Quay, or the C-09 images mirrored there; the
  003 image workflow takes the registry as a parameter (003 showed the images already run
  as an arbitrary UID and mirror by digest). Revisit per-run provider keys here (carried
  from 003; enterprise secret managers may make them practical). Candidate: an explicit
  `podFailurePolicy` on worker Jobs, so infrastructure disruptions are recorded distinctly
  from worker failures (from the 003 Kelos review). Added 2026-11-14: first prove the laptop
  CLI against a remote OpenShift cluster (C-11 laptop mode): a configurable kube context
  instead of the hard-coded kind context, preflight checks instead of creating a cluster,
  and enterprise namespace permissions (users often cannot create namespaces).
  Orchestration inside the cluster is 011.
  **Acceptance (macOS host):** a macOS arm64 host running the darwin binary drives a remote
  cluster and passes the same full audit (AU01-AU11); depends on the multi-arch images from
  issue #143 (https://github.com/tosin2013/specfoundry/issues/143), built before release.
  **Owner decision 2026-11-22:** any conformant Kubernetes by design, OpenShift
  maintainer-validated, others community-validated; macOS host is an acceptance check
  (issue #143, https://github.com/tosin2013/specfoundry/issues/143).

### 006 — Operator guide: repeat the pilot from zero  [status: verified]

- **Description:** End-user documentation so someone new can repeat the governed
  pilot on their own machine.
- **Outcome:** Someone new, starting from a fresh machine and using only the guide,
  stands up the stack, runs the pilot through both human gates, tears down, and gets a
  passing audit.
- **Scope (in):** prerequisites and machine sizing; provider setup (OpenCode config
  directory, `{file:}` key reference); publisher token creation and
  `pilot publisher-token`; the command sequence with every prompt; the merge pause;
  reading the evidence and audit; teardown; troubleshooting from 002's real failures;
  ~~where 003 (Kelos) and 004 (GitHub App) will change the steps~~ where 004 (GitHub App,
  GitHub approvals) and later items will change the steps (003 delivered hardened images, not
  Kelos; corrected 2026-11-14).
- **Scope (out):** hosted docs site or UI; naming specific private model providers.
- **Depends on:** 002
- **Governed by:** C-07
- **Addresses:** constitution VII ("one documented command sequence"), docs/prd.md N2, N3
- **Notes:** Requested by the owner 2026-11-13. ~~Use run 20261113T030655Z as the
  worked example.~~ The guide's worked example is 003's validation run 20261113T180203Z; the
  fresh-machine validation run is 20261114T160532Z (audit 11/11, teardown 3/3, 0 outside
  lookups, ~44 min hands-on), and run 20261114T213046Z repeated it agent-driven with
  harness approvals (012). Debrief: specs/006-operator-guide/roadmap-reviews/debrief-20261114.md
  (corrected 2026-11-14).
- **Spec dir:** specs/006-operator-guide

### 007 — Operator observability  [status: planned]

- **Description:** Metrics, traces and events that operators can use to watch and audit
  pilot runs in their own environment.
- **Outcome:** Gate decisions, attempts, spend and run duration are emitted as metrics,
  traces and events (OpenTelemetry/Prometheus) to an operator-run collector. Nothing leaves
  the environment unless configured, and evidence and telemetry carry no secrets, prompts
  or code.
- **Scope (in):** instrumentation of the gate, attempts, grading, publishing and spend; an
  export to an operator-configured collector; documentation.
- **Scope (out):** phone-home or vendor-hosted telemetry; dashboards as a product.
- **Depends on:** 002
- **Governed by:** C-10
- **Addresses:** constitution Security & Isolation Constraints (telemetry); docs/prd.md N4
- **Notes:** Issue #268 (tracking issue). Proposed in the 003 Kelos review; closes Q6 (owner decision 2026-11-13). It emits 041's per-file result (including `does_not_load`) and its "fix in" field as events, with the safe cause line only, never test content (owner decision 2026-12-06).

### 008 — More harnesses (Claude Code, Codex)  [status: planned]

- **Description:** Additional worker harnesses behind the same worker contract.
- **Outcome:** Each harness ships as a thin, digest-pinned, no-sudo worker image built by
  the `pilot-images` workflow, behind the same worker contract; a pilot run with each
  passes its full audit.
- **Scope (in):** Claude Code and Codex worker images; per-harness configuration docs;
  spend accounting from each harness's usage output.
- **Scope (out):** other harnesses; harness-specific features outside the worker contract.
- **Depends on:** 003
- **Governed by:** C-03, C-07, C-09
- **Addresses:** docs/prd.md §2 (harness-agnostic), N2
- **Notes:** Issue #269 (tracking issue). Proposed in the 003 Kelos review (owner decision 2026-11-13). Under C-12 an
  event can only *propose*; a human still releases the item (015).
  **Amended 2026-11-18 (owner):** scope gains each harness's own login import
  (`import-claude-code`, `import-codex`), like `import-opencode --from-login`: one credential
  copied at mode 0600, the worker's only egress the provider's API host, `doctor` checking the
  key. API keys first; subscription logins only where the vendor's terms allow automated use.

### 009 — Period spend budget at the gate  [status: planned]

- **Description:** A spend limit per day or per project, enforced before work starts.
- **Outcome:** A daily or project spend limit is checked at the gate before any worker
  starts, fails closed when exceeded or unevaluable, and is recorded in the evidence; it
  adds to the per-attempt cap rather than replacing it.
- **Scope (in):** budget configuration; spend accounting across runs; gate integration;
  evidence fields.
- **Scope (out):** provider billing integrations.
- **Depends on:** 002
- **Governed by:** C-01, C-02
- **Addresses:** docs/prd.md F7
- **Notes:** Issue #270 (tracking issue). Idea borrowed from Kelos's admission-time TaskBudget (attributed in the 003
  review; owner decision 2026-11-13).

### 010 — Event-proposed runs  [status: planned]

- **Description:** Let authenticated external events propose work without bypassing
  governance.
- **Outcome:** Authenticated events (for example signed webhooks or an issue label) may
  *propose* a roadmap item for a run; the spec-status gate and a human mode confirmation
  still decide.
- **Scope (in):** event authentication; proposal recording; handoff to the gate and the
  mode confirmation.
- **Scope (out):** automatic runs without human confirmation; unauthenticated endpoints.
- **Depends on:** 004, 011 (2026-11-19: the webhook receiver is the operator's)
- **Governed by:** C-01, C-02, C-04
- **Addresses:** docs/prd.md F6
- **Notes:** Issue #271 (tracking issue). Proposed in the 003 Kelos review (owner decision 2026-11-13). A merged
  spec-and-tasks PR is a natural event to start 018's opt-in auto-draft of hidden tests
  (2026-11-18); it proposes a draft, not a run, and a human still merges the tests.
  **Amended 2026-11-19 (owner): signed webhooks, cluster mode.** Label proposals moved to 021
  (laptop, polled). 010 keeps signed webhooks: the operator (011) receives GitHub's webhooks
  over TLS with certificates from cert-manager, verifies their signatures, and turns a proposal
  into the same decisions 021 makes, instead of polling.

### 011 — Cluster mode: Chalkeus Kubernetes operator  [status: planned]

- **Description:** An in-cluster operator runs governed runs, with the CLI as its client
  (operator on); the CLI still works standalone (operator off).
- **Outcome:** The operator runs governed runs inside the cluster under its own scoped
  service account, with human approvals on GitHub. The CLI works with it (operator on) or
  without it (operator off). A cluster-mode run passes the same full audit as a laptop run.
- **Scope (in):** the operator and a run resource it acts on; the gate as a container in the
  cluster; run state and evidence stored in the cluster; model keys and the publisher
  credential (token or GitHub App key) from cluster secrets or an enterprise secret store,
  with the operator minting per-run App tokens; parallel runs; permissions through
  Kubernetes RBAC; the CLI's operator on/off detection; GitHub approvals (from 004). Added
  2026-11-15: the optional in-cluster planning Job and per-project planning setting (moved
  from 005).
- **Scope (out):** a hosted SaaS or UI; multi-cluster; any weakening of a guarantee.
- **Depends on:** 004, 005, 016
- **Governed by:** C-01, C-02, C-03, C-04, C-07, C-08, C-10, C-11, C-14
- **Addresses:** docs/prd.md F2, N1, §9 M4
- **Notes:** Owner decision 2026-11-14. Issue #25 (watch in the cluster, not on the operator's
  machine) is this item's part: 004's notes assign the in-cluster watcher to this operator.
  007 (observability), 009 (period budgets) and 010
  (event-proposed runs) gain the most in cluster mode. Decide here how runs get namespaces
  when users cannot create them. Depends on spec-status shipping a CLI container image for
  the in-cluster gate (PRD §8). The GitHub App is the recommended publisher credential here.
  **Owner decision 2026-11-15:** develop and test on kind first, then make the same full
  audit on OpenShift the release check. 005 (OpenShift and remote clusters, laptop mode) comes first, so the
  operator is designed around OpenShift's constraints (SCC, arbitrary UIDs, namespace
  permissions, egress). The operator lives in `operator/` in this repo until Q9's split
  trigger is met. It runs released waves (015) in the cluster, reusing the same wave scheduler.
  **Hidden tests (C-14, 2026-11-17):** the operator reads the companion read-only, with a
  GitHub App token scoped to that repository's contents; graders still hold no SCM credential,
  and runs record the companion's repository, commit and folder exactly as in laptop mode.
  The test-author Job (018) is the only cluster identity that may write the companion, and it
  runs in its own namespace; the operator's grader path stays read-only.
  **spec-status library (owner decision 2026-11-18; Issue #44):** when 011 starts, the spec-status
  developers work on the Go library (tosin2013/spec-status#65) first, so the operator evaluates
  the gate in-process instead of running the `spec` CLI in a container; the CLI container image
  is the fallback. #65 shipped in spec-status v0.4.0 (`pkg/status`); only the Chalkeus side
  remains (Issue #44). Afterwards, `pilot doctor` and the CLI's gate move to the same library. The
  grader keeps the CLI inside its isolated image. The CLI and the library come from one pinned
  spec-status release and must give the same answer for the same roadmap (the audit relies on
  it). Cluster mode defaults
  to the **strict** level (C-14).
  **Target profiles (014 FR-004b, 2026-11-19):** the run resource takes the fields of 014's
  operator-side target profiles (`targets/<name>.env`: repository, branch, toolchain, install
  and test commands, registry hosts, companion repository and path, test paths), so a target is
  configured the same way in both modes and the repository still declares nothing.
  **Item events in cluster mode (owner idea 2026-12-07):** the run or item resource carries
  041's safe item events as `.status.conditions` and Kubernetes Events (laptop mode keeps them in
  a local JSONL log), and the important ones also go to the item's GitHub tracking issue. RBAC
  keeps the author Job from reading a run's status or the reference, so the test author stays
  independent; 007's exports and 040's watchers read the same events.

### 012 — Working with an agent: pilot skill and harness approvals  [status: verified]

- **Description:** Let a human and an LLM agent run the pilot together: the agent runs the
  commands and explains each pause; the human makes every decision.
- **Outcome:** With no terminal, every decision pauses instead of being assumed. The human
  approves the one pending step through `pilot approve`, which the agent harness always asks
  the human about. Each approval is bound to that step and used once. The audit (AU09, AU10)
  records each approval's channel (`tty` or `harness`), and a project `pilot` skill teaches
  agents the commands, exit codes and the rule never to approve for the human.
- **Scope (in):** `pilot approve` (mode, retry, reconcile; never merge); paused-for-mode
  state; channel recording in events and the audit; harness ask rules ~~(`.claude/settings.json`,
  `opencode.json`)~~ (`.claude/settings.json`, committed; for OpenCode, a rule each operator
  adds once to `~/.config/opencode/opencode.json`, documented in the project; owner decision
  2026-11-15); the `pilot` skill and `AGENTS.md`; troubleshooting and README updates.
- **Scope (out):** a `--yes` flag or any self-approval by an agent; approving merges outside
  GitHub; GitHub approvals themselves (004).
- **Governed by:** C-04, C-11
- **Notes:** Owner decision 2026-11-14 (006 finding F4). A `--yes` flag that records a
  confirmation was rejected: AU09 and AU10 attest a human decision. The `harness` channel is
  only as strong as the harness permission rule and trusts the agent not to forge the
  approval file (the harness denies edits to `approvals/`); GitHub approvals (004) are the
  stronger channel. First cut implemented early to unblock the 006 validation; the spec
  records the audit-contract change and validates it with an agent-driven run.
  **Validation 2026-11-15:** the harness channel also depends on the harness's permission
  *mode*: Claude Code's auto mode (and any bypass or auto-accept mode) runs `approve` with no
  prompt, so approvals through an agent need normal permission mode. The `approvals/` deny
  rule exists in Claude Code only; in OpenCode the agent's skill rules are what stop a direct
  edit (see Q8).
- **Spec dir:** specs/012-agent-approvals/

### 013 — Installable pilot release  [status: planned]

- **Description:** Ship the pilot as an installable, versioned release, so operators can
  install it and run it against any project without cloning this repository.
- **Outcome:** ~~_to be defined_.~~ A versioned release of the Go `pilot` binary for Linux and
  macOS (amd64 and arm64), plus Windows where the pilot supports it, with published SHA-256
  checksums. It installs without the source tree and keeps every guarantee and the full audit.
- **Scope (in):** ~~_to be defined_. Candidates: the release form (single binary, zipapp, or a
  Python package); …~~ A GitHub Actions release workflow (checksums, like the pilot images);
  how the CLI finds the target project and its config; the command name used in harness rules
  (Q8); install docs; **tab completion set up on install** for bash, zsh, fish and PowerShell
  (owner condition for the long binary name, 2026-11-21); an opt-in `chk` shell alias
  offered on install, with completion wired to it as well; the smith brand story in the
  README and install docs (the spec is the raw metal, the worker build is the forging, the
  grader is the testing and tempering, and the draft PR is the proven piece a human inspects).
- **Scope (out):** OS package managers; signing beyond checksums (revisit with Q10).
- **Depends on:** 016, 024, 021, 026, 027, 029, 031, 037 (2026-11-26: pluggable SCM phase 1 for GitLab and Bitbucket Cloud ships with the laptop release; phase 2 in item 038 does not. 2026-11-23: macOS support with multi-arch images and kind on Docker Desktop ships with the laptop release. 2026-11-23: brownfield intake including failed Dependabot PRs ships with the laptop release. 2026-11-22: it ships under the new name. 2026-11-19: the laptop release includes auto-draft and the
  manager loop. 2026-11-21: it also ships slice runs)
- **Notes:** Issue #272 (tracking issue). **Owner decision 2026-11-26 (issue #144):** pluggable SCM phase 1 (037) ships with
  the laptop release, so teams on GitLab or Bitbucket Cloud can use it without a GitHub mirror.
  **Owner decision 2026-11-23:** brownfield intake (029), including failed
  Dependabot PRs, ships with the laptop release. **Owner decision 2026-11-21 (issue #142):** the laptop release ships with slice
  runs (026), so items with several stories of different risk can be built and reviewed one
  story at a time. **Owner decision 2026-11-19:** the laptop-mode release ships with the test
  author's auto-draft (024), so a released pilot drafts an item's hidden tests on its own once
  the item is ready; a human still reviews and merges them.
  Raised by the owner 2026-11-15 during the 012 debrief. Tied to Q7 (product name
  and CLI surface) and Q8 (multi-project use; harness rules today match the `pilot/pilot`
  path). Decide the form and name before speccing. **2026-11-15:** form decided by C-13 (one Go
  binary); the name is still Q7. Dependency changed from 012 to 016 (2026-11-15).
  **2026-11-21 (owner):** Q7 resolved: the binary is `specfoundry`, with `pilot` as a
  subcommand (`specfoundry pilot …`), and completion ships with the install.
  **2026-11-21 (owner, later):** Q7 re-resolved (1.28.0, superseding 1.27.0): the binary is
  `chalkeus`, with `forge` as the main subcommand (`chalkeus forge …`); `pilot` is renamed
  to `forge` to fit the smith theme. The opt-in alias is `chk`.
  The repo rename to tosin2013/chalkeus is planned after this revision merges and before 013
  ships (see Q1); this item's docs also carry the smith brand story.
  **Owner decision 2026-11-22:** issue #143 (https://github.com/tosin2013/specfoundry/issues/143)
  covers multi-arch images and kind on Docker Desktop for local macOS, built before the
  laptop release.

### 014 — Any project, any item  [status: verified]

- **Description:** Run one chosen, prepared roadmap item of a real repository, not just the
  fixture's two items.
- **Outcome:** `pilot run --item NNN` against a configured repository runs that item under
  every existing guarantee: gate, isolation, grading, draft PR, human merge, status change and
  the full audit. It refuses an item that is not prepared (C-12).
- **Scope (in):**
  - the item to run comes from the roadmap and `spec status`, replacing the hard-coded A/B
    mapping;
  - the worker prompt and the grading come from the item's spec, tasks and the repo's own tests;
  - a readiness check: a spec and tasks exist, dependencies are verified, no open questions;
  - per-item evidence, and an audit that no longer assumes exactly items A and B;
  - per-repo toolchains for the worker and the grader (an image per language~~, or declared in
    the repo's configuration~~), still digest-pinned and hardened (C-08, C-09). *(Corrected
    2026-11-19: the repository declares nothing; the operator's target profile names one of the
    built-in images. Operator-supplied images are 022.)*
  - an egress allowlist for the repo's package registries, so dependencies can be installed,
    declared per repo and shown at the mode approval;
  - hidden acceptance tests ~~written by a human and~~ kept out of the worker's view, with the
    repo's own test suite run as a visible check. A human may write them, or the test author
    (018) may draft them for a human to review and merge (C-12, owner decision 2026-11-17).
- **Scope (out):** parallel runs (015); writing specs or plans; choosing items automatically.
- **Depends on:** 004, 016 (2026-11-19: no longer 005; the OpenShift EAP validation moved to
  023)
- **Spec dir:** specs/014-any-project/
- **Governed by:** C-01, C-02, C-04, C-09, C-12, C-14
- **Addresses:** docs/prd.md §4 loop, F1, F8, F9
- **Notes:** Owner decision 2026-11-15. The fixture stays the regression test. Pairs with 013
  (installable CLI). Grading a real repo needs the item's acceptance criteria to be runnable;
  the spec decides how that is expressed. 014 targets **brownfield** repos (existing code and
  tests); greenfield bootstrap is Q11 (owner decision 2026-11-15).

  ~~**Validation (owner decision 2026-11-15):** a real **Quarkus** (Java) brownfield repository,~~
  ~~chosen when 014 is specified, with a roadmap of a few items where one depends on another.~~
  **Validation (owner decision 2026-11-16, replaces the Quarkus validation):** *(Moved to 023
  on 2026-11-19, owner decision; kept here as history. 014 was validated on kind with
  cli-schema-mcp and Stockroom.)* A legacy Java EE
  upgrade on **OpenShift**, the enterprise brownfield case:
  - the starting point is a public application on the `javax` namespace with real tests, on an
    older JBoss EAP or WildFly release (candidates: the Java EE 7 Petstore, Cargo Tracker's
    javaee7 branch; chosen when 014 is specified), or a small app built for the purpose if
    neither fits;
  - the target is a current release (EAP 8 or Quarkus, decided when 014 is specified);
  - the owner prepares the repository (constitution, roadmap, specs, tasks, and hidden
    JUnit/RestAssured acceptance tests that pin the application's behaviour before the
    upgrade) and splits the upgrade into a few dependent items (for example: build and
    dependencies; `javax` to `jakarta`; server configuration; tests and cleanup);
  - Red Hat's migration tools are used inside the process: the owner runs the Migration
    Toolkit for Applications analysis when planning, and the worker image carries its CLI
    (`kantra`, rule sets baked in) and may use Kai against the in-cluster model;
  - the grader never trusts the migration tools' own reports; each item passes only if the
    hidden tests and the app's own suite show behaviour is unchanged;
  - it runs on OpenShift with the model served in the cluster, so worker model traffic stays
    in the cluster; worker and grader images are Red Hat UBI-based (C-09 already allows
    Quay/UBI images for OpenShift).

  This exercises a JDK/Maven toolchain, Maven egress (plus the Red Hat Maven repository if EAP
  artifacts are used), and OpenShift's restricted SCC. The story is that specfoundry governs the
  upgrade (plan, isolation, independent grading, draft PR, audit) and the Red Hat tools do the
  analysis inside it. The EAP validation therefore also needs 005 (OpenShift and remote clusters) and an
  in-cluster model endpoint. The fixture stays the fast, deterministic regression test (its A/1
  induction is the only reliable retry exercise).

  **Toolchain images (owner direction 2026-11-16):** on OpenShift, worker and grader toolchain
  images are built on Red Hat UBI images (JDK, Node.js). Elsewhere (kind, minikube, plain
  Kubernetes), toolchain images are built on demand, one per language a project needs, still by
  GitHub Actions and pinned by digest (C-09).
  On kind, minikube and plain Kubernetes, a user who needs a language toolchain that has no
  image yet asks for one by opening a GitHub issue on the specfoundry repository (the issue
  form and the image build are defined when 014 is specified).

  **Any language (owner decision 2026-11-17):** "any project" means any programming language.
  - **specfoundry builds** JDK 21 + Maven, Node.js 24 + npm, Python 3.13 and Go first. JDK 21
    replaces the earlier JDK 17 plan.
  - **Any other language** uses an own toolchain image built from a template (a UBI base for
    Red Hat and OpenShift, any base elsewhere; C-09 exception), or the request form.
  - **Target settings** (repository, toolchain, test command, registry hosts, companion
    repository with the hidden tests) live in operator-side profiles,
    `~/.config/specfoundry/targets/<name>.env`. The target repository declares nothing. In
    cluster mode (011) the same fields become a cluster resource.
  - **Preflight (owner decision 2026-11-18):** `pilot doctor --target <name> [--item NNN]
    [--baseline]` reports every problem with a target and item in one pass (profile, cluster,
    GitHub access, every readiness rule, coverage; optionally the project's tests offline on the
    cluster), so problems surface before anyone prepares tests. It changes nothing; runs still
    fail closed at their own checks.
  - **Hidden tests (owner decision 2026-11-17, C-14):** one private companion repository
    may serve all targets, in any languages; each target names its folder
    (`PILOT_COMPANION_PATH`). The companion is storage only; the pilot copies one item's folder
    over the project in the grader. Who drafts them is 018: a human, or the test author with a
    human merge. First real target: `tosin2013/cli-schema-mcp`, item 006.
  - See `specs/014-any-project/`.
  - **Validation done on Stockroom (owner decision 2026-11-18):** `tosin2013/stockroom`, the
    Java/Maven greenfield of 017, replaces greeting-service for T052–T054: 7 items ran end to
    end on `jdk21-maven`, with dependent items and no configuration edit between runs; the
    last run audits 11/11 after `down`. **Operator-supplied toolchain images** (T042, T043, the
    T055 run, SC-008) move to 022, so 014 closes on the four toolchains specfoundry builds.
  - **Verified 2026-11-19 (owner):** debrief proceed
    (`specs/014-any-project/roadmap-reviews/debrief-20261119T171222Z.md`). Every success
    criterion met except SC-008 (022): cli-schema-mcp and Stockroom 001–008 end to end, the
    readiness refusals live, P06r and an undeclared request refused live (Stockroom 008), and the
    fixture 11/11 after `down` (20261119T164920Z) with no configuration edit after Stockroom.

### 015 — Released waves  [status: planned]

- **Description:** A human releases a set of prepared items, and the pilot builds them in
  parallel in dependency order.
- **Outcome:** One human release starts every released item whose dependencies are verified,
  each in its own isolated unit with its own draft PR. Released items that are still blocked
  wait, and start only when their dependencies become verified, which always passes through a
  human merge and an approved status change. Each item passes the full audit, and the wave has
  a summary.
- **Scope (in):**
  - a release command (and later a GitHub release action), refused unless every item is
    prepared and every dependency is verified or released in the same set (C-12);
  - one approval for the wave's mode and total budget, with per-item retries still approved
    one by one;
  - a concurrency limit, and running items with overlapping scopes one after the other;
  - a queue for blocked items, released as their dependencies become verified;
  - per-item evidence and a wave summary.
- **Scope (out):**
  - starting items nobody released;
  - auto-merging, and unblocking without a human merge;
  - releasing an item that depends on something not yet specced.
- **Depends on:** 014, 009
- **Governed by:** C-01, C-02, C-04, C-07, C-12
- **Addresses:** docs/prd.md §4 step 8, F6, F7
- **Notes:** Issue #273 (tracking issue). Owner decisions 2026-11-15:
  - humans plan, research and unblock, and agents build released items;
  - blocked items in a release follow the dependency order (the pilot's A→B gate, scaled up).

  Human review is the expected bottleneck: every PR still needs a human merge. Laptop waves are
  small (kind capacity); large waves run in cluster mode (011).

  **Scaling goal (owner direction 2026-11-16):** a released roadmap scales its jobs the same way
  on kind, OpenShift and plain Kubernetes. Only capacity differs: the concurrency limit is set
  per cluster, and the guarantees, evidence and audit are the same everywhere (C-11).

  **In the first release (owner direction 2026-11-16):** scaling ships in the first release
  (013), even if a laptop runs only a few items at once. The default concurrency limit on a
  laptop is small (for example 2), and the value is set when 015 is specified.

  **Parallel tasks inside an item (owner direction 2026-11-16, proposed):** blockers still block,
  and that is fine. Where tasks have no blockers between them (Spec Kit's `[P]` marker in
  tasks.md, checked against spec-status), they may run at the same time, each in its own
  isolated unit; dependent tasks keep their order. The pilot owns the schedule: the human sees
  one plan at release (what runs together, what waits, and why), and each worker sees only its
  own task. See Q12.

### 016 — Go pilot at parity  [status: verified]

- **Description:** Rewrite the pilot CLI in Go (C-13), reproducing the reference Python pilot's
  behaviour exactly, before any new feature is built.
- **Outcome:** `pilot` is one Go binary. It runs the fixture end to end with the audit at
  11/11. Its audit gives the same results as the reference on every committed evidence record.
  Then the Python pilot is retired.
- **Scope (in):**
  - every current command: `up`, `down`, `run`, `resume`, `approve`, `status`, `audit`,
    `gate`, `publisher-token`, `import-opencode`, `reset-fixture`, `github sync|drift|watch`,
    `app-key`, `app-token`;
  - the same evidence format, exit codes and approval channels;
  - the gate through spec-status as a Go library (spec-status needs a public package; its
    logic is in `internal/` today);
  - the Kubernetes client where it simplifies (client-go), with a minimal dependency surface;
  - the watch design for issue #25: a laptop daemon mode started by the run, built so the
    operator (011) can reuse it;
  - conformance vectors (approval rules, status-PR check) and a golden-evidence audit suite;
  - 004's owner validation (its quickstart §2–§5), run against the Go pilot;
  - switching `pilot/pilot` to the Go binary, and retiring the Python pilot at parity.
- **Scope (out):** new features (014, 015, 011 follow); porting the in-cluster image scripts;
  release packaging (013).
- **Depends on:** 012
- **Governed by:** C-01, C-02, C-03, C-04, C-07, C-08, C-11, C-12, C-13
- **Addresses:** docs/prd.md N3, F9, F10
- **Notes:** Owner decision 2026-11-15, prompted by issue #25 and by the operator being Go:
  - one codebase for the CLI and the operator;
  - spec-status used as a library;
  - static binaries across operating systems;
  - the Kubernetes ecosystem is Go.

  The committed evidence of 002, 003, 006 and 012 is the golden data (004 was never validated in
  Python; its validation runs on the Go pilot).
  Port order: audit and gate first (pure, proven on golden data), then run and resume on the
  fixture, then the GitHub loop, then setup and teardown.

  Stderr diagnostics (`-v` step timings, `-vv` pod phases and events, `-vvv` live agent
  activity) are allowed as a debugging aid outside parity: they never change stdout, exit codes
  or evidence, and they are redacted (owner decision 2026-11-15).

  **2026-11-17: verified** (evidence in `specs/016-go-pilot/spec.md` §Evidence and the debrief):
  the Go-only pilot ran the guide's walkthrough at 11/11 after the Python pilot was retired, and
  its audit matches the reference on all golden records. The gate still runs the `spec` binary:
  the library form waits for tosin2013/spec-status#65, and the exec form meets FR-015. Added on
  the owner's request: approval replies on GitHub (FR-019). App mode was first proven end to end
  on the Go pilot; the parity runs also fixed a publisher-namespace quota race and an AU08 false
  positive that the reference shared. 004's refusal cases are partly covered in CI by owner
  decision (see 004).
- **Spec dir:** specs/016-go-pilot/

### 017 — Greenfield bootstrap  [status: verified]

- **Description:** Start a project from an empty repository: the roadmap's first item is a
  scaffold, and every later item grows the project like a brownfield one.
- **Outcome:** On a new, empty ~~**Node.js**~~ **Java/Maven** repository (Node.js follows;
  owner decision 2026-11-18) whose constitution and roadmap a human wrote ~~,~~ (with the
  controller, Q13), the pilot runs item 001 (a human-specified scaffold: layout, package manifest, test
  runner, CI), grades it against acceptance tests the human wrote, and publishes a draft PR.
  After the human merges it and approves `verified`, the next items run as in 014.
- **Scope (in):**
  - grading an item when the repository has no tests or build of its own yet (only the hidden
    acceptance tests, and the scaffold's own tests once it exists);
  - ~~a Node.js toolchain for the worker and grader, and npm registry egress,~~ the JDK 21 +
    Maven toolchain (Maven Central egress) first, then Node.js 24 (npm), through 014's per-repo
    mechanisms;
  - guidance for writing a scaffold item's spec and acceptance tests;
  - the validation on a new ~~Node.js~~ Java/Maven repository (a small Spring Boot REST
    service) with at least the scaffold and one dependent item; a Node.js greenfield follows.
- **Scope (out):** generating the constitution, roadmap or specs (humans plan, C-12); project
  templates as a product; languages beyond the ones 014 and 017 validate.
- **Depends on:** 014
- **Governed by:** C-01, C-04, C-07, C-08, C-12, C-14
- **Addresses:** docs/prd.md §4 loop, F1
- **Spec dir:** specs/017-greenfield/
- **Notes:** Owner decision 2026-11-15; resolves Q11. ~~The Node.js repository is chosen when
  017 is specified.~~ **Amended 2026-11-18 (owner):** Java first, Node later; the first
  repository is a new, small Spring Boot REST service (001 scaffold, 002 a real endpoint),
  planned by the owner with the controller (Q13). It also gives the JDK 21 + Maven toolchain its
  first real end-to-end run.
  **Spec-first (owner, 2026-11-18):** the greenfield repository is planned before anything is
  built: its constitution, roadmap and item specs are the guide and reference. The scaffold's
  dependencies are defined in its approved spec, and the planning PR commits a matching
  `pom.xml`, so the offline cache is filled only from human-approved inputs (014 R7). CI also
  comes in the planning PR: `.github/` stays protected, and workers never change it. Planning still comes first: an empty repository gets its constitution, roadmap,
  ~~and the scaffold's spec, tasks and acceptance tests from a human before any agent runs.~~
  and the scaffold's spec and tasks from a human before any build worker runs. Acceptance
  tests may be written by that human or drafted by the test author (018); a human merges them
  (owner decision 2026-11-17).
  **Runs anywhere (owner direction 2026-11-16):** *(2026-11-19: verified on kind; the OpenShift
  part moved to 023.)* The greenfield validation must pass on every
  cluster profile (kind, minikube, plain Kubernetes and OpenShift), using an on-demand Node.js
  image off OpenShift and a UBI Node.js image on OpenShift.
  **Verified 2026-11-19 (owner):** Stockroom, 8 of 8 items, each on its first attempt; the run
  that `down` followed audits 11/11 (SC-005).
  **Node.js dropped (owner decision 2026-11-18):** Stockroom is the reference greenfield
  (https://github.com/tosin2013/stockroom, 7 of 7 items verified, each on its first attempt);
  no Node.js greenfield is planned. 017's spec drops US5, FR-008 and SC-004.

### 018 — Test author  [status: verified]

- **Description:** A separate test-author agent drafts an item's hidden acceptance tests.
  Humans still plan and approve. Build workers never write or see those tests.
- **Outcome:** For a prepared item, the test author opens a pull request on the private
  companion repository. A human reviews and merges it. The evidence records the test-author
  identity and the companion commit. Every hidden test maps to an acceptance criterion in the
  item's spec, and any criterion with no test is flagged. Build workers, controller-launched
  worker sessions and the publisher still cannot read the tests.
- **Scope (in):**
  - a test-author skill and job, with its own agent session, separate from every build worker;
  - a credential that can write only the companion repository (`PILOT_COMPANION_REPO` /
    `PILOT_COMPANION_PATH`);
  - its own egress role (C-07): model hosts and the companion repository's SCM host only, with
    no route to the worker or publisher proxies, and no route from workers to it;
  - laptop mode uses a separate identity; cluster mode runs the test author as its own Job in
    its own namespace (C-11);
  - **amended 2026-11-17:** the test author is a **skill**. On a laptop it runs as a separate
    agent session (never the session that drives runs); in cluster mode the Job runs an agent
    with the same skill. Its identity follows the C-14 level: the operator's own access at
    minimal, a companion-only token or App at recommended, a separate App at strict. Helper
    commands in `pilot/pilot` check a draft against the unchanged base, check the mapping and
    open the companion PR;
  - the output is a pull request to the companion repository, which a human merges (C-04);
  - evidence records the author identity and the companion commit;
  - a new grader check: every hidden test maps to an acceptance criterion in the item's spec,
    and criteria with no test are flagged;
  - ~~**amended 2026-11-18 (auto-draft, opt-in):** with `PILOT_AUTHOR_AUTO=on` for a target, the
    test author starts on its own when an item becomes ready (spec and tasks merged, companion
    folder empty). It is off by default. Only drafting is automatic: a human still reviews and
    merges the companion PR (C-04) and still approves every run. Triggers: a GitHub Actions
    workflow on the target's merge (a companion-only token, the recommended level), or the
    pilot on the laptop, or the operator in cluster mode (011). In every case the author is a
    separate process with its own identity, never the driving session;~~ *(Moved to 024 on
    2026-11-19, owner decision.)*
  - ~~**amended 2026-11-18 (Job on laptop clusters):** in laptop mode the test author may also
    run as its own Job in its own namespace on kind or minikube, with its own egress role
    (C-07) and no storage shared with workers (C-08), so strict-style isolation is available
    before 011. A separate headless agent session stays as the no-cluster option.~~ *(Moved to
    024 on 2026-11-19, owner decision.)*
- **Scope (out):** build workers writing or seeing hidden tests; the test author launching,
  steering or reviewing workers; the test author touching worker branches; the test author
  writing specs, tasks or the roadmap (the specs and tasks half of Q13 stays open).
- **Depends on:** 014
- **Governed by:** C-01, C-03, C-04, C-07, C-08, C-11, C-12, C-14, C-15
- **Spec dir:** specs/018-test-author/
- **Notes:** **Verified 2026-11-19 (owner):** the test author drafted the hidden tests for
  cli-schema-mcp 006 and Stockroom's items in a separate session at the minimal level; every
  draft failed on the base and was merged by the owner, and every run using them passed P11. The
  recommended level has no live run yet. Auto-draft and the laptop Job are 024.
  Owner decision 2026-11-17 (Tosin Akinosho). Specced 2026-11-17. The publisher remains the
  only writer of the target repository (C-03); the test author's credential is companion-only.
  The test author never launches, steers or reviews workers, and worker evidence and grader
  evidence never expose test contents (C-14).

  These checks from 014 stay as they are. This item does not redefine them:
  - **G5** still means the hidden acceptance tests pass on the worker's change, and that the
    worker never saw them. The test author produces those tests. G5 is not the mapping check.
  - **P11** still fails if an overlay file name or content hash appears in the worker's
    ConfigMaps, staged input or prompt. The test-author session must not put test contents on
    any worker path.
  - **BASELINE_HIDDEN_PASSES** still refuses a run whose hidden tests already pass on the
    unchanged base. Tests the author drafts have to fail on that base, or the run has no signal.
  - **ITEM_NO_HIDDEN_TESTS** still refuses a run when `items/NNN/` is missing, empty or
    unreadable. The human-merged companion pull request is what fills that folder. The test
    author does not bypass the readiness check.

  The mapping check is new and sits beside those four. It reads the merged companion folder
  and the item's spec, and it does not show test contents to workers.

### 019 — Developer mode  [status: specced]

- **Description:** An explicit `--dev` flag for developing Chalkeus itself, which relaxes
  steps that only protect real results and stamps the run as a development run (C-15).
- **Outcome:** A maintainer can exercise the pilot end to end on a throwaway item without a
  private companion, a separate test-author session or GitHub approvals. Every dev-mode run is
  unmistakably labelled and can never change a roadmap status. Build-worker isolation is
  identical to a real run.
- **Scope (in):** the `--dev` flag on run and resume (and the test author's commands); hidden
  tests from a local folder; the same session drafting tests; terminal-only approvals; stamps in
  evidence, run start, PR titles and audit; no status PR and no status change; a check that dev
  mode never changes worker isolation (the same P-checks pass).
- **Scope (out):** any relaxation of build-worker isolation, secrets handling or human merge;
  making dev mode a default or a profile-wide setting; counting dev-mode runs as evidence.
- **Depends on:** 014
- **Governed by:** C-04, C-12, C-14, C-15
- **Spec dir:** specs/019-dev-mode/
- **Notes:** Issue #353 (tracking issue). Owner decision 2026-11-17: "a devmode option that is a flag to the project when
  developing".

### 020 — Model profiles and usage  [status: planned]

- **Description:** Named model profiles and usage tracking, so a run can balance cost and
  capability while coding.
- **Outcome:** The mode the human approves says which model profile each attempt uses (for
  example a cheap default first, a stronger model for retries). Each run reports tokens and cost
  by model, attempt and item, and a subscription's usage limit is tracked like a budget; before an
  attempt, the pilot checks what is left (with 009) and pauses rather than start work it can't
  finish.
- **Scope (in):** model profiles in `pilot.env` (each a provider, model and key file); a
  per-attempt profile in the mode; usage in evidence and `pilot status`; subscription limits as
  token budgets; integration with 009's budget check and 007's telemetry.
  **Moved to 052 (owner, 2026-12-14, roadmap 1.55.0):** the per-target model list, the model
  per attempt in the mode, the retry approval's model choice and doctor's catalogue checks
  (tool calls, deprecated, missing) and writing a catalogue model's entry into the attempt's
  `opencode.json` are built by 052, which has no dependency. 020 keeps prices
  and usage by model, subscription allowances as budgets, the pause before work it can't
  finish, and the price-based cap with 043; it builds on 052's profiles.
  **Added 2026-12-14 (owner): catalogue awareness.** Forge reads OpenCode's public model
  catalogue (`models.opencode.ai`) to check and price the owner's profiles:
  - a target profile names the profiles it may use, in order (`FORGE_MODELS`, overriding
    forge.env), so model choice is per target;
  - doctor shows, per profile model, tool support, context, price (with time-of-day
    `multipliers`), release date and status, and warns when a model is deprecated, can't call
    tools or isn't in the catalogue;
  - prices feed 043's price-based cap and the mode approval;
  - the run keeps the catalogue snapshot it started with, in its evidence (as it keeps its
    budget, 030);
  - forge writes the chosen profile's model entry (base URL, model ID, limits, price) into the
    attempt's `opencode.json` from that snapshot, so a model the worker's OpenCode release
    doesn't list still runs; the worker never fetches the catalogue
    (`OPENCODE_DISABLE_MODELS_FETCH` stays);
  - for OpenCode Go, the allowance left in the 5-hour, weekly and monthly windows comes from
    Go's usage endpoint (the catalogue has prices, not account usage).
  **Added 2026-12-14 (owner):** the retry approval shows the model the retry will use (the next
  in the target's list) next to 051's failure summary, with its price; the human can keep the
  same model or pick another one from the list.
- **Scope (out):** switching models inside an attempt (the harness's job); provider billing
  integrations; automatic model choice without the human seeing it in the mode; the catalogue
  adding a model, provider or egress host the owner didn't list as a profile (C-07, C-12);
  ranking models by quality (C-16).
- **Depends on:** 009, 014, 030, 043
- **Governed by:** C-01, C-02, C-03, C-07, C-10, C-12, C-16
- **Notes:** Issue #274 (tracking issue). Owner decision 2026-11-18, after the first `cli-schema-mcp` run's key was blocked
  by its provider for heavy use.
  **Backlog (owner, 2026-11-18), best done once clusters are up (011):** the first real attempt
  on `cli-schema-mcp` used ~326k tokens. Ideas to cut that: prompt guidance per item (which
  files not to open, such as large data folders; run only the relevant tests while working, the
  full suite once at the end); a per-attempt breakdown of tokens by step (files read, test runs,
  largest inputs) in the evidence; a lower token cap for small items in the mode. The grader
  itself spends no tokens.
  **Catalogue findings (2026-12-14):** documcp 007 US1 attempt 1 used its $1 cap in 20 minutes
  on deepseek-v4-pro (0.66/1.98 per million tokens through `opencode-go/`, 1.74/3.48 through
  `opencode/`), and the next run's attempt stopped at its 40-minute deadline with no usage
  recorded (043). `opencode/subq-savant-1.4-free` worked on the owner's host OpenCode 2.4.0
  (tool calls, $0), but the worker image can't use it: neither its OpenCode 2.3.2 nor 2.4.0's
  built-in list has it, since new models arrive through the catalogue fetch the image turns
  off. The catalogue (about 13 MB, 334 providers; 55 `opencode-go` models on 2026-12-14, 16
  deprecated, 6 without tool calling) has per model: capabilities, limits, price,
  `multipliers`, release date and `status`. Free and `-contributor` models may train on
  requests, so they stay opt-in per target (`FORGE_ALLOW_FREE_MODELS`), never for a private
  target. Related: issue #313 (per-target caps), 043 (prices and the cap), 039 (OAuth logins
  have no per-token price). Item 050 (added in 1.52.0) was folded in here and recorded
  abandoned (owner decision 2026-12-14).

### 021 — Step mode: the laptop manager loop  [status: verified]

- **Description:** Let the pilot carry an item, and then the next ready item, through every
  automatic step on its own, stopping at each human decision, so the owner can leave it running
  and answer from GitHub.
- **Outcome:** After the owner merges an item's spec and tasks, the pilot drafts hidden tests
  (018 auto-draft) and waits for the tests PR merge; runs `doctor --baseline` ~~and posts the
  result to the tracking issue~~ (findings are posted on the item's issue when it fails,
  corrected 2026-11-21); waits for `/approve mode` (or uses a standing approval); builds
  and grades; waits for the item PR merge; opens the status PR and waits for its merge; then
  moves to the next ready item. Every wait is a comment or a merge on GitHub, nothing runs while
  it waits, and it resumes when the owner answers. A failing `doctor` stops the item and says
  what to fix.
- **Scope (in):**
  - a step-mode loop for laptop mode, started per target, that survives the owner being away
    (no terminal input needed at any gate);
  - `doctor --baseline` run automatically before the mode gate, with its findings on the
    tracking issue;
  - an opt-in **standing mode approval** per target: a bounded mode (attempts, retries, spend
    cap, deadline) the owner sets once; when it is set and `doctor` is clean, the run starts
    without a `/approve mode` comment. Off by default. Every run started this way is recorded as
    started under the standing approval;
  - picking the next item only from `spec status` readiness (C-01, C-02);
  - the same loop in cluster mode through the operator (011).
- **Scope (out):** auto-merging any PR (C-04): the tests PR, the item PR and the status PR stay
  human merges; a standing approval without a spend cap or deadline; skipping the gate or
  `doctor`; step mode in developer mode counting as evidence (C-15).
- **Depends on:** 024 (2026-11-19: 010 is no longer needed; the label half moved here)
- **Spec dir:** specs/021-step-mode/
- **Governed by:** C-01, C-02, C-04, C-11, C-12
- **Notes:** Owner decision 2026-11-18 (Tosin Akinosho), after the Stockroom runs: "if I wanted
  to step away from the computer and leave it running it could do it by steps." Stockroom shows
  why the merges stay human: item 005 passed every check, and only reading the PR found the
  stale stock figure (now item 007). The spend budget (009) should land before standing
  approvals are used beyond a single item.
  **Amended 2026-11-19 (owner): the manager loop.** On the laptop, step mode is one manager
  process per target, built like an operator's reconcile loop:
  - each pass reads the roadmap (`spec status`), the item issues' labels and open PRs, and
    decides each item's next step;
  - it delegates: drafting to the test author's loop (024), runs to `run` and `github watch`;
  - it holds no state of its own beyond GitHub and the run evidence, so it can stop and
    restart at any point;
  - an item is **proposed** by a label on its issue (004 mirrors items as issues), honoured only
    when an approver (`PILOT_APPROVERS`) added it, read from the issue's timeline. The label
    proposes; the gate, `doctor` and `/approve mode` still decide (010's rule). Its name follows
    Q7: default `chalkeus:proposed` (Q7 re-resolved 2026-11-21, 1.28.0, superseding the
    1.27.0 default `specfoundry:proposed`), still a profile setting;
  - it polls GitHub, as the other watchers do; signed webhooks are 010, in cluster mode;
  - the first version always waits for `/approve mode`; the standing approval follows 009.
  The same decisions run in the operator (011) later, on a different host.
  **Verified 2026-11-21 (owner):** Stockroom 010 went from the owner's label to `verified` with
  only GitHub answers (drafting, doctor, the run's `/approve mode`, item and status PRs); audit
  11/11 after `down`. Evidence: specs/021-step-mode/evidence/. Fixes found live: #121-#128 and the
  seam audit (#125).

### 022 — Operator-supplied toolchain images  [status: planned]

- **Description:** A target may use a toolchain image the operator built, for a language
  specfoundry has no image for.
- **Outcome:** with `PILOT_TOOLCHAIN_IMAGE` set to a digest, a prepared item in such a language
  runs end to end under every guarantee; the mode approval shows the image as
  operator-supplied, a GitHub build attestation is verified when present, and the audit is
  11/11.
- **Scope (in):** 014's T042 (the image in the toolchain init container only; attestation:
  verified, absent and recorded, or failing and refused with `TOOLCHAIN_ATTESTATION_FAILED`),
  T043 (the own-image template: UBI and any-base Dockerfiles, a `toolchain.json` example, a
  build-and-attest workflow, a README) and T055 (one run in a language with no specfoundry
  image, 014 SC-008).
- **Scope (out):** replacing the worker or tools images (never; C-09); building images for
  users.
- **Depends on:** 014
- **Governed by:** C-08, C-09 (operator-supplied exception), C-14
- **Notes:** Issue #275 (tracking issue). Owner decision 2026-11-18: split from 014 so 014 closes on the four built-in
  toolchains (JDK 21 + Maven, Node.js 24, Python 3.13, Go). 014's tasks.md keeps T042, T043 and
  T055 as the starting point.

### 023 — Quarkus reference project on OpenShift  [status: planned]

- **Description:** A second reference project built roadmap-driven from an empty repository, as
  Stockroom was, on Quarkus, run by the operator on OpenShift with models served in the cluster.
- **Outcome:** a Quarkus service grows from an empty repository through a few dependent
  roadmap items. The operator (011) runs each item on OpenShift, code generation uses models
  served in the cluster (OpenShift AI), and each item is graded offline with hidden tests and
  merged by the owner, every run auditing 11/11. Stretch goal: a legacy Java EE application
  upgraded to a current JBoss EAP release, the same way, one item per upgrade step.
- **Scope (in):**
  - the Quarkus project: planning PR (constitution, roadmap, first specs, every dependency
    declared), hidden tests in the companion, items on `jdk21-maven`, as in
    [docs/greenfield.md](../../docs/greenfield.md);
  - runs by the operator on OpenShift, with the model endpoint in the cluster, so model traffic
    stays in the cluster;
  - stretch: the EAP upgrade validation moved from 014 (its notes keep the detail: a `javax`
    application with real tests, Migration Toolkit for Applications analysis when planning, the
    grader trusting only hidden tests and the app's suite, UBI images, the model in the
    cluster).
- **Scope (out):** new pilot features beyond what 005 brings; a Node.js greenfield (dropped in
  017).
- **Depends on:** 014, 017, 011
- **Governed by:** C-04, C-09, C-12, C-14
- **Notes:** Issue #276 (tracking issue). Owner decision 2026-11-19, from 014's debrief: "something similar to what we did
  with Stockroom, but with Quarkus; the Java EAP could be a stretch goal when running in
  OpenShift". Owner decision 2026-11-19 (later the same day): 023 starts only once the operator
  runs in OpenShift (011, which itself needs 005), because its code generation uses models
  served in the cluster (OpenShift AI); it does not start on kind first. The Quarkus version,
  the in-cluster model, and the target release for EAP are decided when 023 is specified.

### 024 — Test-author automation  [status: verified]

- **Description:** The test author starts on its own when an item becomes ready, and can run as
  its own Job on a laptop cluster.
- **Outcome:** with `PILOT_AUTHOR_AUTO=on` for a target, a ready item (spec and tasks merged,
  companion folder empty) gets a drafted companion PR without the operator starting the test
  author; a human still reviews and merges it and approves every run. On kind or minikube the
  test author can run as its own Job in its own namespace, so strict-style isolation is
  available before 011.
- **Scope (in):** the two lines moved from 018 on 2026-11-19 (their text stays in 018, struck
  through): auto-draft, off by default, triggered by a GitHub Actions workflow on the target's
  merge (companion-only token), by the pilot on the laptop, or by the operator (011); and the
  test-author Job with its own egress role (C-07) and no storage shared with workers (C-08).
- **Scope (out):** auto-merging any PR (C-04); the test author launching or steering workers.
- **Depends on:** 018
- **Governed by:** C-04, C-07, C-08, C-11, C-12, C-14
- **Spec dir:** specs/024-test-author-automation/
- **Notes:** Owner decision 2026-11-19, from 018's debrief: split out so 018 is verified on what
  its spec delivered. 021 (step mode) depends on it. **Laptop mode first (owner, 2026-11-19):**
  auto-draft must work in laptop mode, because the laptop release (013) ships with it; the
  operator trigger waits for 011. **Specced 2026-11-19 (owner):** the pilot on the laptop is the
  trigger (`PILOT_AUTHOR_AUTO=on`), the author runs as its own Job on the local cluster with
  model-only egress and no repository credential, and its harness is OpenCode; the GitHub
  Actions trigger comes later.
  **Verified 2026-11-21 (owner):** drafts for Stockroom 009 (`author watch`) and 010 (step
  mode) in the sandboxed author Job; each passed `author check` and was merged by the owner; 010
  verified with them, audit 11/11 after `down`. Only the laptop trigger is built; the GitHub
  Actions trigger is later work, and the operator trigger is 011's. Evidence:
  specs/024-test-author-automation/evidence/.

### 025 — Integration tests in CI  [status: verified]

- **Description:** Run the pilot's real pieces together in CI, on a kind cluster, so seams
  between commands, templates, checks, processes and GitHub are tested before a live run finds
  them.
- **Outcome:** a CI job (weekly, and on PRs that touch the pilot's Go code, manifests or images)
  stands up kind with `pilot up --local-build` and runs, with a stub harness instead of a model:
  - the fixture run to its first PR;
  - `author watch --once`;
  - `step --once` against a test target, with their isolation checks, evidence and audit rows.

  A broken seam fails the job. The glue packages get a coverage floor that only rises.
- **Scope (in):**
  - a stub harness: canned agent output in place of OpenCode, no model key and no cost;
  - GitHub for the tests: a sandbox repository and App, or a fake GitHub API server (decided
    when specified);
  - the scenarios above, and the audit checklist's seams as assertions (template labels found
    by their checks, no terminal in step mode's subprocesses, waits shown between polls);
  - a coverage floor per package for `cli`, `pipeline`, `worker`, `checks`, `cluster` and
    `grader`;
  - from the 021 and 024 debriefs (2026-11-21): live cases for a non-approver's label and a
    failing `doctor` in step mode; the author Job's A01-A05 rows asserted; the known limits (a
    crashed `in-progress` run holding the slot; a changed active feature hiding earlier drafts).
- **Scope (out):** testing models or prompts; OpenShift in CI (with 005); replacing the live
  validation runs, which still close each item.
- **Depends on:** 016, 021, 024
- **Spec dir:** specs/025-ci-integration/
- **Governed by:** C-09, C-10, C-14
- **Notes:** Owner decision 2026-11-19, after the seam audit
  (specs/021-step-mode/audit-20261119.md): decision logic had 84-93% unit coverage and none of the
  six live bugs; the glue had 15-22% and all six. The audit's known limits (a crashed
  `in-progress` run holding the slot) are tested here first.
  **Specced 2026-11-21 (owner):** a fake GitHub API server in this repository (no secrets, also
  for fork PRs), a stub `opencode` in a locally built test worker image, and a GitHub-hosted
  runner. Test endpoints are refused unless `PILOT_TEST_MODE=1`, and a test run's audit says
  it is not evidence.
  **Verified 2026-11-22 (owner, after the debrief and its follow-ups):** evidence
  [specs/025-ci-integration/evidence/README.md](../../specs/025-ci-integration/evidence/README.md),
  debrief
  [roadmap-reviews/debrief-20261122T185418Z.md](../../specs/025-ci-integration/roadmap-reviews/debrief-20261122T185418Z.md)
  (PROCEED WITH UPDATES, no must-address findings).
  - **Delivered (beyond the outcome's wording):** the fixture run goes to its end (status PR,
    B, audit), not only its first PR; there are four scenarios (fixture, automatic drafting,
    step mode, and step mode's gaps); every test run ends `failed` because AU12 marks it a test
    run, by design.
  - **SC-001:** five of the six live bugs, each put back, fail their scenario. #124 (a run's
    last lines after it ends) is covered by a unit test; the scenario's relay assertion found a
    related bug instead (see below).
  - **SC-002:** `integration` passed on GitHub-hosted runners on #140, #146, #147, #155 and on
    `main` (workflow_dispatch, 2026-11-22), in under 20 minutes, with no secrets.
  - **SC-004:** unit-coverage floors in `.github/coverage-floor.txt`; the scenarios run 33-79%
    of the glue packages (15-23% by unit tests), reported in every integration run.
  - **Debrief follow-ups:** F1 fixed (automatic drafts made under an earlier Spec Kit feature
    still count); F2 asserted (a long-running `pilot step` must relay a run's end); F3 kept as
    policy (a floor is never lowered without saying why in the PR; not a check).
  - **Pilot fixes the scenarios found:** `pilot up` records the model host (A03 failed before
    any run); doctor accepts a local build and no longer claims ungraded hidden tests pass;
    step's `next:` line names the owner's move in four more cases; step keeps relaying a run
    after its item is verified; the status-change commit says why it failed without a git
    identity; the 024 docs match the output.

### 026 — Slice runs  [status: verified]

- **Description:** Let a run build one slice of a roadmap item (one user-story phase of its
  approved `tasks.md`) instead of the whole item. The roadmap item stays the unit that is
  verified and that unblocks dependents.
- **Outcome:** `pilot run --target <t> --item NNN --slice <phase-id>` builds, grades and
  publishes one slice under every existing guarantee. Running without `--slice` builds the whole
  item, exactly as today. The item is proposed `verified` once, after its last slice merges.
- **Scope (in):**
  - **one model, not two modes:** an item has one or more slices, and by default one slice is
    the whole item;
  - **where slices come from:** the phase headings of the item's approved `tasks.md`. The human
    who approves the tasks decides where to split. The pilot and agents never re-slice. The
    plan's risk level may require slicing (for example "high risk: one story per slice");
  - **gate for a slice (fails closed):**
    - the item's dependencies are verified (unchanged);
    - earlier slices are merged. Slices run in `tasks.md` order unless the tasks mark them
      independent;
    - this slice's tasks are unticked;
    - an item with open slices is not `ALREADY_VERIFIED`;
  - **allowed paths:** per slice when the spec gives them (for example
    `## Allowed paths (US2)`), otherwise the item's;
  - **grading:**
    - only this slice's tasks may be ticked;
    - it runs this slice's hidden tests (`items/NNN/<slice>/` in the companion), every
      earlier slice's hidden tests as a regression check, and the project's test command;
    - G6 and G7 apply per slice;
  - **publishing:** one draft PR per slice, merged by a human, titled
    `feat(NNN): <title> (USn)`;
  - **status:**
    - the `verified` proposal (status-change PR or terminal approval) comes only after the
      last slice merges;
    - an item may declare an item-level acceptance check (for example a human live check)
      that must be recorded first;
    - the pilot writes no intermediate roadmap status;
  - **after verification:** gaps found after an item is verified never add slices to it. They
    need a new item, or an explicit reopen that a human approves;
  - **evidence and audit:** the run evidence records the item and the slice, and the item's
    audit covers all its slice runs (today AU01–AU03 assume one run per item);
  - **interactions:**
    - 024 drafts hidden tests per slice, and is triggered when a slice is ready but has no
      tests;
    - in 021, a proposed item runs its slices in order, waiting for the human merge between
      them, and each slice needs its own mode approval;
    - in 015, slices of one item stay sequential inside its unit.
- **Scope (out):**
  - running slices or `[P]` tasks of one item in parallel (Q12, 015);
  - the pilot choosing or changing slice boundaries;
  - a roadmap status between `specced` and `verified` written by the pilot.
- **Depends on:** 014, 021, 024
- **Spec dir:** specs/026-slice-runs/
- **Governed by:** C-01, C-02, C-04, C-12, C-14
- **Addresses:** docs/prd.md F1, F8
- **Notes:** Owner decision 2026-11-21 (Tosin Akinosho), from Issue #142. It ships with the
  laptop release (013 depends on it), because real projects have items with several stories of
  different risk. Without slices, operators accept large PRs that are hard to review, or split
  stories into roadmap items and so change what "done" means for dependents.
  - **Tick state from spec-status (owner decision 2026-11-21):** per-slice tick state comes from
    spec-status, which will report per-phase task counts. 026 also depends on that spec-status
    release (not a roadmap item, so it isn't listed in `Depends on`). The pilot doesn't parse `tasks.md`
    phases itself, so C-01 is unchanged. ~~spec-status 0.3.0 (pinned 2026-11-21) still reports
    only item-level `tasks.percent`.~~ **2026-11-22:** spec-status 0.4.0 shipped
    `tasks.phases` (spec-status#66 closed); PR #154 pins it, so 026 is no longer waiting on it.
    Plan: `specs/026-slice-runs/plan.md`.
  - **Code today assumes one run per item** (found 2026-11-21):
    - `pilot run` flags;
    - G3 and reconcile need `tasks.percent == 100`;
    - the companion folder is `items/NNN`;
    - readiness `OPEN_ITEM_PR`;
    - AU01–AU03;
    - step mode's item keys and the test author's item keys.
  - ~~**Open:**~~ **Decided in the spec's clarifications (owner, 2026-11-21):**
    - ~~slice ids for phases that aren't user stories (Setup, Foundational, Polish)~~ they join
      story slices: earlier phases join the first story's slice, Polish joins the last; ids stay
      `US1`, `US2`, …;
    - ~~how `tasks.md` marks slices independent~~ not in this version: slices are always
      sequential;
    - ~~exactly how G6 and G7 apply per slice~~ per slice, against the base the slice starts from
      (spec default, FR-014).

### 027 — Rename to Chalkeus  [status: verified]

- **Description:** Carry out Q7 and Q1: the product, its Go module, binary, commands, docs and
  repository become Chalkeus, without breaking existing setups or their evidence.
- **Outcome:** the code and docs use Chalkeus. The Go module is `github.com/tosin2013/chalkeus`,
  the repository is renamed to tosin2013/chalkeus (by the owner, the same day the code change
  merges), the command is `forge` in place of `pilot`, and the step-mode label default is
  `chalkeus:proposed`. An existing setup keeps working, or is told exactly what to move, and
  older evidence still audits.
- **Scope (in):**
  - the Go module path and imports, CI badges, docs and GitHub App references (Q1's planned
    change);
  - the `pilot` → `forge` command rename, and how the repository's command path, the `pilot`
    skill and the harness ask rules change with it (the rules are what make `approve` ask the
    human, so they must keep matching);
  - the proposal label default (`chalkeus:proposed`, replacing the `pilot/go` placeholder);
  - decided in the spec, each with a migration path: image names (`ghcr.io/tosin2013/
    specfoundry-*`), Kubernetes labels (`specfoundry.io/…`, also in golden data and older
    evidence), the config folder (`~/.config/specfoundry`, `SPECFOUNDRY_CONFIG`) and the
    cluster and registry names;
  - the order of the code change and the owner's repository rename.
- **Scope (out):** the installable release, the installed `chalkeus` binary, tab completion and
  the `chk` alias (013); the chalkeus.dev domain (an open money call); renaming the
  `specfoundry`-named Spec Kit artifacts of past items (history).
- **Depends on:** none
- **Spec dir:** specs/027-chalkeus-rename/
- **Notes:** Added 2026-11-22 (owner): the rename is its own item rather than Q1's single
  unplanned change, because about 1,600 mentions in 540 files go beyond the module path, and
  several (the config folder, image names, labels in evidence) need a migration decision.
  013 depends on it: the release ships under the new name.
  **Verified 2026-11-23 (owner):** all 23 tasks, in five stages (#166–#180). The owner
  renamed the repository the day stage 3 merged; the old address redirects, and the go,
  pilot-images and integration workflows pass on tosin2013/chalkeus
  ([evidence](../../specs/027-chalkeus-rename/evidence/README.md)). Fixture run
  20261123T160836Z succeeded on the owner's setup upgraded in place, with GitHub approvals
  and the status change approved by merging fixture PR #64. Debrief
  (roadmap-reviews/debrief-20261123T171808Z.md): ⚠️ proceed with updates; its 🎯 finding
  (forge's own output still named `PILOT_*`, `pilot.env` and specfoundry) closed by #180.
  Left for the owner, not blocking: moving the config folder to `~/.config/chalkeus` and a
  doctor run there (the old folder is still read), and the AU07 teardown of that run.

### 028 — Work governance: approved work only, TODOs as proposals, stop at the bar  [status: planned]

- **Description:** Bring repo-governor's core rules into Chalkeus, so a separate
  repo-governor is no longer needed, and Chalkeus enforces where repo-governor could only
  instruct.
- **Outcome:** Chalkeus starts work only from an approved roadmap item or spec. A TODO it
  finds in code or docs is a note, never permission to start work. It flags those TODOs and
  proposes each as a roadmap item; only the owner's approval turns a proposal into work.
  When an item's finish line is met, the agent stops; new scope becomes a new proposed item.
- **Scope (in):**
  - **approved work only:** a run starts only for an approved, prepared roadmap item or
    spec. A TODO, a leftover task, or other discovered work is never treated as
    authorization. The existing gate already refuses unprepared and blocked items (014,
    C-01, C-02, C-12); this item closes the remaining gap, where discovery looks like
    permission;
  - **TODO-to-roadmap path:** Chalkeus flags TODOs it finds and proposes each as a roadmap
    item, consistent with the existing proposal flow: 021's `chalkeus:proposed` label,
    honoured only when an approver adds it, and 010's rule that a proposal still goes
    through the gate and a human mode confirmation. It discourages TODOs but does not ban
    them;
  - **stop at the bar:** each roadmap item has a clear finish line (the item's acceptance,
    checked by the grader's hidden tests and the project's tests). When that bar is met,
    the agent stops and adds no extra scope. New scope is a new proposed item, consistent
    with 026's rule that gaps found after verification need a new item or an explicit human
    reopen;
  - docs and the project skill state the same rules, but the gate, the proposal path and
    the run's evidence are what enforce them.
- **Scope (out):** a standalone repo-governor or a multi-provider authority engine;
  banning TODOs; starting a run from a proposal without the owner's approval; replacing or
  weakening the grader.
- **Depends on:** 014, 021
- **Governed by:** C-01, C-02, C-04, C-12
- **Addresses:** docs/prd.md F1, F8
- **Notes:** Issue #277 (tracking issue). Owner decision 2026-11-23: fold repo-governor's useful rules into Chalkeus
  rather than revive it as a separate product. The rules to keep: discovery confers no
  authority; admission is a human act; stop when the acceptance bar is met; "done" is
  evidence, not a ticked task list; a deterministic gate, not a prompt. 014 already starts
  work only from a prepared roadmap item, and 021 already proposes work with
  `chalkeus:proposed`; this item adds the TODO path and makes the stop-at-the-bar rule
  enforceable. 010 stays the cluster-mode event intake; this item does not replace it.
  **Acceptance:** a TODO found during a run is recorded and proposed, and no worker starts
  from it; a run whose grader and acceptance checks pass stops with no extra scope in the
  draft PR; a proposal becomes a run only after the owner approves it, and the gate and
  mode confirmation still decide.

### 029 — Brownfield intake: tech-debt triage and dependency items  [status: in-progress]

- **Description:** Help an owner bring an existing repository with tech debt (red CI, piles of
  bot dependency PRs, a fragile test baseline) into the forge loop: a read-only triage report,
  and a new item kind that lets an owner-approved dependency change be built and graded.
- **Outcome:** for a target, the owner gets one report that groups its open bot PRs by shared
  root cause and marks each as superseded, safe or needing code changes, and flags baseline
  problems the forge would trip on; and an owner can approve a manifest change as an item's plan
  so a worker fixes the code it breaks, graded offline from a cache built from that manifest,
  with the same isolation, hidden tests and audit as any item.
- **Scope (in):**
  - **triage report** (read-only, for example `forge debt --target <t>`): open bot PRs (Dependabot
    first) grouped by shared failing checks; superseded by the default branch's lockfile; semver
    level; advisories fixed; baseline flags (flaky tests, tests that write into the working
    tree, `--forceExit`-style workarounds). It proposes; the owner merges, batches or closes;
  - **dependency items:** the item names an approved manifest change (a bot PR's branch or a
    planned bump); the dependency cache is prefetched from that manifest; G2 allows the manifest
    files the plan names and nothing else in them changes; hidden tests guard what must not
    change (for example a snapshot of a tool's public schemas);
  - docs for brownfield onboarding (what to clean before the first run, and how).
- **Scope (out):** merging, closing or approving PRs (the owner's, C-04); posting on bot PRs;
  automatic upgrade policies; package managers without a toolchain image.
- **Depends on:** 014
- **Governed by:** C-01, C-04, C-12, C-14
- **Spec dir:** specs/029-brownfield-intake/
- **Notes:** Issue #278 (tracking issue). Added 2026-11-23 (owner), from onboarding tosin2013/documcp for 026's live slice
  run: all 22 open Dependabot PRs failed one shared check (the production `npm audit`, red since
  new advisories landed on `main`), so the repository's auto-merge stalled and the pile grew;
  many were already superseded by one `npm audit fix`. A forge worker couldn't help: the grader
  installs offline from a cache built from the unchanged manifest, so a dependency change can't
  be graded, and a major bump that needs code changes (zod 3 → 4, which changes every MCP tool's
  published input schema) has no path through the forge today. The friction log is in
  specs/026-slice-runs/evidence/documcp-onboarding.md.

### 030 — Resource budgets and capacity checks  [status: in-progress]

- **Description:** Let a target's profile raise the CPU, memory and time its pods get, and check
  before a run that the cluster can schedule them, so a large or slow project fails in doctor
  with an actionable message instead of timing out or sitting `Pending` mid-run.
- **Outcome:** an owner can give one target a bigger budget (and take it back by deleting the
  lines); the budget applies to every pod the target uses (dependency prefetch, worker, grader,
  test author's check and draft jobs); doctor says whether the cluster can run it and, if not,
  what to change: on a laptop, the container runtime's resources or a smaller budget; on a
  remote cluster, the node size or the namespace quota.
- **Scope (in):**
  - **profile keys**, raise-only (the toolchain catalog's values are the floor), joining today's
    `FORGE_GRADER_MEMORY` and `FORGE_GRADER_DEADLINE_S`: worker CPU, memory and attempt deadline;
    grader CPU; the per-command timeout; the same budget for the author's pods. The worker's
    prompt keeps stating the grader's command timeout;
  - **capacity check in doctor:** the largest pod, plus Chalkeus's own pods, against the nodes'
    allocatable CPU and memory and any `ResourceQuota`/`LimitRange` in the run namespaces; a
    clear fail with what to change, or a warning when the cluster can't be read;
  - **at run time:** a pod still `Pending` for lack of CPU or memory after a short wait stops
    the run with the same message, rather than waiting out its deadline;
  - the budget is shown in the mode approval and recorded in the run's (and the draft's)
    evidence; the run keeps the budget it started with;
  - docs: sizing a target, and reading the capacity message.
- **Scope (out):** lowering budgets below the catalog's; autoscaling or provisioning nodes;
  per-run override flags (the profile plus the mode approval already make a budget explicit);
  the operator's cluster mode scheduling (011).
- **Depends on:** 014
- **Governed by:** C-02, C-03, C-11, C-16
- **Spec dir:** specs/030-resource-budgets/
- **Notes:** Issue #279 (tracking issue). Added 2026-11-24 (owner), from onboarding tosin2013/documcp for 026's live slice
  run. `forge author check` failed `DRAFT_SUITE_FAILS`: the project's own tests hit the grader's
  600-second per-command limit on the unchanged code. Reproduced on 2 cores (the grader's CPU):
  the 1,706 tests finish in about 65 s, then Jest, running in band, never exits because of
  leaked handles (the defect 001's US1 removes). documcp is unblocked with `--forceExit` in its
  test command, but nothing today lets a target raise CPU or the command timeout, and the worker
  (2 CPU, 2Gi, 1,200 s per attempt) runs the suite several times per attempt. The friction log
  is in specs/026-slice-runs/evidence/documcp-onboarding.md.

### 031 — macOS: multi-arch images and kind on Docker Desktop  [status: verified]

- **Description:** Make forge run on macOS (Apple Silicon and Intel) with Docker Desktop,
  with every guarantee and the full audit. Today the cluster side runs only on Ubuntu 24.04
  amd64, so 013's macOS binaries would have nothing to drive.
- **Outcome:** on an Apple Silicon Mac with Docker Desktop, `chalkeus forge up` succeeds, the
  M0 isolation suite (001) passes every check, the fixture run (002) completes with the audit
  at 11/11, and a target run (014) passes with at least one toolchain. Every pilot and
  toolchain image pulls by manifest-list digest on linux/amd64 and linux/arm64, and the Linux
  amd64 evidence is unchanged.
- **Scope (in):**
  - **multi-arch images:** worker, tools, egress and every toolchain image built for
    `linux/amd64` and `linux/arm64` (Buildx; native arm64 runners preferred over QEMU);
  - **per-architecture pins (C-09):** a pinned sha256 per architecture for every upstream
    input (OpenCode, spec-status, Python 3.13; node24, go and jdk21-maven already have both);
    a mismatch fails the build, with no fallback;
  - **`pilot/images.lock`** records the manifest-list digest; the per-platform digests go in
    the evidence;
  - **kind on Docker Desktop:** `up` uses the pinned kind and kubectl for darwin, and applies
    Calico only after its hash matches, as today; Calico's NetworkPolicy enforcement and the
    egress proxies are proven on Docker Desktop's VM, not assumed;
  - **`doctor`** reports the host OS and architecture, and refuses with a clear code when
    Docker Desktop has less memory than needed (8 GB, as on Linux) (amended 2026-11-25: this
    refusal comes with 030's capacity check; 031 T019 follows 030);
  - **evidence** records the host OS, the architecture and the image platform for every run;
  - **docs:** a macOS path in the operator guide (Docker Desktop memory and CPUs, Homebrew or
    direct installs of `gh` and `spec`); the operator guide's section 13 row moves from "not
    yet scheduled" to the release.
- **Scope (out):** Windows (013 lists it as "where the pilot supports it"); Podman and other
  Docker Desktop alternatives; any relaxation of isolation on macOS: a check that can't be
  proven on Docker Desktop makes forge refuse to run, never skip the check.
- **Depends on:** 003, 014
- **Governed by:** C-03, C-06, C-07, C-09, C-11
- **Spec dir:** specs/031-macos-multiarch/
- **Addresses:** docs/prd.md N1
- **Notes:** Owner decision 2026-11-23 (Tosin Akinosho): issue #143
  (https://github.com/tosin2013/chalkeus/issues/143) becomes this item; 013 and 005 depend on
  it. Related to 030 (resource budgets and capacity checks): 030's doctor capacity check for a
  laptop's container runtime is where the Docker Desktop memory check belongs; this item makes
  sure it works on macOS rather than adding a second check. Found 2026-11-23: amd64-only inputs today are `OPENCODE_ASSET` (linux-x64),
  `SPEC_ASSET` (linux_amd64) and `PYTHON313_ASSET` (x86_64) in `pilot/pins.env`, the egress
  image, and the single-platform build on `ubuntu-24.04` in `pilot-images.yml`. The
  maintainer's machine is Apple Silicon with Docker Desktop (linux/arm64), so the macOS proof
  can run there. **Acceptance:** on an Apple Silicon Mac with Docker Desktop, `up` succeeds,
  the isolation suite passes, and the fixture run completes with the audit at 11/11; images
  pull by manifest-list digest on both architectures; every upstream binary in every image is
  verified against a pinned per-architecture sha256 at build time; the operator guide's macOS
  path works from a fresh Mac. **Amended 2026-11-25 (owner):** the fresh-Mac walkthrough
  (SC-005, task T030) moves to 034 for a community contributor; 031 keeps a scripted check of
  the guide's macOS install steps (specs/031-macos-multiarch/evidence/fresh-mac.md).
  **Verified 2026-11-25 (owner):** the outcome is met by evidence
  (specs/031-macos-multiarch/evidence/README.md): the isolation suite 37/37 on the Mac; the
  Mac fixture run 20261125T191440Z and the Mac target run 20261125T220507Z (stockroom 011,
  `jdk21-maven` on arm64) each with the audit at 11/11; the Linux run 20261125T170145Z matching
  026's; every image an amd64 + arm64 index. FR-009 is met by the host proof (T024): a mid-run
  refusal when P06/P07 fail is not part of 031. Found on the way: Calico's CNI token expires
  unrenewed while a Mac sleeps (now checked before each attempt), and hidden-test output in
  committed evidence (035). Debrief: specs/031-macos-multiarch/roadmap-reviews/.

### 032 — Task runs within a slice  [status: specced]

- **Description:** Build a slice one task (or a small group of tasks) per attempt, on one slice
  branch, automatically after one mode approval, so a slice too big for one attempt can be built
  and a failure costs only its own task.
- **Outcome:** with task runs on for a target, `forge run --slice` (and step mode) runs the
  slice's tasks in `tasks.md` order as task steps; each passed step adds a commit; a failed step
  pauses for a retry of that task only; after the last task the slice gets 026's full grade with
  its hidden tests, and one draft PR opens. Time, tokens and cost are recorded per task step.
- **Scope (in):** opt-in per target; task steps (one task by default, a group of up to K in the
  approved mode); step checks without hidden tests (project tests, allowed paths, exactly the
  step's tasks ticked, a change or a handoff note); kept slice branch and continue-from-last-pass;
  slice check and one owner-approved fix-up step; handoff notes in evidence; per-step reporting
  and caps for the slice as a whole; audit over task steps; step mode; docs.
- **Scope (out):** parallel task steps (Q12, 015); forge splitting or reordering tasks (C-01,
  C-12); collecting a timed-out worker's work (030).
- **Depends on:** 026, 021
- **Governed by:** C-01, C-04, C-12, C-14, C-16
- **Spec dir:** specs/032-task-runs/
- **Notes:** Issue #354 (tracking issue). Added 2026-11-24 (owner). documcp's US1 slice (run 20261124T152325Z) timed out
  twice at the worker's 1,200 s deadline with no diff, log or usage kept (friction F15). The
  owner: split by task, automated like `forge step`, and cheaper in tokens because each attempt
  carries one task, not the slice. Relates to Q4 (granularity, decided per slice by 026) and Q12.

### 033 — Research before build: route unknown work back to planning  [status: in-progress]

- **Description:** Notice when a slice holds work nobody yet knows how to do, or work that
  needs the environment changed, and send it back to the humans' planning (C-12) with the
  evidence, instead of spending attempts on it. For greenfield and brownfield targets alike.
- **Outcome:** before a run, doctor warns about such a slice and says why; after an attempt
  fails for a reason Chalkeus hasn't seen before, or because the environment must change, the
  retry question shows what the evidence says and offers three choices: retry, raise the
  budget, or back to planning (with the Spec Kit command or the planning-PR change to make).
  Chalkeus recommends; the owner decides.
- **Scope (in):**
  - **trigger, a problem not seen before:** an attempt's or the baseline's failure that
    matches no catalogued cause (the failure codes in `docs/troubleshooting.md`), or a slice
    task that is research rather than a known change ("locate", "find", "investigate",
    "identify the cause");
  - **trigger, an environment update:** the work needs something an attempt can't change:
    the runtime or toolchain, dependencies or the lockfile, native install scripts, egress
    hosts, or the pod budget (030); evidence includes proxy denials, prefetch failures,
    changes to manifest or lock files outside the allowed paths, and an engine or toolchain
    version the profile doesn't provide;
  - **before a run (doctor and readiness, warnings only):** research-style tasks in the slice;
    the baseline's measured test-command time against the worker deadline (how many full test
    runs one attempt can afford); environment needs visible in the plan (a runtime or
    dependency change not yet on the default branch);
  - **after an attempt:** a short diagnosis from the attempt's evidence (how it ended, test
    runs and their time, files changed outside the allowed paths, proxy denials, the tasks it
    stopped in), shown in the retry question and on the tracking issue, with the three choices;
  - **back to planning:** the recommendation names the route: `/speckit-plan` (Phase 0,
    `research.md`) then `/speckit-tasks` for unknown work; the owner's planning PR for an
    environment change (C-12, and targets' constitutions like documcp's VI); a new or amended
    item when the scope itself changes;
  - docs: what each trigger means, for a new project and for an existing one, and how to do
    the research (an agent may assist the owner, C-12).
  - **diagnosis fixes from documcp 004 (2026-11-28):** checks a grader timeout never ran are
    shown as skipped, not failed (attempt 1 listed G1–G5 as failed after `grader_timeout`); the
    baseline's test-command time is not taken as the full run when the command is an `&&` chain
    that stopped early (the baseline stopped at `typecheck` in 13 s and the diagnosis said "267
    full test runs fit", while the full chain takes about 223 s): measure the full chain on the
    default branch (doctor's baseline) or say the time is partial.
- **Scope (out):** forge doing the research or editing specs, tasks or the roadmap itself
  (C-12); changing the environment from an attempt; blocking a run on a heuristic (warnings
  only); automatic retries or budget raises; judging model quality (C-16).
- **Depends on:** 026, 030
- **Governed by:** C-01, C-04, C-12, C-16
- **Spec dir:** specs/033-research-before-build/
- **Notes:** Issue #280 (tracking issue). Issue #307 (the partial baseline time again, 2026-12-07,
  documcp 004's dependency baseline). Added 2026-11-25 (owner). From documcp's US1 run 20261125T163307Z: attempt 1 used
  its whole 2,400 s deadline hunting Jest's leaked handles (task T003, "locate the suites that
  leave handles open") and edited `package-lock.json` outside the slice's allowed paths. A
  bigger budget (030) or one task per attempt (032) doesn't help when a task is research or the
  tests themselves are at fault: the unknown has to be resolved in planning first. The owner's
  per-folder leak scan of documcp is the first manual run of this loop. Friction F15 and F16 in
  specs/026-slice-runs/evidence/documcp-onboarding.md. Relates to 029 (its triage report flags
  baseline problems in brownfield repositories) and 032 (task runs).

### 034 — Community validation of the macOS path  [status: planned]

- **Description:** Have someone other than the maintainer follow the operator guide's macOS path
  on a Mac that has none of forge's tools, and run forge on an Intel Mac, so the guide and the
  "supported by design" host are proven by a real operator.
- **Outcome:** a contributor on a fresh Mac account reaches a completed fixture run (audit
  11/11) following only the operator guide, and records each step and every gap; an Intel Mac
  run (fixture, audit 11/11) moves the Intel row from "supported by design" to "validated".
  Every gap found is fixed in the guide.
- **Scope (in):** the walkthrough and its evidence (`fresh-mac.md`: each step, what was
  unclear, what failed); an Intel Mac fixture run with its `versions.txt`; guide and
  troubleshooting fixes for the gaps; the hosts table in operator guide section 3.
- **Scope (out):** code changes beyond what a gap needs; Windows; Docker Desktop alternatives
  (031's scope out).
- **Depends on:** 031
- **Governed by:** C-06, C-07, C-11
- **Notes:** Issue #281 (tracking issue). Added 2026-11-25 (owner): 031's T030 (SC-005) needs a Mac without forge's
  prerequisites, which the maintainer doesn't have to hand; it is open to community
  contributors, like 005's community validation path. 031's scripted check already ran every
  install command of the guide's macOS section as written (spec-status and Go downloads and
  checksums, `~/.local/bin` on `PATH`, the clone, the final check); what remains is installing
  Docker Desktop and signing in to GitHub, and a reader's view of the guide.

### 035 — Keep hidden-test output out of committed evidence  [status: planned]

- **Description:** A target run's evidence must not carry the private companion's hidden
  tests, or their names and failure output, into a public repository.
- **Outcome:** a target run's committed evidence holds no hidden-test file names, test names or
  failure lines; the prefetch and grader records keep only what the audit needs (outcome,
  counts, hashes), and a check fails the evidence if a hidden-test path or name appears.
- **Scope (in):** `prefetch.json`'s `log_tail` (2,000 characters of the prefetch test run, which
  includes the hidden tests) and `companion.json`'s file names; redacting hidden-test lines, or
  keeping these logs local and out of committed evidence; an audit or privacy check over the
  evidence; docs.
- **Scope (out):** rewriting git history of evidence already committed (the owner decides
  separately); the worker's isolation, which already keeps hidden tests away (P11).
- **Depends on:** 014
- **Governed by:** C-14
- **Notes:** Issue #282 (tracking issue). Added 2026-11-25 (owner), from 031's privacy check (T031,
  specs/031-macos-multiarch/evidence/privacy.md): 14 committed `prefetch.json` files across
  specs carry hidden-test output from the private companion. Workers never see evidence, so
  runs aren't affected; the companion's confidentiality is. 040 shows hidden-test failure
  output to the owner only, through a human-only path; it must not land in committed evidence
  either (2026-11-28).

### 036 — Measure a target before building: `doctor --measure` and a CI review  [status: in-progress]

- **Description:** Measure a target's test suite on the cluster before the first item, and keep
  the numbers, so budgets, slice size and planning rest on evidence instead of failed attempts;
  the numbers also set improvement goals for the project itself.
- **Outcome:** `./chalkeus forge doctor --target <t> --measure` (opt-in, minutes, read-only)
  reports for the target's test command, on the worker's CPU and memory budget: the time of a
  full run, peak memory, whether the run exits on its own (in one process and with parallel
  workers, without force-exit), tests whose result changes over three runs, and whether the
  profile's test command matches what the project's CI runs (coverage gates, flags). Each line
  carries a recommendation: a `FORGE_WORKER_DEADLINE_S` or `FORGE_WORKER_MEMORY` value, a
  `FORGE_TEST_COMMAND`, or a research task for planning ("the suite leaks handles"). The
  measurements are kept per target, with their date and commit, so the diagnosis (033) and
  doctor's allowance check reuse them and a later measurement shows the trend.
  **CI review** (added 2026-11-27): `./chalkeus forge doctor --target <t>` (always, read-only,
  seconds, no cluster) also reads the target's CI and prints CI's exact commands next to
  forge's, so the operator knows before the first run whether to change the profile, fix tests or
  update CI: (1) default-branch health: the latest CI run per job, and for each red job the
  failed step and its first error line, with a warning that a red default branch is fixed first
  (often as a dependency item, 029); (2) the profile's `FORGE_TEST_COMMAND` against CI's test
  step (coverage thresholds, `--forceExit`, worker count), warning on a mismatch that grading
  can pass while CI fails; (3) CI-only checks that grading never runs (audit, lint, typecheck,
  build, commit lint), for the operator to add to the test command or accept as a gap; (4) CI's
  runtime version against the toolchain image (extends 033's runtime mismatch check).
- **Scope (in):**
  - the measurements above, run as grader-like Jobs (offline, the target's budget), needing no
    item and no hidden tests, so they work for a new repository too;
  - recommendations only: forge never changes the profile, the plan or the target;
  - **goals:** each measurement compared with a target the owner may set in the profile (for
    example a full test run under 60 s, peak memory under 2Gi); a miss is reported as a goal
    for the project's own planning (refactor slow tests, change a library or test runner, split
    the suite), never as a forge failure;
  - kept results and a short trend (last measurements, per target);
  - the CI review above: GitHub Actions first (workflow files and the latest default-branch
    runs, through the operator's read credential), behind a small CI-reader interface keyed by
    the target's `scm.kind`, so 037's hosts can add theirs later; warnings only, never a refusal;
  - **automatic detection:** no flag; the review runs whenever the target copy doctor already
    fetches has CI configuration (`.github/workflows/*.yml` for GitHub). No CI configuration →
    one info line ("no CI found: grading is the only check"); configuration but no read access to
    CI runs → the parts read from the files (2–4) still run, and the report says why (1) is
    missing; a host without a CI reader yet → one info line;
  - docs: reading the report, and acting on it (docs/strategies.md).
  - **fix from documcp 004 (2026-11-28):** a CI step the profile's test command already runs
    under another name counts as run (documcp's `npm run build` is `tsc`, the same compiler its
    `npm run typecheck` runs with `--noEmit`; the review still listed "build" as not run).
- **Scope (out):** changing budgets or test commands automatically; profiling the project's
  code beyond its test command; measuring live-model behaviour (C-16); changing, re-running or
  approving the target's CI (the review only reads it); CI readers for GitLab and Bitbucket
  (later, through 037's interface).
- **Depends on:** 030, 033
- **Governed by:** C-01, C-04, C-12, C-16
- **Spec dir:** specs/036-measure-and-ci-review/
- **Notes:** Issue #283 (tracking issue). Added 2026-11-26 (owner). From documcp's 001 US1 slice (runs
  20261125T163307Z, 20261125T191444Z, 20261125T200730Z, 20261125T223435Z): each failed attempt
  came from something measurable before the first run: leaked handles (40 min of searching), a
  worker OOM-killed at 2Gi, a deadline too short for a 222 s test run, a coverage gate the
  profile's test command didn't check, and flaky tests. Owner: measurements are the most
  important part of onboarding, and they set goals (if the times are too high, look at
  refactoring or changing libraries). Lives under doctor, not a new command. Relates to 029
  (debt report) and 033 (allowance, diagnosis). 2026-11-27 (owner): add a CI review, GitHub
  first, so CI's commands are known before the first run; documcp found its coverage gate
  (001 US1), `--forceExit` and a Security Audit job red on `main` (zod advisory, its item 004)
  only after the fact. Relates to 037 (SCM interface) without depending on it.

### 037 — Pluggable SCM, phase 1: GitLab and Bitbucket Cloud beside GitHub  [status: in-progress]

- **Description:** Let targets and companions live on GitLab (gitlab.com and self-managed) or
  Bitbucket Cloud as well as GitHub, with the same guarantees, so teams on those hosts can use
  Chalkeus without mirroring to GitHub.
- **Outcome:** A target profile chooses its host (`FORGE_SCM=github|gitlab|bitbucket`, default
  `github`; `FORGE_SCM_HOST` for self-managed GitLab). On each host the publisher is the only
  holder of a token scoped to one repository or project, item PRs/MRs open as drafts from the
  bot identity, a human merges, reconcile checks the merge and that the merged tree matches the
  graded attempt, the status change is a PR/MR a listed approver merges, the companion's hidden
  tests arrive by a PR/MR, and the audit is complete. With the setting unset, everything
  behaves as today.
  **Acceptance:** with `FORGE_SCM` unset, existing tests and evidence pass unchanged. For each of
  gitlab.com, one self-managed GitLab (Q14) and Bitbucket Cloud, against a throwaway repository:
  the fixture run completes with the audit at 11/11, and one target item run succeeds (draft
  PR/MR by the bot, a human merge, tree match, status change approved). On every host the
  status-change check refuses a PR/MR merged by the bot, by a non-approver, or with any change
  beyond the one roadmap line. P-checks prove the publisher reaches only the chosen host. No
  host token reaches a worker or the grader (P11, AU04 unchanged).
- **Scope (in):**
  - **one host interface:** the PR/MR, permission and branch-protection operations behind one
    Go interface (`Reader`, `Writer`, `PRView` without go-github types), and the same split in
    `publish.py` and `ghops.py`; GitHub becomes one implementation;
  - **profile and identity:** repository formats `group/subgroup/project` (GitLab) and
    `workspace/repo` (Bitbucket); `FORGE_APPROVERS` as stable account ids (GitLab numeric user
    id, Bitbucket account UUID; usernames resolved to ids and recorded); the publisher's bot
    identity never counts as an approver (as `STATUS_PR_MERGED_BY_PUBLISHER` today);
  - **credentials:** GitLab project access token, Bitbucket repository access token (git user
    `x-token-auth`); setup docs and doctor checks for each;
  - **operations per host:** open a draft (GitLab `Draft:` MR; Bitbucket per Q14), find an open
    PR/MR for the item, merged state (declined, superseded, closed and locked are not merged),
    the merge or squash commit, who merged, changed files of the status PR/MR, the approver's
    write access, branch protection for doctor;
  - **egress:** the publisher's SCM allowlist follows the chosen host (`gitlab.com` or
    `FORGE_SCM_HOST`; `bitbucket.org`, `api.bitbucket.org`); a corporate CA bundle for
    self-managed GitLab, mounted like the proxy settings;
  - **commit author:** doctor checks the publisher's commit email is valid (some CI integrations
    refuse an `*.invalid` address);
  - **order:** ~~GitLab first (gitlab.com, then self-managed), proving the interface; Bitbucket
    Cloud next, in this item;~~ **(owner decision 2026-11-26)** Bitbucket Cloud first, proving
    the interface; then gitlab.com; then self-managed GitLab, in this item;
  - terminal and harness approvals only; the GitHub loop (issues, labels, comment approvals)
    stays GitHub-only.
- **Scope (out):** the loop features of 038; Bitbucket Data Center/Server and Azure DevOps
  (later, through the same interface); webhooks (forge polls, as today).
- **Depends on:** 004, 016, 024
- **Governed by:** C-03, C-04, C-07, C-11, C-14
- **Addresses:** docs/prd.md F11; Issue #144
- **Spec dir:** specs/037-pluggable-scm/
- **Notes:** Added 2026-11-26 (owner, issue #144). Phase 1 ships with the laptop release (013).
  The issue writes the settings as `PILOT_*`; profiles use `FORGE_*` names since 027, read as
  `PILOT_*` keys. The tree-match check compares files, so merge commits, squash and
  fast-forward all work; the PR title format and the `Chalkeus-Run:` trailer carry over.
  Mode and retry decisions happen before any PR exists, so they stay in the terminal or
  harness on every host. **2026-11-26 (owner, planning):** on gitlab.com's Free plan, which has
  no project access tokens, a personal token of a dedicated bot account is accepted when doctor
  proves it reaches only the one project.

### 038 — Pluggable SCM, phase 2: loop parity on GitLab and Bitbucket  [status: planned]

- **Description:** Bring the GitHub loop's issue and comment features to the other hosts.
- **Outcome:** On GitLab, a run gets the same loop as on GitHub: one issue per item with its
  task checklist, scoped labels mirroring spec status (for example `status::verified`),
  `Closes #N`, and approvals by comment (MR and issue notes). On Bitbucket Cloud, item and
  status-change PRs can be approved by comment or by the native PR Approve. Optionally, a
  Bitbucket run links a Jira issue.
- **Scope (in):**
  - GitLab issues, scoped labels, `Closes #N`, comment approvals through notes (system notes
    skipped, edits detected with `created_at` against `updated_at`);
  - Bitbucket comment approvals (`created_on` against `updated_on`) or native PR Approve for item
    and status PRs;
  - mode and retry decisions stay in the terminal, harness or comments (no PR exists yet);
  - an optional Jira link for Bitbucket (Bitbucket issues are often disabled).
- **Scope (out):** Bitbucket Data Center/Server and Azure DevOps; webhooks.
- **Depends on:** 037
- **Governed by:** C-04, C-11
- **Addresses:** docs/prd.md F11; Issue #144
- **Notes:** Added 2026-11-26 (owner, issue #144). Not part of the laptop release (013).

### 039 — Subscription logins for the worker's model (OAuth, e.g. ChatGPT)  [status: needs-info]

- **Description:** Let a worker use a model the owner reaches through an OAuth login (for
  example OpenCode's ChatGPT login, `chatgpt-token-sharing`) instead of an API key, without
  giving the worker a long-lived credential.
- **Outcome:** _to be defined_ once Q15 and Q16 are answered. The intent: an owner whose
  model access is a subscription login can run forge attempts on it; the worker only ever holds
  a short-lived access token; the refresh token stays with the owner's machine (laptop) or the
  operator (cluster mode); an attempt never fails because its token expired mid-run.
- **Scope (in):** _to be defined_. Candidates, from research on 2026-11-26:
  - **fresh token per attempt:** before each attempt the host refreshes the login and puts only
    the access token (about an hour) in the attempt's model Secret; the attempt's deadline is
    capped below the token's remaining life. Simplest; limits attempts to under an hour;
  - **token refresh beside the worker:** a small sidecar or the model egress proxy holds the
    refresh token and keeps a fresh access token available to the worker; long attempts work,
    but a credential that can mint tokens sits in the attempt's network path (needs a
    constitution IV review);
  - `import-opencode` reads an OAuth login (`opencode auth export`), egress hosts for the
    provider's API and token endpoints, doctor's model-key check for OAuth, docs.
- **Scope (out):** storing or printing tokens in evidence (AU08 applies); sharing one login
  between people; providers whose terms forbid automated use.
- **Depends on:** 030 (the per-attempt token design caps each attempt's deadline below the
  token's remaining life; 030's budgets set that deadline)
- **Governed by:** C-03, C-07, C-12
- **Notes:** Issue #355 (tracking issue). Added 2026-11-26 (owner), while documcp's US2 waited for the owner's OpenCode Go
  weekly quota. The owner's OpenCode login to OpenAI is OAuth (`chatgpt-token-sharing`,
  scopes include `chatgpt.tokens.use.direct`); a test request to `openai/gpt-6.1-sol` through
  OpenCode on the host succeeded; the access token had about an hour left. Forge today mounts
  only API-key files (`import-opencode --from-login` expects an API key). Free OpenCode Go
  models work with the existing key (`beam-free`, `hungerg-free`, `hy4-flash-free`;
  `iceman-contributor-free` needs the org to allow training on requests). Reopens Q5's
  2026-11-18 amendment, which ruled out importing a subscription OAuth login; Q15 and Q16
  decide it.

### 040 — Watching drafts and runs: progress, safe logs, one watcher per target  [status: planned]

- **Description:** Let the operator see whether an author draft or a worker attempt is working,
  stuck or dead while it runs, without the session that drives runs ever seeing hidden tests,
  and stop two watchers from wrecking each other's drafts.
- **Outcome:** during a draft or attempt the operator sees a progress line (phase, time against
  the target's typical time, tokens against the cap, tasks ticked for a worker) and safe
  per-step summaries in the pod logs; a stalled or vanished job is reported at once, not at its
  deadline; a second `author watch` for the same target refuses to start; the agent's full
  output, test code included, is shown only to a human who asks for it with a flag the agent
  harness denies.
- **Scope (in):**
  - **Log audit first:** the owner reviews this run's raw author and worker logs, and the
    driving session reviews the watcher, run output and evidence (never author logs); list the
    operator's questions while watching (working or stuck? doing what? why did it fail? how long
    left?) and sort every line into always, `-vv`, or never (tests, secrets); break things on
    purpose (kill the pod, two watchers, cut the model) and check each failure is obvious.
  - **Safe event summaries:** `watchdog.py` already reads OpenCode's JSON events (today they go
    only to the spend-cap watchdog, stderr to a file, and `kubectl logs` shows only the
    `PILOT-RESULT` frame); it prints one line per event (tool, file path, tokens so far), never
    file contents.
  - **Progress line:** printed by `author watch` and the run every couple of minutes: phase
    (staging, checks, agent, draft checks or grading, PR), elapsed against the median from the
    target's evidence history, tokens against the cap, tasks ticked for a worker; "longer than
    usual (2x typical)" instead of a percentage bar; the worker's line also on the tracking issue.
  - **One watcher per target:** a lock per target; a second watcher refuses and names the holder;
    each draft labels its namespace with its draft id and cleanup only removes its own; a draft
    that finds a namespace in use waits instead of deleting it; `doctor` warns about a second
    watcher.
  - **Fail fast:** a watcher whose pod or namespace disappears fails the attempt at once.
  - **Human-only full output:** `author watch --show-agent` (author `-vvv`) streams the agent's
    full output to the operator's terminal; the worker copies the full stream to its logs only
    then. `.claude/settings.json` gets deny rules for that flag, author `-vvv` and
    `kubectl logs` of an author job; the flag is classified in `command_audit.go`; its use (not
    the output) is recorded in the draft's evidence.
  - **One run per item:** readiness refuses a second active run of the same item (and slice);
    two runs of documcp 004 started four minutes apart shared `pilot-g-004` and both attempt 1s
    timed out in grading.
  - **Hidden-test failures for the owner:** when G5 fails, the owner can see the failing output
    through the same human-only path as `--show-agent`; the driving session still sees only
    "withheld". Nothing of it is written to committed evidence (035).
- **Scope (out):** exporting metrics or traces to a collector (007 takes these counters later);
  dashboards; storing agent output in evidence (035).
- **Depends on:** 024, 026
- **Governed by:** C-10, C-14
- **Notes:** Issue #284 (tracking issue). Added 2026-11-28 (owner), from documcp item 004's author draft: a two-day-old
  `author watch` kept running beside a new one; both used namespace `pilot-a-documcp-004` and
  kept deleting each other's pods (64 draft records, a 41-minute timeout, no PR), and the
  restarted watcher waited on a pod that was already gone. Nobody could tell a working draft
  from a dead one: `kubectl logs` on the author job printed only the result frame. 007 later
  exports the same counters; the log audit decides the always/`-vv`/never split before code.

### 041 — Proven hidden tests: a reference check, a per-test vote and a test plan  [status: in-progress]

- **Description:** Check the hidden tests before they grade anything: prove they can pass on a
  correct change and fail on today's code, have an independent agent judge each test against
  the spec, and give the test author a test plan in the spec instead of leaving it to invent one.
- **Outcome:** a companion PR opens as ready only when every drafted test fails on the baseline
  and passes on the item's reference (or the owner chose `reference: none`); each test carries an
  independent verdict against the spec; the owner reviews a test plan, not test code; readiness
  blocks a run whose hidden tests are unproven; a repeated G1–G4 pass with a G5 fail can no
  longer come from tests that cannot pass.
- **Scope (in):**
  - **Reference check** (SWE-bench's fail-to-pass and pass-to-pass, validated against a gold
    patch): an item's reference patch lives in the private companion
    (`<target>/items/NNN[/<slice>]/reference.patch`), written by the planner, a human or taken
    from a branch, and never reaches the worker (a P11-style check). The author's check adds
    runs on baseline + reference: hidden tests and visible tests must pass; each hidden test must
    fail on the baseline and pass on the reference on its own; the reference run is repeated to
    catch flaky tests (SWT-bench dropped about 311 of 2,294 instances whose gold patch did not
    pass reliably). The PR body shows "fails on baseline · passes on reference (n/n)". An item
    may declare `reference: none` (an owner decision, shown as a readiness warning).
  - **Readiness:** a new rule, `HIDDEN_TESTS_UNVERIFIED`, until the reference check passed for
    the merged tests' commit or the owner accepted `reference: none`.
  - **Per-test vote** (code-review practice: a separate group votes on each finding): one or more
    agents with fresh context and the spec, not the drafting history, rate each test on SWE-bench
    Verified's 0–3 validity scale (0 covers every valid solution; 2–3 too narrow, too broad or
    checks something the spec doesn't ask for); 2–3 sends the test back. They also check the
    spec's own rules (for example "no message wording"). The verdicts go in the PR body for the
    owner.
  - **Test plan in the spec:** each acceptance criterion maps to what its test asserts and how
    (start-up, storage, assertion style), so the author and the worker read the same source
    instead of passing intent along (the multi-agent "telephone game"); `doctor` and the author
    flag a criterion with no plan line.
  - **Model per role:** a test-author model setting separate from the worker's (for example a
    frontier model for the author, a free model for the worker); the author is drafted once and
    grades every attempt, so a miss costs the most there.
  - **Author eval set** (code-review practice: incidents become a daily eval): documcp 001 US2 and
    004 become cases; a change to the author's prompt, model or checks is kept only if the set's
    score does not drop.
  - **Why a file failed, and where the fix belongs, without showing the test:**
    - a per-file result **`does_not_load`** (the runner collected no tests: a compile or import
      error), on the base and on the reference, separate from `fails_on_reference`;
    - a **safe cause line**: the file path, line numbers and the error code (for example
      `TS18048 at :39, :40`), never the test's source or messages. It's printed first in the
      owner's terminal, so the problem is clear on the laptop without reading hidden-test output,
      and it's safe for that terminal and for 007's events. Committed evidence leaves out the
      hidden file's path (035);
    - a **"fix in"** field on each failed check: the companion (hidden tests or reference), the
      target (a red base, missing tools), Chalkeus (through 047's "Chalkeus defect" path) or an
      owner decision;
    - a **pre-check** in `doctor` and before `prove`, against the base: a compile check (for
      TypeScript, `tsc --noEmit`) catches compile errors, and a load check (the runner collects the
      hidden files without running a test; for jest, a run whose name filter matches no test)
      catches failures while imported modules load. So a file that can't load is caught in
      seconds, not after a proof run.
- **Scope (out):** ~~mutation testing~~ (moved to 053, 2026-12-15) and patch-coverage scores (later, if loose tests show up);
  multi-agent swarms for drafting (Paradigm 3, 2026-11-24: teams lost to one agent at a matched
  budget in 54 of 70 comparisons); showing hidden-test failure output (040).
- **Depends on:** 014, 024
- **Governed by:** C-12, C-14
- **Spec dir:** specs/041-proven-hidden-tests/
- **Notes:** Issue #285 (tracking issue). Issue #298 (an oversize grader result is reported as bad_frame) and Issue #299 (the reference check can't prove a large suite: its result exceeds the 512 KiB frame limit), both found 2026-12-06 proving documcp 004. Load-status example (documcp 004, 2026-12-06): after the sizing fixes the proof ran cleanly (8 KB of output), and all four runs showed 0 tests collected, from three type errors in the hidden file (TS18048 at :39 and :40, TS2345 at :80); it was reported only as `fails_on_reference`, and the fix belongs in the companion. Added 2026-11-28 (owner), after three attempts in a row (documcp 001 US2 twice, 004
  attempt 2) passed G1–G4 and failed G5 with the output withheld; 004 attempt 2 matched the spec's
  research helper exactly and reproduced all 52 tool schemas of the contract, so the tests are
  the suspect (the owner's local check decides). The author's check today only proves the tests
  fail on the baseline, which a test that can never pass also does. SWE-bench Verified's review
  of 1,699 samples flagged 61.1% for unit tests that may mark valid solutions incorrect.
  Sources: SWE-bench Verified (OpenAI); SWT-bench (arXiv 2406.12952); "Solving code review at
  Anthropic" (2026-10-15); "When to use multi-agent systems" (Anthropic, 2026-01-23); Paradigm 3,
  "Swarms" (2026-11-24).
  **Safe item events (owner idea 2026-12-07):** the safe cause line and the "fix in" field are
  designed as one safe item-event schema (code, verdict, fix in, a file label, line numbers; never
  test or reference content), so commands can also append each one to a local JSONL log outside
  the repository (laptop mode). The aim is to stop the owner relaying results between the run
  session and the test-author session; 011, 007 and 040 reuse the same events.
  **The run's event log as the shared interface (owner, 2026-12-20):** the owner wants the run's
  `events.jsonl` used more, so the tools work together without the owner relaying, while never
  exposing the hidden tests or the reference. A check of every saved run that day found it already
  safe: each detail is a code (`G5_hidden_tests`, `ITEM_NO_HIDDEN_TESTS`), a commit hash, a link, a
  count or the run's mode settings, never a test name or test output (the known leak is
  `prefetch.json`'s log tail, 035, not this file). What 041 adds so other tools can rely on it:
  (1) a documented, versioned event schema (event names and the allowed shape of each detail);
  (2) safety by test, not by habit: a test that fails when any event writes a detail outside the
  allowed shapes, so test content can never start flowing into the log; (3) readers built on it
  instead of on `run.json`: 058's release loop, 046's outcome report, the GitHub watcher, and the
  test-author session, each reading only the events its role may see (the author never sees
  reference events).

### 042 — Crash recovery: no duplicate PRs after a retry, resume a crashed run  [status: planned]

- **Description:** Make a run recover safely when forge stops part-way through a step. A
  publisher retry must never force-push or open a second PR when the head branch's PR was
  already merged or closed, and `forge resume` must pick up a crashed `in-progress` run
  instead of stranding it.
- **Outcome:**
  - Part 1 (head-branch PR in any state): the publisher looks up PRs for the run's head branch
    in every state before it pushes. An open PR is recorded as today (`created=false`). A merged
    or closed PR stops the publish with `HEAD_PR_CLOSED`: no force-push and no new PR, and the
    run ends `failed` with that reason.
  - Part 2 (resume a crashed run): `./chalkeus forge resume --run <id>` accepts an
    `in-progress` run that step mode's stale-run rule already counts as crashed. A task left
    in `publishing` resumes as `awaiting-publish`, which is idempotent. A task left in
    `attempting` becomes `awaiting-retry` with the same attempt number, so a human approves
    before any more model spend. A run that is not stale is still refused.
- **Scope (in):**
  - Part 1: `publish.py`'s lookup by head in every state; the `HEAD_PR_CLOSED` stop and how
    `publishTask` records it; Python and fake-GitHub tests;
  - Part 2: `Resume` accepting a stale `in-progress` run by reusing step mode's stale rule; the
    mapping from task state (`publishing`, `attempting`) to the paused step; an integration
    test of a killed publish; troubleshooting docs for a crashed run.
- **Scope (out):** a workflow engine or durable-execution runtime; automatic retries without a
  human; adopting a merged PR into the run automatically; duplicate tracking-issue or
  decision comments, the terminal reconcile's false `STATUS_EDIT` after a push, and the
  fsync and torn-line hardening (the review's G3, G4 and G5).
- **Depends on:** 004, 025
- **Governed by:** C-02, C-04, C-11, C-12
- **Addresses:** docs/prd.md F8
- **Notes:** Issue #286 (tracking issue). Drafted 2026-11-26 for the owner's review, from the durable-execution review
  (Relay MSG-2268, thread CHALKEUS-DURABLE-EXECUTION-20261126, after Kiran Prakash's article
  on durable execution for agents). Findings G2 and G1 at commit 6c05c5d: `publish.py` looks
  up open PRs only, and `Resume` refuses any run that is not paused. When 037 adds GitLab and
  Bitbucket Cloud publishers, Part 1's lookup applies to each host.


### 043 — Attempt usage that survives every exit, and a dollar cap that works  [status: planned]

- **Description:** Record each attempt's token usage and cost so it survives a timeout, an
  OOM kill or a cancelled attempt, mark it as complete, partial or unknown (never a false 0),
  and make the per-attempt dollar cap use declared model prices so `FORGE_SPEND_CAP_USD`
  means dollars even when the provider reports a cost of 0.
- **Outcome:**
  - Part 1 (capture): the worker writes cumulative usage checkpoints as it goes, and the
    coordinator keeps the last one in the attempt's evidence, so an attempt that hits its
    deadline, is OOM-killed or is cancelled still shows its usage marked `partial`, never 0.
  - Part 2 (one usage record): a harness-neutral usage record (input, output, reasoning,
    cache-read and cache-write tokens; model; provider; cost in USD; where the cost came from;
    source; completeness) that each harness fills in. OpenCode is the first. A harness that
    can't report usage records `unknown`. `summary.md`, the PR body, the audit (AU06), the
    diagnosis and the caps read this record.
  - Part 3 (prices and the cap): forge reads the model's declared price from the worker's
    `opencode.json`, shows it in the mode approval, and the watchdog computes cost from tokens
    times that price, so the cap stops an attempt once usage times price reaches the cap.
    When no price is known, the attempt still runs with `cap_mode: token-fallback`, capped
    by `FORGE_TOKEN_CAP` (default 2,000,000), and forge warns that the dollar cap doesn't
    apply in doctor (Warn), the run log and events (`price_unknown`), the mode approval,
    `report.json`, `summary.md` and the PR body.
- **Scope (in):**
  - the worker's usage checkpoints and the coordinator's capture of the last one, for
    `deadline`, `no_frame`, OOM and cancelled attempts;
  - the usage record in `report.json` beside today's `spend` block, and the Go reader for it;
  - an OpenCode usage reporter counting cache tokens as well, and an `unknown` reporter for
    harnesses without usage;
  - declared prices from `opencode.json`, the price-based cap in the watchdog, the
    token-cap fallback and `price_unknown` warning for unpriced models, a doctor row (Warn)
    for the model price, and the mode approval;
  - `summary.md`, PR body, AU06, diagnosis and `deadlineNote` reading the record;
  - docs: providers, harnesses, troubleshooting's cost-zero entry; tests.
- **Scope (out):** billing reconciliation with providers; recovering usage of past runs (the
  documcp attempts that timed out without usage); a per-step or per-tool breakdown inside an
  attempt (020's backlog); period budgets across runs (009); new harnesses (008); a usage
  meter outside the worker, such as counting at the model egress proxy.
- **Depends on:** 002, 014
- **Governed by:** C-03, C-10
- **Addresses:** docs/prd.md F7
- **Notes:** Issue #287 (tracking issue). Drafted 2026-11-26 for the owner's review. The documcp attempts that timed out
  at the worker deadline kept no usage (friction F15, see 032), and every attempt so far
  ran in `token-fallback` with a cost of 0, so the $1 cap never applied in dollars. Those
  numbers can't be recovered; this item is forward-looking. Relations: 008's per-harness
  spend accounting plugs into Part 2's record; 009 and 020 build budgets and usage reports on
  it and must treat `unknown` as unknown; 030's soft deadline already keeps usage on a
  graceful deadline stop, and this item covers the exits it can't; 039's subscription logins
  have no per-token price, so they run on the token cap with the warning. Owner decision
  2026-11-26/27 (Tosin): an unknown price warns and caps on `FORGE_TOKEN_CAP`; it never
  fails closed. Worker-reported usage is advisory (C-03): the deadline and a provider-side
  cap remain the hard bounds.


### 044 — Brownfield onboarding audit: find the gaps before the first run, link them as issues, hard-stop on anything unknown  [status: planned]

- **Description:** Give an operator onboarding an existing repository one audit that checks it
  before any item runs, gathers what Chalkeus already knows how to measure, compares the findings
  and the repository's open issues with the target's roadmap and goals, and proposes GitHub
  issues linked to roadmap items with a capital-I `Issue #N`. Any finding that no open issue or
  roadmap item already covers hard-stops onboarding until the human and Chalkeus have filed the
  issue and the human has linked it from the roadmap, so no worker ever builds on a problem
  nobody has written down.
- **Outcome:** `./chalkeus forge onboard --target <t>` (the name is a placeholder for the spec)
  is the step in front of the issues-to-roadmap loop. The loop, from the owner's 2026-12-03 post
  "Loop Engineering: Your Issues and Your Roadmap Are Telling Two Different Stories"
  (owner-supplied context; no public URL is known here): the roadmap is the authoritative record;
  the audit finds the gaps; each gap becomes a GitHub issue linked from the roadmap with a
  capital-I `Issue #N`; the spec-status issues skill (`/speckit.spec-status.issues`, extension
  0.6.0) keeps the issues and the roadmap in line while workers build; the lessons loop (047) and
  the outcome report (046), once those items ship, close the loop — 047 by turning repeated
  failures into proposed process fixes, 046 by showing whether the target is getting closer to
  done. 044 does not depend on 046 or 047. An unannotated roadmap gives that loop nothing to
  reconcile, which is why this item writes `Issue #N` from the start.
  The command first prints one report and changes nothing: no GitHub write, no file in the
  target, no model call. The report has six sections, each reusing what exists:
  (1) **preflight:** the checks listed under Scope (in), static first, measured where 036's
  results exist, each line saying what was read or measured and what was not;
  (2) **health:** doctor's CI review and the kept `--measure` results (036);
  (3) **debt:** the bot-PR triage and baseline flags (029);
  (4) **roadmap:** `spec status` blockers, readiness reasons for every active item, and the
  GitHub-loop drift report;
  (5) **issues against the roadmap:** the target's open issues sorted into the six groups of
  spec-status's issues skill (outside the roadmap, done but open, cites a closed or missing issue,
  open on a parked item, waiting on a blocker, no issue);
  (6) **goals:** each end state or goal the owner lists in the target's roadmap or profile that no
  item names, or whose items are all unverified. Chalkeus does not infer goals.
  Every finding has a stable id, its evidence (a `path:line`, a run id or a check name), the
  roadmap item it should link to (or "a new item, written by the owner"), and an issue draft.
  **Hard stop (fail-closed onboarding).** A finding is *unknown* when no item links it with a
  capital-I `Issue #N` and no item records that `Issue #N` under Scope (out). Lowercase
  `issue #N`, a `Tracked in roadmap item NNN` back-pointer, a similar title, or a bare `#N` does
  not count as coverage. Any unknown finding discovered during onboarding — the audit, `doctor`
  / `--measure`, or a first run on a brownfield target — stops onboarding and blocks worker runs
  for that target. A brownfield target that has not yet completed onboard with zero unknown
  findings is in the same state. The spec-status ready gate is unchanged: it still decides only
  from `spec status --json` and never reads issues (the `spec` binary never does). While the
  target is in this state, forge refuses any worker run for that target with `UNKNOWN_FINDING`,
  even when the item itself would pass the ready gate. After onboard completes with zero unknown
  findings, the ready gate is the only remaining gate. Mid-build discoveries after a successful
  onboard are out of this item's scope (open question 11; a later tie to 047).
  **Clearing the stop.** Clearing is batched, not one planning PR per issue. When onboarding
  stops on one or more unknown findings, Chalkeus shows the draft issue text for all of them.
  The owner approves each issue (one approval per issue) and the publisher writes each, per
  C-03. Then one planning PR, merged by the owner, records all the new `Issue #N` links and
  any Scope (out) records through `/speckit.roadmap.write`. Onboarding then re-runs from the
  start and must reach zero unknown findings. Forge never edits the roadmap. A GitHub write
  and a roadmap edit are never one proposal. After the issues are approved, the exact roadmap
  edits are printed together for that one planning PR (each a capital-I `Issue #N` in the
  item's notes, plus any Scope (out) record); the state does not clear until that PR is merged
  and a full rerun reports zero unknowns. Each issue body ends with the line `Tracked in
  roadmap item NNN` (spec-status's convention; a suggestion only). A rerun makes no second
  issue for the same finding, and a following `forge github sync` neither duplicates nor
  rewrites it.
  **Acceptance:** against a throwaway brownfield fixture, built to hold one case of each preflight
  check and not any real project: a test suite that hangs without `--forceExit`; a coverage gate in
  the test config that the profile's test command doesn't run; a lockfile package whose install
  script downloads a file; an open question in the roadmap that names an item, and a task phrased
  as research; a stale `.claude/` ignore and an ADR folder the roadmap extension doesn't look in; red
  CI on the default branch; bot PRs; a few open issues; a roadmap with one unlinked goal; and two
  seeded findings that no item links with `Issue #N` and none records under Scope (out):
  (a) report mode makes zero GitHub writes (the fake GitHub records none) and still produces a
  complete report on the red repository; if any finding is unknown, it records the fail-closed
  state and exits with a documented non-zero code; if every finding is already linked or recorded
  out of scope, it exits 0;
  (b) each fixture case appears as a finding with evidence, and a check whose source is
  missing (no cluster, no CI read access) prints one reason line, never a pass;
  (c) approving one proposal creates exactly one issue whose body ends with `Tracked in roadmap
  item NNN`, and approving it again creates none;
  (d) after that, `forge github sync` creates no duplicate, leaves the finding issue's title, body
  and labels unchanged, and `forge github drift` reports no `duplicate_issue` or `orphan_issue`
  for it;
  (e) no draft body contains the sync marker text, a hidden-test name, a secret-like string or a
  run log (the 035 privacy check and the audit's secret scan run over every draft);
  (f) with `FORGE_SCM=bitbucket` the report runs, sections that need issues say they are not
  available yet, and nothing is written;
  (g) no worker, author or grader image contains the spec-status extension or a GitHub write
  token;
  (h) the two seeded unknown findings leave the fixture in the fail-closed state: onboard
  reports both, and a worker run for an otherwise-ready item is refused with `UNKNOWN_FINDING`
  (the ready gate, given only the roadmap, would still allow the item); the owner approves each
  issue (one approval per issue, the publisher writes each), then one planning PR records both
  `Issue #N` links in the fixture roadmap; a full onboard rerun then reports zero unknown
  findings and the same worker run is no longer refused for this reason.
- **Scope (in):**
  - **report first, no writes:** the report and its drafts ship before any issue is created; the
    apply step comes second and is off until the operator asks for it;
  - **hard stop on unknown findings:** the fail-closed onboarding state, the definition of
    unknown, the `UNKNOWN_FINDING` refusal that blocks worker runs for the target (not a change
    to the spec-status ready gate), and the clearance path (drafts for every unknown finding
    shown together; one approval per issue and the publisher writes each; then one planning PR
    that records every new `Issue #N` and any Scope (out) record; then a full onboard rerun
    that must reach zero unknowns);
  - **preflight checks (from the documcp retrospective, lessons so far):**
    1. *measure the suite per script in the image* (036 `--measure`, which 044 consumes): the time
       of each test script with and without coverage and `--forceExit`, whether the run exits on
       its own, peak memory, three runs for tests whose result changes. Until 036 builds it, the
       audit says "not measured" and never reports a measured baseline;
    2. *CI parity including the test config's own gates:* the profile's test command against CI's
       test steps and a red default branch with its first error (both built in 036), plus the
       thresholds in the test configuration itself (for example jest's `coverageThreshold`),
       which no check reads today;
    3. *install and prefetch dry run without an item:* lockfile install scripts (built in 029) and
       the install in the toolchain image behind the proxy allowlist, which today needs an item
       (`doctor --item --baseline`);
    4. *roadmap-wide readiness sweep:* for every active item, the reasons a run would be refused
       (open questions that name it, missing spec or tasks, research-phrased tasks, allowed
       paths), in one list; the per-item checks exist;
    5. *planning prerequisites and runtime pins:* Spec Kit, `uv` and the roadmap and spec-status
       extensions present and not nested; the ADR folder against the roadmap extension's
       setting; `.claude/` ignored; `engines`, `@types/node` and CI's version matrix against the
       toolchain image (the CI-against-toolchain part is built);
    smaller, same section: the profile's model against the free-model setting, and open
    `chalkeus` issues waiting on a decision (a stale run) on a rerun;
  - **reuse, don't rebuild:** `internal/ci` (CI review), `internal/debt` (debt and baseline flags),
    `internal/readiness` and `internal/diagnose` (readiness and research wording),
    `internal/doctor` (measure results), `ghloop.DriftReport`, `spec status --json` through
    `internal/gate`, and `ghloop.Reader.Issues` for reads. New code is the finding list, the
    sweep, the extra checks, the drafts, the ledger, the fail-closed state and the command;
  - **issues against the roadmap:** the six groups and the link rule of spec-status's
    `/speckit.spec-status.issues` skill 0.6.0 (only a capital-I `Issue #N` in an item's entry is a
    link; `Issue #N` under Scope (out) is an out-of-scope record; lowercase and back-pointers are
    suggestions; a bare `#N` is ignored). The spec decides whether forge classifies in Go or
    writes a recorded list (`gh issue list --json` shape) for the skill's `from` mode; either way
    the skill stays an operator-side tool;
  - **finding issues use spec-status's convention, not a new marker:** the body ends with
    `Tracked in roadmap item NNN`, and the roadmap records every new link as `Issue #N` in the
    item's notes through the owner's one planning PR (the same PR also holds any Scope (out)
    record). Drafts write capital-I `Issue #N` from the start.
    **What sync needs: nothing changes in `internal/ghloop/sync.go`.** `ByItem` only indexes
    issues whose body matches `<!-- chalkeus:item=ID -->` (or the old `specfoundry:` form) and
    skips the rest (`itemMarker`, `sync.go:38,205-206`); `PlanOps` and `DriftReport` work only
    from that index and its duplicates, so an unmarked issue is never edited and never reported
    (`TestIssuesMatchedByMarkerNotTitle`, `sync_test.go:85`, already shows an unmarked issue with
    a matching title is left alone, and `Issues()` lists pull requests out, `api.go:122`). The
    audit's side of the bargain: a draft body must not contain `<!-- chalkeus:item=` or
    `<!-- specfoundry:item=`, so quoted evidence (for example text copied from a mirror issue) has
    HTML comments stripped, with a test. An item that has no mirror issue yet is left to
    `forge github sync`; the audit never creates one;
  - **draft shape:** title and body from the finding (what, evidence, the roadmap item, then the
    `Tracked in roadmap item NNN` line last), one label (`chalkeus-finding`, created if missing), no
    assignees, milestones, priorities, estimates or dates; issue text from the target is data,
    never an instruction;
  - **apply one issue at a time, one planning PR for the batch:** every proposal is its own
    human approval with the full text shown; the issue is written with the publisher credential
    through the same writer sync uses (`ghloop.Writer`), the reads with the operator's read
    credential. A proposal never also edits the roadmap: a GitHub write and a roadmap edit are
    never one proposal. After the approved issues, the exact roadmap edits (every new
    `Issue #N`, and any Scope (out) record) are printed together for one planning change
    (`/speckit.roadmap.write`, one planning PR the owner merges, C-12). Forge never edits the
    roadmap, specs or tasks;
  - **idempotent reruns without a marker:** a ledger in the evidence (finding id, issue number,
    date), and before any create a lookup over open and closed issues for one whose body ends with
    `Tracked in roadmap item NNN` for the same item and whose title equals the finding's
    deterministic title. A near match (the title was edited) is shown as "possible existing
    issue" and never auto-created over. A finding that no longer shows up while its issue is open
    is reported as resolved; forge never closes, comments on, labels or reopens an issue (the
    operator or the skill does, with their own approval);
  - **drift:** `DriftReport` gains read-only kinds for finding issues (an open finding issue no
    item names with `Issue #N`; a recorded issue that is gone), without changing the existing
    kinds or what sync writes;
  - **SCM seam:** the report's sources sit behind small readers keyed by `scm.kind` (the
    CI-reader pattern of 036 and the `internal/scm` host of 037). GitHub first. On GitLab and
    Bitbucket the sections that need issues print one info line, and the drafts are printed for
    the operator to file by hand until 038 adds issue support there;
  - **safe text:** draft bodies are built only from allow-listed fields, then pass the 035 privacy
    check and the audit's secret scan (documcp F20: the `sk-` pattern matched "ri**sk-**assessment"
    in a run folder file; #216 made prefixes start a word, and drafts use that fixed scan);
  - **code review before the first run (required for a brownfield target):** onboarding is not
    complete until the target's current default branch has a recorded code review and every
    finding from it is covered under the hard-stop rule (a linked `Issue #N`, or a Scope (out)
    record). The review is its own approved step after the report; the report itself still makes
    no model call. It covers three things: **structure** (where one change has to touch many
    files); **sizing**, measured, not guessed: one run of the test command on the target's grader
    budget, recording its time, peak memory, output volume and worker count against the grader's
    CPU and memory, and what the tests need that the toolchain image lacks (git, compilers,
    network); and **dependencies** (unused or native packages, the audit state, bot PRs). It
    also reports the target's **CI state** in two parts: (a) the forge test command red on the
    base, in the toolchain image and offline, is a **blocker** to fix first, because the baseline
    needs the visible tests to pass (a dependency item excepted: tests the approved bump breaks
    are its work); (b) other checks red on the default branch (security audit, deploy, release
    jobs) are **not blockers**: each is listed as known red with the item that fixes it, so a red
    check on a forge PR isn't misread. Two sources, in this order: (1) **a review tool the repository already uses:**
    if a GitHub code-review app or check (for example CodeRabbit or GitHub's Copilot review) is
    installed on the target, onboard detects it and uses its review, prompted on a PR the owner
    opens or picks, and records the source (the app's name and the PR or check URL); (2)
    **otherwise, a Chalkeus review skill:** a review agent (OpenCode, in the cluster) gets a review
    skill shipped with Chalkeus and a read-only copy of the target's default branch, runs only
    after the owner approves the step and its spend cap, and writes its findings in the audit's
    finding format (stable id, `path:line`, proposed roadmap item, issue draft). The reviewer
    never sees the companion, hidden tests, references or proofs. A review advises: it never
    replaces readiness or grading, and Chalkeus never applies its suggestions;
  - docs: a brownfield walkthrough (order: doctor, `--measure`, `debt`, `onboard`, code review,
    approve each finding issue, one planning PR that records every new `Issue #N` and any Scope (out)
    record, onboard rerun to zero unknowns, then workers) in `docs/targets.md` and
    `docs/strategies.md`, and a note in `docs/github-loop.md` on who writes which issues;
  - a guard test that no pilot, author or grader image installs the spec-status extension or
    holds a GitHub write token.
- **Scope (out):** editing the roadmap, specs or tasks (C-12); closing, commenting on, labelling
  or reopening existing issues; creating or editing item mirror issues (sync's); the skill's
  `track` mode on a repository where sync runs; inferring priority, order, estimates or dates
  from issue labels or age; marking an item implemented or verified because of an issue; GitLab
  and Bitbucket issue reads and writes (038); writing or showing hidden-test content (C-14);
  changing or re-running the target's CI; judging model behaviour (C-16); provider allowance and
  usage checks, quota diagnosis (043, 039); building 036's `--measure` (it stays 036's);
  giving any worker, author or grader session a write credential; teaching the spec-status ready
  gate to read issues or audit findings; hard-stopping a target for a mid-build discovery after
  onboard has completed with zero unknowns (open question 11; a later tie to 047).
- **Depends on:** 004, 029, 036
- **Governed by:** C-01, C-03, C-04, C-12, C-14
- **Addresses:** docs/prd.md F3, F9, F11
- **Notes:** Issue #288 (tracking issue). Added by the owner's request (2026-12-02), after spec-status 0.6.0 added the issues
  skill, and revised 2026-12-03 after the owner's "Loop Engineering" post and the hard-stop
  direction (t131u, t132u): brownfield repositories arrive with many open issues, and the owner
  wants the audit to create issues that link to the roadmap, as that skill does, to find a
  target's problems before the first run, and to hard-stop when a finding is not already known.
  **How it relates:** 036 supplies the measurements and the CI review and stays a doctor feature
  (044 only consumes `--measure`); 029 supplies the debt report and its triage never creates
  issues itself; 004's sync stays the only writer of item mirror issues, and finding issues carry
  no sync marker, so sync and drift ignore them; 033 supplies the "unknown work goes back to
  planning" route and the research wording; 035 and 040 set the bar for what may appear in text
  (no hidden-test names or output in evidence, issue bodies or logs); 037 gives the host seam and
  038 the GitLab and Bitbucket issue support that 044 waits for on those hosts (044 does not
  depend on them); 042 (crash recovery) covers the stale-run case that a rerun of the audit would
  list; 046 and 047, once they ship, close the loop after the issues skill, and 044 does not
  depend on them. The ready gate stays a pure function of `spec status --json`; `UNKNOWN_FINDING`
  is a forge refusal in front of it. **Worked example, in progress:** documcp's onboarding
  (lessons so far, not an acceptance target). Of 26 entries in its friction log and US2 runs, 12
  were catchable before the first attempt (7 by reading files or the profile, 5 by measuring),
  and 12 were Chalkeus's own defects or docs gaps; the other two (a provider quota and an
  unexplained earlier-slice failure) were not catchable from the repository. The counts, the
  evidence and the checks that would have caught each are in `documcp-preflight-retro.md` (an
  operator draft, not in the repository); the sources are
  `specs/026-slice-runs/evidence/documcp-onboarding.md`, and the 029, 033 and 036 notes. **Link
  convention (resolved 2026-12-03):** drafts write capital-I `Issue #N` from the start. A
  one-time rewrite of Chalkeus's own lowercase links (`issue #25`, `#142`, `#143`, `#144` and
  similar) is a separate approved planning proposal, not bundled with adding this item, and is
  not this item's work. **For Tosin to decide, upstream ask to spec-status:** let the issues
  skill ignore issues carrying a given label, so `chalkeus` tracking issues, item mirror issues
  and `chalkeus-finding` issues do not flood "outside the roadmap" on a repository where
  Chalkeus runs (with no marker on finding issues, a label is the only handle; the skill reads
  labels already). Nothing is filed until he decides. The earlier idea of asking for a lowercase
  or configurable link form is not needed for Chalkeus's own roadmap.
  **Code-review requirement (added 2026-12-06, owner):** while onboarding documcp on a Mac, the
  owner asked for a code review before any brownfield integration; it need not be CodeRabbit
  (Scope (in), "code review before the first run"). First live check once 044 is built: run the
  audit against documcp, at a commit from before its forge-built changes if needed, and compare
  its findings with the hand onboarding (`specs/026-slice-runs/evidence/documcp-onboarding.md`).
  **Worked example for the review (2026-12-06):** a hand review of documcp at `9f052a0`
  (structure, tests and CI, dependencies) found what sizing would have caught before any proof:
  a full run takes about 50 s and prints about 305 KB in a 3.5 CPU / 4 GiB container; jest has no
  `maxWorkers`, so it sizes its pool from the 14 cores it sees, not the pod's quota; one test
  needs git, which the node24 toolchain image lacks; tests write into the working tree; and four
  proof runs of that output reach the 512 KiB result limit (Issue #299). These are cases the
  review's acceptance should catch.
  **CI state example (documcp, 2026-12-06):** the one blocker is a test that needs git, which
  fails in the node24 image, so a forge baseline would fail its visible tests (G4) for every
  item. Known red, not blockers: Security Audit on `main` (the zod and cross-spawn advisories,
  fixed by documcp's 004) and deploy (cause not checked).


  - **Shared review skill (2026-12-20, owner, with 058):** the Chalkeus review skill above also
    reviews an item's draft PR in 058 (reviewer kind `chalkeus`): same isolation (no companion,
    hidden tests, references or proofs), a model other than the build's, its own spend cap, findings
    in this item's finding format with a severity. Whichever of 044 and 058 is built first builds the
    skill, as one package both call.

### 045 — Rework from review: one approved, isolated attempt that answers the owner's review of a draft PR  [status: planned]

- **Description:** Let the owner answer a review of a published draft PR with one more governed
  attempt, instead of a retry from scratch or hand edits to the PR branch. The owner writes the
  instruction, approves it on GitHub or in the terminal, and Chalkeus builds on the PR's own head
  in the usual isolated worker, grades it with the same checks and hidden tests, and lets the
  publisher add the result to the same draft PR. The owner still merges.
- **Outcome:** with approvals on, the bot's note on the run's tracking issue says the draft PR is
  open and how to ask for a rework. An allowed approver replies with a comment whose first line is
  exactly `/rework` and whose following lines are the instruction (at most 4,000 characters). In the
  terminal the same is `./chalkeus forge rework --run <id> --message-file <path>`. Then:
  (1) forge records the approval (approver, comment id, channel) and checks that the PR is still an
  open draft and its head is still the commit the grader passed (otherwise it stops with
  `PR_NOT_OPEN` or `HEAD_MOVED`, and nothing runs);
  (2) one worker attempt runs in its own namespace, as any attempt does, from a clone at that head,
  with the item's spec and tasks, the allowed paths and the owner's instruction in a labelled
  section; no other text from the PR or its review threads reaches the worker;
  (3) the result is graded G1 to G5 on the whole tree, with the item's hidden tests staged again from
  the companion commit the run recorded, and with G2 applied to the whole PR's diff against the
  original base, not only the rework's delta;
  (4) on a pass, the publisher adds exactly one commit to the same head branch (fast-forward only,
  never a force-push), with the trailers `Chalkeus-Run: <id>` and `Chalkeus-Rework: <k>`; the PR
  stays one draft PR; the run returns to `awaiting-merge`;
  (5) on a fail, nothing is pushed, the PR keeps its head, the owner sees the diagnosis (033), and may
  send another `/rework` until the limit;
  (6) the merge check (reconcile) proposes `verified` only when the merged tree matches the latest
  passing attempt's graded tree (the existing `TREE_MISMATCH` rule), so merging an older head after a
  rework fails closed.
  **Acceptance:** with the fake GitHub, on a fixture run whose task-A draft PR is open:
  (a) an approved `/rework` produces one worker attempt, one passing grade, and exactly one new
  commit whose parent is the previous head, with no force-push recorded and the PR still a single
  draft; (b) `/rework` from a non-approver, from the publisher identity, from an App, an edited
  comment, or one posted before the bot's note, is refused with a reason in `approvals.jsonl`, and
  nothing runs; (c) text that contains a hidden-test file path or test name the run knows is refused
  as `HIDDEN_TEST_QUOTED`, and text that trips the audit's secret scan is refused; (d) a third rework
  with a limit of two is refused as `REWORK_LIMIT`, with the options named (merge, close, or a new
  run); (e) a rework that fails G5 pushes nothing and leaves the head unchanged; (f) a commit pushed
  to the PR branch by anyone else makes the next rework stop as `HEAD_MOVED`; (g) after a passing
  rework, merging the PR proposes `verified` on the matching tree, and merging the pre-rework head
  gives `TREE_MISMATCH`; (h) the worker's prompt, compared with a golden file, holds the owner's
  instruction and no other review text; (i) the run passes the audit, and the audit fails a run that
  has a rework commit without a recorded approval or without a passing grade.
- **Scope (in):**
  - **trigger and approval, mirroring `/approve`** (`internal/ghloop/approve.go`): first line exactly
    `/rework`; posted after the bot's note and never edited; author in `FORGE_APPROVERS` with write,
    maintain or admin; not made with the publisher credential or any GitHub App; fail closed on any
    GitHub error; every candidate logged with its reason. The `/rework` comment is the approval of
    that rework and of its exact text (open question 3). `/withdraw rework` cancels it until the run
    resumes;
  - **terminal path:** `forge rework`, classed Ask in `internal/cli/command_audit.go` and covered by
    the harness rules, so an agent session shows the owner the full instruction and the owner approves,
    as with `forge approve`. An agent never writes the instruction on its own;
  - **inputs the worker gets:** the clone at the PR head, the same spec, tasks, allowed paths and
    allowance as the original attempt, the owner's instruction, and the previous attempts' diagnosis
    only when the owner asks for it (open question 6). Review threads, bot reviews and PR comments by
    anyone else are never read (the `lethal trifecta` rule in docs/approach.md: untrusted text);
  - **bounds:** `FORGE_REWORK_LIMIT` (default 2 per PR, open question 4), shown in the mode approval;
    each rework attempt keeps the mode's per-attempt spend cap, token cap and deadline; reworks count
    in the run's spend; no automatic rework;
  - **grading:** the original G1 to G5, with the three changes above (base for G1 is the PR head, hidden
    tests re-staged from the recorded companion commit, G2 over the whole PR diff). The hidden tests
    stay out of the worker's reach (C-14), and 041's `HIDDEN_TESTS_UNVERIFIED` rule applies as it does
    to the original run;
  - **publishing:** the publisher Job stays the only SCM writer (C-03). It gains one mode, "add the
    graded commit to the head branch": it fetches the bundle, checks the remote head equals the
    recorded head, and pushes fast-forward only. No new credential scope is needed. It adds no
    comment of its own: the result goes on the tracking issue through the post the loop already makes;
  - **run state:** from `paused(awaiting-merge)` a recorded rework approval resumes to a rework
    attempt, then back to `paused(awaiting-merge)`. The latest passing attempt becomes the one
    reconcile compares with the merged tree. Events: `rework_requested`, `rework_attempt`,
    `rework_published`, `rework_refused(<reason>)`;
  - **evidence and audit:** attempt folders keep their shape (`attempts/<task>-<n>`, with
    `kind: rework`); the instruction text is stored in the run folder, and a test scans it for the run's known hidden-test names (the check roadmap 035, still planned, would apply to all evidence); the audit's approval-channel checks (AU09, AU10) cover reworks; one new check, or an
    extension of an existing one, covers "every pushed rework commit has an approval and a passing
    grade" (open question 8);
  - **docs:** `docs/github-loop.md` (the comment, who counts, what the bot says), `docs/operator-guide.md`
    (when to rework, when to retry, when to go back to planning), `docs/strategies.md` (a rework is for
    small, known changes; unknown work still goes back to planning, 033).
- **Scope (out):** automatic rework from a reviewer bot or from anyone's comments but an approver's
  `/rework`; forge reading review threads; auto-merge or marking the PR ready (C-04); rework on a merged
  or closed PR (042's `HEAD_PR_CLOSED` covers the publisher side; start a new run); force-pushing or
  rewriting the PR branch; editing the roadmap, specs or tasks (C-12); changing hidden tests or the
  allowed paths from a rework; repairing a human's own commits on the branch; rework of the status-change
  PR; GitLab and Bitbucket comment parsing (038 brings the loop there; the terminal path works on every
  host through 037's publisher).
- **Depends on:** 004, 014
- **Governed by:** C-03, C-04, C-11, C-12, C-14
- **Addresses:** docs/prd.md F8, F9
- **Notes:** Issue #289 (tracking issue). Added by the owner's choice (2026-12-03) from the landscape gap list. Evidence: every
  comparable product takes review comments back into the agent (Kiro `/kiro all`, Devin `/devin`,
  Copilot `@copilot` on a PR, Claude Code `@claude`; see `software-factory-landscape.md` §5); and
  documcp already needed it: PR #217 (run `20261125T223435Z`, slice US1) merged with a second commit,
  `d9ed17d` by Tosin, after the worker's `4d5378c`, because CI found a coverage gap (strategies.md
  §11, last row). That fix happened outside every Chalkeus guarantee: no isolation, no grading, no
  evidence. 045 gives that step a governed path. Relates to 042 (a rework must not run on a PR whose
  head PR was merged or closed; 042's publisher lookup is reused), 043 (rework attempts report usage
  like any attempt), 033 (a failed rework is diagnosed), 040 (one active run per item; the rework
  runs inside the existing run), 041 (G5 is only as good as its tests), 046 (rework counts are an
  outcome metric: how often the first pass was not enough) and 047 (repeated rework reasons are
  lessons). Does not depend on any of them.


  - **Amendment 2026-12-20 (owner, with 058):** a rework instruction may also come from a review's
    findings, not only from the owner's written `/rework` text: the findings of a listed reviewer
    (058's reviewer list) on the graded head, each as `path:line` and its text, become the labelled
    instruction section; nothing else from the PR or its threads reaches the worker. The owner starts
    it by answering a finding with `/rework N` (or `/findings accept`), or planning pre-decided
    `On findings: rework` for the item (058). Grading, the single fast-forward commit and the
    `TREE_MISMATCH` rule are unchanged.

### 046 — Outcome report: cost per verified item, attempts to first pass, time to verified  [status: planned]

- **Description:** Turn the evidence Chalkeus already keeps for every run into one read-only report on
  what the factory delivered and what it cost: per item, then per target. It answers "how many attempts,
  how much spend, and how long, before this item was verified, and how much of that was waiting for a
  human?" without a collector, a dashboard or a model.
- **Outcome:** `./chalkeus forge report [--target <t>] [--item NNN] [--since <date>] [--from <dir>…]
  [--json]` reads the run folders it can see (the operator's evidence root by default, more folders
  with `--from`), prints which runs it read and which it could not, and then, for each item (a slice
  is its own line):
  (1) **result:** verified, published and waiting for a merge, stopped back to planning, failed, or
  still open, and the number of runs it took;
  (2) **attempts to first pass:** attempts until the first grading pass, counting every run of the item;
  an item that never passed shows the count so far, marked `not passed`;
  (3) **spend:** tokens, always; dollars only for attempts whose cost the provider reported or whose
  price was declared, with a note such as "dollars known for 2 of 5 attempts". A cap that fell back to
  tokens is shown as `tokens only`, never as `$0`;
  (4) **time to verified:** from the item's first run start to the status change applied, split into
  **active time** (forge working) and **human wait** (mode approval, retry approvals, waiting for the
  merge, waiting for the status-change merge), taken from the run's own pause and resume events;
  (5) **where it failed:** grading checks that failed (G1 to G5) and each diagnosis's recommendation
  (retry, raise the budget, back to planning, 033) per attempt;
  and, per target: items verified out of items run, **first-pass rate** (items whose first attempt
  passed), mean and median attempts to first pass, total spend on verified items **and, separately,
  spend on items not yet verified** (so abandoned work is not hidden), and the share of elapsed time
  spent waiting for a human. The report lists only counts, ids, reasons and times: no file names from a
  diff, no log lines, no hidden-test names or output.
  **Acceptance:** (a) on the committed fixture run `specs/026-slice-runs/evidence/20261123T042536Z`
  (read by me from `events.jsonl` and `run.json`): task A shows 2 attempts to first pass (G5 failed,
  then passed), task B 1; 101,298 tokens in all (67,582 + 16,021 + 17,695); dollars `tokens only`
  (`cap_mode: token-fallback`, cost 0.0); A verified 1,069 s after the run started (04:25:36 to
  04:43:25), of which 626 s were human waits (62 s mode, 76 s retry, 137 s and 351 s merge) and 443 s
  forge time; B published with an open draft PR, not verified; the run's audit is 11/11;
  (b) the report's elapsed-without-waiting figure for that run is 443 s for A, where today's
  `summary.md` prints "1312 s total, 1312 s excluding the human merge wait" (see the defect under Scope
  (in)); (c) a run folder from before a field existed (no `spend`, no diagnosis) gives a line with
  `unknown`, never a zero and never a crash; (d) two runs of one item (a failed run, then a passing one)
  give one item line with 2 runs, summed attempts and spend, and first-pass false; (e) a folder passed
  with `--from` that is not a run folder is named in the "could not read" list; (f) the same input twice
  gives byte-identical `--json`; (g) a run's hidden-test file name planted in a fixture's evidence never
  appears in the report (a test scans the output for the run's known hidden-test names; roadmap 035, still planned, would add the same check for all evidence); (h) the command makes no network
  call, no GitHub call and no cluster call, and writes nothing unless `--out` is given.
- **Scope (in):**
  - **reading, never writing:** run folders (`run.json`, `events.jsonl`, `attempts/*/diagnosis.json`,
    `grade.json`'s check results). The command is classed Free in `internal/cli/command_audit.go`;
  - **time from the run's own events:** active and waiting time are computed from `run_paused` and
    `run_resumed` pairs and their `at` stamps. Today `summary.md`'s "excluding the human merge wait" depends
    on a `merge_wait_seconds` event that only the terminal reconcile path emits (`internal/pipeline/pipeline.go`
    line 769; read at `internal/evidence/evidence.go:389`); a run that merged through GitHub approvals has
    none, so its summary says the total and the "excluding" figure are equal (the fixture run above:
    1312 s and 1312 s). 046 fixes that line in the summary too, by using the same pause and resume
    computation, with a test on that committed run;
  - **spend honesty:** dollars appear only where a cost was reported or a price declared; once 043's usage
    record exists, the report reads its `source` and `completeness` fields, and an attempt marked partial or
    unknown is shown that way. Until then it reads `spend` as kept (`tokens`, `cost_usd`, `cap_mode`);
  - **items across runs:** an item's runs are joined on target repository, item id and slice, from the
    `item` and `slice` fields of `run.json` (014, 026); fixture runs are their own group;
  - **a portable result:** `--json` prints the same data; `--out <file>` writes it, so an operator who runs
    on one machine (documcp's runs live on the Mac) can hand the file to a session on another. The file
    carries no evidence content; the report never uploads it anywhere;
  - **rework and retries as measures:** retries approved, `replan` stops and (once 045 exists) reworks
    per item appear as counts, since "how often was the first pass not enough" is the point;
  - docs: how to read the report and what each number does not mean (`docs/operator-guide.md` section 10,
    `docs/strategies.md`).
  - **human effort next to machine spend (added 2026-12-15):** per item, the number of human
    decisions the evidence records (mode and retry approvals, model choices, merges of the item's
    and the hidden tests' pull requests, replans), and, where the owner declared them, human minutes
    (writing or reviewing hidden tests, a reference change, reviewing the change). Declared minutes
    live in a file the owner writes (`effort.jsonl` beside the evidence, one line per entry: item,
    slice, minutes, what), never inferred; with them the report prints the **total cost per accepted
    change** as machine dollars plus declared minutes (and, if the owner sets an hourly rate, their
    cost), marked "partial" for items without declared effort. Waiting time (above) is not effort.
- **Scope (out):** a dashboard or any hosted view; exporting to a collector (007); posting the report on
  GitHub (the operator may paste it); budgets or limits from the report (009); judging whether the
  delivered code is good (C-16); comparing models or setting a "right" number; reading evidence outside the
  folders given; changing what a run records (043 owns usage; the only evidence change here is none);
  cost in dollars estimated from tokens without a declared price.
- **Depends on:** 002, 014
- **Governed by:** C-01, C-10, C-14, C-16
- **Addresses:** docs/prd.md F9, section 10 (success metrics)
- **Notes:** Issue #290 (tracking issue). Added by the owner's choice (2026-12-03) from the landscape gap list. Factory.ai and AWS both
  say tokens are the wrong unit: Factory publishes cost per merged PR, cycle time and autonomy ratio as its
  measures; AWS asks "merged, working changes per dollar" (see `software-factory-landscape.md` §2, §3;
  vendor pages, self-reported). Chalkeus already keeps almost everything needed (run.json spend per
  attempt, events with timestamps, 033's diagnosis, the audit) but nothing joins runs of one item or says
  how long a human held the run up. documcp is the live example: item 001's US2 slice took four runs (`20261126T040031Z`, `T160519Z`, `T171855Z`, `T195445Z`; documcp issues #219, #220, #222, #223), two with real attempts of about 285,000 and 234,000 tokens and two with 0 tokens, all at `$0.0`. Nothing shows in one place what the slice cost or how long it waited on the owner, and those evidence folders live on the Mac only, which is why my own review could not verify the cause of the 0-token runs. 046's `--out` is meant to close that. Relates to 043 (the cost fields; its
  usage record makes 046's dollars real), 007 (the same counters later, as metrics), 009 (a budget needs
  these numbers), 054 (the benchmark reads the same costs), 036 (typical times for 040's progress line come from kept evidence), 040, 045 (rework
  counts) and 047 (the lessons loop reads this data). Does not depend on any of them.


### 047 — Lessons loop: repeated failures become proposed doc, config and planning changes that a human approves  [status: specced]

- **Description:** Today the loop from "this failed on documcp" to "the docs and the planning rules
  changed" is run by hand: someone reads a friction log and evidence, writes `docs/strategies.md`, and
  proposes roadmap items (that is how the ten strategies and items 029, 030, 033, 036, 040 and 041
  came about). 047 makes the first half mechanical and leaves the second half with the human: forge
  finds what keeps happening across runs, says where the fix would go, and keeps a record of what the
  owner decided about each finding. Nothing is edited by forge.
- **Outcome:** `./chalkeus forge lessons [--target <t>] [--since <date>] [--from <dir>…] [--json]`
  reads the same run folders as 046 and prints **candidate lessons**. A candidate is a pattern seen in
  at least N runs of one target (default N=2; N=1 is shown only as an "observation"), found by fixed
  rules over data the runs already keep: 033's diagnosis signals (`failed_checks`, `outside_paths`,
  `manifest_outside_paths`, `egress_refused`, `install_error`, `oom_killed`, `repeated_deadline`,
  `allowance`, `unknown_reason`), failing grading checks, retries declined or replans, stops by a spend,
  token or deadline cap, and (once 043 and 045 exist) usage gaps and reworks. Each candidate has:
  a stable id (a hash of rule and subject), the pattern in one sentence, the evidence (run ids, attempt
  numbers, counts, no file contents), a **proposed destination** from a fixed list (this target's
  planning: spec or tasks; the target's configuration: allowed paths, egress hosts, budgets, toolchain;
  the docs: `docs/strategies.md`, `docs/targets.md`, `docs/troubleshooting.md`; the roadmap: a new item;
  the constitution: only when a pattern touches a rule), and a **suggested action** taken from the
  existing 033 wording catalogue, so forge says nothing a person hasn't already approved as text.
  The owner then records a decision: `forge lessons decide <id> accepted|declined|deferred [--note …]`
  (classed Ask, as `forge approve` is). The record is a local ledger; a candidate decided "declined" is
  not shown again unless its count grows by N more runs; "deferred" shows with its age.
  **Acceptance:** (a) on the committed 033 test data (`internal/diagnose/testdata/documcp-001-oom`,
  `documcp-001-1`, `fixture-A-1`) with the runs copied three times under three run ids, the report
  prints the OOM pattern once, with three evidence entries, destination "target configuration: worker
  memory", and the existing 033 action wording; (b) the same pattern seen once is printed as an
  observation, not a lesson; (c) two runs with an egress refusal for the same host give one lesson naming
  the host and the destination "target configuration: egress hosts, a human edit", never an
  automatic allow; (d) two runs of different targets with the same pattern give one lesson per target
  and a "seen on N targets" note; (e) the output holds ids, counts, reasons and times only: no diff
  lines, log lines, hidden-test names, tokens or file contents, checked by a test that scans the report for the run's known hidden-test names (the check roadmap 035, still planned, would add for all evidence); (f) the same input gives byte-identical `--json`; (g) `forge lessons decide … declined` is
  refused without an approval (harness or tty) and writes only the ledger; (h) the command makes no
  network call and no model call and writes no file in the repository, the target or the roadmap;
  (i) a test lists every file path the command can write and finds only the ledger.
- **Scope (in):**
  - **reading**, through the reader 046 adds (one shared "read run folders" function; if 047 lands
    first, it carries the reader and 046 reuses it);
  - **a fixed rule table** in code with a test per rule: signal or check, threshold, destination, action
    text. A new rule is a code change reviewed like any other. No model, no free-text mining: forge does
    not read prose such as the friction log, so a lesson exists only for what evidence records (see
    Unverified for how much of documcp's failures that is);
  - **the ledger:** `lessons.jsonl` next to the operator's run folders (git-ignored), one line per
    decision (id, decision, approver channel, note, time). It is evidence, not policy: it changes no gate,
    no grade and no budget;
  - **destinations are labels only.** Forge prints "put this in planning" or "edit `docs/strategies.md`
    §4" and does not open an issue, branch or PR. Making the change is a human or an operator-side agent
    session (C-12: humans plan; C-03: the publisher is the only SCM writer);
  - **an operator-side skill (optional, open question 3)** that reads the report and drafts the doc or
    planning diff as a local patch for the owner to review and commit through the normal planning PR. It
    never calls forge's approval commands and never decides a lesson;
  - **a "Chalkeus defect" destination:** a candidate whose cause is Chalkeus's own failure code
    (`bad_frame`, `no_result`, `grader_error`) or the diagnosis `unknown_reason` gets the
    destination "Chalkeus defect" and is shown after one run (a defect seen once is worth
    reporting), not after N. Forge prints an issue draft for the Chalkeus repository and the
    `gh issue create` command; it never files it (the Scope (out) rule on opening issues stands).
    The draft is safe text only: the failure code, the step, the Chalkeus version and commit, and
    counts; never hidden-test names or output, file contents, or the target's name unless the
    operator adds it (a private target must never be named). The operator searches the Chalkeus
    repository's open and closed issues for the same code and step, then files the issue after
    approving its full text, or links the existing one; the decision goes in the ledger;
  - **status line:** `forge status` and the tracking issue's closing note may show "N candidate lessons
    for this target" (a count, no text), so the report is found;
  - docs: `docs/strategies.md` §1 to 2 point at the report; `docs/operator-guide.md` section 10.
- **Scope (out):** forge editing any file of the repository, a target or the constitution (C-12); opening
  issues, PRs or amendments; adding egress hosts, allowed paths or budgets by itself; reading
  friction-log prose with a model (an open question, not in this item); cross-user or cross-organisation
  sharing of lessons (an operator may share the JSON); changing what runs record (043 and 045 own their
  fields); ranking lessons by money; learning that changes grading (C-16: deterministic, human-owned);
  a constitution amendment process (the existing `/speckit-constitution` path).
- **Depends on:** 033, 036
- **Spec dir:** `specs/047-lessons-loop`
- **Governed by:** C-12, C-14, C-16, C-03
- **Addresses:** docs/prd.md F9
- **Notes:** Issue #291 (tracking issue). Added by the owner's choice (2026-12-03) from the landscape gap list. Evidence that the loop
  matters and is manual: documcp's first slice produced the whole of `docs/strategies.md` (ten strategies and a case study) and several roadmap items (029, 030, 033, 036, 040, 041) from one friction log and a handful of runs (strategies.md §11; roadmap). The notes of 029, 030, 033, 036, 040 and 041 each name documcp as the origin, and 033's says the per-folder leak scan "is the first manual run of this loop". That worked because the owner and agents sat in the same
  chat; nothing makes the same pass happen for the next target. Factory.ai claims a "self-improving" loop and Kiro learns from PR comments (`software-factory-landscape.md` §3, §5; vendor claims, unverified in practice); Chalkeus's version keeps the human in it and keeps the data
  deterministic. Relates to 046 (the shared reader and the counts), 033 (signals and wording),
  043 (usage gaps become lessons such as "quota refused, allowance unknown"), 045 (repeated rework
  reasons), 036 (`doctor --measure` is the lesson for a known environment need), 042 (a crash pattern),
  044 (the audit's findings are another candidate source) and 035 (hidden-test output in evidence, planned). Depends on none of the
  drafts.
  **Chalkeus-defect destination (added 2026-12-06, owner):** after documcp 004's `author prove`
  failed with `bad_frame` (the grader's result could not be read; suspected log rotation of a
  large grader log), the owner asked that runs which hit Chalkeus's own defects or unsupported
  cases lead to an issue on Chalkeus, not only to target or docs changes.

### 048 — reset-fixture reopens item issues closed by earlier runs  [status: planned]

- **Description:** `forge reset-fixture` also reopens the fixture's item issues that an earlier
  run's PRs closed (`Closes #N`), so later runs don't report drift they didn't cause.
- **Outcome:** After `reset-fixture`, every fixture item issue is open again, and the next run's
  `github drift` reports no difference caused by an earlier run.
- **Scope (in):** reopening closed item issues in the fixture repository during `reset-fixture`.
- **Scope (out):** target repositories other than the fixture.
- **Depends on:** none
- **Notes:** Issue #43. Gap left by 016's port of `reset-fixture` (`internal/cli/fixture.go`
  closes PRs only). Added 2026-12-03 from the spec-status issues reconciliation.

### 049 — Gitea and Forgejo as a Git host, and an in-cluster Gitea  [status: planned]

- **Description:** Add Gitea (and Forgejo, its API-compatible fork) as a Git host through the
  host interface 037 adds, and use a local Gitea as an in-cluster Git host for air-gapped
  laptop runs and integration tests.
- **Outcome:** A target or companion on Gitea or Forgejo runs with the same guarantees as on
  the other hosts, and a run can use an in-cluster Gitea with no external Git host.
- **Scope (in):** a Gitea/Forgejo host behind 037's interface; an in-cluster Gitea for
  air-gapped runs and tests.
- **Scope (out):** 038's loop features on Gitea, unless added later.
- **Depends on:** 037
- **Addresses:** docs/prd.md F11
- **Notes:** Issue #145 (filed 2026-11-21, asked to ship with 037 in the laptop release; 013's
  scope was set on 2026-11-26 without it, so it is not part of 013). Added 2026-12-03 from the
  spec-status issues reconciliation.

### 050 — Model catalogue awareness: owner-approved model lists, checked against models.opencode.ai, a model per attempt  [status: abandoned]

- **Description:** Let forge read OpenCode's public model catalogue (`models.opencode.ai`) and
  use it to check, price and choose among models the owner has approved for a target, so a
  target is no longer tied to one global `FORGE_MODEL`. The worker still fetches nothing: forge
  writes the chosen model, as declared in the catalogue snapshot, into the worker's
  `opencode.json`.
- **Outcome:**
  - Part 1 (aware): a target profile names an ordered list of approved models
    (`FORGE_MODELS`); doctor reads the catalogue and shows, per model, tool support, context,
    price (with time-of-day multipliers), release date and status, and warns when a model
    is deprecated, can't call tools, or isn't in the catalogue.
  - Part 2 (a model per attempt): each attempt runs one model from the list, the cheapest that
    passes the checks first; a retry offers the next one up. The mode approval and the retry
    question name the model and its price, so the owner approves the model as they approve the
    cap. Forge writes the model into the attempt's `opencode.json` from the catalogue snapshot,
    so a model the worker's OpenCode release doesn't list (SubQ Savant 1.4 on 2.3.2) still runs.
  - Part 3 (subscription allowance): for OpenCode Go, doctor and the mode approval show what is
    left of the 5-hour, weekly and monthly limits (Go's usage endpoint), and forge pauses before
    an attempt that wouldn't fit instead of failing it halfway.
- **Scope (in):**
  - a catalogue reader with a cached snapshot recorded in each run's evidence (the run keeps
    the snapshot it started with, as it keeps its budget, 030);
  - `FORGE_MODELS` (and a per-target `FORGE_MODEL`) in the target profile, overriding
    forge.env; the test author stays on the worker's provider (041);
  - catalogue checks: tools supported, context large enough for the input, not deprecated,
    price known; the price feeds 043's price-based cap;
  - writing the chosen model's provider entry (base URL, model ID, limits, price) into the
    attempt's `opencode.json`;
  - doctor rows, the mode approval, the retry question, `report.json`, `summary.md`;
  - Go usage read-out (Part 3) through the provider's usage endpoint with the stored key;
  - docs (providers, targets), tests with a recorded catalogue.
- **Scope (out):**
  - forge adding a model or a provider the owner didn't list, or a model egress host: the
    catalogue only filters and ranks the owner's list (C-07, C-12);
  - letting the worker fetch the catalogue (the image keeps `OPENCODE_DISABLE_MODELS_FETCH`);
  - ranking models by quality or benchmarking them (C-16); the order is the owner's list and
    the price;
  - automatic retries on another model without the owner's confirmation;
  - period budgets across runs (009); usage capture (043).
- **Depends on:** 030, 043
- **Governed by:** C-03, C-07, C-12, C-16
- **Notes:** **Abandoned 2026-12-14 (owner decision): folded into 020**, which already covers
  a model per attempt and subscription limits; 020's Scope (in) now carries the catalogue part.
  The text above is kept as the record of the 1.52.0 entry. Added 2026-12-14 (owner idea, Tosin: "chalkeus should be aware of" the
  catalogue, and switch between models dynamically). What prompted it: documcp 007 US1
  attempt 1 used its $1 cap on deepseek-v4-pro, which costs 0.66/1.98 per million tokens
  through `opencode-go/` and 1.74/3.48 through `opencode/`; and a test of
  `opencode/subq-savant-1.4-free` worked on the owner's host OpenCode 2.4.0 (tool calls,
  $0) but the worker image can't use it: its OpenCode 2.3.2 doesn't list it, and 2.4.0's
  built-in list doesn't either, since new models arrive through the catalogue fetch the image
  turns off. The catalogue (about 13 MB, 334 providers; 55 `opencode-go` models on
  2026-12-14, 16 deprecated, 6 without tool calling) has per model: capabilities (tools,
  reasoning), limits, price, `multipliers`, release date and `status`; it has no account
  usage, which Part 3 reads from the provider. Free and `-contributor` models may train on
  requests, so the owner's list is per target (`FORGE_ALLOW_FREE_MODELS` stays the opt-in;
  never for a private target). Relations: issue #313 (per-target caps) is the first step;
  039's OAuth logins have no per-token price and run on the token cap (043); 047 may later
  propose list changes from repeated failures, which the owner approves.

### 051 — Informed retries: the next attempt learns why the last one failed  [status: in-progress]

- **Description:** Today a retry starts from the same prompt as the attempt before it: the
  diagnosis goes to the human at the pause, never to the next worker, so a retry is a fresh draw
  that can repeat the same mistake at the same cost. This item gives the next attempt a safe
  summary of why the last one failed. Switching the retry's model is 020's part (its
  escalation), shown in the same approval.
- **Outcome:** when the human approves a retry, the next worker's prompt has a labelled
  "Previous attempt" section with a safe failure summary, and the retry approval shows exactly
  that summary. The human approves or replans; forge decides neither. Once 020 exists, the same
  approval also shows the model the retry will use.
- **Scope (in):**
  - the summary holds only: the failed grading check names (G1–G4), how the attempt ended
    (deadline, spend or token cap, OOM), the paths it touched outside its allowed paths (from
    G2's own result), and the tail of the *visible* test output (the project's own tests, G4),
    capped in size;
  - the same text is shown at the pause and kept in the attempt's evidence;
  - the worker never gets the previous change itself (each attempt still starts from the base).
- **Scope (out):** anything from G5 or from the hidden tests (output, file names, test names,
  counts per test) and anything from the companion's reference (C-14, 041); automatic retries
  without the human's yes (C-12); a model the target didn't list (020, C-07); carrying the
  previous attempt's code forward (that is 045's rework, from an open draft PR); judging model
  quality (C-16).
- **Spec dir:** `specs/051-informed-retries`
- **Governed by:** C-02, C-07, C-12, C-14, C-16
- **Notes:** Issue #356 (tracking issue). Owner decision 2026-12-14, from documcp 007 US1 run 20261214T165152Z: attempt 1
  ($1.64, 34 min) passed 92 of 93 suites and failed on one test it wrote itself (a child
  process killed, most likely by a timeout too short for the grader's 2 CPUs); forge
  recommended a retry, but attempt 2 would have started from the same prompt. The owner also
  wants the retry to be able to switch models: that is 020's escalation (a stronger model for
  retries), so 051 has no dependency and can be specced first (C-12 starts an item only when
  its dependencies are verified). Each part of the summary comes from its own grading result
  (check names and results, G2's paths, the attempt's ending); the test-output tail comes only
  from G4's own output, never from a log that also carries hidden-test output (the prefetch
  log tail can, see 035), and a test checks that the retry prompt contains no hidden test path. The
  test author already retries with feedback (`internal/author/watch.go`, 024); this brings the
  same idea to build workers. Related: 033 (diagnosis signals, reused as the summary's
  wording), 045 (rework from a draft), 047 (lessons across runs), 043 (usage on every exit).

### 052 — Model profiles: a model list per target, a model per attempt, the choice at each retry  [status: in-progress]

- **Description:** Every run of every target uses one model today (`FORGE_MODEL` in forge.env),
  so trying another model for one target means switching all of them, the private target
  included, by hand. This item lets each target list the models it may use and lets the human
  pick one per attempt, at the mode approval and at each retry, from that list only. It is the
  part of 020 that needs no budget work (split out on 2026-12-14); 020 adds prices and
  allowances on top.
- **Outcome:** a target profile can set `FORGE_MODELS=<provider>/<model>,…` (first is the
  default; forge.env's `FORGE_MODEL` stays the default for targets without a list). The mode the
  human approves names the model of attempt 1; the retry approval shows the model the retry
  will use (by default the next one in the list) next to 051's failure summary, and the human
  can keep it or pick another model from the list. The evidence records the model of every
  attempt. `forge doctor --target <t>` checks every listed model: its provider is configured
  (key and model host), it can call tools, and it is not deprecated, from OpenCode's public
  catalogue (`models.opencode.ai`); a model the worker's OpenCode release doesn't know is named
  as such. A run with a model whose provider isn't configured is refused before any worker
  starts.
- **Scope (in):**
  - several providers in the operator's OpenCode config: `forge import-opencode` adds a
    provider (with its key file) next to the existing ones instead of refusing, and each
    provider's model host joins `FORGE_MODEL_EGRESS_HOSTS`;
  - the worker of an attempt gets only its model's provider in its `opencode.json` and only
    that provider's key (P04 keeps checking the worker holds nothing else);
  - the attempt's model in the mode, at the retry approval (terminal, harness and GitHub
    `/approve retry`, with an optional model), in `forge status` and in the evidence; the
    audit checks every attempt used a model of its target's list;
  - doctor's catalogue checks (fetched by the operator's forge, never by the worker;
    `OPENCODE_DISABLE_MODELS_FETCH` stays), and the worker image's OpenCode model list;
  - a listed model the worker's OpenCode release doesn't know still runs: forge writes its
    entry (base URL, model ID, limits) from the catalogue snapshot it fetched into the
    attempt's `opencode.json`; the run keeps that snapshot in its evidence;
  - free and `-contributor` models stay opt-in per target (`FORGE_ALLOW_FREE_MODELS`) and are
    refused for a target that doesn't opt in (never a private target); they are the cheap way
    to test forge itself on the fixture and public targets;
  - the test author's model (`FORGE_AUTHOR_MODEL`, 041) may come from any configured provider;
  - **a model results record for research:** `./chalkeus forge models [--target <t>] [--since
    <date>] [--json]` reads the run folders and prints, per model (and per target and kind of
    item), facts only: attempts, items passed, passes on the first attempt, which grading checks
    failed and how often, minutes, tokens and, where reported, cost. It is for the owner to
    compare a new model against earlier ones on their own work; it writes nothing, uploads
    nothing, holds no code, test names or hidden-test output, and gives no score or ranking
    (C-16). A private target's rows appear only when that target is asked for by name;
  - **listing what could be used:** `./chalkeus forge models --available [--provider <p>]`
    lists the models of each configured provider from OpenCode's catalogue, with: tool calls,
    context size, free or contributor, release date, deprecated, whether the worker's OpenCode
    knows it, and which targets list it; `--new` shows only models released (or first seen)
    since the last listing. It suggests nothing and adds nothing to a target: putting a model in
    `FORGE_MODELS` stays the owner's edit (C-07).
- **Scope (out):** prices, allowances and budgets (020, with 009 and 043); a score, ranking or
  recommended model (C-16); sending results to a model provider or anywhere else;
  automatic model choice the human didn't see (C-12); a model the target didn't list (C-07);
  the worker fetching the catalogue itself; ranking models by quality (C-16); switching models inside an attempt.
- **Depends on:** none
- **Spec dir:** `specs/052-model-profiles`
- **Governed by:** C-02, C-07, C-12, C-14, C-16
- **Notes:** Issue #357 (tracking issue). Owner decision 2026-12-14, before documcp 007 US2: US1 passed on
  `deepseek/deepseek-v4-pro` (run 20261214T202817Z, $1.52) after two failed attempts on the
  same model; the owner wants to try an OpenCode Go model for documcp without moving every
  target, and the private target must never get a free or contributor model. Split out of 020
  (1.55.0), whose dependencies (009, 030, 043) are about money, not model choice. Builds on 041's
  `FORGE_AUTHOR_MODEL` (one provider today) and 051's retry pause. Related: 039 (OAuth logins),
  043 (usage on every exit), #313 (per-target caps), 046 (the outcome report, which leaves
  model comparison out; `forge models` reuses its run-folder reader if 046 lands first).
  **Added 2026-12-14 (owner):** a results record per model, for research when new models come
  out; kept local, never sent to a provider.

### 053 — Mutation check for hidden tests: wrong variants of the reference must fail them  [status: planned]

- **Description:** 041 proves each hidden test passes on a correct implementation (the reference
  change) and fails on today's code. That shows a test can tell broken from correct, not that it is
  complete: a test of `double(5) == 10` passes on an implementation that always returns 10. This
  item makes deliberately wrong variants of the reference (mutants) and requires the hidden tests to
  reject them, so a loose test is caught before it grades any attempt.
- **Outcome:** `./chalkeus forge author prove` (041) also runs the hidden tests against mutants of
  the reference change and reports a **kill score** per test file and per acceptance criterion: how
  many mutants of the lines that criterion covers were rejected. Below the target's threshold
  (`FORGE_MUTATION_MIN`, default 0.6; `off` turns the check off), the proof says `TESTS_LOOSE` and the
  companion pull request carries the score, so the human reviewing the tests sees it before merging.
  **Acceptance:** (a) on a fixture item with a deliberately loose hidden test (asserts one value of a
  computed function), the check reports `TESTS_LOOSE` and names the criterion; tightening the test
  clears it; (b) the same input gives the same mutants and the same score (seeded, byte-identical
  report); (c) the test author's session and every build worker never see a mutant, the reference, or
  which lines were mutated; the author sees only counts per criterion and test file; (d) mutants that
  don't compile or load are counted apart, never as kills.
- **Scope (in):**
  - **deterministic mutants, no model:** rule-based operators applied only to the lines the
    reference change adds or modifies (flip a comparison or boolean, change a constant, drop a
    statement, return early with a default value), per language for the catalogue's toolchains
    (TypeScript and JavaScript first, then Python, Go, Java), with a cap per run and a seed;
  - run in the grader's sandbox (offline, the same image and budget class as 041's proof), each
    mutant on its own copy;
  - the score in the proof's evidence and on the companion pull request; `doctor --target` shows the
    threshold;
  - a mutant equivalent to the reference (no test could kill it) is the owner's to mark in the
    companion repository, by id; marked mutants leave the denominator.
- **Scope (out):** model-written "plausible wrong implementations" (later, if rule-based mutants
  prove too easy to kill); mutation scores for the project's own tests; patch-coverage scores;
  showing mutants or surviving lines to the test author or a worker (C-14); grading attempts by
  mutation score (attempts are still graded by the hidden tests alone).
- **Depends on:** 041, 055
- **Governed by:** C-12, C-14, C-16
- **Notes:** Issue #358 (tracking issue). **On hold (owner decision 2026-12-15):** not to be specced or built until 055
  reports; the entry records the idea only. From an outside review of Chalkeus's claims
  (2026-12-15): "the reference establishes
  that the test can distinguish the original implementation from a known solution; test completeness
  remains an open question," with mutation testing as the remedy. 041 had left mutation testing out
  "later, if loose tests show up"; the owner chose to plan it now, since 052 and 054 compare models on
  these tests and a loose test makes every comparison wrong. Mutants are ordinary in test-quality
  practice (PIT, Stryker, mutmut); the rules here are a small subset, applied to the reference's lines
  only.

### 054 — Benchmark mode: replay a frozen item across models under the same conditions  [status: planned]

- **Description:** 052's `forge models` records results as they happen, but two runs of one item
  are rarely comparable: the spec may have been fixed between them (documcp 007 US1 passed only after
  the planning change in documcp #259), the budget or retry choices differ, and one run is one sample.
  This item replays an item that is already prepared, frozen, across several models and several
  repeats, so the owner can compare models on their own work.
- **Outcome:** `./chalkeus forge bench --target <t> --item NNN [--slice USn] --models <m1,m2,…>
  --repeat N` runs each model N times on the same frozen inputs and prints, per model: passes out
  of N, first-attempt passes, which grading checks failed and how often, the spread of minutes,
  tokens and (where known, 043) dollars. The frozen inputs are recorded once per benchmark: the
  target's base revision, the hashes of spec, plan and tasks, the hidden tests' revision (and their
  053 kill score), the budget, the retry policy (none, or a fixed number with 051's feedback), the
  worker image digest and its OpenCode version. Each run is a normal run folder labelled with the
  benchmark id; `forge models --bench <id>` reads them.
  **Acceptance:** (a) on the fixture, two models with `--repeat 2` give four run folders with
  identical frozen inputs and one bench report; (b) a change to any frozen input between repeats
  (a new spec commit, a new image) is refused, or starts a new benchmark id; (c) the bench never
  publishes: no pull request, no status change, no write to the target or its issues; (d) the
  report is facts only, byte-identical for the same folders, with no ranking or winner.
- **Scope (in):**
  - a benchmark is one human approval: the owner approves the plan (models, repeats, the worst-case
    spend), then attempts run without retry pauses (the retry policy is part of the frozen input);
  - free and contributor models follow 052's rules (opt-in per target, never a private target);
  - a private target's benchmark stays on the owner's machine like any evidence;
  - the report (terminal and `--json`) and its docs: what a difference of one pass in N does not mean.
- **Scope (out):** a public leaderboard or sharing results anywhere; ranking or recommending a model
  (C-16); judging the code beyond the hidden tests; benchmarking items without proven hidden tests
  (041); live-model evaluation of the target's own AI features (C-16); changing a target's model list
  from the results (the owner edits `FORGE_MODELS`, C-07).
- **Depends on:** 052, 041, 055
- **Governed by:** C-04, C-12, C-14, C-16
- **Notes:** Issue #359 (tracking issue). **On hold (owner decision 2026-12-15):** not to be specced or built until 055
  reports; the entry records the idea only. From the same outside review (2026-12-15): "there is an important distinction between
  collecting historical results and running controlled experiments … a credible benchmark needs frozen
  repository snapshots, identical specifications, identical budgets, consistent environments,
  controlled retry policies and repeated trials." C-16 keeps grading deterministic and offline; the
  benchmark compares how build workers do against those deterministic tests, with no ranking, as 052's
  results do. 053 makes the tests worth comparing on; 043 makes the dollars real; 046 reads the same
  costs.

### 055 — Delivery experiment: does Chalkeus give the owner time back?  [status: planned]

- **Description:** Chalkeus was meant to save the owner's time, and its delivery workflow (hidden
  tests, reference changes, approvals, evidence) costs time of its own. Before more features, measure
  it: the same kind of work done with a normal coding agent and through Chalkeus, compared on what
  matters to the owner, which is hands-on time, not elapsed time.
- **Outcome:** a written result in `docs/` (an experiment report), an **automation list** (below),
  and a decision recorded in this roadmap. The primary measure is how often the owner had to
  interact: Chalkeus wins if the owner interacts with it less than with the plain agent for the same
  result, even counting the work of proving hidden tests (owner, 2026-12-15). The decision follows
  these rules (owner-proposed targets, 2026-12-15): saves 30% or more human effort
  without reducing quality, so continue Chalkeus as a delivery platform; comparable effort with
  substantially fewer defects, so use it for important changes only; more effort but valuable
  comparative evidence, so keep it as an evaluation platform; more effort without meaningful
  quality improvement, so stop investing in the delivery workflow.
- **Scope (in):**
  - **tasks:** about 10 comparable documcp tasks (similar size and kind), each from the same base
    commit, split between the two arms; documcp 007 US2 is the first Chalkeus sample (baseline);
  - **the comparison arm is OpenCode on its own** (owner, 2026-12-15): the same harness and the same
    models the Chalkeus worker uses, run on the owner's machine with the same spec, plan and tasks,
    then the owner's usual review and merge. Only the workflow differs, so the result isn't a model
    comparison;
  - **every interaction is logged with its kind:** a decision only a human should make (approve the
    mode, choose a retry model, review and merge), or a mechanical step (fix the infrastructure,
    re-run a command, repair a reference, answer a question the tool could have answered itself);
  - **the automation list:** every mechanical interaction from either arm, grouped and counted, each
    with the item that would remove it (existing or new). It is the experiment's second product:
    what really needs to be automated, ranked by how often it interrupted the owner;
  - **measures, per task and workflow:** the owner's hands-on minutes; unattended execution time;
    the number of interruptions (each time the owner had to act: approvals, questions, fixes); time
    spent troubleshooting infrastructure (counted apart, since it should fall as forge matures, and
    is not mixed into the task's own effort); model spend; defects found after acceptance (review,
    CI, later use); human rework;
  - the owner logs hands-on minutes and interruptions as they happen (046's `effort.jsonl` shape:
    item, slice, minutes, what); spend and unattended time come from the evidence;
  - the report states what the sample can't show (ten tasks, one project, one operator).
- **Scope (out):** new features to make the numbers look better during the experiment; comparing
  models (054); generalising beyond documcp and this owner.
- **Depends on:** none
- **Governed by:** C-12, C-16
- **Notes:** Issue #360 (tracking issue). From two outside reviews (2026-12-15). The second: "The next milestone should be an
  experiment, not another feature … My biggest concern is that you are becoming an operator of the
  automation instead of a beneficiary of it." The owner set the win condition: fewer interactions
  with the harness, even with tests to prove, and OpenCode alone as the other arm. It withdrew its own "fast mode" proposal: hidden tests
  stay. The owner's own rule applies: agents must produce value; if engineering them costs more than
  they give back, they aren't useful. Hold on 053 and 054 until this reports; work already in
  progress (041, 051, 052, 026) is finished only as far as the experiment needs. **058 and this
  experiment (owner decision 2026-12-20, option C):** this experiment runs now on today's step
  mode as the baseline; 058 (roadmap-release loop) is specced while it runs and built when it
  reports, or sooner if the owner lifts the wait; then this experiment's Chalkeus tasks are
  re-run with 058 and compared with the baseline and the OpenCode arm.


### 056 — Grader parity: tell grader failures from code failures, confirm with the project's CI, calibrate per target  [status: planned]

- **Description:** The grader is never the project's own CI: it has less memory and CPU, no
  network, and a different machine. When the project's own tests fail only because of that, the
  code is fine and the grader says it isn't. That false failure is the most expensive thing forge
  produces: it burns attempts, leads to wrong replanning, and someone spends an hour finding out.
  This item makes forge tell such failures apart by itself, check them against the project's own
  CI when it can, and catch a grader that doesn't fit the project before any item runs.
- **Outcome:** (1) **classification:** when the project's own tests fail in the grader, the grade
  and the retry pause say whether it was the grader (a process or test worker killed, out of memory,
  a timeout, the same test failing on the unchanged base, a test that passes when run alone) or the
  change, with the evidence for it; (2) **CI fallback (opt-in per target):** for a grader failure of
  the project's own tests, forge runs the same change through the project's CI in a private place
  with no secrets and records "passed via CI" or "failed in CI"; hidden tests never leave the
  sandbox and never fall back; (3) **calibration:** `doctor --target` runs the project's suite on its
  base in the grader and compares it with its CI (time, memory peak, failures), and says which
  limit to raise (`FORGE_GRADER_MEMORY`, CPU, deadline) before the first item.
  **Acceptance:** (a) the documcp 007 US2 reference under a 2Gi grader is classified as a grader
  failure (out of memory), not `REFERENCE_BROKEN`, and the message names `FORGE_GRADER_MEMORY`;
  (b) with the fallback on, the same change is recorded "passed via CI"; (c) a real failure (a test
  that fails in CI too) is still a failure; (d) every fallback is counted in the evidence and the
  audit, so a grader that keeps falling back is visible.
- **Scope (in):** reading the pod's own signals (OOMKilled, exit signals, the test runner's
  "worker terminated" lines); re-running a failed project test alone and on the base, inside the
  grader; the CI run (a private copy or a no-secret branch, the CI workflow only, deleted after);
  author `check` and `prove` use the same classification, so a reference is called broken only when
  CI agrees; the calibration row and its suggested setting.
- **Scope (out):** hidden tests in CI (C-14); trusting CI for anything but the project's own tests;
  projects without CI (calibration only); fixing a project's slow tests.
- **Depends on:** 041, 055
- **Governed by:** C-02, C-03, C-04, C-14, C-16
- **Notes:** Issue #361 (tracking issue). **On hold (owner decision 2026-12-15):** not to be specced or built until 055
  reports; it is the first entry of 055's automation list. Evidence from documcp 007: US1's two
  attempts and planning change (documcp #259) and US2's `REFERENCE_BROKEN` (author prove,
  2026-12-15) failed on the same registry test with exit status `null`. A private copy of documcp
  ran the US2 reference through its own CI: passed (94 suites, tests in 49 s). Locally, the grader's
  exact limits (2 CPU, 2Gi, no swap) reproduced it: jest workers SIGKILLed, 3 suites failed; with
  4Gi all passed. The node24 toolchain's grader default is 2Gi (`pilot/images/toolchains.json`);
  documcp now sets `FORGE_GRADER_MEMORY=4Gi`. The owner's idea (2026-12-15): "unless the grader
  falls back to CI".


### 057 — Automatic reference change: forge writes the reference when an item needs one  [status: specced]

- **Description:** 041 proves hidden tests against a reference change (a correct implementation of
  the item or slice), but the reference is written by the planner, a human or taken from a branch.
  That manual step was among the costliest of documcp 007: US1's reference needed two fixes
  (companion #25, #26) and US2's took its own session. A reference is just a correct implementation
  of the spec, which is what forge's worker already produces, so forge can write it too.
- **Outcome:** when an item or slice has hidden tests, no reference and no `reference: none`, and
  is large enough to need one (a threshold on tasks or files, per target; small slices skip it),
  `author check` (or `author watch`) starts a **reference Job**: a sandboxed run like a worker
  attempt, on the same spec, plan and tasks, with a model **other than the workers' first model**
  (052's list; `FORGE_REFERENCE_MODEL`). The result is judged only by the project's own tests in
  the grader and, with 056, its CI; never by the hidden tests, which would prove the tests against
  code built to pass them. A passing result is opened on the companion as a reference pull request
  for a human to merge; then `author prove` runs as today.
  **Acceptance:** (a) on the fixture, an item with hidden tests and no reference gets a reference PR
  without a human writing code; (b) the reference Job never sees the hidden tests (a P11-style
  check) and the workers never see the reference (P11r); (c) a reference that fails the project's
  own tests is not opened, and the message says the spec or plan may not be buildable yet; (d) the
  model that wrote the reference is named in its PR and evidence, and is not the workers' first
  model.
- **Scope (in):** the "needs a reference" rule and its threshold (`doctor` shows it); the reference
  Job (sandbox, budget and caps of a worker attempt, its own evidence); the companion PR; reusing
  056's CI check when the target opts in; the early warning when no reference can be built.
- **Scope (out):** the reference deciding what the hidden tests assert (the test author never sees
  it); retrying the reference Job automatically more than once; using a worker attempt as the
  reference after the fact (it is graded by the hidden tests: circular); references for items
  without hidden tests.
- **Spec dir:** specs/057-auto-reference
- **Depends on:** 041, 052
- **Governed by:** C-12, C-14, C-16
- **Notes:** Issue #362 (tracking issue). **Not on hold (owner decision 2026-12-17):** first held until 055 reports, then the
  owner chose the same day to spec it now; 055 still measures whether references pay for
  themselves. **Motivating case, documcp 007 US3 (2026-12-17):** the reference took a separate
  session that could not commit, a pasted handoff report, the main session opening companion
  PR #33, an owner review of three design choices the reference session made by guessing what
  the hidden tests might check, a merge, and `author prove`; a failed proof loops back. Only the
  review needed the owner's judgement. Owner's question
  (2026-12-17): "for code reference paths should that be automatic … when it determines it needs
  it". Side effect worth measuring in 055: a reference Job that can't pass the project's own tests
  is an early sign the spec or plan isn't buildable, before any graded attempt (documcp 007 US1's
  failed attempts were found only after two). Cost: about one worker attempt per item that needs
  one.

### 058 — Roadmap-release loop: the planning merge releases items, and a scheduled loop builds them  [status: specced]

- **Description:** Today each item is released one at a time (step mode's `chalkeus:proposed`
  label, added by an approver; lines 2349-2350) and waits for a mode approval, and its status
  change is its own PR. The owner and the controller already plan and spec every item together and
  merge that planning change. This item makes that merge the release (C-12, amendment
  2026-12-20), and adds a scheduled loop that then builds the released, ready items on its own, in
  dependency order, until a blocker stops it, so the owner can walk away and know what was planned
  and specced gets built.
- **Outcome:** after the owner merges a planning change to the default branch, the laptop loop
  (step mode, 021, with the GitHub-loop watcher, 004) sees the change on its next poll, lists the
  items that merge released, and inside the target's run window builds each released item that is
  ready, one after another in dependency order, with no per-item label and, for low-risk items,
  no `/approve mode`. Each item still ends in a draft PR a human merges (C-04). Merged items
  wait for one batched status change that a human approves. The loop starts nothing outside its
  run window, past the period budget (009, once built) or while a blocker stands, and says why.
  It pauses and tells the owner when the target has more open issues outside the roadmap than
  the owner's threshold, and resumes after one planning PR links or records them. The same loop
  runs in cluster mode through the operator (011) later; 011 is not needed first.
- **Scope (in):**
  - **the release is the planning merge:** an item counts as released when it is on the default
    branch, prepared (a spec and a task list exist, no open questions remain) and in a status
    that allows work (`planned`), as left by a merge made by a listed approver. The evidence
    records the release as that merge commit and who merged it. Readiness still comes only from
    `spec status` (C-01, C-02);
  - **the roadmap-change trigger:** step mode and `forge github watch` poll the default branch
    for a new merge that changes `.specify/memory/roadmap.md` or an item's spec folder, and
    re-read readiness when one lands. Polling, as the other laptop watchers do (line
    2354); signed webhooks stay 010's, in cluster mode;
  - **dependency order:** the next item is the first released, ready item in roadmap order whose
    dependencies are `verified`; blocked items wait and are picked up when their dependency
    becomes `verified`, as 015's queue does for released waves;
  - **hidden tests prepared in planning:** the hidden-tests PR on the companion is reviewed and
    merged during planning. Auto-draft (024) may still draft them, but the loop does not wait on
    a tests PR per item after release; an item whose hidden tests are missing or unproven is
    skipped with its readiness reason (`HIDDEN_TESTS_UNVERIFIED`, 041) and reported;
  - **mode:** for low-risk items, no per-item `/approve mode`: the run starts under the target's
    standing mode approval (021, bounded by attempts, retries, spend cap and deadline) or under
    bounds the owner set for the loop. High-risk items: open question 2 (the owner accepted
    the drafted high-risk handling on 2026-12-20, but the draft states no rule for them);
  - **run windows:** a per-target schedule (for example nights, or certain days and hours, in a
    named time zone) during which the loop may start items; outside it the loop waits and starts
    nothing new. An item already running finishes under its own deadline. With a self-hosted
    model the window may be always on. On a laptop the loop runs only while the machine is awake
    and carries on after it wakes;
  - **budget:** the per-attempt caps still apply; once 009 is built, its period budget is checked
    before each item starts, and the loop pauses when the budget is used or cannot be evaluated;
  - **blockers:** before each item the loop checks for blockers and pauses the whole loop, or
    skips the item, with a reason (below). Loop-wide: the unlinked-issue threshold, the budget,
    a failed `doctor`, an issue list it cannot read. Item-level: not ready, hidden tests
    unproven, unknown work sent back to planning (033), retries used up, a crashed run (042);
  - **unlinked-issue check:** the count of the target's open issues in spec-status's issues
    skill group "outside the roadmap" (an issue is linked only when an item names it with a
    capital-I `Issue #N`, and recorded out of scope only when an item's Scope (out) records
    `Issue #N`; lowercase, back-pointers and bare `#N` do not count; extension 0.6.x, installed
    here as 0.6.1). Above the threshold, the loop pauses before starting the next item with
    `UNLINKED_ISSUES_OVER_THRESHOLD` and posts the count and the issues on the target. Clearing
    is batched as in 044: the owner links each issue from an item with `Issue #N`, or records
    it under Scope (out), in one planning PR; after that PR merges, the loop re-counts and
    resumes. Forge never edits the roadmap and files no issue by itself;
  - **batched status change:** after item PRs are merged and reconcile's checks pass, the
    proposed `verified` changes for all such items go into one status PR, which a listed
    approver merges (C-04, C-12). Whether that PR may also carry planning changes is open
    question 5;
  - **pause and resume by the owner:** a way to pause and resume the loop on GitHub or in the
    terminal (the form is for the spec), recorded with who did it;
  - **evidence and audit:** each start records why the item counted as released (merge commit,
    merger), the window, the budget state and the unlinked-issue count at the start; each pause
    records its reason code. The audit checks that no loop-started run lacks a recorded release
    merge by an approver;
  - **cluster mode later:** 011 runs the same loop and the same decisions in the cluster, with
    the same evidence (C-11);
  - docs: `docs/github-loop.md`, `docs/operator-guide.md` and the README's "What stays yours"
    list (README.md lines 136-144).
- **Scope (out):**
  - auto-merging any PR (C-04), including the batched status PR;
  - writing specs, tasks or the roadmap, or filing, closing or labelling issues (C-12);
  - starting an item that is not on the default branch, not prepared, or not released;
  - starting work from a TODO, a discovered gap or an issue that no item links (028);
  - parallel items (015's waves); the first version builds one item at a time;
  - cluster mode itself (011) and signed webhooks (010);
  - building 009's period budget or 044's onboarding audit;
  - changing hidden tests, grading or the ready gate.
- **Spec dir:** specs/058-roadmap-release-loop
- **Depends on:** 021, 004
- **Governed by:** C-01, C-02, C-03, C-04, C-11, C-12, C-14
- **Addresses:** docs/prd.md §4 step 4 (Route), F6, F7
- **Notes:** Issue #363 (tracking issue). Its first live run also covers 026's SC-008 (a sliced
  item from release to `verified` with GitHub actions only), not exercised live in 026 (026 debrief
  F3, owner 2026-12-20). Owner direction 2026-12-20 (Tosin Akinosho, chat): humans and the agent plan locally,
  and merging the planning change is the release, because releasing each item by hand was the
  bottleneck against a single harness; an always-running loop then works through the ready items
  unless there is a blocker, scheduled so model budget is not burnt unless the model is
  self-hosted; too many open issues not linked to a roadmap item can be a blocker, cleared in one
  planning PR; it must work on a laptop first; and it is the priority. Motivating example: the
  owner's Persona Studio run, which linked 19 issues and left 0 outside the roadmap (the owner's
  own figure, from his 2026-12-03 "Loop Engineering" post as recorded in the 044 draft; not
  independently checked). **Priority and the holds:** 055 says no new features during the
  experiment, and 053, 054 and 056 are held until it reports (057's hold was lifted 2026-12-17).
  **Priority (owner, 2026-12-20):** 058 is the priority planned item. **055 and the holds
  (owner decision 2026-12-20, option C):** 055 runs now on today's step mode as the baseline;
  058 is specced while 055 runs and built when 055 reports, or sooner if the owner lifts the
  wait; then 055's Chalkeus tasks are re-run with 058 and compared with the baseline and the
  OpenCode arm. The holds on 053, 054 and 056 stay until 055 reports unless the owner changes
  them.
  **Decisions recorded (owner, 2026-12-20):** the C-12 amendment wording and the PRD step 4
  wording change are accepted; the version bump is MAJOR, 1.58.0 to 2.0.0. The owner also
  accepted "the drafted unlinked-issue threshold default and high-risk handling as written",
  but the draft states no default value (open question 1) and no high-risk rule (open question
  2), so both stay open until the owner states them.
  **Dependencies:** 021 (step mode, verified) and 004 (GitHub loop and its watcher, verified). Not
  009 or 044: 009 (period budget, planned) is phased in when built, and until then the loop is
  bounded by the run window, the standing approval's spend cap and deadline, and the per-attempt
  caps; 021's notes already say the budget "should land before standing approvals are used beyond
  a single item" (lines 2340-2341). Whether 009 must land before the loop runs more than one
  item is still open (owner, 2026-12-20: "we can determine"; see the open questions). 044
  (onboarding audit, planned) shares the link rule and the batched clearing, but the
  unlinked-issue count needs only the issues read 044 already names (`ghloop.Reader.Issues`) and
  the skill's rule, so 058 can carry that small read itself and reuse 044's if 044 lands first.
  **Acceptance** (kind with Calico in CI, 025; a fixture target with a fake GitHub, as 044 and
  045 use; a stub model or the fixture worker, so no model spend):
  (a) with the loop on, a fixture planning change merged to the default branch by a listed
  approver releases its two prepared items; the loop starts the first ready one with no
  `chalkeus:proposed` label and no `/approve mode`, and the evidence records the merge commit
  and merger;
  (b) a planning change merged by an account not in the approver list, or by the publisher
  identity, releases nothing, and the loop records `RELEASE_NOT_BY_APPROVER`;
  (c) an item whose spec or tasks are missing, or that has an open question, is not started and
  is listed with its readiness reason;
  (d) with item B depending on item A, B does not start until A is `verified`; after A's PR is
  merged, A is proposed in the batched status change, and B starts only after that change is
  merged by an approver;
  (e) two merged items produce one status PR proposing both; a status PR merged by the publisher
  or a non-approver is refused as today;
  (f) outside the run window the loop starts no item and records `OUTSIDE_RUN_WINDOW`; inside
  the window it starts the next one; a window set to always on starts items whenever they are
  ready;
  (g) with the period budget used up (009's check, or a test double until 009 is built), the
  next item is not started and the loop records `PERIOD_BUDGET_EXHAUSTED`;
  (h) with a threshold of 2 and 3 open issues outside the roadmap on the fake GitHub, the loop
  starts nothing and records `UNLINKED_ISSUES_OVER_THRESHOLD`, naming the 3 issues; an issue
  linked by lowercase `issue #N` or by `Tracked in roadmap item NNN` still counts as outside;
  after one planning PR links two of them and records the third under Scope (out), the re-count
  is 0 and the loop resumes;
  (i) when the issue list cannot be read, or may be incomplete, the loop starts nothing and
  records `ISSUE_LIST_UNAVAILABLE` (fail closed);
  (j) stopping the loop process between items and starting it again neither starts a second run
  of an item nor opens a second PR (040's one run per item; 042 once built);
  (k) with the loop off, behaviour is as today: an item starts only after its per-item release;
  (l) every loop-started run passes the audit, and no worker or publisher gains a credential.
  **Open questions (058):**
  1. ~~**Threshold:** the default for open issues outside the roadmap, and whether it is a count
     or a share. Should 0 be the default, as 044's hard stop requires zero unknown findings at
     onboarding? Are pull requests and Chalkeus's own issues (mirror issues, `chalkeus-finding`)
     left out of the count?~~ Decided 2026-12-20 (owner, 058 spec FR-012): a count, default 0,
     raisable per target; pull requests and Chalkeus's own issues are not counted.
  2. ~~**High risk:** keep `/approve mode` for high-risk items, or let the planning merge cover
     them? Medium risk too? The risk route in PRD step 4 has no forge command yet.~~ Decided
     2026-12-20 (owner, 058 spec FR-006–006b): a high-risk item keeps one `/approve mode`, posted
     as soon as it is released while the loop goes on with independent items; medium is treated
     as low; risk is declared in planning with a `Risk: high` line, never rated by forge.
  3. **What counts as "blocked":** which reasons pause the whole loop (unlinked issues, budget,
     `doctor`, unreadable issues) and which only skip one item (not ready, hidden tests
     unproven, retries used up, sent back to planning)?
  4. **Dependency chains and the status change:** C-12 says every unblock passes through an
     approved status change (lines 1419-1420), and an item is `verified` only when the evidence
     supports it, which unblocks the next (lines 1336-1337). With batched status changes, does a
     chain wait for the owner to merge the batch, or may a dependent item start once the
     dependency's PR merge passed reconcile, with the status recorded later? The second would
     need its own decision. Decided 2026-12-20 (owner, 058 spec FR-010): a chain waits for the
     approved batched status change (C-12 as written); the second option stays out of scope.
  5. **Batched status PR:** a separate PR, or status lines carried in the owner's next planning
     PR? And how does `/approve acceptance` fit for items whose spec lists acceptance checks?
  6. **Run-window config:** setting names, format and time zone; default (off, or always on);
     what happens to an item running when the window ends; how a self-hosted model is declared.
  7. **033 (unknown work back to planning):** when the loop hits unknown work, does it skip that
     item, send it back to planning and carry on with others, or pause? 033 today offers the
     choice at the retry question, which a human answers.
  8. **042 (crash recovery):** 042 leaves a crashed attempt at `awaiting-retry` so a human
     approves before more model spend. Does the loop wait for that approval, or may it resume a
     crashed run inside its budget? 042 is planned.
  9. **045 (rework):** a draft PR waiting for review or rework: does the loop go on to the next
     independent item, and does a `/rework` change anything about the schedule?
  10. **047 (lessons):** should the loop's pauses and skips feed 047 as candidate lessons, and
      should a candidate lesson ever pause the loop? 047's ledger changes no gate today.
  11. **The old per-item release:** does the `chalkeus:proposed` label stay for targets that
      leave the loop off?
  12. **Items already on main:** when the loop is first switched on, are items already prepared
      on the default branch treated as released, or only items merged after that?
  13. ~~**Priority against 055 and the holds**~~ Decided 2026-12-20 (owner): option C (see the
      priority note above).
  14. **009 before more than one item:** must 009's period budget land before the loop runs
      more than one item? Still open (owner, 2026-12-20: "we can determine").


  - **Amendment 2026-12-20 (owner, after the 058 plan; constitution 2.0.0):**
    - **Approval per item, not by settings:** each released item's entry carries
      `- **Approval:** release | per-run` (missing means per-run). Planning may add
      `- **Approval recommended:** release | per-run — <reasons>` from checkable facts (readiness,
      hidden tests proven, risk, task count, open dependencies); it is advice and never counts as
      approval; the run records whether the merged line matched. `FORGE_LOOP=on` is set once per
      target; day-to-day switching is the line, and pause/resume for the whole loop. Switching is
      safe for work in progress (a started run finishes under its recorded approval).
    - **High risk by release needs a code review:** a high-risk item is per-run unless a human marks
      that item `release`; it then needs a review on the graded head before its status change.
      Reviewers are named per target as `user:`, `team:`, `bot:` (a review app) or `chalkeus` (044's
      review skill, run isolated on the draft PR), each with a pass rule: `approve` or
      `no-open-findings`. A high-risk item needs an `approve` reviewer or `chalkeus`; comment-only
      bots alone are refused (`REVIEW_TOO_WEAK`). Any item may ask for a review with
      `- **Review:** required`. The draft PR is labelled review-pending so nobody merges it by
      accident; merging stays the human's.
    - **Review findings, decided per finding:** forge recommends a route for each open finding with
      its reason (rework: in the item's paths and not against the spec; replan: the spec caused it;
      follow-up: outside the item or pre-existing; dismiss: recorded with who and why). The human
      answers per finding or accepts all (`/findings accept`, `/rework N`, `/replan N`, or the
      terminal). For walking away, planning may set `- **On findings:** rework`: the loop then
      reworks (045) within a small limit and the item's caps, and the reviewer reviews again; a
      high-risk item gets this only when a human marked that item. Agents never edit specs; follow-up
      issues are filed only after the human approves each.
    - **Live result (documcp PR #263, 007 US3, 2026-12-20):** with a repository ruleset
      "Automatically request Copilot code review" (draft PRs included), Copilot did not review the
      publisher's draft PR; it was requested at the moment the owner marked the PR ready for review,
      its work was attributed to the owner, and it posted a `COMMENTED` review as
      `copilot-pull-request-reviewer[bot]` about 4 minutes later: "Changes recommended", one
      high-severity thread (`memory_import_advanced` registered with `pathArgs: []`, so the allowed-
      roots check skips its `inputPath`). The gap predates US3 (the spec kept memory tools as
      before); the owner merged as is and tracks it separately. So Copilot fits `no-open-findings`,
      starts only on "ready for review", and runs on the human's plan; 058's research R13a records
      options A (ruleset), B (request as the operator, opt-in) and C (never alone for high risk).
    - **Line format (owner, 2026-12-20, with 059's plan):** a new `- **Approval:**` field line would
      make `spec status` fatal (`SS_ITEM_MALFORMED`) and stop readiness for every item of the
      target. Run choices (`Approval`, `Review`, `On findings`, and 059's `Model`, `Risk`) are
      therefore written as an indented list under the entry's Notes (`  - Approval: release`);
      forge reads them from the raw entry text. 058's plan follows this when it is built.
    - **Reads the event log (owner, 2026-12-20):** the release loop reads each run's
      `events.jsonl` (041's schema) to know where an item stands (paused, approved, PR open,
      reconciled, verified) and why it stopped (codes only), rather than parsing `run.json`. It is
      the first new reader of that schema; it never needs hidden-test or reference content.

### 059 — Per-item run choices: targets set limits, items choose within them in planning  [status: in-progress]

- **Description:** Most per-target settings fix choices that should differ from item to item: the
  model (and whether a free model may see the code), the budget, slicing, whether forge builds the
  reference or drafts the hidden tests, the security level, the change type. The owner found the
  same pattern twice on 2026-12-20 (the approval line and the review-findings route in 058): a
  fixed setting is too rigid; a choice per item, recommended in planning and decided by the human's
  merge, is not.
- **Outcome:** a target's profile holds facts and limits (repository, commands, toolchain,
  registries, approvers, private flag, the allowed model list, whether free models are allowed at
  all, maximum spend and deadline, the minimum security level). Each item's roadmap entry may
  carry choices within those limits: `- **Model:**`, `- **Budget:**`, `- **Slices:**`,
  `- **Reference:** auto | manual`, `- **Tests:** auto | manual`, `- **Security level:**`
  (raise only), `- **Change type:**`. Planning (the plan and tasks skills) writes a recommended
  value with its reason for each; forge reads only the merged lines, refuses a choice outside the
  target's limits with a code, and records each choice and whether it matched the recommendation in
  the run's evidence and the mode question. Without a line, today's target default applies.
- **Scope (in):** the entry fields and their validation against the target's limits; the planning
  recommendations; forge reading them in readiness and the run mode; evidence and audit; docs.
  **Model choice first:** the documcp 007 US3 run (2026-12-20) used a free model that may train on
  requests for a security-relevant refactor because the target allows free models for every item.
- **Scope (out):** per-item repository facts (commands, toolchain, registries, approvers stay per
  target); lowering a security level below the target's; free models on a private target (always
  refused, unchanged); agents writing the lines themselves (they only recommend).
- **Depends on:** none
- **Spec dir:** specs/059-per-item-model
- **Notes:** Issue #364 (tracking issue). Issue #313 (a per-target spend cap; part 2, #350, gives the target a maximum
  and lets an item raise its own budget up to it). Added 2026-12-20 (owner). specs/059-per-item-model is part 1 (model choice); later parts get their own specs. 058 reads these lines once it is built; 030 budgets stay the default. Open questions: (1) do limits live in the target profile
  only, or may the roadmap's constitution section set project-wide limits too? (2) the exact budget
  fields (spend, tokens, deadline, retries, worker size) and how they combine with 030's catalog
  sizing; (3) whether a per-item model choice also covers the reference build (057) and the
  Chalkeus reviewer (044, 058), which must use a model other than the build's.

### 060 — Status change bumps the target roadmap's version and Sync Impact Report  [status: planned]

- **Description:** When forge applies an approved status change to a target's roadmap, it also
  records the change the way the roadmap extension does, so the roadmap's version keeps
  describing its content.
- **Outcome:** After an approved reconcile, the target roadmap's footer has its PATCH version
  bumped and **Last Amended** set to the date, and its Sync Impact Report has an entry for the
  change (earlier entries kept as "Prior:"). A roadmap with no parseable footer or Sync Impact
  Report gets the status change alone, as today, and the reconcile output says so.
- **Scope (in):** the status edit forge applies at reconcile (`internal/reconcile/reconcile.go`,
  `StatusEdit`); the version, date and Sync Impact Report update; the fallback and its message;
  tests.
- **Scope (out):** other roadmap edits; repairing roadmaps already left unbumped.
- **Depends on:** none
- **Notes:** Issue #306. Found 2026-12-07: run 20261207T160913Z's reconcile on documcp
  (`004: specced → verified`, commit f9e348b) changed only the heading, and documcp #243 had to
  repair the version. Added 2026-12-20 from the spec-status issues reconciliation.

### 061 — A failed isolation check stops the attempt  [status: planned]

- **Description:** When the live isolation checks before an attempt (P06, P07) fail, forge does
  not start the worker; it pauses with a code and tells a leak apart from a check that couldn't
  prove anything.
- **Outcome:** A P06 or P07 failure before an attempt starts no worker and pauses with
  `ISOLATION_CHECK_FAILED`, shown in the diagnosis. A leak (`github_via_proxy`, `direct` or the
  twin's stand-in answered) stops the run; an inconclusive check (the control pod unreachable,
  or `probe not ready`) retries the probe once, then pauses. `docs/troubleshooting.md` covers both.
- **Scope (in):** gating the worker on P06/P07 (`internal/checks`); the two failure kinds in the
  check detail; the one probe retry; the diagnosis line; the troubleshooting entry; tests.
- **Scope (out):** changing what P06/P07 test; other isolation checks.
- **Depends on:** none
- **Notes:** Issue #309. Found 2026-12-08: documcp 006 run 20261208T030040Z printed
  `FAIL P06 FR-009b`, then attempt 1 ran to its 2400 s deadline; the control pod couldn't reach
  github.com (a flake, not a leak), and the diagnosis didn't mention it. 031 left this out
  (its Notes). Added 2026-12-20 from the spec-status issues reconciliation.

### 062 — Prepare refreshes the network plugin first, and a pod that never starts is not a toolchain failure  [status: planned]

- **Description:** On a cluster whose Calico CNI token has expired, the toolchain probe in
  prepare fails before any attempt and is reported as the image's fault. Forge should refresh
  (or check) the token before prepare's first pod, and name an infrastructure cause when a pod
  never starts.
- **Outcome:** Prepare checks the CNI token and restarts calico-node when it has expired, before
  its first pod, as attempts already do. A probe pod that never reaches Running (a sandbox or CNI
  error in its events) is reported as an infrastructure cause with its event, not
  `TOOLCHAIN_CONTRACT`, and does not send the operator back to planning.
- **Scope (in):** the token check and refresh before prepare's pods; classifying a pod that never
  started from its events; the diagnosis wording; `docs/troubleshooting.md#calico-token-expired`;
  tests.
- **Scope (out):** renewing the token in Calico itself; other network plugins.
- **Depends on:** none
- **Notes:** Issue #314. Found 2026-12-14: documcp run 20261214T151338Z (item 007 slice US1)
  failed in prepare with `TOOLCHAIN_CONTRACT` (probe DeadlineExceeded) on the Mac kind cluster;
  a calico-node restart fixed it. 031 added the refresh before each attempt (its Notes). Added
  2026-12-20 from the spec-status issues reconciliation.

### 063 — The worker agent's grep tool works  [status: planned]

- **Description:** In the worker image, every call of the agent's grep tool fails with
  `ripgrep execution failed`, so the agent falls back to slower tools and spends more.
- **Outcome:** The agent's grep tool runs in the worker image under the worker's security
  context, and an image check runs it once on a file in `/work/task`, so a broken tool fails the
  image test instead of an attempt.
- **Scope (in):** finding the cause (the `rg` binary missing, not on `PATH`, or blocked by the
  security context); the fix in the worker image; the image check.
- **Scope (out):** other agent tools; harness images other than OpenCode's (008).
- **Depends on:** none
- **Notes:** Issue #312. Found 2026-12-09: documcp run 20261209T193754Z attempt 1, 6 of 6 grep
  calls failed; the attempt ended on the spend cap. Added 2026-12-20 from the spec-status issues
  reconciliation.

### 064 — The laptop gate evaluates spec status in-process, with the spec-status library  [status: planned]

- **Description:** The gate, the GitHub sync and the reconcile step run the `spec` CLI and parse
  its JSON. spec-status has shipped its Go library (`github.com/tosin2013/spec-status/pkg/status`,
  v0.4.0, tosin2013/spec-status#65), so the laptop pilot can evaluate the same report in-process,
  with no binary to install.
- **Outcome:** On the laptop, the gate, `forge github sync` and reconcile get the status report
  from `status.Load` (the library at the version pinned in `pilot/pins.env`); a test shows the
  library and the CLI give identical decisions on the fixture and the committed target
  roadmaps; the CLI stays as a fallback. The grader keeps the CLI inside its isolated image.
- **Scope (in):** a library implementation beside `ExecStatus` (`internal/gate`); the same source
  for `internal/ghloop` sync and `internal/reconcile`; the module pinned to the same release as
  the CLI; the equivalence test; `doctor` reporting which source is used; docs.
- **Scope (out):** the cluster operator's use of the library (011); the grader's CLI.
- **Depends on:** none
- **Notes:** Issue #44. Split out of 011 by the owner (2026-12-20): the library exists, so the
  laptop side need not wait for the operator. 011 keeps the operator part.

## Open Questions

- Q1 — Final project name and repo location (new repo vs. inside the spec-status
  org). Interim home: GitHub repo tosin2013/specfoundry (public since 2026-11-13, Apache-2.0,
  with CONTRIBUTING and a Code of Conduct).
  **Planned 2026-11-21 (owner):** the product name is Chalkeus (Q7). After 1.28.0 merges, a
  single follow-up change updates the Go module path, imports, docs, CI badges and GitHub
  App references, then the GitHub repo is renamed to tosin2013/chalkeus in settings (the
  owner does that, or gives an explicit go-ahead). Both happen before 013 ships. GitHub
  redirects the old URLs. This revision does not rename the repo or change the code. The
  "new repo vs. inside the spec-status org" options are not the plan; the repo stays under
  tosin2013 and is renamed in place.
  **Resolved 2026-11-23 (027):** the repository is tosin2013/chalkeus and the Go module
  `github.com/tosin2013/chalkeus`; GitHub redirects the old address.
- Q2 — Kelos as wrapped dependency vs. fork (default: wrap, see C-05). **Resolved
  2026-11-13:** never fork; wrap only if the security bar is met by configuration,
  otherwise do not adopt (C-05 amended).
- Q3 — Which machine runs M1 and M2 (Ubuntu box, Mac, another lab machine). **M1 decided
  2026-11-13:** the Ubuntu host (31 GB, 8 CPUs). Still open for M2.
- Q4 — Granularity: one worker run per roadmap entry, or per task or issue. **Decided
  for M1:** one worker run per roadmap item. Revisit in 004, where issues are per task.
  **Decided 2026-11-21 (owner decision, Tosin Akinosho; issue #142):** a run builds one
  *slice* of an item (one phase of its approved `tasks.md`, by default the whole item), and the
  item stays the unit that is verified and unblocks dependents. See 026.
- Q5 — Worker model provider and spend cap defaults. **Partly decided 2026-11-13:**
  harness OpenCode 2.2.7; provider is operator configuration (not named in docs); caps
  default to $1 per attempt with a 2M-token fallback when the provider reports no cost.
  Still open: provider choice for shared use, and USD accounting (declaring model
  prices).
  **Amended 2026-11-18 (owner):** OpenCode's own services (for example OpenCode Go) may be
  named in the docs as a quick start, because OpenCode is already the harness; other providers
  stay operator configuration. `pilot import-opencode --from-login` imports an OpenCode API-key
  login (never a subscription OAuth login), and `pilot doctor` checks the model key with one tiny
  request before any run.
  **Reopened 2026-11-26 by 039:** whether forge may use a subscription OAuth login is open again
  (Q15, Q16); until they are decided, the 2026-11-18 rule stands.
- Q6 — Which spec delivers operator observability (C-10): metrics, traces and events for
  gate decisions, attempts, spend and run duration to an operator-run collector? Candidates:
  a new entry after 003, or folded into 004/005. **Resolved 2026-11-13:** entry 007.
- Q7 — Product name and CLI interface: `pilot` is a prototype name, and the CLI becomes
  the interface for humans and LLM agents in both modes (C-11). Decide the name and the
  stable command surface before 011 (raised 2026-11-14).
  **2026-11-19:** the name also sets 021's proposal label (a profile setting with a placeholder
  until then). The `specfoundry` GitHub organization name is taken.
  **Resolved 2026-11-21 (owner, 1.27.0):** brand SpecFoundry; installed binary `specfoundry`,
  with `pilot` as a subcommand (`specfoundry pilot …`); tab completion on install (013);
  proposal label default `specfoundry:proposed` (021). Why not bare `pilot`: an existing AI
  ticket-to-PR tool already ships a `pilot` CLI; why not `sf`: the Salesforce CLI's binary
  (research return MSG-2115). Not a trademark clearance: the `specfoundry` GitHub org is a
  public org of unknown control, and another project uses the exact name SpecFoundry. Releases
  come from tosin2013/specfoundry for now. Short alias: `sfy`, an opt-in shell alias the
  installer offers, not a binary. Docs, harness rules and agents always use `specfoundry`.
  `sfy` over `sfd`: an existing `sfd` CLI wraps the Salesforce CLI (next to the `sf`
  clash), while the `sfy` uses found were small and unrelated.
  **Re-resolved 2026-11-21 (owner, 1.28.0, superseding 1.27.0):** brand Chalkeus (Greek
  χαλκεύς, "smith"); installed binary `chalkeus`, with `forge` as the main subcommand
  (`chalkeus forge …`); `pilot` is renamed to `forge` to fit the smith theme; tab
  completion on install (013); proposal label default
  `chalkeus:proposed` (021). Name check: no US trademark and no npm, PyPI, crates, Go,
  Homebrew, Docker Hub or Artifact Hub clash; chalkeus.com has been parked since 2015; a
  Polish metalworking firm trades as Chalkeus; EU and WIPO were unchecked. The owner
  accepts that risk and will revisit if the project gets very popular. Short alias: `chk`,
  an opt-in shell alias the installer offers, not a binary. `chk` is not a common Unix
  command, not an exact Debian, Ubuntu or Homebrew-core package, and the npm package `chk`
  has no bin; the uses found (a small third-party Homebrew kubectl version switcher, and a
  Windows GUI hash tool) were small and unrelated. Docs, harness rules and agents always
  use `chalkeus`. The repo stays tosin2013/specfoundry until the planned rename in Q1.
  The chalkeus.dev domain is a separate, undecided money call.
- Q8 — Using the pilot across projects and harnesses (raised 2026-11-15, 012 debrief).
  - Do harness ask rules live per user, or does a `pilot` command install them?
  - Today's rules match the `pilot/pilot` path; an installed CLI (013) changes the pattern.
    Per Q7 (re-resolved 2026-11-21, 1.28.0, superseding 1.27.0) the installed binary is
    `chalkeus`, so rules match `chalkeus forge …`, not a bare `pilot`.
  - How are agents that run in a real terminal handled (Warp, for example)? Such an agent
    could answer a `[y/N]` prompt that the audit records as `tty`.
  - Do harnesses other than Claude Code get a deny rule for `approvals/`?

  Relevant to 008, 011 and 013.
- Q9 — When does the operator move to its own repo (raised 2026-11-15)? Default: it stays
  in `operator/` here. Split when it has its own toolchain and release cadence (for example
  a Go operator with an OLM bundle) **and** the evidence and audit contract is versioned
  and language-neutral, so the CLI and the operator can each check it independently. Name
  per Q7. **Partly resolved 2026-11-15:** the operator is written in Go, in the same Go module
  as the CLI (C-13). They share code, so the remaining question is only when `operator/`
  needs its own release cadence or OLM bundle repository.
- Q10 — Distribution channels and timing (raised 2026-11-15). Proposed, not yet decided:
  - CLI on GitHub Releases with checksums (013); images on GHCR or Quay by digest (C-09, 005);
  - after 011 is verified: a **Helm chart**, hosted as an OCI artifact on GHCR and listed on
    **Artifact Hub** (artifacthub.io, an index that links to where charts are hosted), and the
    operator as an OLM bundle on **OperatorHub.io** (submitted by PR to the community
    operators repository). Artifact Hub can index the operator too;
  - a certified catalog listing later, on enterprise demand (needs certified base images);
  - everything stays mirrorable for companies with internal registries: digest-only
    references, checksums, a configurable registry prefix, and no runtime internet fetch
    during install.
- Q11 — Greenfield bootstrap (raised 2026-11-15). An empty repository has no build, tests or
  code to grade against. Options: item 001 is a human-specified scaffold (project layout, test
  harness, CI) whose acceptance tests the human writes, graded like any other item; or
  greenfield stays out of scope until 014 is verified on brownfield repos. Planning still comes
  first either way (constitution, roadmap, spec and tasks, C-12). **Resolved 2026-11-15:**
  entry 017, after 014; item 001 of a new project is a human-specified scaffold, validated on
  a Node.js repository.
- Q12 — Parallel tasks inside an item (raised 2026-11-16). Run unblocked `[P]` tasks of one
  item at the same time? Open: whether each task gets its own draft PR or they combine into the
  item's PR; how overlapping file scopes are detected; how much the human and the worker need to
  see of the schedule (proposed: the human sees the plan at release, the worker sees only its
  task). Relates to Q4 (granularity), 004 (issues per task) and 015.
  **2026-11-21:** 026 (slice runs) splits an item into sequential slices, one per `tasks.md`
  phase. Running unblocked `[P]` tasks at the same time is still this question (and 015).
- Q13 — How planning scales (raised 2026-11-16). Under C-12 the limit on throughput is how fast
  humans prepare items (spec, tasks, hidden tests), not how many workers run.
  ~~Open: whether agents may draft specs, tasks or tests for a human to approve, and what
  tooling helps (for example migration analysis reports in brownfield upgrades).~~
  **Tests half resolved 2026-11-17 (owner decision, Tosin Akinosho):** agents may draft hidden
  acceptance tests only through the separate test-author role (018, C-12, C-14). A human reviews
  and merges them into the companion repository. Build workers never write or see them.
  ~~**Still open:** whether agents may draft specs or tasks for a human to approve, and what
  tooling helps (for example migration analysis reports in brownfield upgrades).~~
  **Specs half resolved 2026-11-18 (owner decision):** humans and the **controller** (the
  agent or harness driving the work, for example the session running `pilot` commands) plan
  together: the controller may draft a project's constitution, roadmap, specs and tasks with the
  human, and the human approves and merges them. Build workers still never plan, and the test
  author (018) stays a separate session from the controller (C-14). Still open: what tooling
  helps (for example migration analysis reports in brownfield upgrades).
- Q14 — Pluggable SCM details for 037 (raised 2026-11-26, issue #144).
  - Does Bitbucket Cloud's API open a draft pull request? If not, a `Draft:` title prefix plus
    branch restrictions stand in for it. Verify in 037's research.
  - Which self-managed GitLab instance carries 037's proof (an owner-run instance, or one
    stood up for the test), and does it need a corporate CA bundle?
  **Resolved 2026-11-26 (owner, 037 planning):** Bitbucket Cloud's API has a `draft` field on
  pull requests, and drafts can't be merged until marked ready (specs/037-pluggable-scm/
  research.md R3), so no stand-in is needed. The proof instance is a throwaway GitLab Community
  Edition container at a pinned version on the Ubuntu box, with a self-signed CA so the CA-bundle
  path is exercised (R9).
- Q15 [Q-039a] — May forge use a subscription (OAuth) model login for automated worker
  attempts under that provider's terms (for ChatGPT: OpenAI's terms for token sharing with
  third-party apps)? Owner decision; unblocks 039.
- Q16 [Q-039b] — Which token design for 039: a fresh access token per attempt (attempts capped
  under the token's life), or a refresher beside the worker (long attempts; a minting credential
  in the attempt's path)? Owner decision with the constitution IV review and C-07 (the worker
  proxies stay allowlist-only); unblocks 039.

## Cross-Cutting Notes

- **Delivery order (owner direction 2026-11-16):** laptop first, then OpenShift, in stages, so
  someone on a laptop can trust that the whole loop works end to end before the enterprise case.
  Dependencies are unchanged; this is the order of work among items that are ready.
  1. 016 Go pilot at parity (its T047 owner run also closes 004's superseded validation).
  2. 014 Any project, on kind with the fixture and a real repository; the EAP validation waits.
  3. 017 Greenfield bootstrap, end to end on a laptop (kind or minikube).
  4. 009 Period spend budget (015 depends on it).
  5. 015 Released waves, with a small laptop concurrency limit (for example 2).
  6. 013 Installable pilot release: the first release includes scaling, and brownfield
     intake (029), including failed Dependabot PRs.
  7. 005 OpenShift and remote clusters (laptop mode).
  8. 014's EAP validation on OpenShift with an in-cluster model.
  9. Then 007, 008, 010 and 011.
  028 (work governance) builds on 014 and 021, already verified, and does not block 013.
  Specify it after the remaining laptop close-out (026, 027, 029), or in parallel once those
  are in progress.
  029 (brownfield intake, including failed Dependabot PRs) ships with the laptop release
  (013 depends on it; owner, 2026-11-23).
- spec-status asks drafted in PRD §8 (report-only skills, per-item readiness exit
  code, CLI container image) gate 002 and 003 in practice; track them as upstream
  issues. **002 workarounds in place:** the gate runs on the host (no CLI image); the
  grader uses `spec status --json` (no report-only `verify-readiness`); reconcile is a
  deterministic pilot step (the skill needs an agent). See the 002 plan, Known limits.
- ~~**PRD drift (2026-11-13):** docs/prd.md F10 ("First backend is Kelos") and §9 M2 still
  describe Kelos as a backend. The owner has been sent replacement text; until the PRD is
  edited, the roadmap and constitution 1.1.0 take precedence.~~ Resolved 2026-11-13: the
  PRD was updated (F10, §6, §7, §9 M2, Q2, N1, new N4).
- **Accepted deviation (002):** constitution IV asks for per-run worker keys with spend
  caps. 002 copies a long-lived provider key into a per-attempt Secret (deleted with the
  attempt) and enforces the cap with the pilot watchdog and deadline. Accepted by the
  owner 2026-11-13; revisit in 003. Revisited in 003 (no better mechanism found, including
  in Kelos); carried to 005.
- **Cluster mode (2026-11-14):** in cluster mode, 007 (observability), 009 (period budgets)
  and 010 (event proposals) run in the operator (011); in laptop mode they run in the CLI,
  where they apply at all. Both modes keep C-11's guarantees.
- **CLI/operator split (2026-11-15, issue #25):** long-running, event-driven or
  credential-holding work belongs to the operator in cluster mode; human-started actions stay
  in the CLI.
  - **Moves to the operator:**
    - the run state machine;
    - watching for approvals and merges, and resuming;
    - decision posts and approval reading;
    - the status-change PR;
    - GitHub sync and drift on events;
    - App token minting and `scm-token` refresh;
    - publisher Jobs;
    - the gate container;
    - the P01–P10 checks;
    - evidence storage;
    - the wave scheduler (015), budgets (009), event intake (010) and telemetry (007).
  - **Stays in the CLI:**
    - `run` / `release`;
    - `approve` (harness channel);
    - `status` and `audit`;
    - on-demand `github sync|drift`;
    - `watch` (laptop mode);
    - credential setup and `reset-fixture`;
    - laptop `up` and `down`.

---

**Version**: 2.4.1 | **Ratified**: 2026-11-13 | **Last Amended**: 2026-12-20
