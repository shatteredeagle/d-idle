"""ledger.py status also mirrors the status word onto the Dark ledger card (tools/backlog/darkcards.py)."""
import json
import os
import shutil
import sys
import tempfile
import unittest

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
import ledger  # noqa: E402

BACKLOG_TOOLS = os.path.join(os.path.dirname(HERE), "backlog")


class T(unittest.TestCase):
    def root(self, with_tool=True):
        d = tempfile.mkdtemp()
        self.addCleanup(shutil.rmtree, d)
        for sub in ("backlog/tasks", "backlog/milestones", "data/darklaunch", "tools"):
            os.makedirs(os.path.join(d, sub))
        if with_tool:
            os.symlink(BACKLOG_TOOLS, os.path.join(d, "tools", "backlog"))
        with open(os.path.join(d, "backlog/milestones/m-13 - dark-ledger.md"), "w") as f:
            f.write('---\nid: m-13\ntitle: "Dark ledger"\n---\n')
        with open(os.path.join(d, "data/darklaunch/bot.x.json"), "w") as f:
            json.dump({"name": "bot.x", "status": "dark", "review_by": "2026-12-01", "owner": "coordinator"}, f)
        return d

    def test_status_then_sync(self):
        d = self.root()
        self.assertEqual(len(ledger.sync_cards(d)), 1)  # creates the mirror card
        ledger.set_status(os.path.join(d, "data", "darklaunch"), "default-on", ["bot.x"])
        lines = ledger.sync_cards(d)
        self.assertEqual(len(lines), 1)
        self.assertIn("-> Done (default-on)", lines[0])
        self.assertNotIn("darkcards", sys.modules)

    def test_without_backlog_tool_nothing_happens(self):
        self.assertEqual(ledger.sync_cards(self.root(with_tool=False)), [])


if __name__ == "__main__":
    unittest.main()
