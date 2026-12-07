# Case study: reviewing documcp before planning (2026-12-06)

A hand version of the brownfield code review that roadmap item 044 will make a step of
`forge onboard` ([targets: review the code before you plan](targets.md#review-the-code-before-you-plan)).
The target is [tosin2013/documcp](https://github.com/tosin2013/documcp). GitHub `main` at
`9f052a0`, read-only, three reviews (structure; tests and CI; dependencies). Line numbers are
documcp's. **Measured**, **verified** (read in code) and **inferred** are marked.

## Fix now (small, independent)

1. **Path checks that never run (security, verified).** `setup_structure` checks `args.basePath`
   (`src/index.ts:2607`) but its schema field is `path` (`:453`), so the tool is never
   path-checked. `generate_config` (`:2600`, `outputPath`), `setup_playwright_tests`, `deploy_site`,
   `update_existing_documentation` (`:2701`) and `detect_documentation_gaps` (`:2842`) have no check.
   The check is copy-pasted 19 times. S.
2. **Production audit stays red after 004 (verified).** Besides zod (GHSA-mrhx-c7xc-m3w5), a
   critical in `cross-spawn` 7.0.6 via `@modelcontextprotocol/sdk` and `linkinator`. 004's "no high
   or critical" outcome can't be met by zod alone. Fold a cross-spawn ≥7.1.1 refresh into 004. S.
3. **zod 4 is not on main (verified).** `package.json:95` is `zod ^3.22.4`. The approved bump
   `d63d0e1` is only on branch `deps/zod-4`, which needs a rebase (main is 3 commits ahead).
   All 9 tasks of 004 are unchecked.

## Test infrastructure item, before feature work (about a day)

Measured in a 3.5 CPU / 4 GiB container, single process, cold cache: 92 suites, about 1,700 tests,
**about 50 s, about 305 KB of output**. The suite is not slow; the way it is run is the problem.

4. **No `maxWorkers` (verified; cause inferred).** Jest sizes its pool from the cores it sees
   (14 on this Mac), not the pod's CPU quota, so a 3.5 CPU grader runs about 15 type-checking
   workers. Likely cause of the first proof timeout and of Docker Desktop hanging. Set
   `maxWorkers` for CI (or the grader passes `--maxWorkers=2`) and `workerIdleMemoryLimit`. S.
5. **Console noise (measured).** Over half of the 305 KB comes from 4 test files
   (`tests/scripts/generate-release-notes.test.ts`, `tests/tools/deploy-pages*.test.ts`,
   `kg-health-check`). Four proof runs of about 305 KB each is about the 1.2 MB result that broke
   Chalkeus's 512 KiB limit (Chalkeus issue #299). `silent` in CI or a console-mocking setup file. S.
6. **Tests write into the working tree (verified).** `.documcp/memory/**` (`src/index.ts:3885`
   defaults to `cwd`), `backup_<ts>.json`, `user/test-repo/…`, `test-*-temp` folders; `process.chdir`
   in 6 files. Dirties agent diffs; CI hides it with `rm -rf .documcp`. Temp dirs in
   `tests/setup.ts`. M.
7. **Tests need git (verified).** `validate-documentation-freshness.test.ts` fails with
   `spawn git ENOENT`; the Chalkeus node24 toolchain image has no git, so a graded baseline can be
   red. Skip without git, or add git to the image. S.
8. **CI runs the suite three times (verified)** (`ci.yml:47,67,106`); benchmark files match the
   default `testMatch`, including a flaky timing assert (`tests/benchmarks/performance.test.ts:110`).
   Coverage thresholds are global, so a subset run with `--coverage` fails. S.
9. **ESM preset is misleading (verified).** `ts-jest/presets/default-esm` but it runs as CommonJS;
   no `isolatedModules`. Drop the ESM settings, add `isolatedModules` (or `@swc/jest`). S.

**Keep jest; don't migrate to Vitest now.** Vitest doesn't touch the real causes (worker count,
output volume, working-tree writes, git), and porting `jest.mock` of `child_process` and `fs` plus
CI's JSON-reading issue filer is an M-sized change.

## Structure refactor, before 001's later slices and 002 (L, mostly mechanical)

10. **`src/index.ts` is the whole server (verified).** Inline schemas (`:400-1307`), prompts and
    resources (`:1317-1727`), one ~52-case `switch` (`:2535-3876`). Every tool change edits it in
    up to three places; parallel agent branches will conflict there. Per-tool registration objects
    (`name, schema, handler, pathArgs`), `index.ts` loops over them. Fixes 1's root cause.
11. **Schemas defined twice or three times (verified),** e.g. `setup_structure` at
    `src/index.ts:450` and `src/tools/setup-structure.ts:6`; five unused hand-written MCP `Tool`
    objects (`populate-content.ts:3553`, `validate-content.ts:1568`, …). One schema per tool.
12. **No central validation (verified):** raw `args`, 39 `as any` casts; some handlers validate
    nothing (`populate-content.ts:3594`). Parse once in the dispatcher.
13. **Importing `index.ts` starts the server (verified)** (`:99-120`, `:3879-3893`), and
    `generate-llm-context.ts:13` imports it back (a cycle). 001's skills layer and a CLI need the
    tool list without a server: split `server.ts` / `registry.ts` / `bin`.

**Order:** 004 first. Its plan publishes every schema through one helper (`index.ts:1732`), and
its schema snapshot becomes the safety net for this refactor. Then this refactor, before 001's
US2/US3 and 002 (the rename touches identifiers spread across `index.ts`). 003 is unaffected.

## Fold into existing items

- **001 US1** ("green, offline test run"): drop the native tree-sitter packages; the code loads
  `.wasm` only (`src/utils/ast-tree-sitter.ts:52-59`). `tree-sitter-yaml` is unused and needs a C
  compiler to install. Bump `web-tree-sitter` with it. M.
- **002 (rename):** stop committing generated `docs/api/**` (TypeDoc, about 422 KB) and the tracked
  `docs/.docusaurus/*` files. S.
- **005 (memory, already on the roadmap):** two memory singletons (`memory/integration.ts:9`,
  `memory/kg-integration.ts:18-21`); a memory error fails a successful analysis
  (`integration.ts:98-114`); about 530 lines of memory handlers inline in `index.ts:3317-3848`;
  about 2,050 lines of modules imported only by tests (`kg-health-check.ts`,
  `semantic-analyzer.ts`, …).
- **Owner work:** `linkinator` unused (comments only) and stale `docs:*` scripts; `tmp` is test-only
  but a runtime dependency; 14 open Dependabot PRs (13 in `/docs`) — group them; eslint 8 is EOL.

## What this review changed in Chalkeus's understanding

- The proof failures were the run setup and output volume, not a slow test stack: the earlier
  guess of about 4 minutes a run, and the idea of moving to Vitest, were wrong for documcp.
- A review plus one measured run would have caught findings 4–7 before any proof ran.
