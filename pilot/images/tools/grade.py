"""Grader (runs in a fresh `pilot-g-<task>-<n>` namespace with no secrets and no egress; R7).

Inputs  /in/meta.json {run_id, task, attempt, item_id, base_revision, allowed_paths}
        /in/base.bundle, /in/change.bundle (may be absent)
        /grading/test_hidden_<item_id>.py  (grading material: never mounted in a worker)
Output  stdout frame with grade.json (contracts/grade-report.schema.json)

Item runs (014, specs/014-any-project/contracts/grading.md) add optional meta fields:
  mode               "attempt" (default) | "baseline": no change bundle; G4 must pass, G5 must fail
  test_command       run with `sh -c` from the project root for G4 and G5 (else pytest, as the fixture)
  hidden_mode        "overlay": copy /grading/overlay/ over the project, then run test_command again
  command_timeout_s  per-command timeout (default 180)
  test_paths         globs of the project's test files (the target's PILOT_TEST_PATHS). When set,
                     two more checks run on an attempt:
                       G6_tests_changed        the change adds or edits at least one test file
                       G7_existing_tests_kept  the base's versions of the test files the change
                                               edited or deleted still pass against the changed
                                               code (an agent can't weaken a test to pass)
  tests_may_change   globs of existing tests the item's spec says may change (skipped by G7)
  author_check       true for `pilot author check` (018): the baseline's hidden-test output is
                     returned in a separate frame file, hidden_output.txt, for the test author's
                     own terminal; grade.json keeps only the withheld summary
  mode "reference"   041: prove the hidden tests against a reference change
                     (/grading/reference.patch, grader only): see reference() below. Adds
                     repeats (reference runs per file, default 3, at least 2) and
                     hidden_test_command (optional focused command; {files} is replaced)
Without them, grading is exactly the fixture's.
"""
from __future__ import annotations

import fnmatch
import json
import os
import shutil
import subprocess
import sys
import tempfile
import time

CHECKS = ["G1_bundle_applies", "G2_allowed_paths", "G3_tasks_checked", "G4_visible_tests", "G5_hidden_tests"]
TEST_CHECKS = ["G6_tests_changed", "G7_existing_tests_kept"]
SLICE_CHECKS = ["G8_earlier_slices_kept"]  # 026: only in slice runs with earlier slices
# 057: a candidate reference is graded by the project's own checks only; its item's hidden tests
# are never staged or read, and G5 is recorded as skipped with this detail.
CANDIDATE_G5 = "candidate reference: hidden tests not used (057)"


def candidate(meta):
    """057: grading a candidate reference change (never the item's hidden tests)."""
    return bool(meta.get("candidate"))


def earlier_slices(meta):
    """026: the earlier slices of a slice run (each a list of phase headings), or []."""
    return list((meta.get("slice") or {}).get("earlier") or [])
AUTHOR_OUTPUT: list = []  # author_check only: the hidden tests' output, never put in grade.json


def matches(path, globs):
    return any(fnmatch.fnmatch(path, g) for g in globs or [])


AUTHOR_OUTPUT_LIMIT = 200_000  # 018: the test author sees enough to tell why each of its tests fails


def run_full(cmd, cwd=None, timeout=180):
    """For output the grader parses (file lists, spec status JSON): the whole stdout, never cut.
    run() keeps only an output's tail for evidence; parsing a tail silently drops data (a large
    project's spec status JSON, or files in a large change)."""
    try:
        r = subprocess.run(cmd, cwd=cwd, capture_output=True, text=True, timeout=timeout)
        return r.returncode, r.stdout, r.stderr[-1000:]
    except subprocess.TimeoutExpired:
        return 124, "", "timeout"


def run(cmd, cwd=None, env=None, timeout=180, limit=3000):
    try:
        r = subprocess.run(cmd, cwd=cwd, env=env, capture_output=True, text=True, timeout=timeout)
        return r.returncode, (r.stdout + r.stderr)[-limit:]
    except subprocess.TimeoutExpired:
        return 124, "timeout"


