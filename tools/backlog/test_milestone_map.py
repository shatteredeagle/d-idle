import contextlib
import io
import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import milestone_fill  # noqa: E402
import milestone_map as mm  # noqa: E402
from msfixture import card, repo  # noqa: E402

FM = "---\nid: TASK-1\ntitle: 'a: b'\nlabels:\n  - bot\ndependencies: []\npriority: medium\n---\nbody\n"


class T(unittest.TestCase):
    def test_initiatives_by_card_id(self):
        for cid, want in (("tabshop", "Vault tabs"), ("loadoutwire", "Combat loadout"), ("wordsexec", "Combat loadout"),
                          ("itemgen-rare", "Item generator fidelity"), ("forkrebase3", "Fork and upstream sync"),
                          ("warpgrad", "Dark ledger closeout"), ("boardfix2", "Backlog and merge tooling"),
                          ("legitcore", "Legit hero generator and test heroes"), ("imgroll3", "Sandboxes and autodeploy"),
                          ("dark-loot.vaultTabs", "Dark ledger")):
            self.assertEqual(mm.classify(cid, cid + ": x", ["bot", "feature"]), want, cid)

    def test_areas_and_fallbacks(self):
        self.assertEqual(mm.classify("toolstrade12", "toolstrade12: x", ["bot", "bug"]), "Proving Ground and lab")
        self.assertEqual(mm.classify("zzz", "zzz: answer CodeRabbit", ["d2d", "chore"]), "Upstream PRs (decomp)")
        self.assertEqual(mm.classify("zzz", "zzz: x", ["d2d", "upstream-pr"]), "Upstream PRs (decomp)")
        self.assertEqual(mm.classify("zzz", "zzz: the Cain chunk parks", ["bot", "bug"]), "Quests and navigation")
        self.assertEqual(mm.classify("zzz", "zzz: x", ["watch", "bug"]), "Watch screen and UI")
        self.assertEqual(mm.classify("zzz", "zzz: x", ["container", "chore", "tester"]), "Friends build")
        self.assertEqual(mm.classify("zzz", "zzz: x", []), mm.UNASSIGNED)

    def test_for_branch(self):
        self.assertEqual(mm.for_branch("agent/cardsync3"), "Backlog and merge tooling")
        self.assertEqual(mm.for_branch("agent/tabui"), "Vault tabs")
        self.assertIsNone(mm.for_branch("agent/somethingnew"))
        self.assertIsNone(mm.for_branch("main"))

    def test_set_milestone_adds_one_line_before_dependencies(self):
        out = mm.set_milestone(FM, "m-5")
        self.assertEqual(out, FM.replace("dependencies:", "milestone: m-5\ndependencies:"))
        self.assertEqual(mm.set_milestone(out, "m-9"), out)
        self.assertIn("x: 1\nmilestone: m-2\n---", mm.set_milestone("---\nx: 1\n---\n", "m-2"))

    def test_fill_writes_only_empty_cards(self):
        d = repo(self, cards=[(1, card(1, "tabshop: x")), (2, card(2, "uifix: x", labels=("watch", "bug"))),
                              (3, card(3, "keep: x", milestone="m-0")), (4, card(4, "orphan: x", labels=()))])
        before3 = (d / "backlog/tasks/task-3 - c.md").read_text()
        with contextlib.redirect_stdout(io.StringIO()) as out:
            milestone_fill.main(["--write", "--tasks", str(d / "backlog" / "tasks")])
        self.assertIn("TASK-4 orphan -> unassigned", out.getvalue())
        self.assertIn("milestone: m-5\n", (d / "backlog/tasks/task-1 - c.md").read_text())
        self.assertIn("milestone: m-19\n", (d / "backlog/tasks/task-2 - c.md").read_text())
        self.assertEqual((d / "backlog/tasks/task-3 - c.md").read_text(), before3)
        self.assertNotIn("milestone:", (d / "backlog/tasks/task-4 - c.md").read_text())

    def test_every_mapped_name_has_a_milestone_file(self):
        root = Path(__file__).resolve().parents[2]
        titles = set(mm.load_milestones(root / "backlog" / "milestones").values())
        names = {n for n, _ in mm.INITIATIVES} | {n for n, _, _ in mm.AREAS} | {n for _, n in mm.TRACK_FALLBACK}
        names |= set(mm.COMPONENT_FALLBACK.values()) | set(mm.KIND_FALLBACK.values())
        self.assertEqual(sorted(names - titles), [])


if __name__ == "__main__":
    unittest.main()
