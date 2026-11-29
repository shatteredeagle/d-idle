import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import check  # noqa: E402
import darkcards  # noqa: E402
from msfixture import card, repo, row  # noqa: E402

NOW = "2026-11-29T00:00:00Z"


def mirror(d, knob):
    for f in (d / "backlog" / "tasks").glob("task-*.md"):
        fm = check.parse(f)
        if fm.get("card") == "dark-" + knob:
            return f, fm
    return None, None


class T(unittest.TestCase):
    def test_creates_one_card_per_open_row(self):
        d = repo(self, cards=[(7, card(7, "a: x", milestone="m-0"))],
                 rows=[row("loot.x", "dark"), row("bot.y", "enabled"), row("town.z", "by_design", owner="owner"),
                       row("bot.old", "default-on"), row("watch.w", "enabled")])
        lines = darkcards.sync(d, now=NOW)
        self.assertEqual(len(lines), 4, lines)
        f, fm = mirror(d, "loot.x")
        self.assertEqual(f.name, "task-9 - dark-loot.x-ledger-mirror.md")  # next free id, rows in name order (bot.y is 8)
        self.assertEqual((fm["status"], fm["milestone"]), ("In Progress", "m-13"))
        self.assertEqual(fm["_lists"]["labels"], ["bot", "feature", "dark"])
        _, fm = mirror(d, "town.z")
        self.assertEqual(fm["status"], "Deferred")
        self.assertEqual(fm["_lists"]["labels"], ["bot", "feature", "dark", "by-design"])
        self.assertEqual(fm["_lists"]["assignee"], ["user"])
        self.assertEqual(mirror(d, "watch.w")[1]["_lists"]["labels"][0], "watch")
        self.assertIsNone(mirror(d, "bot.old")[0])
        self.assertEqual(check.check(d / "backlog" / "tasks", d / "data" / "darklaunch"), [])
        self.assertEqual(darkcards.sync(d, now=NOW), [])  # idempotent

    def test_graduation_closes_the_card_and_drops_the_label(self):
        d = repo(self, rows=[row("bot.y", "enabled")])
        darkcards.sync(d, now=NOW)
        (d / "data/darklaunch/bot.y.json").write_text((d / "data/darklaunch/bot.y.json").read_text().replace('"enabled"', '"default-on"'))
        self.assertEqual(darkcards.sync(d, now=NOW), ["update TASK-1 dark-bot.y -> Done (default-on)"])
        f, fm = mirror(d, "bot.y")
        self.assertEqual(fm["status"], "Done")
        self.assertNotIn("dark", fm["_lists"]["labels"])
        self.assertIn("- [x] #1", f.read_text())
        self.assertIn("default-on", fm["result"])
        self.assertEqual(check.yaml_findings(check.front_matter(f)), [])

    def test_ship_dark_card_carries_the_label_while_open(self):
        extra = 'ship: dark\nknob:\n  - "bot.y"\n'
        d = repo(self, cards=[(1, card(1, "feat: x", status="In Progress", milestone="m-21", extra=extra))], rows=[row("bot.y", "dark")])
        darkcards.sync(d, now=NOW)
        self.assertIn("dark", check.parse(d / "backlog/tasks/task-1 - c.md")["_lists"]["labels"])

    def test_dry_run_writes_nothing(self):
        d = repo(self, rows=[row("bot.y", "dark")])
        self.assertEqual(len(darkcards.sync(d, write=False, now=NOW)), 1)
        self.assertEqual(list((d / "backlog" / "tasks").glob("*.md")), [])


if __name__ == "__main__":
    unittest.main()