def grade(meta: dict, inp: str = "/in", grading: str = "/grading", work: str | None = None) -> dict:
    work = work or tempfile.mkdtemp(prefix="grade-")
    repo = os.path.join(work, "repo")
    results = []

    def add(cid, ok, detail=""):
        results.append({"id": cid, "result": "pass" if ok else "fail", "detail": str(detail)[-4000:]})
        return ok

    base = meta["base_revision"]
    if meta.get("mode") == "baseline":
        return baseline(meta, inp, grading, work, repo)
    if meta.get("mode") == "reference":
        return reference(meta, inp, grading, work, repo)
    change = os.path.join(inp, "change.bundle")
    ok = os.path.exists(change)
    detail = "no change.bundle from worker"
    if ok:
        rc1, o1 = run(["git", "clone", "--quiet", os.path.join(inp, "base.bundle"), repo])
        rc2, o2 = (run(["git", "checkout", "--quiet", base], cwd=repo) if rc1 == 0 else (1, ""))
        rc3, o3 = (run(["git", "bundle", "verify", change], cwd=repo) if rc2 == 0 else (1, ""))
        rc4, o4 = (run(["git", "fetch", "--quiet", change, "HEAD:refs/pilot/graded"], cwd=repo) if rc3 == 0 else (1, ""))
        rc5, o5 = (run(["git", "merge-base", "--is-ancestor", base, "refs/pilot/graded"], cwd=repo) if rc4 == 0 else (1, ""))
        rc6, o6 = (run(["git", "checkout", "--quiet", "refs/pilot/graded"], cwd=repo) if rc5 == 0 else (1, ""))
        ok = rc6 == 0
        detail = " | ".join(x for x in (o1, o2, o3, o4, o5, o6) if x)[:2000] or "fast-forward from base"
    if add("G1_bundle_applies", ok, detail):
        rc, out, _ = run_full(["git", "diff", "--name-only", base, "HEAD"], cwd=repo)
        changed = [p for p in out.splitlines() if p]
        bad = [p for p in changed if not any(fnmatch.fnmatch(p, g) for g in meta["allowed_paths"])]
        fixed = fixed_changed(meta, repo, base)
        g2_detail = f"changed={changed} disallowed={bad}"
        if fixed:
            g2_detail = "MANIFEST_CHANGED: " + ", ".join(fixed) + " " + g2_detail
        if add("G2_allowed_paths", rc == 0 and not bad and not fixed and bool(changed), g2_detail):
            if meta.get("slice"):
                g3_ok, g3_detail = slice_tasks_checked(meta, repo, work, base)
            else:
                rc, out, err = run_full(["spec", "status", "--json", "--root", repo])
                pct, why = None, ""
                try:
                    items = json.loads(out if rc in (0, 1) else "{}")["items"]
                    item = next((i for i in items if i["id"] == meta["item_id"]), None)
                    if item is None:
                        why = f" (item {meta['item_id']} not in spec status output)"
                    else:
                        pct = (item.get("tasks") or {}).get("percent")
                except Exception as e:  # noqa: BLE001
                    why = f" (spec status unreadable: rc={rc} {type(e).__name__}; {err.strip()[:200]})"
                g3_ok, g3_detail = pct == 100, f"tasks percent={pct}{why}"
            if add("G3_tasks_checked", g3_ok, g3_detail):
                if meta.get("test_command"):  # an item run (014)
                    if not meta.get("test_paths") or tests_changed(meta, repo, base, add):
                        visible_and_hidden(meta, grading, repo, add, work, base)
                else:  # the fixture, unchanged
                    env = {**os.environ, "PYTHONDONTWRITEBYTECODE": "1"}
                    rc, out = run([sys.executable, "-m", "pytest", "-q", "-p", "no:cacheprovider", "tests/"], cwd=repo, env=env)
                    if add("G4_visible_tests", rc == 0, out) and not candidate(meta):
                        hidden = os.path.join(grading, f"test_hidden_{meta['item_id']}.py")
                        tdir = os.path.join(work, "hidden")
                        os.makedirs(tdir, exist_ok=True)
                        shutil.copy(hidden, tdir)
                        env["PYTHONPATH"] = os.path.join(repo, "src")
                        rc, out = run([sys.executable, "-m", "pytest", "-q", "-p", "no:cacheprovider",
                                       os.path.join(tdir, os.path.basename(hidden))], cwd=tdir, env=env)
                        add("G5_hidden_tests", rc == 0, out)
    expected = CHECKS + (TEST_CHECKS if meta.get("test_command") and meta.get("test_paths") else []) \
        + (SLICE_CHECKS if earlier_slices(meta) else [])
    done = {r["id"] for r in results}
    if candidate(meta) and "G5_hidden_tests" not in done and all(r["result"] == "pass" for r in results) \
            and done >= set(expected) - {"G5_hidden_tests"}:
        results.append({"id": "G5_hidden_tests", "result": "skipped", "detail": CANDIDATE_G5})
        done.add("G5_hidden_tests")
    for cid in expected:
        if cid not in done:
            results.append({"id": cid, "result": "skipped", "detail": "earlier check failed"})
    passed = all(r["result"] == "pass" or (candidate(meta) and r["detail"] == CANDIDATE_G5) for r in results) \
        and len(results) == len(expected)
    return {"version": 1, "run_id": meta["run_id"], "task": meta["task"], "attempt": int(meta["attempt"]),
            "result": "pass" if passed else "fail", "failure": None,
            "grader_image": os.environ.get("GRADER_IMAGE", "unknown"), "checks": results}


