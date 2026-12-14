# CLI contract: Model profiles

- `./chalkeus forge approve --run <id> retry [--model <provider>/<model>]` — the model must be in
  the run's list; otherwise exit 2 and nothing is recorded.
- GitHub: `/approve retry model=<provider>/<model>` (first line). Unlisted → ignored, logged
  `model_not_listed`.
- `./chalkeus forge import-opencode … --add` — merge a provider into the existing config.
- `./chalkeus forge models --available [--provider <p>] [--new] [--json]` — one line per model:
  `<provider>/<model>  tools=yes|no  context=<n>  free=yes|no  released=<date>  status=<s>  listed_by=<targets>`.
- `./chalkeus forge models [--target <t>] [--since <date>] [--from <dir>…] [--json]` — per model:
  attempts, items_passed, first_attempt_passes, failed_checks{G…: n}, minutes, tokens, cost_usd (or "unknown").
- Retry pause line: `The retry will use <model> (list: a, b; change with --model).`
- Mode line (item runs): `model: <m> (list: a, b)`.
