#!/usr/bin/env python3
"""python3 -I tools/backlog/test_drift_report.py"""
import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import drift_report as dr  # noqa: E402


def card(d, n, labels, lane="next", status="To Do", serves="", branch="", title="x"):
    s = f"---\nid: TASK-{n}\ntitle: {title}\nstatus: {status}\nlabels:\n" + "".join(f"  - {x}\n" for x in labels)
    s += f"lane: {lane}\n" + (f"serves: {serves}\n" if serves else "") + (f"branch: agent/{branch}\n" if branch else "") + "---\n\nbody\n"
    (d / f"task-{n} - t.md").write_text(s)


class T(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        d = Path(self.tmp.name) / "backlog" / "tasks"
        d.mkdir(parents=True)
        card(d, 1, ["lane-ui"])
        card(d, 2, ["lane-bot"])
        card(d, 3, ["lane-bot"], title="player app tutorial")
        card(d, 4, ["lane-ops"])
        card(d, 5, ["lane-bot"], serves="player:vault")
        card(d, 6, ["lane-ui"], serves="evidence")
        card(d, 7, ["lane-ops"], serves="upstream")
        card(d, 8, ["lane-lab"], lane="later")
        card(d, 9, ["lane-hero"], status="Done", branch="a")
        card(d, 10, ["lane-ops"], status="Done", branch="b")
        card(d, 11, [], lane="now")
        self.dir = d

    def fm(self, n):
        return dr.parse(next(self.dir.glob(f"task-{n} - *")))

    def test_classify(self):
        want = {1: "player-facing", 2: "pilot+evidence", 3: "player-facing", 4: "infra", 5: "player-facing",
                6: "pilot+evidence", 7: "other", 11: "other"}
        for n, c in want.items():
            self.assertEqual(dr.classify(self.fm(n)), c, n)

    def test_open_split(self):
        cards = [self.fm(n) for n in range(1, 12)]
        c = dr.open_split(cards)  # 8 is later, 9/10 done
        self.assertEqual(c, {"player-facing": 3, "pilot+evidence": 2, "infra": 1, "other": 2})

    def test_weekly(self):
        cards = [self.fm(9), self.fm(10)]
        w = dr.weekly(cards, [("2026-12-21", "b"), ("2026-12-14", "a"), ("2026-12-15", "zzz")])
        self.assertEqual(w["2026-W51"]["pilot+evidence"], 1)
        self.assertEqual(w["2026-W52"]["infra"], 1)

    def test_alert(self):
        root = self.dir.parent.parent
        thr = root / "thr.json"
        thr.write_text('{"pilot_evidence_max_percent": 10}')
        out = dr.report(root, "HEAD", 4, str(thr))  # not a git repo: no merges
        self.assertTrue(any(l.startswith("ALERT:") and "NOW/NEXT" in l for l in out), out)
        thr.write_text('{"pilot_evidence_max_percent": 90}')
        self.assertFalse(any(l.startswith("ALERT:") for l in dr.report(root, "HEAD", 4, str(thr))))


if __name__ == "__main__":
    unittest.main()