# 029: exit codes of a test command that produced no test result (run's timeout; sh's "not
# executable" and "not found"). For a dependency baseline they don't count as failing tests.
NO_TEST_RESULT = {124: "timed out", 126: "couldn't be executed", 127: "wasn't found"}


def fixed_changed(meta, repo, base):
    """029: the paths of meta.fixed_paths (an approved manifest change) that the attempt touched:
    added, modified, deleted, or renamed from or to (renames are listed as both sides)."""
    fixed = set(meta.get("fixed_paths") or [])
    if not fixed:
        return []
    rc, out, _ = run_full(["git", "diff", "--name-only", "--no-renames", base, "HEAD"], cwd=repo)
    if rc != 0:
        return sorted(fixed)  # fail closed: the diff couldn't be read
    return sorted({p for p in out.splitlines() if p in fixed})


def project_tests(meta, repo, limit=3000):
    """Run the project's own test command from the project root (item runs)."""
    return run(["sh", "-c", meta["test_command"]], cwd=repo, timeout=int(meta.get("command_timeout_s") or 180), limit=limit)


def overlay(grading, repo, name="overlay"):
    """Copy the item's hidden tests over the project; they mirror its layout, and win."""
    src = os.path.join(grading, name)
    if not os.path.isdir(src) or not os.listdir(src):
        return False, f"no hidden tests in /grading/{name}"
    shutil.copytree(src, repo, dirs_exist_ok=True)
    return True, ""


def earlier_kept(meta, grading, repo, add, result=None):
    """026 G8: overlay every earlier slice's hidden tests in order (grading/earlier/<n>), then run
    the project's tests. In an attempt they must pass; in the baseline too (result maps the
    outcome to the baseline's pass/fail strings). Only a summary is recorded (C-14)."""
    n = len(earlier_slices(meta))
    for i in range(n):
        ok, why = overlay(grading, repo, f"earlier/{i}")
        if not ok:
            return add("G8_earlier_slices_kept", result("fail") if result else False, why)
    rc, out = project_tests(meta, repo)
    ok = rc == 0
    detail = (f"{n} earlier slice(s)' hidden tests pass\n" if ok else
              f"{n} earlier slice(s)' hidden tests FAIL: this change broke an earlier slice\n") + hidden_summary(rc, out)
    return add("G8_earlier_slices_kept", (result("pass" if ok else "fail") if result else ok), detail)


def slice_counts(status_out, item_id):
    """026: an item's per-phase task counts from `spec status --json` (spec-status 0.4.0+):
    ({heading: (checked, total)}, checked tasks outside any phase), or None when tasks.phases is
    absent or null (an older spec-status, or the tasks file wasn't read)."""
    items = json.loads(status_out)["items"]
    item = next((i for i in items if i["id"] == item_id), None)
    if item is None:
        return None
    tasks = item.get("tasks") or {}
    phases = tasks.get("phases")
    if phases is None:
        return None
    by = {p["heading"]: (int(p["checked"]), int(p["total"])) for p in phases}
    outside = int(tasks.get("checked") or 0) - sum(c for c, _ in by.values())
    return by, outside


