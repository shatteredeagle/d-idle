#!/usr/bin/env python3
"""Tests for knobbudget.py. Run: python3 -I tools/ci/test_knobbudget.py"""
import os
import subprocess
import sys
import tempfile
import unittest

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import knobbudget as K  # noqa: E402


def knobs(*keys):
    return "x\n<!-- knobdump:begin -->\n| key | default |\n|---|---|\n" + "".join("| %s | 1 |\n" % k for k in keys) + "<!-- knobdump:end -->\n"


class Knobs(unittest.TestCase):
    def test_parse(self):
        self.assertEqual(K.knob_keys(knobs("a.b", "c.d")), {"a.b", "c.d"})
        self.assertEqual(K.knob_keys(None), set())

    def test_add_without_removal_fails(self):
        f = K.knob_findings(knobs("a.b"), knobs("a.b", "c.d"), "")
        self.assertEqual(len(f), 1)
        self.assertIn("adds c.d but removes only 0", f[0])

    def test_add_with_one_removal_fails(self):
        self.assertEqual(len(K.knob_findings(knobs("a.b", "a.x"), knobs("a.b", "a.y"), "")), 1)

    def test_add_with_two_removals_same_group_passes(self):
        self.assertEqual(K.knob_findings(knobs("a.b", "a.x", "a.z"), knobs("a.y"), ""), [])

    def test_removals_of_another_group_do_not_count(self):
        self.assertEqual(len(K.knob_findings(knobs("q.b", "q.x"), knobs("a.y"), "")), 1)

    def test_dead_stock_removals_do_not_count(self):
        self.assertEqual(len(K.knob_findings(knobs("a.b", "a.x"), knobs("a.y"), "", dead={"a.b", "a.x"})), 1)
        self.assertEqual(K.knob_findings(knobs("a.b", "a.x", "a.z"), knobs("a.y"), "", dead={"a.z"}), [])

    def test_pure_removal_passes(self):
        self.assertEqual(K.knob_findings(knobs("a.b", "c.d"), knobs("a.b"), ""), [])

    def test_no_report_mode(self):
        self.assertNotIn("--report", open(K.__file__).read().split("def main")[1])

    def test_dead_keys_parse(self):
        self.assertEqual(K.dead_keys("a.b # why\n\n# c\nc.d\n"), {"a.b", "c.d"})


class Rows(unittest.TestCase):
    base = {"routes": [{"name": "r", "minLevel": 7, "evidence": 1, "evidence_ref": "single incident: needs seed set"}], "gap": 3}

    def run_rows(self, base, head):
        return K.row_findings("f.json", base, head)

    def test_unchanged_passes_even_with_n1(self):
        self.assertEqual(self.run_rows(self.base, self.base), [])

    def test_seeding_evidence_is_not_a_change(self):
        old = {"routes": [{"name": "r", "minLevel": 7}], "gap": 3}
        self.assertEqual(self.run_rows(old, self.base), [])

    def test_change_with_n1_fails(self):
        head = {"routes": [{"name": "r", "minLevel": 9, "evidence": 1, "evidence_ref": "single incident: needs seed set"}], "gap": 3}
        self.assertEqual(len(self.run_rows(self.base, head)), 1)

    def test_change_with_seed_set_passes(self):
        head = {"routes": [{"name": "r", "minLevel": 9, "evidence": 5, "evidence_ref": "docs/probes/seed-x.md"}], "gap": 3}
        self.assertEqual(self.run_rows(self.base, head), [])

    def test_change_with_margin_model_passes(self):
        head = {"routes": [{"name": "r", "minLevel": 9, "evidence": 1, "evidence_ref": "margin-model: zone 5 v2"}], "gap": 3}
        self.assertEqual(self.run_rows(self.base, head), [])

    def test_new_row_without_evidence_fails_top_level_row_too(self):
        head = {"routes": self.base["routes"], "gap": 4}
        self.assertEqual(len(self.run_rows(self.base, head)), 1)

    def test_ancestor_evidence_applies(self):
        head = {"evidence": 3, "evidence_ref": "docs/x.md", "farm": [{"area": 9, "goldPerMin": 8}]}
        self.assertEqual(self.run_rows(None, head), [])


class SyntheticBranch(unittest.TestCase):
    """AC5: a branch that adds one knob fails (the check.sh line is `knobbudget.py` with no --report), on a throwaway git tree."""

    def git(self, root, *a):
        subprocess.run(["git", "-C", root, "-c", "user.name=t", "-c", "user.email=t@t", *a], check=True, capture_output=True)

    def tree(self, head_keys):
        d = tempfile.TemporaryDirectory()
        self.addCleanup(d.cleanup)
        r = d.name
        os.makedirs(os.path.join(r, "docs"))
        os.makedirs(os.path.join(r, "tools", "ci"))
        with open(os.path.join(r, "tools", "ci", "knobbudget-baseline.json"), "w") as f:
            f.write('{"governed_files": []}')
        self.git(r, "init", "-q", "-b", "main")
        with open(os.path.join(r, "docs", "knobs.md"), "w") as f:
            f.write(knobs("a.b", "a.c", "d.e"))
        self.git(r, "add", "-A")
        self.git(r, "commit", "-q", "-m", "base")
        self.git(r, "checkout", "-q", "-b", "agent/x")
        with open(os.path.join(r, "docs", "knobs.md"), "w") as f:
            f.write(knobs(*head_keys))
        self.git(r, "commit", "-q", "--allow-empty", "-am", "head")
        return r

    def test_one_added_knob_fails(self):
        r = self.tree(["a.b", "a.c", "d.e", "a.new"])
        self.assertEqual(K.main(["--root", r, "--base", "main"]), 1)

    def test_add_with_two_same_group_removals_passes(self):
        r = self.tree(["a.new", "d.e"])
        self.assertEqual(K.main(["--root", r, "--base", "main"]), 0)

    def test_no_change_passes(self):
        r = self.tree(["a.b", "a.c", "d.e"])
        self.assertEqual(K.main(["--root", r, "--base", "main"]), 0)


if __name__ == "__main__":
    unittest.main()
