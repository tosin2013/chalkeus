# Quickstart: Model profiles

1. `opencode auth export | ./chalkeus forge import-opencode --from-login --auth-file - --add --model opencode-go/<m> --base-url https://opencode.ai/inference/go/openai/v1` → forge.env's `FORGE_MODEL` unchanged; `FORGE_MODEL_EGRESS_HOSTS` gains `opencode.ai`.
2. In `targets/documcp.env`: `FORGE_MODELS=opencode-go/<m1>,opencode-go/<m2>`.
3. `./chalkeus forge models --available --provider opencode-go` → lists models with flags.
4. `./chalkeus forge doctor --target documcp` → each listed model checked (catalogue + key probe).
5. `./chalkeus forge run --target documcp --item 007 --slice US2` → mode shows `model: opencode-go/<m1>`.
6. On a failed attempt the pause shows `The retry will use opencode-go/<m2>`; `approve retry --model opencode-go/<m1>` keeps the first.
7. `./chalkeus forge models --target documcp` → rows per model.
