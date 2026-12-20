# CLI contract: Per-item model choice (059, part 1)

## `forge gate --target <t> --item <NNN>` (no cluster)

Adds one line: `model: <m> (from the item's entry | target default | target default; free models
skipped: Risk: high); recommended: <r> (matches | differs | none)`. A refusal prints its code
(data-model) and exits 10, as other readiness codes do.

## Mode (run start)

052's model line gains the source and the recommendation:
`model: deepseek/deepseek-v4-pro, from the item's entry (recommended: same) (list: …)`.
For a `Risk: high` item whose `Model:` names a free model:
`model: <free> — chosen in planning for a high-risk item; a free model may train on requests`.

## Retry pause

052's retry line, using the effective order; excluded free models are not listed. A
`--model`/`model=` choice of an excluded model is refused with `ITEM_MODEL_FREE_HIGH_RISK` and the
pause stays.

## `forge models --recommend --target <t> --item <NNN> [--json]` (new, read-only)

Prints `  - Model recommended: <model> — <reason>; <reason>` ready to paste under the entry's
Notes. `--json`: `{model, eligible:[…], excluded:[{model, why}], reasons:[…], history:{…}}`.
Exit 10 with `ITEM_NO_ALLOWED_MODEL` when nothing is eligible. Never writes a file.
