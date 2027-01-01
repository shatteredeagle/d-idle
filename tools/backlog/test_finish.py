import contextlib
import io
import sys
import tempfile
import unittest
from pathlib import Path
from types import SimpleNamespace

sys.path.insert(0, str(Path(__file__).resolve().parent))
import cardstate  # noqa: E402
import check  # noqa: E402
import finish  # noqa: E402
import new_task  # noqa: E402
new_task.scheme.SERVES_FROM = "9999-12-31"  # these tests do not pass --serves

BRANCH = "agent/wk"


def fake_cli(path):
    """Stands in for `backlog task create`: writes the file the CLI would, with the --ac boxes."""
    def run(cmd, **kw):
        if cmd[0] != "backlog":
            return SimpleNamespace(returncode=0, stdout="", stderr="")
        acs = [cmd[i + 1] for i, x in enumerate(cmd) if x == "--ac"]
        body = "\n".join(f"- [ ] #{k} {t}" for k, t in enumerate(acs, 1))
        path.write_text("---\nid: TASK-9\ntitle: 'wk: thing'\nstatus: Proposed\nassignee:\n  - credit-runner\ncreated_date: '2026-12-21 10:00'\n"
                        "labels:\n  - ops\n  - chore\ndependencies: []\npriority: medium\nordinal: 9000\n---\n\n## Description\n\n"
                        "<!-- SECTION:DESCRIPTION:BEGIN -->\nWhy: x.\n<!-- SECTION:DESCRIPTION:END -->\n\n## Acceptance Criteria\n"
                        f"<!-- AC:BEGIN -->\n{body}\n<!-- AC:END -->\n")
        return SimpleNamespace(returncode=0, stdout=f"File: {path}\n", stderr="")
    return run


def make(d, worker=True, acs=("do the thing", "test it")):
    f = Path(d) / "task-9 - wk-thing.md"
    argv = ["wk: thing", "--card", "wk", "--owns", "tools/x", "--component", "ops", "--kind", "chore", "--branch", BRANCH]
    for a in acs:
        argv += ["--ac", a]
    if not worker:
        argv += ["--no-milestone", "test"]
    if worker:
        argv += ["--worker", "--verify-by", "unit-only", "--live", "the next 5 queue adds log no failure"]
    ms = Path(d) / "ms"
    ms.mkdir(exist_ok=True)
    with contextlib.redirect_stdout(io.StringIO()):
        rc = new_task.main(argv, run=fake_cli(f), tasks_dir=d, milestones_dir=ms, alloc=lambda _r: 0)
    return f, rc


