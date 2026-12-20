# Release notes

## Forge builds the reference change (057)

- **`./chalkeus forge author reference --target <t> --item NNN [--slice USn]`** builds an item's
  reference change in a build worker's sandbox, with a model other than the workers' first, and
  opens it on the companion as a pull request for you to review and merge. Then `author prove`
  proves the hidden tests against it, as before ([targets](targets.md#letting-forge-build-the-reference)).
- **The reference never sees the hidden tests and isn't graded by them**: G5 is skipped as "not
  used", and two new isolation checks, R01 and R02, keep companion paths away from the worker and
  hidden tests away from the grader.
- **`FORGE_REFERENCE_AUTO=on`** lets `author watch` build one per pass for items with at least
  `FORGE_REFERENCE_MIN_TASKS` tasks (default 5), once per spec version. Off by default.
- **A failed build is a warning about the spec**: `REFERENCE_NOT_BUILT` with the failed checks,
  before any run spends on it.

## OpenCode 2.5.1, and a watch on new releases

- **The worker image runs OpenCode 2.5.1** (was 2.3.2), the same as the host after
  `opencode upgrade`. Since 2.4.0 OpenCode Go is reached through the one **OpenCode** login, and
  2.4.6 to 2.5.1 fix tool calls and report OpenCode Go plan refusals as `provider.go-access`
  ([changelog](https://opencode.ai/changelog)).
- **`forge doctor` compares the two**: an `opencode` row (the host's version against the
  worker's pin) and an `opencode release` row (whether a newer OpenCode is out).
- **The `opencode-watch` workflow** checks once a week and opens an issue for each new release,
  with the six pin values computed from that release's own files. A human moves the pin in a
  reviewed PR; the workflow never edits it.

## Model profiles (052)

- **A model list per target.** `FORGE_MODELS` in a target's profile lists the models its
  workers may use; attempt 1 uses the first. Targets without a list keep forge.env's
  `FORGE_MODEL` ([targets](targets.md)).
- **Pick the model at each retry.** The retry question says which model the retry will use (the
  next in the list) and you can choose another listed one:
  `./chalkeus forge approve --run <id> retry --model <model>`, or `/approve retry model=<model>` on
  GitHub. An unlisted model is refused.
- **Several providers.** `import-opencode --add` adds a provider beside the existing one; each
  worker (and the test author) gets only its own model's provider and key
  ([providers: several providers](providers.md#several-providers)).
- **Checked before the run.** A run is refused before any worker when a listed model's provider
  isn't configured, it is free without the opt-in (never for `FORGE_PRIVATE=on` targets), it
  can't call tools, or OpenCode's catalogue doesn't have it. `doctor --target` checks each listed
  model, and probes its key.
- **`forge models`**: `--available` lists the providers' models from OpenCode's catalogue
  (`--new` for new ones); without it, each model's results across your runs, facts only.
- A new audit row, **AU15**, checks every attempt ran a listed model. Fixture runs and runs started before this release get none.

## Informed retries (051)

- **A retry is told why the last attempt failed.** When you approve a retry, the next worker's
  prompt ends with a `# Previous attempt` section: how the attempt ended, the grading checks'
  results, paths outside the allowed paths, and the end of the project's own test output (G4).
  Nothing from the hidden tests or the reference is ever included
  ([strategies: informed retries](strategies.md#informed-retries)).
- The retry question shows **"The next attempt will be told:"** with the exact text, also posted
  on the tracking issue (inside a longer code fence now, so the summary's own fence can't break
  it). The text is kept in the failed attempt's evidence as `retry-feedback.md` and `.json`.
- A new audit row, **AU14**, checks every retry prompt carries exactly the recorded summary. Runs
  without a retry, and runs started before this release, get no AU14 row.
- On by default; `FORGE_RETRY_FEEDBACK=off` in a target's profile turns it off.

## spec-status 0.6.1

- **The gate's spec-status is now 0.6.1** (was 0.4.1). It reads a `Description`, `Outcome` or
  `Scope (in)` written as a nested bullet list, which 0.4.1 returned empty. Mirror issues from
  `forge github sync` now show those Outcomes instead of `-`.
- No change to flags, exit codes or the JSON schema (1.0). One new warning,
  `SS_FIELD_CONTENT_UNREAD`, reports other content nested under those fields; a warning never
  refuses a run (the gate refuses only on errors).
- Since 0.5.0, a path component with `:`, a reserved Windows device name, a trailing dot or space,
  or an 8.3 short name is reported unsafe (`SS_PATH_UNSAFE`) and not read, on every platform.

To do:
- **Install spec-status 0.6.1** on your host (operator guide section 4): `doctor` warns while the
  host copy isn't the pinned release.
- **Pull `main`** after the image build's lock update merges, then run `./chalkeus forge up`.

## Scoring the test author (041, fourth part)

- `./chalkeus forge author eval --target <t> [--case <c>]` (owner-run) drafts each case in the
  companion's `evals/` with the current author settings, proves it against the case's reference,
  and prints the score and what changed since the last run; `SCORE DROPPED` exits 1. Results stay
  in `~/.local/state/chalkeus/evals/` ([targets: the eval set](targets.md#scoring-the-test-author-the-eval-set)).

## A run needs proven hidden tests (041, third part)

- **Readiness now refuses an item whose hidden tests aren't proven** (`HIDDEN_TESTS_UNVERIFIED`):
  the companion needs `proofs/NNN.json` for the tests as they are now. Items whose tests were
  merged before this release need one too.
- `./chalkeus forge author prove --target <t> --item NNN [--slice S]` (owner-run) proves merged
  hidden tests against `references/NNN.patch` and opens a companion pull request with the proof.
  Or commit a `reference: none` proof yourself; runs are then allowed with a warning
  ([targets](targets.md#proving-hidden-tests-against-a-reference-change)).
- Each attempt records P11r (no reference path or hash reached the worker); AU04 requires it.

## Hidden tests proven against a reference change (041, second part)

- Put a correct implementation of an item in the companion as `references/NNN.patch`, and
  `author check` (and `author watch`) proves each drafted test file on its own: it fails on
  today's code and passes with the reference, in every one of `FORGE_REFERENCE_REPEATS` runs
  (default 3). A test that doesn't compile, like documcp 004's, is now refused
  (`DRAFT_FAILS_ON_REFERENCE`) instead of reaching a run.
- The companion pull request adds `proofs/NNN.json` (verdicts and hashes only) and a
  "Reference check" line. `FORGE_HIDDEN_TEST_COMMAND` runs one file quickly instead of the
  whole test command ([targets: proving hidden tests](targets.md#proving-hidden-tests-against-a-reference-change)).
- For a dependency item (029), `author check` now grades on the base with the approved manifest
  change, as a run does.

## A separate model for the test author (041, first part)

- `FORGE_AUTHOR_MODEL` (target profile, or `forge.env` for every target) sets the model that
  drafts hidden tests; workers keep `FORGE_MODEL`. Any model of the worker's provider, free or
  paid: for example a free worker and a paid author. Another provider is refused for now.
- `doctor` shows an `author model` row and checks the provider accepts the key for it.
- Each author Job and draft records its model, and the companion pull request names it
  ([targets: drafting hidden tests automatically](targets.md#drafting-hidden-tests-automatically)).

## Doctor reviews the target's CI (036, first part)

- `./chalkeus forge doctor --target <t>` now reads the target's CI whenever it has
  `.github/workflows/`, read-only: jobs red on the default branch (with the failed step, its
  command and the telling log line), CI's test commands next to the profile's (coverage,
  force-exit), the checks grading never runs (typecheck, lint, build, audit, commit lint), and
  CI's runtime versions against the toolchain. Warnings and information only
  ([targets: doctor's CI review](targets.md#doctors-ci-review)).
- Other Git hosts get one information line for now.

## Tracking issues readable by visitors

- A run's tracking issue now names the work instead of the run: `Chalkeus: <story> (<item> · <slice>)`.
  Its body links the item's spec and tasks, keeps a **Status** row up to date (waiting for a
  decision, draft PR ready, finished, back to planning), says visitors needn't do anything, and
  the run id moves to the footer. The issue gets a `chalkeus` label.
- Decision posts open with a plain question and fold the diagnosis into a collapsed section. The
  `/approve` commands and the hidden markers are unchanged.

Applies to runs started after the upgrade; open issues keep their text.

## Free models per target, and OpenCode release 2.3.2

- The worker image ran OpenCode release **2.3.2** (now 2.5.1, above). Attempt reports now record the OpenCode version the
  worker actually ran (it said 2.2.7 whatever the image held).
- **`FORGE_ALLOW_FREE_MODELS=on`** in a target's profile lets that target's worker and test
  author use OpenCode's free models, which the image otherwise turns off. Off by default; the mode
  approval says when it's on ([targets](targets.md#2-configure-the-target)).

Nothing to do unless you want free models for a target.

## macOS: multi-platform images and Docker Desktop (031)

New:
- **Apple Silicon Macs are supported and validated**, with Docker Desktop: the fixture run and a
  target run (stockroom item 011, Java) passed with audit 11/11, and the isolation suite passed
  37/37. An Intel Mac is supported by design but not validated by the maintainer; arm64 Linux is
  untested. The operator guide has a macOS path ([section 4](operator-guide.md#install-on-a-mac)).
- **Multi-platform images:** every image in `pilot/images.lock` is now an index with
  `linux/amd64` and `linux/arm64`, each built natively on GitHub's runners. Docker pulls the
  build for your machine.
- **Per-architecture pins:** `pilot/pins.env` pins each upstream download once per architecture
  (`_AMD64` / `_ARM64` keys). The old single-architecture keys are removed; a build with a missing
  pin fails naming it.
- **spec-status, release 0.4.1**, the first release with builds for every host Chalkeus supports.
- **Doctor's host area:** `host`, `container runtime` and `spec-status` rows first, and after
  `up` the `node platform`, `image platforms` and `network token` rows. `up` refuses an
  unsupported host or a stopped Docker before installing anything.
- **`versions.txt`** records the host (`host_os`, `host_arch`, `runtime`), the node's and images'
  platform, and `host_spec`, the spec-status binary the gate actually ran.
- **Calico's network token:** on a Mac, Docker Desktop's VM pauses while the Mac sleeps and
  Calico can miss renewing its 24-hour token, after which no new pod starts. Forge now checks the
  token before each attempt and restarts `calico-node` when it won't last
  ([troubleshooting](troubleshooting.md#calico-token-expired)).
- **An App-only publisher** no longer needs a `publisher.env`: `up` requires the token file only
  for a token publisher, and `github-app.pem` for the App.

To do:
- **Pull `main`**, then run `./chalkeus forge up`: the lock's new image digests replace the old
  amd64-only ones.
- **Install the pinned spec-status** (then release 0.4.1) if your host has an older copy: the gate runs it, and `doctor`
  warns when it isn't the pinned release (operator guide section 4).
- **If you build images yourself or mirror them:** use the per-architecture keys in
  `pilot/pins.env`, and copy whole indexes, not one platform.

## Research before build: diagnosis, back to planning, doctor warnings (033)

New:
- **A diagnosis after every failed attempt**, shown with the retry question, on the tracking
  issue and in `summary.md` (`## Diagnosis`); kept as `attempts/<task>-<n>/diagnosis.json`. It
  lists what the evidence shows (research-worded tasks, files changed outside the allowed paths,
  egress refusals, an unrecognised failure, the test-run allowance) and recommends retry, raise
  the budget, or back to planning ([troubleshooting](troubleshooting.md#diagnosis)). It uses no
  model and never acts.
- **`replan`**, the other answer to a retry: `./chalkeus forge approve --run <id> replan` or
  `/approve replan` on the tracking issue ends the run as `stopped(back-to-planning)`. Step mode
  counts it as ended; the audit reports AU02 and AU03 as `n/a` for it.
- **Doctor warnings** for research-worded tasks, a runtime version the toolchain doesn't provide,
  and (with `--baseline`) how many full test runs fit in one attempt
  ([targets.md](targets.md#research-tasks)). Warnings never refuse a run.

- **Planning tools in the route back** (033 US5): a back-to-planning diagnosis names the Spec
  Kit Research Harness for unknown work and Bug Triage for a defect, with their commands when the
  target has them enabled and an install hint otherwise. A second timeout in a row with nothing
  else in the evidence now recommends back to planning instead of another retry.

The test-run time comes from the next tools image; until then doctor says it isn't recorded.
Nothing to do.

## Brownfield intake: dependency items (029, part 2)

New: a **dependency item** takes a dependency bump exactly as you approved it, and the agent fixes
the code around it ([targets.md](targets.md#a-dependency-upgrade-as-an-item)). Add a
`## Manifest change` section to the item's `spec.md` with the bump's commit (a bot PR's head
commit, for example) and its manifest files:
- `gate` and `doctor` check it (`manifest_change`): the commit is fetchable, it changes only the
  listed manifest files, and the files on the default branch still equal its parent. Forge never
  rebases a bot PR for you ([troubleshooting](troubleshooting.md#manifest-change)).
- The mode approval shows the commit, the files, and the packages and versions it changes.
- The baseline, the dependency cache and the worker start from the base with the bump applied;
  tests the bump breaks are the work.
- The manifest files are fixed: an attempt that changes them fails G2 with `MANIFEST_CHANGED`.
- The draft PR starts with the manifest commit (your files byte for byte, with
  `Chalkeus-Run: <run>`), then the agent's fixes.
- A dependency item is built whole: `--slice` is refused.

Also: [acting on the debt report](targets.md#acting-on-the-report), and the Spec Kit install
commands with an ADR folder check ([the planning tools](targets.md#the-planning-tools)).

The debt report reads private repositories' checks and each PR's advisories with the GitHub App's
**Checks**, **Commit statuses** and **Dependabot alerts** permissions, all read; it names any that
are missing. Nothing to do unless you want dependency items.

## Brownfield intake: the debt report (029, part 1)

New: `./chalkeus forge debt --target <name> [--json]`, a read-only report for an existing
repository ([targets.md](targets.md#an-existing-repository-the-debt-report)):
- its open Dependabot PRs, grouped by the checks they fail, with the checks shared by many PRs (or
  failing on the default branch) set apart, and each PR marked `superseded`, `safe`,
  `needs code changes`, `pending` or `not triaged`;
- baseline flags: a red default branch, test scripts that force an exit, packages with install
  scripts.

It writes nothing anywhere and runs nothing of the target's. With a GitHub App it mints a token
restricted to read permissions, in memory; otherwise it uses your read token. To read private
repositories' checks and the advisories each PR fixes, grant the App **Checks**, **Commit
statuses** and **Dependabot alerts** (all read). Nothing else to do.

## Chalkeus: forge's own output (027, stage 5)

Forge's messages, help and GitHub text now use the new names too:

| Before | Now |
|---|---|
| messages that name a setting, for example `not in PILOT_APPROVERS` | `FORGE_*`, for example `not in FORGE_APPROVERS` (the `PILOT_SCM_*` publisher keys keep their names) |
| `… in pilot.env` | `… in forge.env` |
| PR and issue text "Opened by the specfoundry … publisher", "Generated from the roadmap by specfoundry" | Chalkeus |
| hidden issue markers `<!-- specfoundry:item=…` and `<!-- specfoundry:decision …` | `<!-- chalkeus:… -->` |
| commit trailer `Specfoundry-Run: <run id>` | `Chalkeus-Run: <run id>` |

Nothing to do. Forge still reads the old markers: an issue synced before is matched to its item,
and its next sync rewrites the body with the new marker; a run paused before the update finds the
decision it already posted instead of posting it again. Commits made before keep their old
trailer. Scripts that matched the old message text need the new names.

## Chalkeus: the cluster, labels and images (027, stage 4)

| Before | Now |
|---|---|
| kind cluster `specfoundry-m1` (context `kind-specfoundry-m1`) | `chalkeus-m1` (`kind-chalkeus-m1`) |
| local registry container `specfoundry-registry` | `chalkeus-registry` (still on port 5001) |
| Kubernetes labels `specfoundry.io/role`, `specfoundry.io/run`, `specfoundry.io/draft` | `chalkeus.io/…` |
| images `ghcr.io/tosin2013/specfoundry-pilot-*` | `ghcr.io/tosin2013/chalkeus-*` |

Runs and evidence from before are unchanged: the audit never read the labels, and old images
stay published.

### Each operator's steps

1. **Finish or stop any run in progress first.** A paused run lives in the old cluster.
2. **Take the old cluster down** with the command from before the update, or by hand:

   ```sh
   kind delete cluster --name specfoundry-m1 && docker rm -f specfoundry-registry
   ```

   If you skip this, `./chalkeus forge up` refuses and prints that command, and
   `./chalkeus forge doctor` warns about it. Chalkeus never removes it for you.
3. **`git pull`, then `./chalkeus forge up`.** It creates `chalkeus-m1`.

### The images

The image workflow publishes `chalkeus-*` when this change reaches `main`, then opens its usual
digest PR for `pilot/images.lock`. Until that PR is merged, `up` pulls the old
`specfoundry-pilot-*` digests from the lock, which stay published. The owner checks once that
the new packages are public (GitHub → Packages → each `chalkeus-*` → Package settings), since
`up` pulls them without credentials.


## Chalkeus: the rename (027, stage 3)

specfoundry is now **Chalkeus**, and its pilot is **forge**. The in-repository command is
`./chalkeus forge <cmd>`. `pilot/pilot` is removed: it's a hard switch, with no alias. Every
command, flag and exit code is the same; only the name in front changes.

| Before | Now |
|---|---|
| `pilot/pilot run`, `pilot/pilot approve …` | `./chalkeus forge run`, `./chalkeus forge approve …` |
| `pilot/pilot version` | `./chalkeus version` (or `./chalkeus forge version`) |
| `~/.config/specfoundry/` | `~/.config/chalkeus/` (the old folder is still read) |
| `pilot.env` | `forge.env` (the old name is still read) |
| `PILOT_*` settings, for example `PILOT_MODEL` | `FORGE_*`, for example `FORGE_MODEL` (the old names are still read) |
| `SPECFOUNDRY_CONFIG` | `CHALKEUS_CONFIG` (the old name is still read) |
| step mode's default label `pilot/go` | `chalkeus:proposed` |
| the `pilot` agent skill | the `forge` skill (`.claude/skills/forge/`) |
| github.com/tosin2013/specfoundry | github.com/tosin2013/chalkeus (GitHub redirects the old address) |

The kind cluster, the local registry, the image names and the Kubernetes labels moved in
stage 4 ([below](#chalkeus-the-cluster-labels-and-images-027-stage-4)).

Every old name that still works prints a one-time notice with its new name. When you set both
an old and a new name, the new one wins and the notice says which one is ignored. The full map is
[contracts/name-map.md](../specs/027-chalkeus-rename/contracts/name-map.md).

### The owner's steps, on the day

1. Merge the stage 3 pull request.
2. The same day, rename the repository: GitHub → Settings → General → Repository name →
   `chalkeus`. GitHub redirects the old address for clones, pulls and links.
3. Never create a new repository named `specfoundry` under the same account: it would replace
   the redirect.
4. Check that the go, integration and image workflows pass on the renamed repository.

### Each operator's steps

1. **Update your checkout.** `git pull`. Optionally point it at the new address (the old one
   redirects):

   ```sh
   git remote set-url origin https://github.com/tosin2013/chalkeus.git
   ```

2. **Use the new command.** `./chalkeus forge doctor` builds it on first use. Scripts and notes
   that call `pilot/pilot` must change; it no longer exists.
3. **Update your own harness rules.** This repository's `.claude/settings.json` already asks before
   the ten commands that decide, destroy or hold credentials, in the new form. If you added rules
   to your own harness config (for example OpenCode's `~/.config/opencode/opencode.json`), replace
   each `pilot/pilot <cmd>` pair with `./chalkeus forge <cmd>` and `chalkeus forge <cmd>`
   ([prompts answer "no"](troubleshooting.md#prompts-answer-no) lists the ten).
4. **Restart your coding agent's session** in this repository, so it loads the `forge` skill and
   the new rules.
5. **Move the config folder (optional, recommended).** Until you do, Chalkeus reads the old one
   and says so once. Keep its permissions with `mv`:

   ```sh
   mv ~/.config/specfoundry ~/.config/chalkeus
   ```

   Chalkeus never moves, copies or writes into either folder itself.
6. **Rename your settings (optional).** In `forge.env` (or `pilot.env`) and in each
   `targets/<name>.env`, `FORGE_X` replaces `PILOT_X` with the same suffix. Keep the publisher
   credential files (`publisher.env`, `targets/<name>.publisher.env`) as they are: their keys
   don't change.
7. **Step mode's label.** If a target profile sets no `FORGE_PROPOSE_LABEL` (or
   `PILOT_PROPOSE_LABEL`), step mode now looks for the label `chalkeus:proposed`. Either relabel
   the issues you proposed with `pilot/go`, or keep the old label in the profile:

   ```sh
   FORGE_PROPOSE_LABEL=pilot/go
   ```

   `./chalkeus forge step` says when open issues still carry `pilot/go` while the profile relies
   on the default.

Runs, evidence and audits from before the rename are unchanged: an old run resumes and audits as
before with the new command.
