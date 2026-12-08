import subprocess
import sys
import tempfile
import threading
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import taskids  # noqa: E402


def git(cwd, *a):
    subprocess.run(["git", "-c", "user.name=t", "-c", "user.email=t@t", *a], cwd=cwd, check=True, capture_output=True)


def card(root, n, slug):
    d = Path(root) / "backlog" / "tasks"
    d.mkdir(parents=True, exist_ok=True)
    (d / f"task-{n} - {slug}.md").write_text(f"---\nid: TASK-{n}\n---\n")


class T(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        t = Path(self.tmp.name)
        self.main, self.wt = t / "main", t / "wt"
        self.main.mkdir()
        git(self.main, "init", "-q", "-b", "main")
        card(self.main, 5, "alpha-x")
        git(self.main, "add", "-A")
        git(self.main, "commit", "-q", "-m", "i")
        git(self.main, "worktree", "add", "-q", "-b", "b", str(self.wt))
        card(self.wt, 9, "beta-y")  # only in the other worktree

    def tearDown(self):
        self.tmp.cleanup()

    def test_sees_other_worktree(self):
        self.assertEqual(taskids.allocate(self.main), 10)
        self.assertEqual(taskids.allocate(self.wt), 11)  # reserved ids count

    def test_race(self):
        got = []
        ts = [threading.Thread(target=lambda: got.append(taskids.allocate(self.main))) for _ in range(8)]
        [x.start() for x in ts]
        [x.join() for x in ts]
        self.assertEqual(len(set(got)), 8)

    def test_stale_reservation_skipped(self):
        (taskids.common_dir(self.main) / "didle-task-ids").mkdir()
        (taskids.common_dir(self.main) / "didle-task-ids" / "40").mkdir()
        self.assertEqual(taskids.allocate(self.wt), 41)

    def test_not_a_repo(self):
        with tempfile.TemporaryDirectory() as d:
            self.assertIsNone(taskids.allocate(d))

    def test_duplicates(self):
        self.assertEqual(taskids.duplicates(self.main), {})
        card(self.wt, 5, "gamma-z")
        self.assertEqual(taskids.duplicates(self.main), {5: ["alpha", "gamma"]})
        card(self.wt, 6, "same-a")
        card(self.main, 6, "same-a")
        self.assertNotIn(6, taskids.duplicates(self.main))


if __name__ == "__main__":
    unittest.main()
