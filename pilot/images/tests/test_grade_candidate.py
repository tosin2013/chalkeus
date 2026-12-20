"""grade.py candidate flag (057 T007/T008, specs/057-auto-reference research R2): a candidate
reference is graded by the project's own checks only; the item's hidden tests are never read."""
import shutil
import unittest
from pathlib import Path

from test_grade_modes import Modes, grade, write

SHOUT = "def greet(n):\n    return 'hi ' + n\n\n\ndef shout(n):\n    return n.upper() + '!'\n"


class Candidate(Modes):
    def poison(self):
        """Hidden tests that fail whatever the change: reading them would fail the candidate."""
        shutil.rmtree(self.grading / "overlay")
        write(self.grading, "overlay/tests/test_hidden.py",
              "import unittest\nclass H(unittest.TestCase):\n    def test_never(self):\n        self.fail('overlay read')\n")

    def g5(self, r):
        return next(c for c in r["checks"] if c["id"] == "G5_hidden_tests")

    def test_a_passing_candidate_passes_with_g5_skipped(self):
        self.poison()
        self.change(SHOUT)
        r = self.run_grade(self.meta(candidate=True))
        self.assertEqual(r["result"], "pass", r)
        self.assertEqual(self.g5(r)["result"], "skipped")
        self.assertEqual(self.g5(r)["detail"], grade.CANDIDATE_G5)

    def test_without_the_flag_the_same_overlay_fails(self):
        self.poison()
        self.change(SHOUT)
        self.assertEqual(self.run_grade(self.meta())["result"], "fail")

    def test_a_candidate_breaking_the_projects_tests_fails(self):
        self.change("def greet(n):\n    return 'bye'\n")
        r = self.run_grade(self.meta(candidate=True))
        self.assertEqual(r["result"], "fail")
        self.assertEqual(self.results(r)["G4_visible_tests"], "fail")
        self.assertNotEqual(self.g5(r)["detail"], grade.CANDIDATE_G5)

    def test_the_overlay_is_never_opened(self):
        self.change(SHOUT)
        shutil.rmtree(self.grading / "overlay")
        (self.grading / "overlay").write_text("not a folder: opening it as one would fail")
        self.assertEqual(self.run_grade(self.meta(candidate=True))["result"], "pass")

    def test_candidate_baseline_needs_only_the_projects_tests(self):
        self.poison()
        r = self.run_grade(self.meta(mode="baseline", candidate=True))
        self.assertEqual(r["result"], "pass", r)
        self.assertEqual(self.g5(r)["result"], "skipped")

    def test_candidate_baseline_fails_when_the_base_fails(self):
        write(self.repo, "tests/test_visible.py", "import unittest\nclass T(unittest.TestCase):\n    def test_x(self):\n        self.fail('x')\n")
        from test_grade_modes import sh
        sh(self.repo, "commit", "-qam", "broken base")
        self.base = __import__("test_grade_modes").out(self.repo, "rev-parse", "HEAD")
        sh(self.repo, "bundle", "create", "-q", str(self.inp / "base.bundle"), "main")
        r = self.run_grade(self.meta(mode="baseline", candidate=True))
        self.assertEqual(r["result"], "fail")


if __name__ == "__main__":
    unittest.main()
