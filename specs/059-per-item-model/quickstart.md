# Quickstart: validate per-item model choice (059, part 1)

Prerequisite: a test target with `FORGE_MODELS=F,P` (F free, P paid) and
`FORGE_ALLOW_FREE_MODELS=on`, two prepared items, the fake GitHub and fake model host of the
pipeline tests. Each scenario is also a Go test (`internal/readiness`, `internal/pipeline`,
`internal/audit`, `internal/cli`).

1. **Item names its model:** item A Notes `- Model: P`. `forge gate` shows `P, from the item's
   entry`; a run's mode shows P; `run.json` `run_choices.model_source=item`; AU15 passes.
2. **Default unchanged:** item B, no lines → attempt 1 on F, `target default`.
3. **Not listed:** `- Model: X` → gate exit 10 `ITEM_MODEL_NOT_LISTED`; no worker staged.
4. **High risk:** item B with `- Risk: high` → attempt 1 on P, `free models skipped`; a retry
   with `--model F` → `ITEM_MODEL_FREE_HIGH_RISK`, still paused.
5. **Only free models:** target `FORGE_MODELS=F`, `Risk: high` → `ITEM_NO_ALLOWED_MODEL`.
6. **High risk, free chosen in planning:** `- Risk: high` and `- Model: F` → runs on F; the mode
   states the free-model warning.
7. **Private target:** any free `Model:` → `MODEL_FREE_PRIVATE` (052), unchanged.
8. **Recommendation:** `forge models --recommend` on item B with `Risk: high` names P with
   reasons; written as `- Model recommended: P — …`; with `- Model: F` also present (and F
   allowed for a normal item) the run records `matched: false`.
9. **spec status stays clean:** the scenario roadmaps pass `spec status` with no new error.
10. **Audit tamper:** edit an attempt's model in a copied run folder to F for a `Risk: high` item
    → AU15 fails.