def status_counts(root, item_id):
    """slice_counts for the checkout at root, or (None, why)."""
    rc, out, err = run_full(["spec", "status", "--json", "--root", root])
    try:
        got = slice_counts(out if rc in (0, 1) else "{}", item_id)
    except Exception as e:  # noqa: BLE001
        return None, f"spec status unreadable: rc={rc} {type(e).__name__}; {err.strip()[:200]}"
    if got is None:
        return None, f"spec status has no tasks.phases for item {item_id} (needs spec-status 0.4.0+)"
    return got, ""


def slice_tasks_checked(meta, repo, work, base):
    """026 G3 for a slice run (contracts/grading.md): every phase of this slice is fully ticked,
    and every other phase, plus the tasks outside phases, has exactly the checked count it had on
    the base. Phases are matched by exact heading."""
    mine = list(meta["slice"]["phases"])
    after, why = status_counts(repo, meta["item_id"])
    if after is None:
        return False, why
    tree = os.path.join(work, "base-tree")
    rc, out = run(["git", "worktree", "add", "--quiet", "--detach", tree, base], cwd=repo)
    if rc != 0:
        return False, f"could not check out the base for G3: {out}"
    before, why = status_counts(tree, meta["item_id"])
    run(["git", "worktree", "remove", "--force", tree], cwd=repo)
    if before is None:
        return False, "base: " + why
    (a, a_out), (b, b_out) = after, before
    problems = []
    for h in sorted(set(a) ^ set(b)):
        problems.append(f"heading changed: {h!r}")
    for h in mine:
        if h not in a:
            problems.append(f"slice phase missing: {h!r}")
        elif a[h][0] != a[h][1]:
            problems.append(f"slice phase not fully ticked: {h!r} {a[h][0]}/{a[h][1]}")
    for h in sorted(set(a) & set(b)):
        if h not in mine and a[h][0] != b[h][0]:
            problems.append(f"another slice's phase changed: {h!r} checked {b[h][0]} -> {a[h][0]}")
    if a_out != b_out:
        problems.append(f"tasks outside phases changed: checked {b_out} -> {a_out}")
    sid = meta["slice"].get("id", "?")
    if problems:
        return False, f"slice {sid}: " + "; ".join(problems)
    return True, f"slice {sid}: {len(mine)} phase(s) fully ticked; other phases unchanged"


def changes(repo, base):
    """(status, path) pairs of the change against the base: A added, M modified, D deleted."""
    rc, out, _ = run_full(["git", "diff", "--name-status", "--no-renames", base, "HEAD"], cwd=repo)
    pairs = []
    for line in out.splitlines() if rc == 0 else []:
        parts = line.split("\t", 1)
        if len(parts) == 2:
            pairs.append((parts[0][:1], parts[1]))
    return pairs


def tests_changed(meta, repo, base, add):
    """G6: a change must add or edit a test file (the project's rule, PILOT_TEST_PATHS)."""
    tests = [p for st, p in changes(repo, base) if st in ("A", "M") and matches(p, meta["test_paths"])]
    return add("G6_tests_changed", bool(tests),
               f"test files added or edited: {tests}" if tests else
               f"the change adds or edits no test file matching {meta['test_paths']}: add tests for the change")


