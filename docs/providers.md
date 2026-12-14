# Model providers

The pilot's worker runs **OpenCode** (v2.5.1, pinned in `pilot/pins.env`). OpenCode is the
default and the only harness supported in this release; other harnesses are listed in
[harnesses.md](harnesses.md). This page covers which model providers work and how to
configure one.

The pilot doesn't prefer a provider. It needs only:
- an endpoint OpenCode can talk to, such as any **OpenAI-compatible** API;
- a model that supports **tool calling**, since the agent edits files and runs tests through
  tools;
- a host name the worker can reach over HTTPS. Workers can connect **only** to the hosts in
  `FORGE_MODEL_EGRESS_HOSTS`, through the allowlisting egress proxy;
- an API key kept in a **file**, never in `opencode.json` itself.

## Where the configuration lives

```text
~/.config/chalkeus/
├── forge.env                  # FORGE_MODEL, FORGE_MODEL_EGRESS_HOSTS, caps, fixture repo
└── opencode/                  # mode 700; mounted as the worker's ~/.config/opencode
    ├── opencode.json          # mode 600; providers, models, default model
    └── <provider>_api_key     # mode 600; the key, one line
```

For each attempt, the pilot copies `opencode/` into a new Kubernetes Secret, mounts it
read-only at `/home/worker/.config/opencode`, and deletes it with the attempt's namespace.
Only files named `opencode.json` and `*_api_key` are copied.

## Option A: you already use OpenCode

If OpenCode already works on your machine, reuse its setup:

```sh
./chalkeus forge import-opencode --fixture-repo <you>/<you>-pilot-fixture
```

```text
imported OpenCode config: ~/.config/opencode -> ~/.config/chalkeus/opencode
  model: <provider>/<model>
  key files: <provider>_api_key
wrote ~/.config/chalkeus/forge.env (model, its egress host, default caps)
```

What it does:
- **Copies only what the worker needs:** the provider of your default `"model"` (choose
  another with `--model <provider>/<model>`), and that provider's key file. Other
  providers, MCP servers, plugins and other settings are left out, and the output lists
  them. The worker couldn't reach them anyway.
- **Writes `forge.env`** with the model and its egress host, if you don't have one yet. If you
  do, it leaves the file unchanged and tells you what doesn't match. It never prints the
  host or the key.
- **Refuses unsafe or unworkable configs:**
  - a literal key: move it into `~/.config/opencode/<provider>_api_key` and reference it as
    `"{file:~/.config/opencode/<provider>_api_key}"`;
  - an `{env:...}` reference: the worker can't see your shell's environment;
  - a key file outside `~/.config/opencode/`, or one not named `*_api_key`.
- **Won't overwrite** an existing worker config unless you pass `--force`.

Your host OpenCode version may differ from the worker's (v2.5.1). `./chalkeus forge doctor`
compares the two, and says when a newer OpenCode is out; the weekly `opencode-watch` workflow
also opens an issue for each new release, with the pin values to move to. If the worker fails on
config that works on your machine, compare against the format in option B.

A model your host's OpenCode knows can be unknown to the worker's: the attempt then fails at
once with `provider.no-route` ("Model unavailable: <provider>/<model>"), 0 tokens and grading
stopped at G1. `./chalkeus forge doctor`'s model check asks the provider directly, so it can
pass anyway. Pick a model the worker's OpenCode lists, or move the pin forward (free OpenCode Go
models such as `opencode-go/beam-free` needed a newer OpenCode than v2.2.7).

### Quick start: OpenCode Go

