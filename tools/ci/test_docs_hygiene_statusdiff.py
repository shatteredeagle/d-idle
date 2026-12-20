#!/usr/bin/env python3
"""Test: a stale STATUS block FAIL shows a diff and the python version. Run: python3 -I tools/ci/test_docs_hygiene_statusdiff.py"""
import os
import sys
import tempfile
import unittest

sys.dont_write_bytecode = True
HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
import docs_hygiene  # noqa: E402

GEN = "#!/usr/bin/env python3\nprint('<!-- statusgen:begin x -->\\nline A\\n<!-- statusgen:end -->')\n"


class T(unittest.TestCase):
    def run_check(self, committed_line):
        with tempfile.TemporaryDirectory() as root:
            os.makedirs(os.path.join(root, "tools/backlog"))
            os.makedirs(os.path.join(root, "docs/plan"))
            with open(os.path.join(root, "tools/backlog/status.py"), "w") as f:
                f.write(GEN)
            with open(os.path.join(root, "docs/plan/STATUS.md"), "w") as f:
                f.write("# s\n<!-- statusgen:begin x -->\n%s\n<!-- statusgen:end -->\n" % committed_line)
            fails = []
            docs_hygiene.check_generated(root, None, "yes", "main", fails, False)
            return fails

    def test_stale_shows_diff_and_version(self):
        fails = self.run_check("line B")
        self.assertEqual(len(fails), 1)
        msg = fails[0][2]
        self.assertIn(sys.version.split()[0], msg)
        self.assertIn("-line B", msg)
        self.assertIn("+line A", msg)

    def test_identical_passes(self):
        self.assertEqual(self.run_check("line A"), [])


if __name__ == "__main__":
    unittest.main()
