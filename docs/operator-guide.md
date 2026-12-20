# Chalkeus operator guide: repeat the pilot from zero

This guide takes you from a fresh Linux machine or Mac to a completed, audited run of the
Chalkeus pilot. Follow it top to bottom. If anything fails, the matching entry in
[troubleshooting](troubleshooting.md) explains why and how to fix it.

**Contents:**
1. [What you'll do](#1-what-youll-do)
2. [How Chalkeus keeps you safe](#2-how-chalkeus-keeps-you-safe)
3. [Before you start](#3-before-you-start)
4. [Install the tools](#4-install-the-tools)
5. [Configure your model provider](#5-configure-your-model-provider)
6. [Prepare a throwaway fixture repo and a scoped token](#6-prepare-a-throwaway-fixture-repo-and-a-scoped-token)
7. [Stand up](#7-stand-up)
8. [Run the pilot, every prompt explained](#8-run-the-pilot-every-prompt-explained)
9. [The merge pause, then resume](#9-the-merge-pause-then-resume)
10. [Read the evidence and the audit](#10-read-the-evidence-and-the-audit)
11. [Tear down and confirm](#11-tear-down-and-confirm)
12. [When something goes wrong](#12-when-something-goes-wrong)
13. [What will change](#13-what-will-change)

---

## 1. What you'll do

You'll run a small, fully governed delivery cycle on your own machine. A throwaway project
has two tasks: **A** (a slug function) and **B** (a unique-slug function that depends on A).
The pilot shows that:
- B can't start until A is verified;
- workers never hold your GitHub token;
- an independent grader judges each attempt;
- only you merge.

```text
 stand up ─► gate A ✔ / gate B ✘ ─► A attempt 1 (fails on purpose) ─► you confirm a retry
   ─► A attempt 2 passes ─► draft PR for A ─► YOU merge it ─► you approve "A verified"
   ─► gate B ✔ ─► B passes ─► draft PR for B ─► audit ─► tear down
```

**When you're done** you'll have a passing audit (11 of 11 checks), two draft PRs on your
throwaway repo (one merged by you), a verified teardown, and an evidence folder you can
inspect.

**Your part:** two `y` answers (run mode, retry), one PR merge on GitHub, and one `y` to
approve a status change.

**Time:** about 60 minutes hands-on, plus downloads and about 10 minutes of model work.

**Afterwards**, point the pilot at your own repositories: a new project from an empty repository
([greenfield](greenfield.md)), or an existing one, starting with its
[debt report](targets.md#an-existing-repository-the-debt-report) and turning a breaking
dependency bump into a [dependency item](targets.md#a-dependency-upgrade-as-an-item).

---

## 2. How Chalkeus keeps you safe

Read this first if you're evaluating Chalkeus. Every guarantee below is checked on every
run, and the check IDs appear in your evidence (section 10).

| Guarantee | How | Proof in your run |
|---|---|---|
| **No work starts on a blocked item** | A deterministic gate (`spec status`) decides; anything blocked, missing or unreadable means *no* | GM01–GM04 (gate self-checks), AU01 (B refused until A verified), AU05 |
| **Workers never hold a repository credential** | One worker per pod and namespace; only the publisher's namespace holds the token | P04, P09, AU04 |
| **Workers can only reach the model** (and, for a target, the registries its profile declares) | Default-deny network plus an allowlisting egress proxy | P06 (P06r for a target's registries); `proxy-denials.log` shows what was refused |
| **An independent grader judges the work** | A separate namespace with no secrets and no network, running hidden acceptance tests | P07, P08; checks G1–G5 in each `grade.json` |
| **Only the publisher opens PRs, and only as drafts** | The publisher Job is the only token holder, and has no merge path | AU03 |
| **Humans decide** | You confirm the mode, every retry, the merge and the status change | AU09, AU10; the reconcile prompt |
| **The induced failure is honest** | Only attempt A/1 has its acceptance details withheld | AU11 |
| **Spend is capped** | $1 per attempt, or a token budget when the provider reports no cost | AU06 |
| **No phone-home** | No third-party telemetry; nothing leaves your machine except model traffic and GitHub calls you configured | Constitution C-10; `proxy-denials.log` |
| **Pinned, verifiable images** | Public images built by GitHub from checksum-verified sources, with provenance and an SBOM, pulled only by digest | P10; `pilot/images.lock`; [image CI evidence](../specs/003-m2-kelos-backend/evidence/ci.md) |
| **The checks aren't vacuous** | Removing the network policies or planting a credential makes them fail | [mutation test](../specs/002-m1-gated-pilot/evidence/20261113T030655Z/mutation.md) |

### Known limits today

- **PRs show your account as author.** A fine-grained token belongs to a person. A GitHub App
  identity is planned (roadmap 004).
- **Spend caps may run on tokens.** Many OpenAI-compatible gateways report a cost of 0, so the
  cap applies to tokens (default 2,000,000 per attempt). See section 5 to declare prices.
- **The gate runs on your machine**, not in the cluster (there's no spec-status container
  image yet).
- **Your provider key is long-lived.** It's copied into a fresh Secret for each attempt and
  deleted with it. Per-run keys are planned for 005.
- **Single-node kind only.** Hosts: Ubuntu on amd64 and Apple Silicon Macs are validated; an
  Intel Mac is supported by design but not validated by the maintainer; arm64 Linux is untested
  (section 3).

For a cited comparison with another agent runner, see the
[Kelos review](../specs/003-m2-kelos-backend/kelos-review.md). For mirroring images into
your own registry and running behind a corporate proxy, see
[enterprise environments](harnesses.md#enterprise-environments).

---

## 3. Before you start

You need:
- **A machine** with 4+ CPU cores, 8 GB of free RAM for the cluster and 30 GB of free disk:

  | Host | Container runtime | Status |
  |---|---|---|
  | Ubuntu 24.04 LTS, amd64 (a VM is fine) | Docker Engine | validated |
  | macOS on Apple Silicon (arm64) | Docker Desktop | validated (031: macOS 27, Docker Desktop 4.100) |
  | macOS on Intel (amd64) | Docker Desktop | supported by design, not validated by the maintainer |
  | Linux on arm64 | Docker Engine | untested: `doctor` warns, the isolation suite and audit still decide |

  The images are built for both amd64 and arm64, and the cluster's node runs Linux for your
  machine's architecture. `./chalkeus forge doctor` names your host and its status in its `host`
  row.
- **On a Mac: Docker Desktop with at least 8 GB of memory and 4 CPUs** for its VM, under
  **Settings → Resources**. The default memory is often lower. Forge doesn't check this yet
  (roadmap 030): with too little memory, pods stay `Pending` or are killed for memory
  ([troubleshooting](troubleshooting.md#docker-desktop-resources)).
- **A GitHub account.**
- **A model provider** with an OpenAI-compatible endpoint, and an API key for it.

> **On a Mac, keep it awake during a run.** Docker Desktop's VM pauses while the Mac sleeps, and
> Calico can then miss renewing its 24-hour network token. Forge checks the token before each
> attempt and restarts `calico-node` when it won't last, and `doctor` shows the time left; a long
> sleep in the middle of an attempt can still stop new pods
> ([Pods don't start on a Mac](troubleshooting.md#calico-token-expired)).

If something in this guide fails, see [troubleshooting](troubleshooting.md).

---

## 4. Install the tools

This section is for Ubuntu. **On a Mac, follow [Install the tools on a Mac](#install-on-a-mac)
below instead**, then continue with section 5.

**Docker Engine.** Follow Docker's official
[Ubuntu instructions](https://docs.docker.com/engine/install/ubuntu/), which are summarised
here:

```sh
sudo apt-get update && sudo apt-get install -y ca-certificates curl git
sudo install -m 0755 -d /etc/apt/keyrings
sudo curl -fsSL https://download.docker.com/linux/ubuntu/gpg -o /etc/apt/keyrings/docker.asc
sudo chmod a+r /etc/apt/keyrings/docker.asc
echo "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.asc] https://download.docker.com/linux/ubuntu $(. /etc/os-release && echo "$VERSION_CODENAME") stable" \
  | sudo tee /etc/apt/sources.list.d/docker.list > /dev/null
sudo apt-get update && sudo apt-get install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin
sudo usermod -aG docker "$USER"     # then log out and back in
```

**GitHub CLI.** Install it with the official
[instructions for Debian/Ubuntu](https://github.com/cli/cli/blob/trunk/docs/install_linux.md),
then sign in:

```sh
gh auth login          # GitHub.com → HTTPS → authenticate in the browser
```

**spec 0.6.1** ([spec-status](https://github.com/tosin2013/spec-status)), the gate.
Verify the checksum before installing:

```sh
mkdir -p ~/.local/bin /tmp/spec && cd /tmp/spec
gh release download v0.6.1 -R tosin2013/spec-status -p 'spec_0.6.1_linux_amd64.tar.gz' -p 'spec_0.6.1_checksums.txt'
sha256sum -c --ignore-missing spec_0.6.1_checksums.txt          # must print: ... OK
tar -xzf spec_0.6.1_linux_amd64.tar.gz && install -m 0755 spec_0.6.1_linux_amd64/spec ~/.local/bin/spec
cd ~
```

If `~/.local/bin` isn't on your `PATH` yet, log out and back in (Ubuntu adds it when it exists).

**Go 1.27** (the pilot is written in Go; `./chalkeus forge` builds it on first use).
Verify the checksum published on [go.dev/dl](https://go.dev/dl/) before installing:

```sh
cd /tmp && curl -fsSLO https://go.dev/dl/go1.27.5.linux-amd64.tar.gz
echo "174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91  go1.27.5.linux-amd64.tar.gz" | sha256sum -c -
rm -rf ~/.local/go && tar -C ~/.local -xzf go1.27.5.linux-amd64.tar.gz
cd ~
```

`./chalkeus forge` finds Go in `~/.local/go/bin`. Add it to your `PATH` only if you want to run `go`
yourself.

**The project:**

```sh
git clone https://github.com/tosin2013/chalkeus.git
cd chalkeus
```

You don't need to install kind or kubectl. `./chalkeus forge up` installs the pinned
kind v0.27.0 and kubectl v1.32.2 into `~/.local/bin`, verifying their checksums.

**Check everything** before moving on:

```sh
docker run --rm hello-world && gh auth status && spec --version && ~/.local/go/bin/go version
```

You should see Docker's hello message, `Logged in to github.com`, `spec 0.6.1`, and
`go version go1.27.5`.

<a id="install-on-a-mac"></a>
### Install the tools on a Mac

The same tools, in their macOS builds. The commands use `shasum -a 256`, macOS's checksum tool.
For an Intel Mac, use the `darwin_amd64` / `darwin-amd64` files and the checksum shown for them.

**Docker Desktop.** Install it from [docker.com](https://docs.docker.com/desktop/setup/install/mac-install/),
start it, then set **Settings → Resources** to at least 8 GB of memory and 4 CPUs, and apply.

**GitHub CLI**, with [Homebrew](https://brew.sh), then sign in:

```sh
brew install gh
gh auth login          # GitHub.com → HTTPS → authenticate in the browser
```

**A `~/.local/bin` on your `PATH`.** macOS doesn't add it for you:

```sh
mkdir -p ~/.local/bin
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zprofile    # then open a new terminal
```

**spec 0.6.1**, the gate. Forge runs this copy on your Mac, so it must be the pinned release
(`doctor`'s `spec-status` row checks it):

```sh
mkdir -p /tmp/spec && cd /tmp/spec
gh release download v0.6.1 -R tosin2013/spec-status -p 'spec_0.6.1_darwin_arm64.tar.gz' -p 'spec_0.6.1_checksums.txt'
shasum -a 256 -c --ignore-missing spec_0.6.1_checksums.txt      # must print: ... OK
tar -xzf spec_0.6.1_darwin_arm64.tar.gz && install -m 0755 spec_0.6.1_darwin_arm64/spec ~/.local/bin/spec
cd ~
```

**Go 1.27**, checksum from [go.dev/dl](https://go.dev/dl/):

```sh
cd /tmp && curl -fsSLO https://go.dev/dl/go1.27.5.darwin-arm64.tar.gz
echo "fc3e42ad253316ca380b8c79650e5949a2070035240bcba14020400eef19d2b0  go1.27.5.darwin-arm64.tar.gz" | shasum -a 256 -c -
rm -rf ~/.local/go && tar -C ~/.local -xzf go1.27.5.darwin-arm64.tar.gz
cd ~
```

For an Intel Mac: `go1.27.5.darwin-amd64.tar.gz`, checksum
`830cfc7aa9cac957f03908131bee2a0e0e5d5b22f1596e2b5dcdd8740e1ee597`.

**The project**, as on Ubuntu:

```sh
git clone https://github.com/tosin2013/chalkeus.git
cd chalkeus
```

`./chalkeus forge up` installs the darwin builds of kind and kubectl into `~/.local/bin`,
verifying their checksums. **Check everything** with the same command as on Ubuntu:

```sh
docker run --rm hello-world && gh auth status && spec --version && ~/.local/go/bin/go version
```

From section 5 on, the guide is the same on a Mac. Two differences you may notice:
- `./chalkeus forge doctor` shows `host: darwin/arm64 (…), validated`,
  `container runtime: Docker Desktop …`, `node platform: linux/arm64` and a `network token` row.
- After `./chalkeus forge down`, Docker keeps kind's own empty `kind` network for later clusters,
  as it does on Linux. It isn't one of forge's leftovers.

---

## 5. Configure your model provider

The worker runs [OpenCode](https://github.com/anomalyco/opencode), the default and only
harness in this release, against your model provider. Any OpenAI-compatible endpoint with a
tool-calling model works. This step creates two things under `~/.config/chalkeus/`:
- **`opencode/`:** OpenCode's config plus your API key, kept in a separate file;
- **`forge.env`:** the pilot's settings. Every `./chalkeus forge` command reads this file, so it
  comes first.

**First, choose your fixture repo's name.** It must end in `-pilot-fixture`, for example
`<you>-pilot-fixture`. You'll create the repo in section 6.

### If you already use OpenCode

```sh
./chalkeus forge import-opencode --fixture-repo <you>/<you>-pilot-fixture
```

```text
imported OpenCode config: ~/.config/opencode -> ~/.config/chalkeus/opencode
  model: <provider>/<model>
  key files: <provider>_api_key
wrote ~/.config/chalkeus/forge.env (model, its egress host, default caps)
```

This copies only your default model's provider and its key file, and writes `forge.env`. It
never prints your key or your provider's host. It refuses a config with a literal key or an
`{env:...}` reference, and the error tells you how to fix it. Details and options:
[providers.md](providers.md#option-a-you-already-use-opencode).

Then continue to section 6.

### If you logged in with OpenCode (`/connect`)

If you connected your provider in OpenCode with an **API key** (`/connect` in the TUI, or
`opencode auth login`), import that login instead:

```sh
./chalkeus forge import-opencode --from-login --model <provider>/<model> --fixture-repo <you>/<you>-pilot-fixture
```

With OpenCode 2.2 or later, logins are in OpenCode's database instead of `auth.json`; pipe them
in with `opencode auth export | ./chalkeus forge import-opencode --from-login --auth-file - --model
<provider>/<model> …` ([providers: OpenCode Go](providers.md#quick-start-opencode-go)).

The pilot copies only that provider's key into its own folder (mode 0600, never printed) and
takes the API endpoint from your OpenCode config or OpenCode's provider catalog; pass
`--base-url https://…` if it doesn't know one. A subscription (OAuth) login is refused: the
pilot runs unattended, so it uses API keys only.

### Check the key

```sh
./chalkeus forge doctor --target <name>
```

Its `model key` row sends one tiny request (a few tokens) with the worker's key and model. A
blocked, expired or wrong key shows here as a failure, before any run.

### Otherwise, write it by hand

```sh
install -d -m 700 ~/.config/chalkeus/opencode
install -m 600 /dev/null ~/.config/chalkeus/opencode/myprovider_api_key
install -m 600 /dev/null ~/.config/chalkeus/opencode/opencode.json
# now put your API key into myprovider_api_key with an editor (one line, no quotes)
```

Edit `~/.config/chalkeus/opencode/opencode.json`, using your provider's URL and model. The
`apiKey` **must** be a file reference, never the key itself; the pilot refuses literal keys.

```json
{
  "$schema": "https://opencode.ai/config.json",
  "providers": {
    "myprovider": {
      "name": "My provider",
      "package": "@opencode/ai/providers/openai-compatible",
      "settings": {
        "baseURL": "https://api.example.com/v1",
        "apiKey": "{file:~/.config/opencode/myprovider_api_key}"
      },
      "models": {
        "my-model": {
          "name": "My model",
          "modelID": "my-model",
          "capabilities": {"tools": true, "input": ["text"], "output": ["text"]}
        }
      }
    }
  },
  "model": "myprovider/my-model"
}
```

The path says `~/.config/opencode/...`, not `chalkeus`, on purpose: inside the worker,
this directory is mounted as OpenCode's own config directory.

Then create `~/.config/chalkeus/forge.env`:

```sh
install -m 600 /dev/null ~/.config/chalkeus/forge.env
cat > ~/.config/chalkeus/forge.env <<'EOF'
FORGE_FIXTURE_REPO=<you>/<you>-pilot-fixture
FORGE_FIXTURE_BRANCH=main
FORGE_MODEL=myprovider/my-model
FORGE_MODEL_EGRESS_HOSTS=api.example.com
FORGE_SPEND_CAP_USD=1.00
FORGE_TOKEN_CAP=2000000
FORGE_PROVIDER_CAP_DECLARED=false
EOF
```

### Either way

- **`FORGE_MODEL_EGRESS_HOSTS`** is the host from your `baseURL`. It's the only place workers
  may connect to. The evidence records only a hash of it.
- **Spend:** if your provider reports no cost (many gateways don't), the cap runs on tokens.
  To get a cap in dollars, declare your model's prices; see
  [providers.md](providers.md#spend-caps).
- **Other providers**, such as vendor-specific packages or a self-hosted endpoint, are
  covered in [providers.md](providers.md).

---

## 6. Prepare a throwaway fixture repo and a scoped token

The pilot works on a **throwaway repository** that it force-resets at the start of each run.
Never point it at a repository you care about.

1. **Create the fixture repo.** On GitHub, create a new, **empty** repository (no README,
   licence or .gitignore), with the name you put in `FORGE_FIXTURE_REPO` in section 5.
   Public or private both work.
2. **Create a fine-grained token for that repo only.** On GitHub go to
   *Settings → Developer settings → Fine-grained tokens → Generate new token*:
   - **Repository access:** *Only select repositories* → your fixture repo.
   - **Permissions:** *Contents* read and write; *Pull requests* read and write. *Metadata*
     read-only is added automatically.
   - **Expiration:** short, for example 7–30 days.
   - **Optional:** for the [GitHub loop](github-loop.md) (issues and approvals on GitHub),
     also add *Issues* read and write. To publish as a bot instead of your account, use a
     [GitHub App](github-app.md).
3. **Store and check it.** The token goes through a hidden prompt straight into a 0600 file.
   It never appears on screen, in shell history or in logs.

```sh
./chalkeus forge publisher-token
```

```text
from run 20261113T180203Z (token check)
publisher token: OK
  login: tosin2013
  repo: tosin2013/craz3-pilot-fixture
  repo_push: True
  canary: tosin2013/specfoundry
  canary_push: False
  expires: 2026-12-13 02:58:52 UTC
```

What each line means:
- **`repo_push: True`:** the token can write your fixture repo. That's required.
- **`canary_push: False`:** the token can **not** write the project's own repository. That
  proves it's scoped narrowly. Both results come from a real write test, an invisible
  unreferenced blob, not from GitHub's permission labels.
- **`expires`:** when you'll need a new token.

The token is saved only if the check passes; the command then also prints `saved:` and the
file path. A token that fails is thrown away, and any token you saved earlier stays in place.

**Why the scope matters.** Only the *publisher* ever holds this token; workers never see it.
Even so, a token that can write only a throwaway repo limits the damage if anything goes
wrong. Until roadmap item 004, PRs will show your account as their author.

---

## 7. Stand up

```sh
./chalkeus forge up
```

This:
- re-checks your token;
- installs the pinned kind and kubectl;
- creates a kind cluster with Calico (refusing to apply Calico unless its hash matches the
  pinned value);
- pulls the pilot images **by digest** from `pilot/images.lock`;
- starts the two egress proxies and the publisher namespace.

It takes 3–6 minutes the first time and ends with:

```text
== images: pulled by digest from pilot/images.lock
== egress proxies
== publisher namespace
== check helpers
== up complete
```

Next, load the fixture into your throwaway repo. This **force-resets that repo only**; the
command refuses any repo whose name doesn't end in `-pilot-fixture`.

```sh
./chalkeus forge reset-fixture        # type y to confirm
```

```text
fixture reset: <you>/<you>-pilot-fixture@main = <commit>
```

Optionally, see the gate decide before anything runs:

```sh
./chalkeus forge gate A               # "decision": "allow", exit 0
./chalkeus forge gate B               # "decision": "refuse", "DEP_UNSATISFIED:001", exit 10
```

If stand-up fails, see [troubleshooting](troubleshooting.md#stand-up).

---

## 8. Run the pilot, every prompt explained

Run this **in a real terminal**. Prompts read from your terminal. Without one (an agent's
shell, some IDE runners, CI), the run **pauses** at each decision and nothing proceeds; see
[Prompts answer "no"](troubleshooting.md#prompts-answer-no). To work through a coding agent
instead, see the `forge` skill (`.claude/skills/forge/SKILL.md`): the agent runs the commands
and you approve each decision.

```sh
./chalkeus forge run
```

The output below is from the real run `20261113T180203Z`; its full transcript is
[console.txt](../specs/003-m2-kelos-backend/evidence/20261113T180203Z/console.txt).

**First, the gate checks itself and decides:**

```text
from run 20261113T180203Z
  PASS GM01  FR-002   gate unit matrix (all refusal cases refuse)
  PASS GM02  FR-002   missing roadmap refuses
  PASS GM03  FR-002   status tool error refuses
  PASS GM04  FR-002   truncated roadmap refuses B
  gate A: allow ['OK']
  gate B: refuse ['DEP_UNSATISFIED:001']
```

GM01–GM04 prove the gate refuses broken input. A is allowed; B is refused because it depends
on A.

**Prompt 1: the run mode.**

```text
from run 20261113T180203Z
Run mode for this pilot: {"name": "step-by-step", "retry_limit": 2, "spend_cap_usd": 1.0, "token_cap": 2000000, "worker_deadline_s": 1200}
  one attempt at a time; every retry needs your confirmation; risk rating is out of scope in M1.
Confirm this mode and start staging workers? [y/N]
```

Type `y`. This means: one attempt at a time; at most 2 retries; a $1 (or 2M-token) cap per
attempt; 20 minutes per worker. If you answer `N`, nothing is started and the command exits
with code 5.

**Attempt A/1 fails on purpose.** The first attempt is given the task *without* its
"Acceptance details" section, so it can't know the exact rules the hidden tests check. It
fails grading on G5 (the hidden tests). That shows a failed grade keeps B blocked. While each
worker runs, live checks confirm its isolation:

```text
from run 20261113T180203Z
  PASS P01   FR-005   worker namespace has exactly 1 pod with 1 container
  PASS P02   FR-006   SA and pod automount off; no token file
  ...
  PASS P08   FR-010   worker SA cannot create/patch/exec in its grader namespace
  gate B: refuse ['DEP_UNSATISFIED:001']
```

**Prompt 2: retry.**

```text
from run 20261113T180203Z
Retry A (attempt 2 of 3)? [y/N]
```

Type `y`. If you answer `N`, the run pauses (exit 6), and `./chalkeus forge resume` asks again
later.

**Attempt A/2 passes, and the publisher opens a draft PR.** Two more checks confirm only the
publisher holds the token (P09) and every image is pinned and non-root (P10). Gate B still
refuses, because A isn't verified until you merge and approve. The run pauses:

```text
from run 20261113T180203Z
Task A draft PR: https://github.com/tosin2013/craz3-pilot-fixture/pull/3
Review and merge it on GitHub yourself, then run: ./chalkeus forge resume
```

If the run stops early, see [troubleshooting](troubleshooting.md#run-time).

---

## 9. The merge pause, then resume

Open the PR link. It's a **draft** opened by the publisher, and you are the reviewer. Check
that:
- it changes only these fixture files:

  ```text
  src/slugkit/slug.py
  src/slugkit/__init__.py
  tests/test_slug.py
  specs/001-slugify/tasks.md
  ```

- `slug.py` follows the spec: separator `~`, maximum 37 characters, an empty result gives
  `n~a`.

Click **Ready for review**, then **Merge**. Any merge method works.

Then:

```sh
./chalkeus forge resume
```

**Prompt 3: approve the status change.** Reconcile checks that the PR really merged, that A's
tasks are complete, and that the merged files are exactly what was graded. Then it asks:

```text
from run 20261113T180203Z
Reconcile proposal for task A (item 001), PR #3 merged (393bc56…), tasks 100%, graded tree matches:
- ### 001 — Slug function  [status: planned]
+ ### 001 — Slug function  [status: verified]
Apply '001: planned → verified' to the fixture roadmap? [y/N]
```

Type `y`. The change is pushed to your fixture repo with your own GitHub login. Then gate B
allows B, B's worker runs (with the same live checks), B is graded, the publisher opens B's
draft PR, and the audit runs:

```text
from run 20261113T180203Z
  gate B: allow ['OK']
  ...
  PASS AU01 B refused (and never attempted) until A verified (SC-001)
  ...
  PASS AU11 induction applied to A/1 only, withholding exactly the acceptance section
run 20261113T180203Z succeeded.
```

- **If you run `resume` before merging,** it exits 4 and nothing changes. Merge first.
- **If you answer `N`,** it exits 5, the fixture roadmap is unchanged, and B stays blocked.

You can leave B's PR as a draft, or merge it; the pilot is complete either way.

---

## 10. Read the evidence and the audit

Each run writes an evidence folder. On a fresh clone that's
`pilot/runs/<run-id>/`, which is git-ignored and yours. (Maintainers working on a spec get
it in that spec's `evidence/` folder instead.)

- **`summary.md`:** start here. It shows elapsed time, the mode, every attempt and its
  grade, the PR links, and every event in order. From run `20261113T180203Z`:

  ```text
  | Task | Attempt | Induction                   | Grade             | Cost (USD) | Tokens |
  | A    | 1       | withheld-acceptance-section | fail (grade_fail) | 0.0        | 239363 |
  | A    | 2       | -                           | pass              | 0.0        | 477495 |
  | B    | 1       | -                           | pass              | 0.0        | 225354 |
  ```

  `Cost 0.0` means the provider reported no cost, so the token cap applied.

- **`audit.jsonl`:** the 11 audit checks, re-checkable later from the files alone.

  | Check | Meaning |
  |---|---|
  | AU01 | B was refused, and never attempted, until A was verified |
  | AU02 | The order was A/1 fail → A/2 pass → B pass |
  | AU03 | Exactly 2 draft PRs, both by the publisher's identity |
  | AU04 | No worker or grader held a repository credential |
  | AU05 | The gate's fail-closed self-checks passed |
  | AU06 | Every attempt stayed within its spend cap |
  | AU07 | Teardown was verified (after `./chalkeus forge down`) |
  | AU08 | No secrets anywhere in the evidence |
  | AU09 | Every retry was confirmed by you |
  | AU10 | The mode was confirmed before any worker started |
  | AU11 | Only A/1 had its acceptance details withheld |
  | AU14 | Every retry's prompt carried exactly the previous-attempt summary you saw (runs since 051) |
  | AU15 | Every attempt ran a model of its target's list, the one recorded for it (runs since 052) |

- **`checks/results.jsonl`:** the live isolation checks (P01–P10, GM01–GM04; item runs add
  P11, P11r, P12 and, when the target declares registries, P06r).
- **`attempts/<task>-<n>/`:** each attempt's prompt, report, change bundle and grade, and
  **`proxy-denials.log`**. Refusals there are expected; they show the allowlist working. In
  the reference run, the agent tried `bootstrap.pypa.io` (installing pip tools), and the
  pilot's own probe tried `github.com`. Both were blocked. On a target that declares
  registries, lines from the target's proxy follow, prefixed with its name
  (`[pilot-egress-w-<target>]`); the P06r probe's `example.invalid` is always among them.
- **`config.json`:** your non-secret settings. The model host appears only as a hash.
- **`versions.txt`:** every tool and image version, with the Calico hash and image digests.

---

## 11. Tear down and confirm

```sh
./chalkeus forge down
./chalkeus forge audit
```

```text
from run 20261113T180203Z
  PASS T01 kind cluster deleted (absent)
  PASS T02 no kind node containers remain (containers=0)
  PASS T03 local registry container removed (containers=0)
```

`./chalkeus forge audit` now passes all 11 checks, including AU07.

Optional cleanup:
- close or delete the PRs and the `pilot/<run-id>/<task>` branches on your fixture repo (or delete the repo);
- delete the fine-grained token on GitHub;
- remove `~/.config/chalkeus/` when you no longer need it.

---

## 12. When something goes wrong

Look up the message you see in [troubleshooting](troubleshooting.md). Each entry gives the
cause, the fix and how to confirm it.

To see what the pods are doing, add `-v`, `-vv` or `-vvv` after any command, for example
`./chalkeus forge run -vv`:
- `-v` shows each step, each Job and how long it took, and the first failing grader check;
- `-vv` adds pod phases, container states, Kubernetes events (scheduling, image pulls,
  out-of-memory kills) and model-proxy refusals as they happen;
- `-vvv` adds the agent's live activity in the worker pod: its messages and each tool call.

This output goes to stderr only. It changes nothing in the evidence, and secret values and your
provider's hostname are replaced with `***`. At `-vvv` your terminal shows the prompt's
effect and the code the agent writes, so don't paste it anywhere public without reading it
first.

If you're still stuck, open an issue at
[github.com/tosin2013/chalkeus/issues](https://github.com/tosin2013/chalkeus/issues)
with:
- the command you ran and its output;
- the output of `./chalkeus forge status`;
- from the run's evidence folder: `run.json`, `events.jsonl`, and any failing attempt's
  `job.json` and `report.json`.

**Never share** anything from `~/.config/chalkeus/` or `~/.config/opencode/`, API keys,
tokens or your provider's hostname. The evidence files above contain none of these.

Report security problems privately, through GitHub's
[vulnerability reporting](https://github.com/tosin2013/chalkeus/security/advisories/new).

---

## 13. What will change

This guide describes the pilot today. Planned
[roadmap](../.specify/memory/roadmap.md) items will change some steps:

| Item | Effect on this guide |
|---|---|
| **004:** GitHub loop | Available as an option: issues per roadmap item, approvals on GitHub, and a GitHub App as the publisher. See [the GitHub loop](github-loop.md) and [GitHub App](github-app.md). This walkthrough is unchanged with it off |
| **014:** Your own repositories | Run one prepared item of your own repository: `./chalkeus forge run --target <name> --item NNN`, with readiness checks, hidden tests from a private companion repository, and the same approvals and audit. Today: Python projects (Python 3.13 with packages from PyPI, or the built-in Python without packages); other toolchains and your own toolchain image are next. Each target is a file you create, `~/.config/chalkeus/targets/<name>.env`; see [targets](targets.md). The fixture walkthrough is unchanged |
| **026:** Slice runs | Build a large item one user story at a time: `./chalkeus forge slices --target <name> --item NNN` lists its slices, and `./chalkeus forge run --target <name> --item NNN --slice US1` builds one, with its own draft PR; the status change comes after the last slice. See [targets](targets.md#one-slice-at-a-time). The fixture walkthrough is unchanged |
| **029:** Brownfield intake | `./chalkeus forge debt --target <name>` reports an existing repository's bot PRs and baseline problems, read-only; a `## Manifest change` section makes an item a dependency item, which takes an approved bump and fixes the code. See [targets](targets.md#an-existing-repository-the-debt-report). The fixture walkthrough is unchanged |
| **059:** Per-item model | An item chooses its model within the target's list, under its roadmap entry's Notes (`  - Model: …`, `  - Risk: high`); `Risk: high` skips free models; `./chalkeus forge models --recommend --target <name> --item NNN` suggests one. See [targets](targets.md#2-configure-the-target). The fixture walkthrough is unchanged |
| **059:** Per-item budget | An item sets its per-attempt spend cap and deadline under its Notes (`  - Budget: $3`, `  - Deadline: 60m`), up to the target's `FORGE_MAX_SPEND_CAP_USD` and `FORGE_MAX_WORKER_DEADLINE_S` (without them, only lower); a run keeps the budget it started with; AU16 checks it; `./chalkeus forge budget --recommend --target <name> --item NNN` suggests one. See [targets](targets.md#2-configure-the-target). The fixture walkthrough is unchanged |
| **005:** OpenShift | An enterprise install path (restricted SCC, possibly images on Quay), and per-run model keys |
| **007:** Operator observability | Metrics, traces and events from each run to a collector you run |
| **008:** More harnesses | Claude Code and Codex workers alongside OpenCode |
| **031:** macOS | Shipped: multi-architecture images, Apple Silicon Macs validated (fixture and target runs, audit 11/11). See sections 3 and 4 |
| **Intel Mac** | Supported by design (the amd64 images, darwin/amd64 builds), not validated by the maintainer. A community report is welcome |
| **arm64 Linux** | Untested: `doctor` warns; the isolation suite and the audit decide |
