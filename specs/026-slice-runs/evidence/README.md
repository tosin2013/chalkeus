# 026 evidence: slice runs

| Run | Target | Item | Slice | Result | Notes |
|---|---|---|---|---|---|
| [20261123T042536Z](20261123T042536Z/) | fixture (`tosin2013/craz3-pilot-fixture`) | A, B | none (whole item) | succeeded: A/1 failed G5 (induced), A/2 passed G1–G5; owner merged #59 and status PR #60; B/1 passed, PR #61; audit 11/11 after `down` | T046, quickstart §2: a whole-item run after 026 gives the same audit rows and results as before (SC-001). Model `opencode-go/deepseek-v4-pro`; publisher the GitHub App. Secret scan: 0 model-host hits, 0 token patterns. |

Earlier runs of T046 on the same day, kept on disk and not committed:

- `20261123T023705Z`: refused at the gate (`ALREADY_VERIFIED`); the fixture still had A verified
  from an earlier run. Fixed with `reset-fixture`.
- `20261123T024453Z`: every attempt ended with `harness_error` and 0 tokens. A/1: the LiteLLM proxy
  rejected the key (401). A/2: after switching `pilot.env` to OpenCode Go mid-run, the run still
  used the model saved when it started (`provider.no-route`). Left paused; a model change needs a
  new run.
- `20261123T025903Z`: A/1 failed G5 and A/2 passed, but the publisher was a token from the
  owner's own account, so the owner's merge of status PR #53 was refused
  (`STATUS_PR_MERGED_BY_PUBLISHER`). Fixed by restoring the GitHub App settings in `pilot.env`.
- `20261123T031511Z`: A/1 passed G1–G5 although the acceptance section was withheld, so AU02
  (A/1 fail → A/2 pass → B pass) failed; every other row passed. The model was not misled by the
  induction; not a 026 regression.

## Live item: documcp 007 (T047, T048)

Owner's choice (2026-12-14): documcp item 007, three slices. Run folders stay local (they hold
hidden-test output); this table is the safe summary.

| Run | Slice | Result | PR (merged) | Audit | Model |
|---|---|---|---|---|---|
| 20261214T202817Z | US1 | succeeded: attempt 1 passed G1–G5; 19/19 checks | documcp #260 (2026-12-14) | 11/11 | target default (before 052 recorded it) |
| 20261215T050408Z | US2 | attempt 1 passed G1–G5; 19/19 checks; run ended `failed (AUDIT)`: AU08 flagged `catalog.json` | documcp #261 (2026-12-15) | 11/12 | `opencode-go/subq-savant-1.4-free` |
| 20261220T175839Z | US3 (last) | succeeded: attempt 1 passed G1–G5; 19/19 checks; status change `specced → verified` applied on documcp (tree matched the graded tree) | documcp #263 (2026-12-20) | 13/13 after `down` | `opencode-go/subq-savant-1.4-free` |

- Slices were built in order and no status change was proposed before the last slice (AU13 on the US3 run).
- Earlier attempts at US1 (`20261214T151338Z` TOOLCHAIN_CONTRACT, from an expired Calico token, Issue #314;
  `20261214T154705Z` and `20261214T165152Z` back to planning) and US2 (four `ITEM_NO_HIDDEN_TESTS` refusals
  before its tests were merged) are kept on disk, not committed.
- After `./chalkeus forge down` (2026-12-20, T01–T03 pass), `forge audit --run 20261220T175839Z` passed 13/13, AU07 included.
- The US2 run's AU08 hit: its model-catalogue snapshot (`catalog.json`, from 052) then held the catalogue's address; fixed by e029cb3, and the US3 snapshot passes AU08. The US2 folder stays uncommitted.
- Debrief follow-ups (owner, 2026-12-20): F2 resolved in code (AU13 names an earlier slice run that
  published its PR and failed only its own audit, `internal/audit/slices.go`); F3 left to 058's first
  live run, recorded in 058's Notes.
