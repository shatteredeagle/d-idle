import contextlib
import io
import json
import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import milestones  # noqa: E402
from msfixture import card, repo, row  # noqa: E402


def fixture(test):
    cards = [
        (1, card(1, "tabstore: x", milestone="m-5", created="2026-11-28")),
        (2, card(2, "tabui: x", status="In Progress", milestone="m-5", boxes=("[x] a", "[ ] b"), created="2026-11-29")),
        (3, card(3, "tabshop: x", status="Proposed", milestone="m-5", boxes=("[ ] a",))),
        (4, card(4, "tabapi: x", status="To Do", milestone="m-5", extra="", boxes=("[ ] a", "[ ] b"))),
        (5, card(5, "g2: x", milestone="m-0", created="2026-11-07")),
        (6, card(6, "nomile: x")),
    ]
    rows = [row("loot.b", "enabled", review_by="2026-12-09"), row("loot.a", "dark", review_by="2026-12-01", crit="a | b"),
            row("bot.gone", "retired"), row("town.c", "by_design", review_by="2026-12-20")]
    return repo(test, cards=cards, rows=rows)


class T(unittest.TestCase):
    def test_summary_counts_and_next(self):
        d = fixture(self)
        ms = {m["id"]: m for m in milestones.summary(d)}
        v = ms["m-5"]
        self.assertEqual((v["total"], v["done"], v["in_progress"], v["todo"], v["percent"]), (4, 1, 1, 2, 25))
        self.assertEqual(v["open_boxes"], 4)
        self.assertEqual(v["newest"], "2026-11-29")
        self.assertEqual(v["next"], ["TASK-2 tabui", "TASK-4 tabapi", "TASK-3 tabshop"])
        self.assertEqual(ms["(none)"]["total"], 1)
        self.assertEqual(ms["m-10"]["total"], 0)
        order = [m["id"] for m in milestones.summary(d)]
        self.assertLess(order.index("m-5"), order.index("m-0"))  # m-0 is all Done: listed after the active ones

    def test_queued_and_verify_are_counted_not_done(self):
        d = repo(self, cards=[(1, card(1, "a: x", milestone="m-5")), (2, card(2, "b: x", status="Queued", milestone="m-5")),
                              (3, card(3, "c: x", status="Verify", milestone="m-5")), (4, card(4, "d: x", status="Verify", milestone="m-5"))], rows=[])
        v = {m["id"]: m for m in milestones.summary(d)}["m-5"]
        self.assertEqual((v["total"], v["done"], v["queued"], v["verify"], v["percent"]), (4, 1, 1, 2, 25))
        self.assertEqual(v["next"], ["TASK-2 b"])
        self.assertIn("1 queued, 2 to verify", milestones.board_header(d)[0])
        self.assertIn("| 1 | 2 |", milestones.markdown(milestones.summary(d), []))

    def test_dark_cards_are_counted_separately(self):
        d = repo(self, cards=[(1, card(1, "a: x", status="In Progress", milestone="m-5")), (2, card(2, "b: x", status="Dark", milestone="m-5")),
                              (3, card(3, "c: x", status="Dark", milestone="m-5"))], rows=[])
        v = {m["id"]: m for m in milestones.summary(d)}["m-5"]
        self.assertEqual((v["in_progress"], v["dark"], v["done"]), (1, 2, 0))
        self.assertIn("1 in progress, 0 queued, 0 to verify, 2 dark", milestones.board_header(d)[0])
        self.assertIn("| Dark |", milestones.markdown(milestones.summary(d), []))

    def test_dark_now_sorted_by_review_by(self):
        d = fixture(self)
        self.assertEqual([r["name"] for r in milestones.dark_now(d)], ["loot.a", "loot.b", "town.c"])

    def test_outputs(self):
        d = fixture(self)
        for args, want in (([], "DARK NOW"), (["--json"], '"dark_now"'), (["--md"], "## Dark now")):
            with contextlib.redirect_stdout(io.StringIO()) as out:
                self.assertEqual(milestones.main(args + ["--root", str(d)]), 0)
            self.assertIn(want, out.getvalue())
        with contextlib.redirect_stdout(io.StringIO()) as out:
            milestones.main(["--json", "--root", str(d)])
        self.assertEqual(json.loads(out.getvalue())["dark_now"][0]["name"], "loot.a")
        with contextlib.redirect_stdout(io.StringIO()) as out:
            milestones.main(["--root", str(d)])
        self.assertNotIn("Gate 2 pass", out.getvalue())  # finished: hidden without --all
        self.assertIn("a \\| b", milestones.markdown(milestones.summary(d), milestones.dark_now(d)))

    def test_board_helpers(self):
        d = fixture(self)
        self.assertEqual(milestones.in_progress_by_milestone(d), {"Vault tabs": ["TASK-2 tabui"]})
        head = milestones.board_header(d)
        self.assertTrue(any(h.startswith("m-5 Vault tabs: 1/4 done (25%)") for h in head), head)
        self.assertFalse(any("Gate 2 pass" in h for h in head))

    def test_write_and_check(self):
        d = fixture(self)
        with contextlib.redirect_stdout(io.StringIO()):
            self.assertEqual(milestones.main(["--check", "--root", str(d)]), 1)
            self.assertEqual(milestones.main(["--write", "--root", str(d)]), 0)
            self.assertEqual(milestones.main(["--check", "--root", str(d)]), 0)
        first = (d / milestones.DOC).read_text()
        self.assertFalse(milestones.write(d))  # byte-stable
        self.assertEqual((d / milestones.DOC).read_text(), first)
        self.assertTrue(first.startswith("# Milestones\n\n> status: GENERATED"))


if __name__ == "__main__":
    unittest.main()
