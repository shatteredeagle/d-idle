#!/usr/bin/env python3
"""Tests for relabel_cards.py. Run: python3 -I tools/lanes/test_relabel_cards.py"""
import contextlib
import io
import os
import shutil
import subprocess
import sys
import tempfile
import unittest

sys.dont_write_bytecode = True
HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
import relabel_cards  # noqa: E402

MANI = "internal/\tbot\ninternal/combat/\thero\ninternal/env/\tcore\ninternal/env/tuning_combat.go\thero\ndocs/\tcommons\nbacklog/\tboard\ncmd/\tlab\n"


def card(status, labels, owns):
    lab = "".join("  - %s\n" % x for x in labels)
    own = "".join("  - \"%s\"\n" % x for x in owns)
    return "---\nid: TASK-1\nstatus: %s\nlabels:\n%sowns:\n%s---\n\nbody lane-bot stays\n" % (status, lab, own)


class T(unittest.TestCase):
    def setUp(self):
        self.d = tempfile.mkdtemp()
        self.addCleanup(shutil.rmtree, self.d)
        self.m = os.path.join(self.d, "lanes.tsv")
        with open(self.m, "w") as fh:
            fh.write(MANI)
        os.makedirs(os.path.join(self.d, "backlog", "tasks"))
        for f in ("internal/combat/a.go", "internal/bot/b.go", "internal/env/k.go", "internal/x/c.go"):
            os.makedirs(os.path.dirname(os.path.join(self.d, f)), exist_ok=True)
            with open(os.path.join(self.d, f), "w") as fh:
                fh.write("x")
        subprocess.run(["git", "init", "-q"], cwd=self.d, check=True)
        subprocess.run(["git", "add", "internal"], cwd=self.d, check=True)

    def put(self, name, text):
        with open(os.path.join(self.d, "backlog", "tasks", name), "w") as fh:
            fh.write(text)

    def get(self, name):
        with open(os.path.join(self.d, "backlog", "tasks", name)) as fh:
            return fh.read()

    def run_it(self, *a):
        buf = io.StringIO()
        with contextlib.redirect_stdout(buf):
            rc = relabel_cards.main(["--root", self.d, "--manifest", self.m] + list(a))
        return rc, buf.getvalue()

    def fill(self):
        self.put("task-1 - hero.md", card("To Do", ["bot", "feature", "lane-bot"], ["internal/combat/a.go", "internal/env/k.go", "docs/x.md"]))
        self.put("task-2 - mixed.md", card("To Do", ["bot", "feature", "lane-bot"], ["internal/combat/", "internal/bot/b.go"]))
        self.put("task-3 - bot.md", card("Proposed", ["bot", "feature", "lane-bot"], ["internal/bot/b.go"]))
        self.put("task-4 - done.md", card("Done", ["bot", "feature", "lane-bot"], ["internal/combat/a.go"]))
        self.put("task-5 - other.md", card("To Do", ["bot", "feature", "lane-bot"], ["cmd/x/", "internal/bot/b.go"]))
        self.put("task-6 - wide.md", card("To Do", ["bot", "feature", "lane-bot"], ["internal/"]))
        self.put("task-7 - ui.md", card("To Do", ["bot", "feature", "lane-ui"], ["internal/combat/a.go"]))
        self.put("task-8 - knob.md", card("To Do", ["bot", "feature", "lane-bot"], ["internal/env/tuning_combat.go"]))

    def test_dry_run_counts_and_writes_nothing(self):
        self.fill()
        before = {n: self.get(n) for n in os.listdir(os.path.join(self.d, "backlog", "tasks"))}
        rc, out = self.run_it()
        self.assertEqual(rc, 0)
        self.assertIn("2 would relabel", out)
        self.assertIn("1 stay, 2 mixed", out)
        self.assertIn("1 other lane", out)
        self.assertIn("MIXED task-2 - mixed.md  (bot hero)", out)
        self.assertIn("MIXED task-6 - wide.md", out)
        self.assertIn("OTHER task-5 - other.md  (bot lab)", out)
        self.assertEqual(before, {n: self.get(n) for n in before})

    def test_write_swaps_only_the_label_line(self):
        self.fill()
        rc, out = self.run_it("--write")
        self.assertEqual(rc, 0)
        self.assertIn("MOVE  task-1 - hero.md", out)
        t = self.get("task-1 - hero.md")
        self.assertEqual(t, card("To Do", ["bot", "feature", "lane-hero"], ["internal/combat/a.go", "internal/env/k.go", "docs/x.md"]))
        self.assertIn("  - lane-hero\n", self.get("task-8 - knob.md"))
        for n in ("task-2 - mixed.md", "task-3 - bot.md", "task-4 - done.md", "task-5 - other.md", "task-6 - wide.md"):
            self.assertIn("  - lane-bot\n", self.get(n), n)
        self.assertIn("  - lane-ui\n", self.get("task-7 - ui.md"))
        rc, out = self.run_it()
        self.assertIn("0 would relabel", out)


if __name__ == "__main__":
    unittest.main()
