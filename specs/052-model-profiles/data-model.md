# Data model: Model profiles

- **Target profile** `FORGE_MODELS` (internal `PILOT_MODELS`): ordered `<provider>/<model>` list.
  Empty → `[FORGE_MODEL]`. Free/contributor entries need `FORGE_ALLOW_FREE_MODELS=on`.
- **run.json** `state.models`: the list at run start (kept on resume).
  `state.attempt_models`: `{task: {n: {"model": m, "chosen_by": "default"|"mode"|"retry", "channel": …}}}`.
- **approvals/pending.json** (retry): optional `model`.
- **evidence** `catalog.json`: `{fetched_at, source, entries: {"<provider>/<model>": {name, limit, tool_call, status, release_date}}}`.
- **events**: `attempt_model` (`model=<m> chosen_by=<…>`).
- **operator config** `catalog/api.json` + `catalog/seen.json` (model ids seen, for `--new`).