def existing_tests_kept(meta, repo, work, base, add):
    """G7: put back the base's version of every test file the change edited or deleted (except
    those the spec says may change), and run the project's tests against the changed code."""
    edited = [p for st, p in changes(repo, base) if st in ("M", "D") and matches(p, meta["test_paths"])]
    allowed = [p for p in edited if matches(p, meta.get("tests_may_change"))]
    touched = [p for p in edited if p not in allowed]
    if not touched:
        return add("G7_existing_tests_kept", True,
                   f"existing test files edited or deleted: only {allowed}, which the spec says may change"
                   if allowed else "no existing test file was edited or deleted")
    # A clean checkout of the change (no build output or bytecode left by G4), then the base's
    # versions of the touched test files on top.
    orig = os.path.join(work, "original-tests")
    rc, out = run(["git", "worktree", "add", "--quiet", "--detach", orig, "HEAD"], cwd=repo)
    if rc == 0:
        rc, out = run(["git", "checkout", "--quiet", base, "--", *touched], cwd=orig)
    if rc != 0:
        return add("G7_existing_tests_kept", False, f"could not restore {touched}: {out}")
    rc, out = project_tests(meta, orig)
    run(["git", "worktree", "remove", "--force", orig], cwd=repo)
    return add("G7_existing_tests_kept", rc == 0,
               (f"the original versions of {touched} still pass\n" if rc == 0 else
                f"the original versions of {touched} FAIL against the change: an existing test was "
                "weakened or removed; keep it passing, or list it in the spec under "
                "'## Tests that may change'\n") + out)


def hidden_summary(rc, out):
    """What an item run's G5 may record: the exit code and the size and hash of the output,
    never the output itself. Test runners print failing assertions and source lines, and grade
    evidence is kept and may be shared, so the hidden tests' contents must not reach it (C-14)."""
    import hashlib
    digest = hashlib.sha256(out.encode()).hexdigest()
    return f"exit={rc} output_lines={len(out.splitlines())} output_sha256={digest} (output withheld: hidden tests)"


def visible_and_hidden(meta, grading, repo, add, work=None, base=None):
    rc, out = project_tests(meta, repo)
    if add("G4_visible_tests", rc == 0, out):
        if meta.get("test_paths") and not existing_tests_kept(meta, repo, work, base, add):
            return
        if earlier_slices(meta) and not earlier_kept(meta, grading, repo, add):
            return
        if candidate(meta):  # 057: the item's hidden tests are never read for a candidate
            return
        ok, why = overlay(grading, repo)
        if not ok:
            add("G5_hidden_tests", False, why)
            return
        rc, out = project_tests(meta, repo)
        add("G5_hidden_tests", rc == 0, hidden_summary(rc, out))


def by_id(results, cid):
    return next((r["result"] for r in results if r["id"] == cid), None)