[OpenCode Go](https://opencode.ai/v2/docs/console/go/) is OpenCode's own model subscription,
the quickest start because OpenCode is already the harness. Log in with an **API key**, then
import that login. OpenCode 2.2 keeps logins in its database, so pipe them in:

```sh
opencode auth login        # choose OpenCode Go, paste its API key
opencode auth export | ./chalkeus forge import-opencode --from-login --auth-file - \
  --model opencode-go/<model> --base-url https://opencode.ai/inference/go/openai/v1
```

- `opencode models` lists the `opencode-go/…` models. Pick one that supports tool calling.
- In `forge.env`, set `FORGE_MODEL=opencode-go/<model>` and `FORGE_MODEL_EGRESS_HOSTS=opencode.ai`
  (the import tells you if they differ). Then run `./chalkeus forge up` again: it recreates the
  model proxy when its host list changed.
- `./chalkeus forge doctor` checks the key with one tiny request. OpenCode Go requires a session
  header (`x-opencode-session`); OpenCode sends it, and so does the doctor's check.
- Usage is billed against your Go allowance (a 5-hour, a weekly and a monthly limit), not
  per request; see the link above. The pilot's per-attempt cap still applies (below).

## Several providers

A target can use models of another provider than forge.env's `FORGE_MODEL` (052). Add the
provider next to the one you have, keeping the default model:

```sh
opencode auth export | ./chalkeus forge import-opencode --from-login --auth-file - --add \
  --model opencode-go/<model> --base-url https://opencode.ai/inference/go/openai/v1
```

- `--add` copies the provider and its key file into the worker config beside the others and adds
  the provider's host to `FORGE_MODEL_EGRESS_HOSTS`; run `./chalkeus forge up` so the model proxy
  allows it. Adding a provider that is already there needs `--force`, which replaces that
  provider only.
- Then list its models in a target's `FORGE_MODELS` ([targets](targets.md)). Every worker gets
  only the provider of its own model, and only that key.
- `./chalkeus forge models --available [--provider <id>]` lists each configured provider's models
  from OpenCode's public catalogue (`models.opencode.ai`): tool calls, context, free or not,
  release date, status, and which targets list it. `--new` shows only models first seen since the
  last listing. It never adds a model anywhere: a model joins a target when you edit its profile.
- Forge fetches the catalogue on your machine and keeps a copy in the config folder's
  `catalog/`; the worker never fetches it. A run keeps the entries it used in `catalog.json`
  and writes the model's entry into the worker's config, so a model newer than the worker's
  OpenCode still runs.
- `./chalkeus forge models [--target <name>] [--since <date>]` prints each model's results
  across your runs: attempts, items passed, passes on the first attempt, the grading checks that
  failed, minutes, tokens and, where reported, cost. Facts only, for your own comparisons; it
  sends nothing anywhere.

## Option B: write it by hand

1. Create the directory and the key file:

   ```sh
   install -d -m 700 ~/.config/chalkeus/opencode
   install -m 600 /dev/null ~/.config/chalkeus/opencode/myprovider_api_key
   # then write the key into that file with your editor or secret manager
   ```

2. Write `~/.config/chalkeus/opencode/opencode.json` (mode 600). This works for any
   OpenAI-compatible endpoint:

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

   The path says `~/.config/opencode/...`, not `chalkeus`, on purpose. In the worker,
   `$HOME` is `/home/worker` and the directory is mounted at `/home/worker/.config/opencode`,
   so the same reference works on your machine and in the worker.

3. In `~/.config/chalkeus/forge.env` (mode 600) set:

   ```sh
   FORGE_MODEL=myprovider/my-model
   FORGE_MODEL_EGRESS_HOSTS=api.example.com   # the host of baseURL; comma-separate several
   ```

4. Optional: check it on your machine first. With the same two files in `~/.config/opencode/`:

   ```sh
   opencode run --standalone --format json --model myprovider/my-model "Reply with ok"
   ```

## Kinds of provider

| Provider | Status | Notes |
|---|---|---|
| **OpenAI-compatible gateway or hosted API** (`openai-compatible` package) | **Verified** in the 002 and 003 runs | Use option A or B. Many gateways report a cost of 0, so the cap falls back to tokens (see below). |
| Enterprise gateway behind a corporate proxy | Partly verified (003: proxy-only egress) | Same as above. See [enterprise environments](harnesses.md#enterprise-environments). |
| OpenCode's built-in provider packages for specific vendors | Not yet verified here | Should work if the key is a `{file:...}` reference and the API host is in `FORGE_MODEL_EGRESS_HOSTS`. Check package names in OpenCode's own docs. |
| Self-hosted endpoint (an OpenAI-compatible server you run) | Not yet verified here | Needs a host name that pods in the kind cluster can resolve and reach; `localhost` on your machine doesn't work from inside the cluster. |

Things that did **not** work in testing (with the worker's earlier OpenCode release, 2.2.7):
- passing the key through environment variables (`{env:...}`, `OPENCODE_CONFIG_CONTENT`);
- `opencode auth`, which showed no credentials even on a configured machine. *(OpenCode 2.2
  keeps logins in its database; `opencode auth export` prints them, and `--auth-file -` reads
  that.)*

## Spend caps

Every attempt has a cap (`FORGE_SPEND_CAP_USD`, default `1.00`), enforced in layers:

1. **Pilot watchdog (always):** adds up `cost` and tokens from OpenCode's `step_finish`
   events, and stops the harness at the cap.
   - If the provider reports a cost, the cap is in USD (`cap_mode: cost`).
   - If it reports a cost of 0, as many OpenAI-compatible gateways do, the watchdog applies
     the token budget `FORGE_TOKEN_CAP` (default 2,000,000) instead, and records
     `cap_mode: token-fallback`. Reference attempts used about 225,000–480,000 tokens.
   - To get USD accounting through such a gateway, declare the model's prices (USD per
     million tokens) in `opencode.json`, so OpenCode computes `cost` itself:

     ```json
     "my-model": { "cost": { "input": 3.0, "output": 15.0 } }
     ```

2. **Provider-side cap (optional):** if your provider can limit a key's spend, set that
   limit, and put `FORGE_PROVIDER_CAP_DECLARED=true` in `forge.env` so the evidence records it.
3. **Deadline (always):** each worker Job is stopped after 1200 seconds.

The evidence shows the cap, its mode and the observed spend for every attempt
(`attempts/<task>-<n>/report.json`). The audit's AU06 check fails any run that went over its
cap.

## Problems

See [troubleshooting](troubleshooting.md), especially
[No API key file](troubleshooting.md#no-api-key) and
[Cost shows 0](troubleshooting.md#cost-zero).
