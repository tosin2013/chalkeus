# Quickstart: Per-item budget and deadline (059 part 2)

Prerequisites: a target with a few past runs; the local cluster for scenarios 1–3 and 7.

1. **Item lines used.** Set `FORGE_MAX_SPEND_CAP_USD=5` and `FORGE_MAX_WORKER_DEADLINE_S=5400` in
   the target profile; add `  - Budget: $3` and `  - Deadline: 60m` under an item's Notes. Run it:
   the mode shows both with `(from the item's entry)`; the audit's AU16 passes.
2. **No lines, unchanged.** Run another item: mode and audit read as before, sources `default`.
3. **Fixed at start.** During a run, edit forge.env's spend cap; the next attempt's manifest still
   has the run's value (AU16 passes).
4. **Lower only without a maximum.** Remove the maximums; `Budget: $0.50` passes the gate,
   `Budget: $3` is refused `ITEM_BUDGET_OVER_MAX` naming the $1.00 default.
5. **Over the maximum.** With maximum $5, `Budget: $8` is refused naming $5.
6. **Malformed.** `Budget: three dollars`, two `Budget:` lines, `Deadline: 3m`: `ITEM_BUDGET_INVALID`.
7. **Retry advice.** Force a deadline stop with a slow test suite: the retry question names the
   item's Notes line and the maximum; at the maximum it suggests nothing higher.
8. **Recommendation.** `./chalkeus forge budget --recommend --target <t> --item NNN` prints a
   paste-ready line within the maximums; with under 2 passing attempts it prints the defaults and
   "too little history".
9. **Roadmap stays valid.** `spec status` on a roadmap with all three lines: no new error or warning.
