# Contract: `./chalkeus forge author reference`

```
./chalkeus forge author reference --target <name> --item <NNN> [--slice <USn>] [--replace] [--json]
```

- Harness: asks first (`author` is `ClassAsk`).
- Never prints hidden-test names, contents or the patch; prints codes, check ids, hashes, sizes,
  model, spend and the PR link.

## Exit codes

The author commands' table (018): 1 for a failed result, 10 for a refusal.

| Exit | Meaning |
|---|---|
| 0 | `REFERENCE_BUILT`; PR opened |
| 10 | a refusal: nothing was built (`REFERENCE_EXISTS`, `_NONE_RECORDED`, `_NO_HIDDEN_TESTS`, `_MODEL_SAME`, `_BASE_FAILS`, `_ISOLATION`, or the item not ready) |
| 1 | the build ran and no PR was opened (`REFERENCE_NOT_BUILT`, `REFERENCE_CAPPED`) |
| 2 | harness or configuration error |

## Terminal output (example)

```
reference 007 US3 (documcp): model opencode-go/muse-ember-1.1-free (workers start with opencode-go/subq-savant-1.4-free)
  needed: hidden tests merged, no reference, 9 tasks ≥ 5
  PASS P01 … P11 P11r R01 (isolation)
  attempt: 14m 02s, 512,330 tokens, $0.00
  checks: G1 pass · G2 pass · G3 pass · G4 pass · G8 pass · G5 skipped (not used)
REFERENCE_BUILT: patch 41,220 bytes, 12 files, sha256 3f9a…
opened https://github.com/<owner>/<companion>/pull/34 — review and merge it, then run:
  ./chalkeus forge author prove --target documcp --item 007 --slice US3
```

`REFERENCE_NOT_BUILT` adds the failed check ids, the visible test output tail (051's safe summary)
and: "no reference passing the project's own checks could be built; the spec, plan or tasks may
not be buildable yet."

## `--json`

One object: the `ReferenceBuild` record of data-model.md.

## Settings (target profile or forge.env)

| Setting | Default | Meaning |
|---|---|---|
| `FORGE_REFERENCE_MODEL` | second model of the target's list | the reference model |
| `FORGE_REFERENCE_MIN_TASKS` | 5 | the size threshold for `ReferenceNeed` |
| `FORGE_REFERENCE_AUTO` | off | `author watch` may start reference builds |

## `doctor`

Rows `author/reference model` (model, or the problem) and, per prepared item, `author/reference
need` (needed or the reason not).