class T(unittest.TestCase):
    def test_worker_card_passes_check_and_cardstate_after_finish(self):
        with tempfile.TemporaryDirectory() as d:
            f, rc = make(d)
            self.assertEqual(rc, 0)
            txt = f.read_text()
            for want in ("branch: agent/wk\n", "verify: live\n", "partial: true\n", "live_check: ", 'result: "not started: card only"',
                         "no_milestone: ", "- [ ] #3 Live check: the next 5 queue adds log no failure (live check)"):
                self.assertIn(want, txt)
            self.assertEqual(check.check(d), [])
            self.assertEqual(cardstate.problems(f, check.parse(f)), [])  # "not started" card with partial: is ready too
            out = io.StringIO()
            with contextlib.redirect_stdout(out):
                rc = finish.main(["9", "--result", "Done offline: tool and tests; not verified live.", "--evidence", "python3 -I tools/backlog/test_finish.py: ok",
                                  "--all-met", "--repo", _repo(d)])
            self.assertEqual(rc, 0, out.getvalue())
            self.assertIn("cardstate strict ok", out.getvalue())
            txt = f.read_text()
            self.assertIn("- [x] #1 do the thing", txt)
            self.assertIn("- [x] #2 test it", txt)
            self.assertIn("- [ ] #3 Live check", txt)  # never ticked
            self.assertIn("live_check:", txt)
            self.assertNotIn("partial", txt)
            self.assertIn("verified: offline\n", txt)
            fm = check.parse(f)
            self.assertEqual(cardstate.problems(f, fm), [])
            self.assertEqual(check.check(d), [])

    def test_split_cards_share_the_work_branch(self):
        # two cards of one branch, both created on a lane base: finish rewrites each to the branch the worker is on
        with tempfile.TemporaryDirectory() as d:
            f, rc = make(d)
            self.assertEqual(rc, 0)
            f.write_text(f.read_text().replace("branch: agent/wk\n", "branch: agent/lane-ops-base\n"))
            f2 = Path(d) / "task-10 - wk2.md"
            f2.write_text(f.read_text().replace("TASK-9", "TASK-10").replace("card: wk", "card: wk2").replace("branch: agent/lane-ops-base\n", ""))
            for n in ("9", "10"):
                with contextlib.redirect_stdout(io.StringIO()), contextlib.redirect_stderr(io.StringIO()) as err:
                    saved, finish.current_branch = finish.current_branch, lambda _r: "agent/wk"
                    try:
                        rc = finish.main([n, "--result", "Done offline; not verified live.", "--evidence", "tests: ok", "--all-met", "--repo", _repo(d)])
                    finally:
                        finish.current_branch = saved
                self.assertEqual(rc, 0)
            self.assertIn("branch: agent/wk\n", f.read_text())
            self.assertIn("branch: agent/wk\n", f2.read_text())
            self.assertEqual(new_task.siblings(d, "agent/wk"), ["TASK-10", "TASK-9"])

    def test_rewrite_branch_only_when_not_a_work_branch(self):
        t = "---\nid: TASK-1\nbranch: agent/x\n---\nbody\n"
        self.assertEqual(finish.rewrite_branch(t, "agent/y"), (t, None))
        self.assertEqual(finish.rewrite_branch(t.replace("agent/x", "worktree-agent-a1"), "agent/y")[0], t.replace("agent/x", "agent/y"))
        self.assertEqual(finish.rewrite_branch(t.replace("branch: agent/x\n", ""), "agent/y")[0], t.replace("branch: agent/x", "branch: agent/y"))
        self.assertEqual(finish.rewrite_branch(t.replace("agent/x", "agent/lane-ops-base"), "agent/lane-ops-base")[1], None)
        self.assertEqual(finish.rewrite_branch(t.replace("agent/x", "agent/lane-ops-base"), "main")[1], None)

    def test_refuses_all_ticked_card_without_live_box(self):
        with tempfile.TemporaryDirectory() as d:
            f, _ = make(d, worker=False)
            before = f.read_text()
            err = io.StringIO()
            with contextlib.redirect_stderr(err):
                rc = finish.main(["9", "--result", "r", "--evidence", "e", "--repo", _repo(d)])
            self.assertEqual(rc, 2)
            self.assertIn("verify_all_ticked", err.getvalue())
            self.assertEqual(f.read_text(), before)

    def test_never_ticks_the_live_box(self):
        with tempfile.TemporaryDirectory() as d:
            f, _ = make(d)
            with contextlib.redirect_stdout(io.StringIO()):
                finish.main(["9", "--result", "r", "--evidence", "e", "--repo", _repo(d)])
            self.assertIn("- [ ] #3 Live check", f.read_text())
            self.assertEqual(f.read_text().count("[x]"), 2)
            # a card whose only open box is the live one: nothing to tick is fine, the live box stays open
            f2, _ = make(d, acs=())
            with contextlib.redirect_stdout(io.StringIO()):
                rc = finish.main(["9", "--result", "r", "--evidence", "e", "--repo", _repo(d)])
            self.assertEqual(f2.read_text().count("[x]"), 0)
            self.assertIn("- [ ] #1 Live check", f2.read_text())
            self.assertEqual(rc, 0)  # partial: true stays (no --all-met), the live box stays open

    def test_all_met_refused_with_open_non_live_box(self):
        with tempfile.TemporaryDirectory() as d:
            f, _ = make(d)
            err = io.StringIO()
            with contextlib.redirect_stderr(err):
                rc = finish.main(["9", "--result", "r", "--evidence", "e", "--all-met", "--tick", "1", "--repo", _repo(d)])
            self.assertEqual(rc, 2)
            self.assertIn("partial: true", f.read_text())

    def test_without_worker_the_card_is_unchanged(self):
        with tempfile.TemporaryDirectory() as d:
            f, rc = make(d, worker=False)
            self.assertEqual(rc, 0)
            txt = f.read_text()
            for absent in ("partial", "live_check", "verify:", "result:", "Live check"):
                self.assertNotIn(absent, txt)
            self.assertIn("verified: U\n", txt)
            self.assertEqual(new_task.render_keys("c", ["a"], [], []), 'card: "c"\nverified: U\nowns:\n  - "a"\nexclusive: []\ncontracts: []')

    def test_worker_needs_live_text(self):
        with self.assertRaises(SystemExit), contextlib.redirect_stderr(io.StringIO()):
            new_task.main(["t", "--card", "c", "--owns", "a", "--component", "bot", "--kind", "bug", "--worker"])


def _repo(d):
    """finish.py wants <repo>/backlog/tasks; the temp dir is the tasks dir, so link it."""
    root = Path(d) / "repo"
    (root / "backlog").mkdir(parents=True, exist_ok=True)
    link = root / "backlog" / "tasks"
    if not link.exists():
        link.symlink_to(d)
    return str(root)


if __name__ == "__main__":
    unittest.main()
