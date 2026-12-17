# Quickstart: validate 057

Prerequisites: `./chalkeus forge up`, the fixture target (`fixture`) with a companion, a target
model list with at least two models.

1. **Unit and grader tests:** `go vet ./... && go test ./...` and
   `python3 -m pytest pilot/images/tests -q -k "candidate or reference"`.
   Expect: candidate mode never reads `/grading/overlay*`; G5 is `skipped`; need rules and codes
   as in data-model.md.
2. **Refusals (no cluster spend):** on a fixture item that already has a reference in the companion, run
   `./chalkeus forge author reference --target fixture --item <that item>` → exit 10, `REFERENCE_EXISTS`.
   With `FORGE_REFERENCE_MODEL` equal to the first listed model → `REFERENCE_MODEL_SAME`.
3. **Build (US1, SC-003):** on a fixture item with merged hidden tests and no reference, run the
   command → exit 0, `REFERENCE_BUILT`, a companion PR whose file starts with the
   `Chalkeus-Reference: v1` preamble. Merge it; `author prove` → passes.
4. **Isolation (US2, SC-002):** in the build's `reference.json`, P11, P11r, R01 and R02 pass; the
   grader inputs list contains no `overlay.tar`; the evidence folder holds no patch or bundle.
5. **Not buildable (US3, SC-004):** on the fixture item whose tasks contradict its spec
   (`fixture` item 003, added by this feature, T023) → exit 1, `REFERENCE_NOT_BUILT` with failed check ids
   and the "may not be buildable yet" hint; no PR.
6. **Watch (US4):** with `FORGE_AUTHOR_AUTO=on` and `FORGE_REFERENCE_AUTO=on`, one `author watch`
   pass on a new fixture item ≥ 5 tasks opens both PRs; a second pass starts no second build.
7. **Live (documcp):** after 007 US3 or the next documcp item, compare `reference.json`'s spend and
   duration with the manual reference's hand-offs in 055's log (SC-001, SC-005).
