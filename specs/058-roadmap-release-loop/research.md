# Research: Roadmap-release loop (058)

All decisions below come from reading today's code (step mode 021, the GitHub loop 004, the
pipeline's mode and status-change steps, the audit) against the spec. Nothing is left as NEEDS
CLARIFICATION; one item needs an owner decision before implementation (R0).

## R0 — Constitution principle V (amendment proposed in PR #339: per item, recommendation, review)

- **Finding:** constitution 1.1.0, principle V: "A human approves the roadmap, confirms the
  risk/mode suggestion before any loop is staged, and merges every PR. The system … MUST NOT
  auto-merge or start a loop on its own." Roadmap 2.0.0 amended C-12 and the PRD (step 4) for 058
  on 2026-12-20; the constitution was not amended (still 1.1.0, 2026-11-13).
- **Decision (proposed):** amend principle V (MAJOR, 1.1.0 → 2.0.0, proposed in PR #339) in the PRD's words: with the
  roadmap-release loop switched on for a target, the human's merge of the planning change confirms
  the released low- and medium-risk items under the bounds the owner set once for the loop; a
  high-risk item still needs its own mode confirmation; the system still never merges and never
  starts work no human released.
- **Rationale:** 058 is legitimate only through the owner's C-12 decision; the constitution must
  say the same, or every loop-started run violates principle V as written.
- **Alternatives:** read "on its own" as already satisfied by the release merge (rejected: the
  text also requires a mode confirmation "before any loop is staged", which loop-started low-risk
  runs don't get per run); keep a per-run mode answer (rejected: that is the bottleneck 058 removes).

## R1 — Where the loop lives

- **Decision:** extend step mode (`internal/step`, `./chalkeus forge step`), not a new service.
  With `FORGE_LOOP=on`, an item counts as proposed when it is **released** (R2) instead of
  labelled; everything else in `step.Plan` stays: one item in flight per target, roadmap order,
  `doctor --baseline` before each run, relays, comments.
- **Rationale:** `step.ItemState.Proposed` and `step.Next`/`Plan` already are the loop the spec
  describes (one at a time, readiness from `spec status`, dependencies from `author.Candidates`).
  The new decisions are a different source for `Proposed`, a gate before `Doctor` (R5–R7), and the
  batched status change (R4).
- **Alternatives:** a new `forge loop` command and package (rejected: duplicates step mode's
  manager, logs and relays); the GitHub watcher (rejected: it is per run, not per target).

## R2 — What a release is, and how the loop finds it

- **Decision:** each pass, the loop reads the default branch's commits since the last one it saw
  (kept in the loop state) and, for each, the pull request it came from (`ListPullRequestsWithCommit`)
  with its `merged_by`. A commit whose pull request changed `.specify/memory/roadmap.md` or
  `specs/` and was merged by a listed approver (`ApproversOr`, compared case-insensitively) and
  not by the publisher identity is a **release merge**. Readiness at that commit decides which
  items it released: every item prepared there (spec, tasks, no open question, startable status)
  that wasn't already released. A later release merge that changes an item's spec folder becomes
  that item's release record from then on. A merge by anyone else releases nothing and is logged
  `RELEASE_NOT_BY_APPROVER`. A direct push (no pull request) releases nothing.
- **Rationale:** the merge is the human act C-12 names; `merged_by` is what 004 already trusts for
  status pull requests (`reconcile.CheckStatusPR`).
- **Alternatives:** any commit touching the roadmap (rejected: status pull requests are merged by
  approvers and would "release" unrelated items, and direct pushes have no merger); labels
  (rejected: the per-item label is what 058 removes).

## R3 — How a run proves it was released (the `release` approval channel)

- **Decision:** the loop starts a released low-/medium-risk item with
  `forge run --target t --item NNN --release <merge commit>`. `run` verifies the release itself,
  never trusting the caller: the target has the loop on; the commit is on the default branch and an
  ancestor of the run's base; its pull request was merged by a listed approver, not the publisher;
  the item's merged roadmap entry says `Approval: release` (R6, R12). Then `confirmMode` records the mode as approved on a new channel,
  `release`, with the merge commit, pull request number and merger (an `approval_channel` event and
  a `release` block in run.json). Any check failing refuses the run before staging anything, with
  `RELEASE_NOT_BY_APPROVER`, `RELEASE_NOT_ON_DEFAULT` or `RELEASE_LOOP_OFF`.
- **Rationale:** mode approvals today come through `tty`, `harness` or `github`
  (`decisions.Decide`); a fourth channel keeps the audit's model (one approved `mode` event per
  run) and puts the human act on record. Verifying in `run` means a hand-typed `--release` can't
  bypass the rule either.
- **Alternatives:** the loop writes an approval file into the run (rejected: the harness denies
  writes to `approvals/`, and an approval written by automation is no approval); skip the mode
  step for loop runs (rejected: the audit and the evidence would lose the mode record).

## R4 — The batched status change

- **Decision:** with the loop on, a run whose reconcile passes does not open its own status pull
  request; it pauses at a new state, `paused(awaiting-status-batch)`, keeping its reconcile record.
  Each pass, the loop collects every run in that state for the target, builds one status-change
  commit on the default branch that sets all their items to `verified` (the same `StatusEdit` per
  item, applied in roadmap order), and has the first run's publisher Job push it and open one pull
  request ("Status: verify 007, 009"). The loop writes the batch record (pull request number, base,
  items) into the step state and gives each run its `status_pr` and `status_batch`. Each run's
  watcher then reconciles as today with a batch-aware check, `CheckBatchStatusPR`: merged by a
  listed approver, not the publisher; only the roadmap changed; and the head equals the base with
  exactly the batch's status edits. Refusals keep today's codes (`STATUS_PR_MERGED_BY_PUBLISHER`,
  `STATUS_PR_EDITED`, …).
- **Rationale:** reuses the publisher Job (the only SCM credential holder, C-04/IV) and the
  existing reconcile; only the check's "exactly one item" rule widens to "exactly these items".
- **Alternatives:** status lines in the owner's next planning pull request (rejected for this
  version, spec assumption); the loop opening the pull request with the operator's own token
  (rejected: only the publisher writes).

