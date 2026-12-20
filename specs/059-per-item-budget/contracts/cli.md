# CLI contract: Per-item budget and deadline (059, part 2)

## `forge gate --target <t> --item <NNN>`
Adds one line (stderr, beside part 1's model line):
`budget: $3.00 per attempt (from the item's entry), deadline 60 min (from the item's entry); max $5.00 / 90 min; run at most $9.00`
Without maximums: `max: the defaults`. Refusals print their code and exit 10.

## Mode (run start)
The spend cap and deadline lines show value and source, the maximums when declared, and the run
total (per attempt × (1 + retry limit)). Values of an item without lines read as before, with
`(default)`.

## Retry question (033 diagnosis)
`raise the budget: add "  - Deadline: 90m" under item NNN's Notes (target maximum 90 min), then a new run (a run keeps the budget it started with)`
At the maximum: `item NNN is at the target's maximum (90 min); only the target's owner can raise FORGE_MAX_WORKER_DEADLINE_S`.

## `forge budget --recommend --target <t> --item <NNN> [--json]` (new, read-only, ClassFree)
Prints `  - Budget recommended: $2.50, 50m — 3 passing attempts on <t>: at most $1.90 and 41 min; +25%`.
`--json`: `{budget_usd, deadline_s, reasons:[…], history:{passing, max_spend_usd, max_minutes}, maximums:{…}}`.
Never writes a file.