def baseline(meta, inp, grading, work, repo):
    """Before any attempt: on the base revision the project's tests must pass and the hidden
    tests must fail, or the hidden tests can't tell a correct change from no change (FR-007)."""
    results = []

    def add(cid, result, detail=""):
        results.append({"id": cid, "result": result, "detail": str(detail)[-4000:]})
        return result == "pass"

    rc1, o1 = run(["git", "clone", "--quiet", os.path.join(inp, "base.bundle"), repo])
    rc2, o2 = (run(["git", "checkout", "--quiet", meta["base_revision"]], cwd=repo) if rc1 == 0 else (1, ""))
    if add("G1_bundle_applies", "pass" if rc2 == 0 else "fail", " | ".join(x for x in (o1, o2) if x)[:2000] or "base checked out"):
        add("G2_allowed_paths", "skipped", "baseline: no change")
        add("G3_tasks_checked", "skipped", "baseline: no change")
        started = time.monotonic()
        rc, out = project_tests(meta, repo)
        test_seconds = max(1, round(time.monotonic() - started))  # 033 R7: one run of the test command
        dependency = bool(meta.get("dependency"))  # 029: the base carries the approved manifest change
        if dependency:
            out = "with the approved manifest change: " + out
        earlier_ok = True
        if add("G4_visible_tests", "pass" if rc == 0 else "fail", out) and earlier_slices(meta):
            # 026: a merged slice's hidden tests must still pass on this slice's base.
            earlier_ok = earlier_kept(meta, grading, repo, add, result=lambda r: r)
        if dependency and rc in NO_TEST_RESULT:
            # A timeout or a command that couldn't start isn't a test failure, so it shows no work.
            add("G5_hidden_tests", "fail", f"not measured: the test command {NO_TEST_RESULT[rc]} (exit {rc}); "
                "that isn't a test result, so it doesn't show there is work. Check the target's test command and limits")
        elif dependency and by_id(results, "G4_visible_tests") == "fail":
            # 029: the failing visible tests are the work, and they prove there is some. The hidden
            # tests run inside the same suite, so their result can't be told apart here.
            add("G5_hidden_tests", "skipped", "not measured: the visible tests fail with the approved manifest change, "
                "so a run of the whole suite can't tell the hidden tests apart (the failing visible tests are the signal)")
        elif candidate(meta) and by_id(results, "G4_visible_tests") == "pass" and earlier_ok:
            add("G5_hidden_tests", "skipped", CANDIDATE_G5)  # 057: never read
        elif by_id(results, "G4_visible_tests") == "pass" and earlier_ok:
            ok, why = overlay(grading, repo)
            if not ok:
                add("G5_hidden_tests", "fail", why)
            else:
                rc, out = project_tests(meta, repo, AUTHOR_OUTPUT_LIMIT if meta.get("author_check") else 3000)
                if meta.get("author_check"):
                    AUTHOR_OUTPUT.append(out)
                # Here a pass means the hidden tests FAILED on the base, as they must.
                add("G5_hidden_tests", "pass" if rc != 0 else "fail",
                    ("hidden tests fail on the base revision (expected)\n" if rc != 0 else
                     "hidden tests PASS on the base revision: they carry no signal\n") + hidden_summary(rc, out))
    done = {r["id"] for r in results}
    for cid in CHECKS + (SLICE_CHECKS if earlier_slices(meta) else []):
        if cid not in done:
            results.append({"id": cid, "result": "skipped", "detail": "earlier check failed"})
    by = {r["id"]: r["result"] for r in results}
    # The base must show there is work: the hidden tests fail on it. 029: for a dependency item,
    # visible tests that fail with the approved change show it too (then G5 isn't measured).
    signal = (by["G4_visible_tests"] == "pass" and by["G5_hidden_tests"] == "pass") or \
        (bool(meta.get("dependency")) and by["G4_visible_tests"] == "fail" and by["G5_hidden_tests"] == "skipped") or \
        (candidate(meta) and by["G4_visible_tests"] == "pass")  # 057: the base's own tests pass
    passed = by["G1_bundle_applies"] == "pass" and signal and by.get("G8_earlier_slices_kept", "pass") == "pass"
    failure = "EARLIER_SLICE_BROKEN_ON_BASE" if by.get("G8_earlier_slices_kept") == "fail" else None
    report = {"version": 1, "run_id": meta["run_id"], "task": meta["task"], "attempt": int(meta["attempt"]),
              "mode": "baseline", "result": "pass" if passed else "fail", "failure": failure,
              "grader_image": os.environ.get("GRADER_IMAGE", "unknown"), "checks": results}
    if "test_seconds" in locals():
        report["test_seconds"] = test_seconds
    return report


# 041: the reference check (specs/041-proven-hidden-tests, research R1-R3, contracts/commands.md).
REFERENCE_CHECKS = ["R1_reference_applies", "R2_reference_suite_passes", "R3_hidden_files"]
MAP_FILE = ".acceptance-map.json"  # the author's coverage map (018), never a test


def hidden_files(grading, meta):
    """(test files, helper files) of the overlay, as paths relative to the project root. With
    test_paths, only matching files are tests; the rest (fixtures, helpers) go in with every run."""
    src = os.path.join(grading, "overlay")
    allf = []
    for root, _, names in os.walk(src):
        for n in names:
            rel = os.path.relpath(os.path.join(root, n), src)
            if rel != MAP_FILE:
                allf.append(rel)
    allf.sort()
    globs = meta.get("test_paths") or []
    tests = [p for p in allf if not globs or matches(p, globs)]
    return tests, [p for p in allf if p not in tests]


def clean_tree(tree):
    """Back to the tree's commit: tracked files restored, untracked (not ignored) files removed, so
    each run sees only the files it overlays; ignored dependency folders stay."""
    run(["git", "checkout", "--quiet", "--", "."], cwd=tree)
    run(["git", "clean", "-fdq"], cwd=tree)


