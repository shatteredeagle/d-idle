#!/usr/bin/env python3
"""status.merges() prints fixed 10-char hashes whatever core.abbrev says. Run: python3 -I tools/backlog/test_status_abbrev.py"""
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import status  # noqa: E402

G = ["git", "-c", "user.name=t", "-c", "user.email=t@t"]


def git(d, *a):
    subprocess.run(G + ["-C", d] + list(a), check=True, capture_output=True)


class T(unittest.TestCase):
    def test_fixed_length(self):
        for ab in ("7", "9", "12"):
            with tempfile.TemporaryDirectory() as d:
                git(d, "init", "-q", "-b", "main")
                git(d, "config", "core.abbrev", ab)
                git(d, "commit", "-q", "--allow-empty", "-m", "base")
                for i in range(3):
                    git(d, "checkout", "-q", "-b", "agent/x%d" % i)
                    git(d, "commit", "-q", "--allow-empty", "-m", "w%d" % i)
                    git(d, "checkout", "-q", "main")
                    git(d, "merge", "-q", "--no-ff", "-m", "Merge agent/x%d" % i, "agent/x%d" % i)
                old, status.ROOT = status.ROOT, d
                try:
                    ms = status.merges(5)
                finally:
                    status.ROOT = old
                self.assertEqual(len(ms), 3)
                for m in ms:
                    self.assertEqual(len(m["hash"]), 10, ab)


if __name__ == "__main__":
    unittest.main()
