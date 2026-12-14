# Research: Model profiles (052)

## R1 — How a worker gets its model today
`internal/worker/worker.go` creates the Secret `model-key` from `config.ModelFiles()` (the
operator's `opencode/opencode.json` plus every `*_api_key` file) and renders `PILOT_MODEL` into
the Job; the worker mounts the Secret at `~/.config/opencode` and runs
`opencode run --model "$PILOT_MODEL"` (`pilot/images/worker/entrypoint.sh`). The author Job does
the same (`internal/author/job.go`).
**Decision:** per attempt, forge writes a temporary config folder (mode 0700, removed after the
Secret is created) holding an `opencode.json` with only the attempt model's provider, `"model"`
set to it, and that provider's key file; the Secret is created from those two files and
`PILOT_MODEL` is the attempt's model. No image change. P04 is unchanged (one Secret,
`model-key`); a new unit test checks the files hold one provider.
**Alternatives:** a Secret per provider with all keys (more than the worker needs: refused);
changing the entrypoint (needs an image release: not needed).

## R2 — Several providers in the operator's config
`opencode.json` already has `providers.<id>.{settings.baseURL, settings.apiKey: {file:…}, models}`;
`CheckModelDir` accepts several `*_api_key` files. `import-opencode` refuses when an
`opencode.json` exists unless `--force`, which replaces it.
**Decision:** `import-opencode --add` merges the imported provider into the existing file (and
copies its key file); the top-level `"model"` stays the old default; the provider's host joins
`FORGE_MODEL_EGRESS_HOSTS` in forge.env (deduplicated). Importing a provider that exists is
refused unless `--force`, which replaces that provider only.

## R3 — The catalogue
`https://models.opencode.ai/api.json` (about 7 MB on 2026-12-14; 330 providers; `opencode-go` 49
models, `deepseek`, `opencode`). Per model: `id`, `name`, `tool_call`, `limit.context`,
`limit.output`, `release_date`, `status` (`deprecated`, `beta`, `alpha` or absent), `cost`,
`provider.api`. Free models have cost 0 and/or a `-free` / `-contributor` id.
**Decision:** fetched only by the operator's forge (`internal/catalog`), saved to
`<config>/catalog/api.json` with its fetch time; read from that copy when the fetch fails (with
its age). A run saves the entries it used in `catalog.json` in its evidence. The worker never
fetches it (`OPENCODE_DISABLE_MODELS_FETCH` stays).

## R4 — A model the worker's OpenCode doesn't know
`provider.no-route` ("Model unavailable") happens when the model isn't in the worker's OpenCode
list. A model declared under `providers.<id>.models.<model>` with `name` and `limit` is accepted
by OpenCode's config schema.
**Decision:** for every attempt, the model's entry under its provider is written from the
catalogue copy (`name`, `limit.context`, `limit.output`, `tool_call`); harmless when the worker
already knows it. Without a catalogue entry the run is refused (doctor says so first).

## R5 — Choosing the attempt's model
Mode text: `confirmMode` shows `ModeOf()` and, for item runs, `modeExtra`. Retry: `confirmRetry`
shows notes, then `decisions.Decide`; the approval record (`approvals/pending.json`) is kept on
`run.LastApproval`.
**Decision:** the item mode line adds "model: <m> (list: a, b)". `run.State["models"]` holds the
target's list at start (a resumed run keeps it) and `run.State["attempt_models"][task][n]`. The
retry pause adds "The retry will use <m>" (next listed model, else the last); `forge approve
retry --model <m>` records `model` in the approval; on GitHub `/approve retry model=<m>`. A model
outside the run's list is refused at approval time.

## R6 — GitHub approval comments
`ghloop.Evaluate` compares the first line with `/approve <step>` exactly (contract vectors in
`specs/004-github-loop/contracts/vectors/approvals.json`).
**Decision:** for the retry step only, a first line `/approve retry model=<m>` counts as
`/approve retry` with an argument; any other suffix stays `wrong_step`. The model is validated
when the approval is recorded (not listed → the comment is logged `model_not_listed` and ignored).

## R7 — Results record
Run folders hold `run.json` (`state`, attempts with spend), `attempts/<task>-<n>/grade.json` and
the new per-attempt model. Older runs: the run's `config.PILOT_MODEL` from its public config
record, else "unknown".
**Decision:** `forge models` reads the evidence root (default the current feature's evidence plus
`--from` folders), groups by model, target and item, and prints counts only. Target profiles have no
private flag today: add `FORGE_PRIVATE=on|off` (default off). A private target's rows appear only
with `--target <it>`, and it can never use a free or contributor model, even with the opt-in.