def run_with(meta, grading, tree, test, helpers, limit):
    """Overlay one hidden test file (and the helpers), run the focused or full test command once."""
    import shlex
    clean_tree(tree)
    src = os.path.join(grading, "overlay")
    for rel in [*helpers, test]:
        dst = os.path.join(tree, rel)
        os.makedirs(os.path.dirname(dst), exist_ok=True)
        shutil.copy(os.path.join(src, rel), dst)
    focused = meta.get("hidden_test_command") or ""
    cmd = focused.replace("{files}", shlex.quote(test)) if focused else meta["test_command"]
    rc, out = run(["sh", "-c", cmd], cwd=tree, timeout=int(meta.get("command_timeout_s") or 180), limit=limit)
    clean_tree(tree)
    return rc, out


def outcome(rc):
    """A timeout, or a command that couldn't start, is no test result: it neither shows that a test
    fails on the base nor that it fails on the reference."""
    return "no_result" if rc in NO_TEST_RESULT else ("pass" if rc == 0 else "fail")


def file_verdict(base, refs):
    if "no_result" in (base, *refs):
        return "not_measured"
    if base == "pass":
        return "passes_on_base"
    if all(r == "pass" for r in refs):
        return "proven"
    if any(r == "pass" for r in refs):
        return "flaky"
    return "fails_on_reference"


def reference(meta, inp, grading, work, repo):
    """041 FR-008..FR-013: on the base (with an approved manifest change, 029, already in the base
    snapshot) apply the reference patch; the project's tests must pass with it; then each hidden
    test file on its own must fail on the base and pass on the reference in every one of `repeats`
    runs. Per-file verdicts go in grade.json; the hidden tests' output only to hidden_output.txt
    (author_check), never to grade.json (C-14)."""
    results, files = [], []
    show = bool(meta.get("author_check"))
    limit = AUTHOR_OUTPUT_LIMIT if show else 3000
    repeats = max(2, int(meta.get("repeats") or 3))
    failure = None

    def add(cid, result, detail=""):
        results.append({"id": cid, "result": result, "detail": str(detail)[-4000:]})
        return result == "pass"

    patch = os.path.join(grading, "reference.patch")
    rc1, o1 = run(["git", "clone", "--quiet", os.path.join(inp, "base.bundle"), repo])
    rc2, o2 = (run(["git", "checkout", "--quiet", meta["base_revision"]], cwd=repo) if rc1 == 0 else (1, o1))
    ref = os.path.join(work, "reference-tree")
    ok, detail = False, "the base could not be checked out: " + o2[:500]
    if rc2 == 0 and not os.path.isfile(patch):
        detail = "no reference patch staged"
    elif rc2 == 0:
        rc, out = run(["git", "worktree", "add", "--quiet", "--detach", ref, meta["base_revision"]], cwd=repo)
        if rc == 0:
            rc, out = run(["git", "apply", "--index", "--whitespace=nowarn", patch], cwd=ref)
        if rc == 0:
            rc, out = run([*GIT_ID, "commit", "--quiet", "--no-verify", "-m", "reference"], cwd=ref)
        ok, detail = rc == 0, ("reference patch applied" if rc == 0 else "the reference patch does not apply to the base\n" + hidden_summary(rc, out))
        if rc != 0 and show:
            AUTHOR_OUTPUT.append(f"===== applying the reference: exit {rc} =====\n{out}\n")
    if not add("R1_reference_applies", "pass" if ok else "fail", detail):
        failure = "REFERENCE_DOESNT_APPLY"
    else:
        rc, out = project_tests(meta, ref, limit)
        clean_tree(ref)
        suite = outcome(rc)
        if suite != "pass" and show:
            AUTHOR_OUTPUT.append(f"===== the project's tests with the reference: exit {rc} =====\n{out}\n")
        if not add("R2_reference_suite_passes", "pass" if rc == 0 else "fail",
                   ("the project's tests pass with the reference change\n" if rc == 0 else
                    "the project's tests gave no result with the reference change\n" if suite == "no_result" else
                    "the project's tests FAIL with the reference change: fix the reference\n") + hidden_summary(rc, out)):
            # The output can quote the reference's source: owner's terminal only, never grade.json.
            failure = "REFERENCE_NOT_MEASURED" if suite == "no_result" else "REFERENCE_BROKEN"
        else:
            tests, helpers = hidden_files(grading, meta)
            for t in tests:
                rc, out = run_with(meta, grading, repo, t, helpers, limit)
                b = outcome(rc)
                if show:
                    AUTHOR_OUTPUT.append(f"===== {t} on the base (must fail): exit {rc} =====\n{out}\n")
                refs = []
                for i in range(repeats):
                    rc, out = run_with(meta, grading, ref, t, helpers, limit)
                    refs.append(outcome(rc))
                    if show:
                        AUTHOR_OUTPUT.append(f"===== {t} on the reference, run {i + 1}/{repeats} (must pass): exit {rc} =====\n{out}\n")
                files.append({"path": t, "base": b, "reference": refs, "verdict": file_verdict(b, refs)})
            verdicts = [f["verdict"] for f in files]
            for code, v in (("REFERENCE_NOT_MEASURED", "not_measured"), ("DRAFT_FAILS_ON_REFERENCE", "fails_on_reference"), ("DRAFT_FLAKY", "flaky"),
                            ("DRAFT_PASSES_ON_BASE", "passes_on_base")):
                if failure is None and v in verdicts:
                    failure = code
            if failure is None and not meta.get("hidden_test_command"):
                # Without a focused command a file's "fail on the base" means something only if the
                # base's own suite passes there. On a red base (a 029 bump) every file would look
                # proven, even one the test runner never collects.
                rc, _ = project_tests(meta, repo)
                clean_tree(repo)
                if rc != 0:
                    failure = "REFERENCE_NEEDS_FOCUSED_COMMAND"
                    for f in files:
                        f["verdict"] = "not_measured"
                    verdicts = [f["verdict"] for f in files]
            proven = sum(1 for v in verdicts if v == "proven")
            summary = f"{proven} of {len(files)} hidden test file(s) proven ({repeats} reference runs each)"
            if not files:
                failure, summary = "DRAFT_FAILS_ON_REFERENCE", "no hidden test files in the overlay"
            add("R3_hidden_files", "pass" if failure is None else "fail",
                summary + "".join(f"\n{f['path']}: {f['verdict']}" for f in files if f["verdict"] != "proven"))
    done = {r["id"] for r in results}
    for cid in REFERENCE_CHECKS:
        if cid not in done:
            results.append({"id": cid, "result": "skipped", "detail": "earlier check failed"})
    return {"version": 1, "run_id": meta["run_id"], "task": meta["task"], "attempt": int(meta["attempt"]),
            "mode": "reference", "result": "pass" if failure is None else "fail", "failure": failure,
            "repeats": repeats, "files": files,
            "grader_image": os.environ.get("GRADER_IMAGE", "unknown"), "checks": results}