## R5 — Unlinked issues

- **Decision:** a new reader call lists **open** issues only, with no 500 cap, and reports whether
  the list is complete (it stops and says "incomplete" past 2,000 or on any page error).
  Excluded: pull requests (as today), issues carrying a Chalkeus marker (`<!-- chalkeus:item=`
  mirror issues, `<!-- chalkeus:run=` tracking issues, and the loop's own control issue, R8) and
  issues labelled `chalkeus-finding`. Linked and out-of-scope sets come from the roadmap text with
  the spec-status issues skill's rule: capital-I `Issue #N` in an entry outside its Scope (out) is
  a link; inside Scope (out) it records the issue out of scope; lowercase `issue #N`, bare `#N`,
  `owner/repo#N` and back-pointers don't count. Above `FORGE_LOOP_ISSUE_THRESHOLD` (default 0) the
  loop pauses with `UNLINKED_ISSUES_OVER_THRESHOLD` and posts the numbers once per distinct set on
  the control issue. An incomplete or unreadable list pauses with `ISSUE_LIST_UNAVAILABLE`.
- **Rationale:** `ghloop.Reader.Issues` lists open and closed issues and stops at 500, so it can
  be silently incomplete (spec FR-013 needs fail-closed). The skill's rule is text matching
  (`spec` 0.6.1 has no issues command), so forge carries a small matcher with test vectors taken
  from the skill (and reuses 044's if it lands first).
- **Alternatives:** call the skill (rejected: it needs an agent session); count closed issues
  (rejected: the rule is about open work).

## R6 — Risk and per-run items

- **Decision:** an item is high-risk when its roadmap entry has a `- **Risk:** high` field (read
  from the entry's `source` lines, as readiness reads the entry). Its approval comes from its
  `Approval:` line (R12); a high-risk item without `Approval: release` is per-run. For a newly
  released per-run item the loop posts once on the item's mirror issue: "This item is approved per
  run. Reply `/approve mode` to let the loop run it within these bounds: …". A comment from a
  listed approver (the existing `ghloop` approval rules: author, permission, edited-after check) is
  recorded in the loop state as that item's mode approval for that release. When the item's turn
  comes, the loop starts `run --release <commit> --mode-comment <id>`; `run` re-reads the comment
  and verifies it before recording the `release` channel with `approval: per-run` and the comment.
  Until approved, the item and its dependents are skipped with `AWAITING_MODE_APPROVAL`;
  independent items go on.
- **Rationale:** asking at release lets the owner answer early (spec FR-006b) without starting a
  run that would hold the target's one slot while waiting; the run still checks the approval
  itself.
- **Alternatives:** start the run and let it pause at `awaiting-mode` (rejected: a paused run is
  "in flight" in `step.Plan` and blocks independent items); a risk command (rejected: risk is
  declared in planning, FR-006a).

## R7 — Run windows and the interim budget

- **Decision:** `FORGE_LOOP_WINDOW` per target: `always`, or one or more `days hh:mm-hh:mm` ranges
  (`mon-fri 22:00-06:00, sat-sun 00:00-24:00`; a range past midnight belongs to the day it starts),
  in `FORGE_LOOP_TZ` (an IANA zone; required unless `always`). `FORGE_LOOP_MAX_ITEMS` (default 1,
  at least 1) caps items started per window occurrence until 009 is built. A loop with no valid
  window refuses to start (`LOOP_WINDOW_MISSING`). Outside the window: `OUTSIDE_RUN_WINDOW` with
  the next opening; cap reached: `WINDOW_ITEM_CAP`. When 009 lands, its check runs before each item
  and `PERIOD_BUDGET_EXHAUSTED` pauses; until then a test double proves the gate (acceptance (g)).
- **Rationale:** Go's `time.LoadLocation` handles zones and daylight saving; a default of 1 item
  per window keeps the pre-009 risk at today's level (021's note: the budget "should land before
  standing approvals are used beyond a single item"); the owner raises it deliberately.
- **Alternatives:** cron syntax (rejected: harder to read in a profile); no cap before 009
  (rejected: unbounded spend between windows).

## R8 — Control: pause, resume, adopt

- **Decision:** terminal: `./chalkeus forge step pause|resume --target t` and
  `./chalkeus forge step adopt --target t --item NNN|--all`, all under the existing `step` command
  (already `ClassAsk` in the command audit, so the harness asks the human). GitHub: one control
  issue per target, "Chalkeus loop: <target>" (marker `<!-- chalkeus:loop -->`), opened by the
  publisher on first use; `/loop pause` and `/loop resume` comments from listed approvers, read
  with the existing approval rules. Each change is logged with who, when and the channel. `adopt`
  releases items already prepared when the loop was switched on (FR-016): it records the current
  default-branch commit as their release with `adopted_by` (the operator's GitHub login, which must
  be a listed approver).
- **Rationale:** reuses step mode's command and the approval-comment reader; the control issue is
  excluded from the issue count (R5).
- **Alternatives:** labels for pause (rejected: harder to attribute); a new top-level command
  (rejected: needs a new command-audit class for the same human-only action).

## R9 — Blockers and their order

- **Decision:** before each start, in this order (first match wins): paused by the owner
  (`LOOP_PAUSED`); outside the window; window cap; issue list unavailable; unlinked issues over the
  threshold; period budget (when 009 exists). These pause the loop. Then per item: not released;
  not ready (readiness reason); hidden tests missing or unproven (`HIDDEN_TESTS_UNVERIFIED`);
  awaiting mode approval (high-risk); retries used up or run failed; sent back to planning (033);
  crashed and awaiting a human (042); a dependency not `verified` (`WAITING_ON_DEPENDENCY`). These
  skip the item; the next independent item is considered. `doctor` failing keeps today's
  behaviour (the item waits until a repository changes) and the loop goes on to the next item.
- **Rationale:** loop-wide checks are cheap and must stop spending first; item checks reuse
  `step.Next`'s reasons.

## R10 — Evidence and audit

- **Decision:** step state (`<evidence root>/step/<target>/`) gains `loop.json` (on/off, paused
  by/at, last commit seen, releases, high-risk approvals, batches) and the existing `log.jsonl`
  gains entries with reason codes. Each loop-started run's run.json gets
  `release: {commit, pr, merged_by, merged_at, adopted_by?, window, budget, unlinked_issues, risk,
  mode_comment?}`. A new audit check, **AU16**, fails a run whose mode was approved on the
  `release` channel without a `release` block, whose merged approval line wasn't `release` and has
  no verified mode comment, whose item required a review that isn't recorded before its status PR, or whose `merged_by`/`adopted_by` isn't in the
  run's recorded approvers, or that is high-risk without a verified mode comment. Existing checks
  (P01–P11r, AU01–AU15) are unchanged.

## R11 — Tests and acceptance

- **Decision:** unit tests with fakes for each decision (release detection, window maths, issue
  matcher vectors, batch check, blocker order, adopt, pause), extending `internal/step`'s
  existing fakes (`Source` is already replaceable) and `internal/fakegh`. The roadmap's acceptance
  (a)–(l) runs as an integration test on kind with Calico (025) against `fakegh`, a fixture target
  and the fixture worker, so no model spend.

## R12 — The approval line and the planning recommendation (owner, 2026-12-20)

- **Decision:** two roadmap entry fields, read at the release commit like `Risk:`:
  `- **Approval:** release | per-run` (missing means per-run) and an optional
  `- **Approval recommended:** release | per-run — <reasons>`. The plan and tasks skills (a
  small addition to the `/speckit-plan` and `/speckit-tasks` project skills' completion step, not
  forge) write the recommendation from checkable facts: `spec status` readiness, whether the item's
  hidden tests are merged and proven, `Risk:`, the task count, and open dependencies. Default
  rule: recommend `release` when ready, tests proven, not high-risk and at most 15 tasks; otherwise
  `per-run`, naming the reason. Forge never writes either line; it only reads them and records in
  the run's `release` block `approval`, `recommended` and `matched`.
- **Rationale:** the human switches per item in the planning PR they already merge, with no
  setting to edit (owner's requirement); the recommendation helps without ever approving.
  Constitution II keeps gates in deterministic tools, so the recommendation is advice only.
- **Alternatives:** an env var or profile switch (rejected by the owner: too awkward); forge
  computing the approval itself (rejected: an agent's judgement would become the gate).

## R13 — Code review for items that need one (owner, 2026-12-20)

- **Decision:** an item needs a review when its entry says `- **Review:** required`, or when it is
  high-risk and marked `Approval: release` (forced). The target names its reviewers in
  `FORGE_REVIEWERS`, a comma-separated list of `<kind>:<who>:<rule>`:
  - kinds: `user:<login>` and `team:<org/slug>` (GitHub review requests), `bot:<login>` (a review
    app such as CodeRabbit or GitHub Copilot code review, started by its own install or by
    `FORGE_REVIEW_TRIGGER`, a comment the publisher posts on the draft PR), and `chalkeus` (R15);
  - rules: `approve` passes on an approving review on the graded head commit; `no-open-findings`
    passes on a finished review on the graded head with none of that reviewer's review threads
    unresolved. Humans and teams default to `approve`; bots must state their rule.
  Facts behind the rules (checked 2026-12-20): GitHub Copilot code review only ever leaves
  `COMMENTED` reviews (never approve or request changes), so it can only use `no-open-findings`;
  CodeRabbit on its defaults also only comments (all its reviews on this repo's PRs #332, #335 and
  #337 were `COMMENTED`), and with `reviews.request_changes_workflow: true` it requests changes
  and approves once they're resolved, so it can use `approve`.
- **High-risk items released by release** need at least one `approve` reviewer (a human, a team,
  CodeRabbit with `request_changes_workflow`) or `chalkeus` (whose findings are structured, R15);
  a list of `no-open-findings` bots alone is not enough for them (`REVIEW_TOO_WEAK`, refused at
  release). `Review: required` items on lower risk may use any rule.
- **Flow:** when the draft PR opens, the publisher (the only SCM writer) requests reviews from the
  `user:`/`team:` entries, posts the trigger if set, adds the label `chalkeus:review-pending`, and
  puts "Code review required before the status change: pending (<reviewers>)" at the top of the PR
  body, so nobody merges it by accident while away; merging stays the human's call. The run waits at
  `paused(awaiting-review)`. Each loop pass reads the reviews on the graded head: every listed
  reviewer's rule passing completes it (the label becomes `chalkeus:reviewed`); a request for
  changes, or open findings, records `REVIEW_CHANGES_REQUESTED` and posts on the item's issue; the
  owner chooses (resolve the threads, a 045 rework whose new head is reviewed again, a new run, or
  closing). A head that moved fails closed as today (`TREE_MISMATCH` at reconcile). If the PR is
  merged before the review completes, the item still isn't proposed `verified` until it does.
- **Codes:** `REVIEW_PENDING`, `REVIEW_CHANGES_REQUESTED`, `REVIEW_NOT_CONFIGURED` (a review needed
  and no reviewer), `REVIEW_TOO_WEAK` (high-risk with only `no-open-findings` bots),
  `REVIEW_HOST_UNSUPPORTED` (a non-GitHub host, until 037's adapters can request reviews). The
  review sees only the public draft PR, never hidden tests or the reference (C-14).
- **Alternatives:** one vendor wired in (rejected: lock-in); GitHub branch protection's required
  reviews (rejected: it gates the merge, which a human does anyway, and Copilot doesn't count
  toward it).

## R13a — GitHub Copilot code review: how the request is made (owner, 2026-12-20)

- **Problem:** forge's draft PRs are authored by the publisher identity, which has no Copilot plan.
  GitHub's docs say a repository ruleset with "Automatically request Copilot code review" makes
  Copilot review every PR whatever the author's license; a licensed author pays from their own
  premium requests, and for an unlicensed author the docs describe billing to an organization or
  enterprise as paid overage. Behaviour for a bot-authored PR on a **personal** repository (the
  owner's targets) isn't stated.
- **Decision:** (A) the owner adds the ruleset on a target; forge only reads Copilot's review
  (`bot:<copilot login>:no-open-findings`) and never requests it — no new credential or writer.
  Verified once live before the docs recommend it: one throwaway draft PR from the publisher on a
  target with the ruleset; record whether Copilot reviewed, its exact reviewer login, and the
  billing it showed. (C) whatever A shows, Copilot never decides alone for a high-risk item:
  it only comments, so `REVIEW_TOO_WEAK` requires an `approve` reviewer or `chalkeus` beside it.
  (B, only if A doesn't run on personal repositories) an explicit per-target opt-in,
  `FORGE_REVIEW_COPILOT_AS_OPERATOR=on`, lets the loop request Copilot's review with the
  operator's own token, so the owner's plan pays; every such request is recorded on the run
  (`review.requested_by: operator`), and it is the only GitHub write the loop makes as the operator.
- **Live result (2026-12-20, documcp PR #263, run 20261220T175839Z, 007 US3):** ruleset
  30058584 on the default branch, draft PRs included, push reviews off, no bypass actors.
  - The publisher opened the draft PR at 18:21:40Z; no review was requested in 6.5 minutes, even
    though `rules/branches/main` listed the `copilot_code_review` rule.
  - The owner marked it ready for review at 18:29:32Z; `review_requested Copilot` fired at the same
    second, and `copilot_work_started` (18:30:02Z) was attributed to the owner.
  - Copilot posted at 18:33:10Z as `copilot-pull-request-reviewer[bot]` (type Bot), state
    `COMMENTED`, summary "Changes recommended", one high-severity inline thread (a pre-existing
    allowed-roots gap the item's spec kept as before). It requested no changes and approved nothing.
  - **So:** A works on a personal repository, but only on "ready for review", and the run is
    attributed to (and presumably billed on the plan of) whoever marked it ready. Copilot fits
    `bot:copilot-pull-request-reviewer[bot]:no-open-findings` and never `approve` (C holds).
    For walking away, the loop needs B, or the owner marks the PR ready. Whether the publisher
    marking it ready starts a review (and on whose plan) is untested; the plan's tasks test it
    before the docs recommend it, and B stays the fallback. Open threads count as open findings
    until resolved; their route is chosen per finding (roadmap 2.1.0, 058 amendment).
- **Rationale:** A keeps constitution IV intact (only the publisher writes); B is a fallback, not a
  default, because it makes the loop act as the human.
- **Sources:** docs.github.com, "Configuring automatic code review by GitHub Copilot" and "Copilot
  code review" (concepts); GitHub changelog 2026-08-07 (Code Quality no longer adds the ruleset).

## R15 — The Chalkeus reviewer (reuses 044's review skill)

- **Decision:** `chalkeus` in `FORGE_REVIEWERS` runs 044's Chalkeus review skill on the item's draft
  PR: a review agent (OpenCode, in the cluster, in its own namespace like a worker attempt) gets the
  skill, a read-only checkout of the PR's graded head and its diff against the base, the item's
  spec and tasks, and nothing else: never the companion, hidden tests, references or proofs (P11
  and P11r apply to its prompt). It uses a model other than the build attempt's (as 057's
  reference build does), under its own spend cap and deadline (`FORGE_REVIEW_SPEND_CAP_USD`,
  default 1.00, and the worker deadline). The release merge approves it along with the run, as for
  the build. It writes findings in 044's audit finding format (stable id, severity `blocking` or
  `advisory`, `path:line`, what and why) to the run's evidence, and the publisher posts them as one
  PR review (`COMMENT`, inline at `path:line`). Rule: passes when it finished and reported no
  `blocking` finding; an `advisory` finding is shown, never blocks. A review that times out, runs
  out of budget or can't be parsed fails closed (`REVIEW_FAILED`; the item waits for the owner).
  It advises only: forge never applies its suggestions.
- **Dependency:** 044's review skill. Whichever of 044 and 058 is built first builds the skill
  (one skill, two callers: 044 on the default branch at onboarding, 058 on an item's draft PR);
  the plan's tasks keep it in its own package so both use it.
- **Rationale:** the owner wants Chalkeus's own reviewer as an option; it is the one reviewer whose
  isolation and output forge controls, so it counts for high-risk items without a human.
## R14 — Switching safely

- **Decision:** `FORGE_LOOP=on` is set once per target; day-to-day switching is per item (R12) and
  pause/resume (R8). Turning the loop off or pausing: a started run finishes under its recorded
  approval; nothing new starts by release; runs at `awaiting-status-batch` fall back to the per-run
  status PR (the watcher opens it as today when it sees the loop off); released, unstarted items
  wait for the label and `/approve mode`. Turning it on again: release records in `loop.json`
  stay valid; the first pass prints and posts the list of released, unstarted items, and starts
  nothing in that pass, so the owner can pause first if any is stale.
