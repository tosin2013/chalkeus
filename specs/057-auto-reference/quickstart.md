# Quickstart: validate 057

Prerequisites: `./chalkeus forge up`, a test target (not the fixture: `author` works on `--target`
items only) with a companion, and a model list with at least two models. `<t>` below is that target.

1. **Unit and grader tests:** `go vet ./... && go test ./...` and
   `cd pilot/images/tests && python3 -m unittest -q test_grade_candidate test_grade_reference`.
   Expect: candidate mode never reads `/grading/overlay*`; G5 is `skipped`; need rules and codes
   as in data-model.md.
2. **Refusals (no cluster spend):** on an item of `<t>` that already has a reference in the companion, run
   `./chalkeus forge author reference --target <t> --item <that item>` → exit 10, `REFERENCE_EXISTS`.
   With `FORGE_REFERENCE_MODEL` equal to the first listed model → `REFERENCE_MODEL_SAME`.
3. **Build (US1, SC-003):** on an item of `<t>` with merged hidden tests and no reference, run the
   command → exit 0, `REFERENCE_BUILT`, a companion PR whose file starts with the
   `Chalkeus-Reference: v1` preamble. Merge it; `author prove` → passes.
4. **Isolation (US2, SC-002):** in the build's `reference.json`, P11, P11r, R01 and R02 pass; the
   grader inputs list contains no `overlay.tar`; the evidence folder holds no patch or bundle.
5. **Not buildable (US3, SC-004):** on an item of `<t>` whose tasks contradict its spec (a
   throwaway branch of the target's roadmap) → exit 1, `REFERENCE_NOT_BUILT` with failed check ids
   and the "may not be buildable yet" hint; no PR.
6. **Watch (US4):** with `FORGE_AUTHOR_AUTO=on` and `FORGE_REFERENCE_AUTO=on`, one `author watch`
   pass on a new item of `<t>` with ≥ 5 tasks opens both PRs; a second pass starts no second build.
7. **Live (documcp):** after 007 US3 or the next documcp item, compare `reference.json`'s spend and
   duration with the manual reference's hand-offs in 055's log (SC-001, SC-005).