GIT_ID = ["git", "-c", "user.name=chalkeus-grader", "-c", "user.email=grader@chalkeus.invalid"]


def main() -> int:
    sys.path.insert(0, "/usr/local/lib/pilot")
    import frame  # noqa: E402
    meta = json.load(open("/in/meta.json"))
    try:
        report = grade(meta)
    except Exception as e:  # noqa: BLE001 - any grader crash is a fail
        report = {"version": 1, "run_id": meta.get("run_id"), "task": meta.get("task"),
                  "attempt": int(meta.get("attempt", 1)), "result": "fail", "failure": "grader_error",
                  "grader_image": os.environ.get("GRADER_IMAGE", "unknown"),
                  "checks": [{"id": c, "result": "skipped", "detail": f"grader crashed: {e}"[:400]} for c in CHECKS]}
    tmp = tempfile.mkdtemp()
    out = os.path.join(tmp, "grade.json")
    with open(out, "w") as f:
        json.dump(report, f)
    files = [f"grade.json={out}"]
    if meta.get("author_check") and AUTHOR_OUTPUT:
        hidden = os.path.join(tmp, "hidden_output.txt")
        with open(hidden, "w") as f:
            # The reference mode collects one block per file and run; the baseline one output.
            f.write("".join(AUTHOR_OUTPUT) if report.get("mode") == "reference" else AUTHOR_OUTPUT[-1])
        files.append(f"hidden_output.txt={hidden}")
    frame.main(["emit", *files])
    return 0


if __name__ == "__main__":
    sys.exit(main())
