# Data model: Per-item budget and deadline (059 part 2)

## RunChoices (readiness, extended from part 1)
- `Budget` (float USD, 0 = none), `DeadlineS` (int seconds, 0 = none)
- `BudgetRecommended` (float), `DeadlineRecommendedS` (int), `BudgetRecommendedReasons` (string)
- `Problem` may now also be `ITEM_BUDGET_INVALID` (malformed, duplicate, below a floor)

## Target limits (config.Target)
- `MaxSpendCapUSD` (float, 0 = the default is the maximum), `MaxWorkerDeadlineS` (int, same)
- Profile error when a maximum is below its default.

## Run budget (`run.json` `budget`, from 030, extended)
- existing: `worker` {cpu, memory, deadline_s, soft_margin_s}, `raised`, `source`
- new: `spend_cap_usd`, `spend_source` (`item` | `default`), `deadline_source` (`item` |
  `default`), `max_spend_cap_usd`, `max_deadline_s`
- Fixed at run start; read back on resume and retries. Absent `spend_cap_usd` (older runs): the
  worker uses forge.env, as before.

## Run choices record (`run.json` `run_choices`, from part 1, extended)
- new: `budget_recommended`, `deadline_recommended_s`, `budget_matched` (`matches` | `differs` |
  `none`), `budget_recommended_over_max` (bool)

## Codes
- `ITEM_BUDGET_INVALID` (readiness), `ITEM_BUDGET_OVER_MAX` (readiness, gate and run start, before
  any worker; names the limit and whether it is a declared maximum or the default)

## Audit
- AU16: per staged attempt, manifest deadline and spend cap equal the run budget's; recorded values
  at most the recorded maximums.
