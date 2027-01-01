import contextlib
import io
import sys
import tempfile
import unittest
from pathlib import Path
from types import SimpleNamespace

sys.path.insert(0, str(Path(__file__).resolve().parent))
import new_task  # noqa: E402

# Tests that do not care about `serves:` run before the cutover; the serves tests below set it explicitly.
new_task.scheme.SERVES_FROM = "9999-12-31"

FM = "---\nid: TASK-9\ntitle: x\nstatus: Proposed\nordinal: 9000\n---\n\nbody\n"


class T(unittest.TestCase):
    def test_render(self):
        k = new_task.render_keys("c", ["a/b"], [], ["docs/contracts/x.md"])
        self.assertEqual(k, 'card: "c"\nverified: U\nowns:\n  - "a/b"\nexclusive: []\ncontracts:\n  - "docs/contracts/x.md"')

    def test_controls_skeleton(self):
        self.assertIn("\ncontrols: TODO\n", new_task.render_keys("c", ["a"], [], [], controls=True) + "\n")
        self.assertNotIn("controls", new_task.render_keys("c", ["a"], [], []))

    def test_values_with_colon_space_are_quoted(self):
        k = new_task.render_keys('c "x"', ["a: b"], [], [], epic="epic: one", due="2026-12-01")
        self.assertIn('card: "c \\"x\\""', k)
        self.assertIn('epic: "epic: one"', k)
        self.assertIn("due: 2026-12-01", k)
        self.assertIn('  - "a: b"', k)
        self.assertEqual(new_task.scheme.yaml_findings(k), [])
        for v, want in (("plain words", "plain words"), ("a: b", '"a: b"'), ("x #y", '"x #y"'), ("*x", '"*x"'), ("a\nb", '"a b"'), ("", '""')):
            self.assertEqual(new_task.yaml_value(v), want)
            self.assertEqual(new_task.scheme.yaml_findings("result: " + new_task.yaml_value(v)), [])

    def test_render_fixes_key(self):
        self.assertIn("fixes: main-red\n", new_task.render_keys("c", ["a"], [], [], fixes="main-red") + "\n")
        self.assertNotIn("fixes", new_task.render_keys("c", ["a"], [], []))

    def test_render_ship_keys(self):
        k = new_task.render_keys("c", ["a/b"], [], [], ship="on", evidence="scenario cain: green")
        self.assertIn("ship: on", k)
        self.assertIn('evidence: "scenario cain: green"', k)
        self.assertEqual(new_task.scheme.yaml_findings(k), [])
        k = new_task.render_keys("c", ["a/b"], [], [], ship="dark", knob=["bot.x"])
        self.assertIn('knob:\n  - "bot.x"', k)
        self.assertEqual(new_task.scheme.yaml_findings(k), [])

    def test_render_wireframe(self):
        self.assertIn("wireframe: https://claude.ai/artifact/x\n", new_task.render_keys("c", ["a/"], [], [], wireframe="https://claude.ai/artifact/x"))
        self.assertNotIn("wireframe", new_task.render_keys("c", ["a/"], [], []))
        with self.assertRaises(SystemExit):
            new_task.main(["t", "--card", "c", "--owns", "a", "--component", "bot", "--kind", "bug", "--wireframe", "http://x"])

    def test_ship_flags_refused_without_their_partner(self):
        for extra in (["--ship", "on"], ["--ship", "dark"]):
            with self.assertRaises(SystemExit):
                new_task.main(["t: x", "--card", "t", "--owns", "a", "--component", "ops", "--kind", "chore"] + extra,
                              run=lambda *a, **k: self.fail("CLI must not run"))

    def test_insert_keeps_body_and_order(self):
        out = new_task.insert_keys(FM, 'card: "c"')
        self.assertEqual(out, FM.replace("ordinal: 9000\n", 'ordinal: 9000\ncard: "c"\n'))

    def test_insert_twice_refused(self):
        with self.assertRaises(ValueError):
            new_task.insert_keys(new_task.insert_keys(FM, 'card: "c"'), 'card: "d"')

    def test_unfold_title(self):
        src = "---\nid: TASK-3\ntitle: >-\n  card: a long\n  title it's\nstatus: Proposed\n---\nbody\n"
        out = new_task.unfold_title(src)
        self.assertIn("title: 'card: a long title it''s'\nstatus: Proposed", out)
        self.assertEqual(new_task.unfold_title(out), out)

    def test_created_path(self):
        self.assertEqual(new_task.created_path("File: /a/b c.md\n\nTask"), Path("/a/b c.md"))
        with self.assertRaises(ValueError):
            new_task.created_path("nothing")

    def test_main_with_fake_cli(self):
        with tempfile.TemporaryDirectory() as d:
            f = Path(d) / "task-9 - x.md"
            f.write_text(FM)
            calls = []

            def run(cmd, **kw):
                calls.append(cmd)
                return SimpleNamespace(returncode=0, stdout=f"File: {f}\n", stderr="")
            ms = Path(d) / "ms"
            ms.mkdir()
            (ms / "m-5 - vault-tabs.md").write_text("---\nid: m-5\ntitle: \"Vault tabs\"\n---\n")
            rc = new_task.main(["t", "--card", "c", "--owns", "a", "--component", "bot", "--kind", "bug", "-l", "T0", "--ac", "s",
                                "--milestone", "vault TABS"], run=run, git_branch=lambda: "agent/c", tasks_dir=d, milestones_dir=ms)
            self.assertEqual(rc, 0)
            self.assertEqual(calls[0][calls[0].index("--milestone") + 1], "m-5")
            self.assertIn("--ac", calls[0])
            self.assertIn("medium", calls[0])
            self.assertIn("credit-runner", calls[0])
            self.assertEqual([calls[0][i + 1] for i, x in enumerate(calls[0]) if x == "-l"], ["bot", "bug", "T0"])
            self.assertNotIn("Size:", calls[0][calls[0].index("-d") + 1])
            self.assertIn('owns:\n  - "a"', f.read_text())
            self.assertIn('card: "c"\nbranch: agent/c\n', f.read_text())

    def test_verify_by_flag(self):
        base = ["t", "--card", "c", "--owns", "a", "--component", "bot", "--kind", "bug", "--no-milestone", "x", "--branch", "agent/c"]
        for extra in (["--verify", "live"], ["--worker", "--live", "y"], ["--verify", "live", "--verify-by", "bogus"],
                      ["--verify-by", "none", "--verify-by", "soak", "--verify-by", "ui"]):
            with self.assertRaises(SystemExit), contextlib.redirect_stderr(io.StringIO()):
                new_task.main(base + extra, tasks_dir=tempfile.mkdtemp())
        k = new_task.render_keys("c", ["a"], [], [], verify_by=["drill:x", "live-arm"])
        self.assertIn('verify_by:\n  - "drill:x"\n  - "live-arm"\n', k + "\n")
        self.assertNotIn("verify_by", new_task.render_keys("c", ["a"], [], []))

    def test_worker_started_stamp_and_finish_refusal(self):
        import datetime
        import finish
        k = new_task.render_keys("c", ["a"], [], [], worker_live="x", started="2026-12-22")
        self.assertIn("\nstarted: 2026-12-22\n", k + "\n")
        self.assertNotIn("started", new_task.render_keys("c", ["a"], [], []))
        txt = ("---\nid: TASK-9\ntitle: x\nstarted: 2026-12-22\nresult: \"not started\"\n---\n\n## Acceptance Criteria\n<!-- AC:BEGIN -->\n"
               "- [ ] #1 do\n- [ ] #2 Live check: y (live check)\n<!-- AC:END -->\n")
        early = datetime.date(2026, 12, 21)
        _, _, err = finish.finish(txt, "r", "e", "offline", False, None, None, early)
        self.assertIn("later than today", err)
        new, ticked, err = finish.finish(txt, "r", "e", "offline", False, None, "clock was off", early)
        self.assertEqual((err, ticked), ("", [1]))
        self.assertIn("finish_note: clock was off", new)
        _, _, err = finish.finish(txt, "r", "e", "offline", False, None, None, datetime.date(2026, 12, 22))
        self.assertEqual(err, "")

    def test_finish_refuses_dates_before_start_or_first_commit(self):
        import datetime
        import finish
        txt = ("---\nid: TASK-9\ntitle: x\nstarted: 2026-12-20\nresult: \"not started\"\n---\n\n## Acceptance Criteria\n<!-- AC:BEGIN -->\n"
               "- [ ] #1 do\n- [ ] #2 Live check: y (live check)\n<!-- AC:END -->\n")
        day = datetime.date(2026, 12, 22)
        _, t, err = finish.finish(txt, "done 2026-12-19", "e", "offline", False, None, None, day)
        self.assertIn("earlier than the card's start", err)
        self.assertEqual(t, [])
        _, _, err = finish.finish(txt, "r", "ran 2026-12-21", "offline", False, None, None, day, "2026-12-22")
        self.assertIn("first commit (2026-12-22)", err)
        _, _, err = finish.finish(txt, "r", "e", "offline", False, None, None, datetime.date(2026, 12, 21), "2026-12-22")
        self.assertIn("earlier than the branch's first commit", err)
        new, t, err = finish.finish(txt, "r", "ran 2026-12-21", "offline", False, None, "clock moved", day, "2026-12-22")
        self.assertEqual((err, t), ("", [1]))
        self.assertIn("finish_note: clock moved", new)
        _, _, err = finish.finish(txt.replace("started: 2026-12-20\n", ""), "2026-01-01", "e", "offline", False, None, None, day)
        self.assertEqual(err, "")
        self.assertIsNone(finish.first_commit_day("/nonexistent", "agent/none"))

    def test_pick_branch(self):
        self.assertEqual(new_task.pick_branch("agent/x", "agent/y"), ("agent/x", ""))
        self.assertEqual(new_task.pick_branch(None, "agent/y"), ("agent/y", ""))
        b, note = new_task.pick_branch(None, "worktree-agent-a80")
        self.assertEqual(b, "")
        self.assertIn("--branch", note)
        self.assertEqual(new_task.pick_branch(None, "main")[0], "")

    def test_work_branch(self):
        wb = new_task.work_branch
        self.assertEqual(wb("agent/lane-ui-base", "agent/x"), "agent/x")
        self.assertEqual(wb("", "agent/x"), "agent/x")
        self.assertEqual(wb("agent/a", "agent/x"), "agent/a")
        self.assertEqual(wb("agent/lane-ui-base", "worktree-agent-1"), "agent/lane-ui-base")
        self.assertEqual(wb("", "main"), "")

    def test_worker_branch_rewritten_from_base(self):
        with tempfile.TemporaryDirectory() as d:
            for k in (1, 2):  # split cards: two cards, one work branch
                f = Path(d) / f"task-{k} - x.md"
                f.write_text(FM)
                with contextlib.redirect_stderr(io.StringIO()):
                    new_task.main(["t", "--card", f"c{k}", "--owns", "a", "--component", "bot", "--kind", "bug", "--branch", "agent/lane-bot-base",
                                   "--worker", "--verify-by", "unit-only", "--live", "x", "--no-milestone", "scratch"], git_branch=lambda: "agent/split",
                                  run=lambda *a, **k: SimpleNamespace(returncode=0, stdout=f"File: {f}\n", stderr=""), tasks_dir=d)
                self.assertIn("branch: agent/split\n", f.read_text())
            self.assertEqual(new_task.siblings(d, "agent/split"), ["TASK-9", "TASK-9"])

    def test_bad_branch_refused(self):
        with self.assertRaises(SystemExit):
            new_task.main(["t", "--card", "c", "--owns", "a", "--component", "bot", "--kind", "bug", "--branch", "worktree-x"],
                          run=lambda *a, **k: self.fail("CLI must not run"))

    def test_shared_branch_reported(self):
        with tempfile.TemporaryDirectory() as d:
            (Path(d) / "task-1 - a.md").write_text("---\nid: TASK-1\ntitle: a\nbranch: agent/c\n---\n")
            self.assertEqual(new_task.siblings(d, "agent/c"), ["TASK-1"])
            self.assertEqual(new_task.siblings(d, "agent/z"), [])
            f = Path(d) / "task-9 - x.md"
            f.write_text(FM)
            err = io.StringIO()
            with contextlib.redirect_stderr(err):
                new_task.main(["t", "--card", "c2", "--owns", "a", "--component", "bot", "--kind", "bug", "--branch", "agent/c",
                               "--no-milestone", "scratch card of a test"],
                              run=lambda *a, **k: SimpleNamespace(returncode=0, stdout=f"File: {f}\n", stderr=""), tasks_dir=d)
            self.assertIn("TASK-1", err.getvalue())
            self.assertIn("branch: agent/c\n", f.read_text())
            self.assertIn('no_milestone: "scratch card of a test"', f.read_text())

    def test_milestone_required_or_from_branch(self):
        with tempfile.TemporaryDirectory() as d:
            ms = Path(d)
            (ms / "m-5 - vault-tabs.md").write_text("---\nid: m-5\ntitle: Vault tabs\n---\n")
            (ms / "m-10 - tooling.md").write_text("---\nid: m-10\ntitle: Backlog and merge tooling\n---\n")
            self.assertEqual(new_task.resolve_milestone("m-10", "", ms), ("m-10", ""))
            self.assertEqual(new_task.resolve_milestone(None, "agent/tabshop", ms), ("m-5", ""))
            self.assertEqual(new_task.resolve_milestone(None, "agent/boardfix3", ms), ("m-10", ""))
            mid, err = new_task.resolve_milestone(None, "agent/whatever", ms)
            self.assertIsNone(mid)
            self.assertIn("--no-milestone", err)
            self.assertIn("unknown milestone", new_task.resolve_milestone("m-99", "", ms)[1])
            with self.assertRaises(SystemExit):
                new_task.main(["t", "--card", "c", "--owns", "a", "--component", "bot", "--kind", "bug", "--branch", "agent/whatever"],
                              run=lambda *a, **k: self.fail("CLI must not run"), tasks_dir=d, milestones_dir=ms)

    def test_after_resolves_card_keys_and_verify_key(self):
        with tempfile.TemporaryDirectory() as d:
            (Path(d) / "task-1 - a.md").write_text("---\nid: TASK-1\ntitle: 'alpha: x'\n---\n")
            (Path(d) / "task-2 - b.md").write_text("---\nid: TASK-2\ntitle: 'b: x'\ncard: beta\n---\n")
            self.assertEqual(new_task.resolve_after(d, ["alpha", "beta", "task-2", "TASK-1"]), (["TASK-1", "TASK-2"], []))
            self.assertEqual(new_task.resolve_after(d, ["nope"]), ([], ["nope"]))
            f = Path(d) / "task-9 - x.md"
            f.write_text(FM)
            calls = []

            def run(cmd, **kw):
                calls.append(cmd)
                return SimpleNamespace(returncode=0, stdout=f"File: {f}\n", stderr="")
            new_task.main(["t", "--card", "c", "--owns", "a", "--component", "bot", "--kind", "bug", "--after", "alpha", "--dep", "TASK-2",
                           "--verify", "live", "--verify-by", "unit-only", "--no-milestone", "test", "--branch", "agent/c"], run=run, tasks_dir=d)
            self.assertEqual([calls[0][i + 1] for i, x in enumerate(calls[0]) if x == "--dep"], ["TASK-1", "TASK-2"])
            self.assertIn("verify: live\n", f.read_text())
            f.write_text(FM)
            del calls[:]
            err = io.StringIO()
            with contextlib.redirect_stderr(err):
                new_task.main(["t", "--card", "c", "--owns", "a", "--component", "bot", "--kind", "bug", "--after", "alpha",
                               "--no-milestone", "test", "--branch", "agent/c"], run=run, tasks_dir=d)
            self.assertIn("die when the root card closes", err.getvalue())
            self.assertIn("lane_note", err.getvalue())
            self.assertEqual([calls[0][i + 1] for i, x in enumerate(calls[0]) if x == "--dep"], ["TASK-1"])  # behaviour unchanged
            f.write_text(FM)
            err = io.StringIO()
            with contextlib.redirect_stderr(err):
                new_task.main(["t", "--card", "c", "--owns", "a", "--component", "bot", "--kind", "bug", "--no-milestone", "test", "--branch", "agent/c"],
                              run=run, tasks_dir=d)
            self.assertNotIn("die when", err.getvalue())
            with self.assertRaises(SystemExit), contextlib.redirect_stderr(io.StringIO()):
                new_task.main(["t", "--card", "c", "--owns", "a", "--component", "bot", "--kind", "bug", "--after", "nope"],
                              run=lambda *a, **k: self.fail("CLI must not run"), tasks_dir=d)

    def test_renumber_to_allocated_id(self):
        with tempfile.TemporaryDirectory() as d:
            f = Path(d) / "task-9 - x.md"
            f.write_text(FM)
            g = new_task.renumber(f, 25001)
            self.assertEqual(g.name, "task-25001 - x.md")
            self.assertIn("id: TASK-25001\n", g.read_text())
            self.assertFalse(f.exists())

    def test_owns_required(self):
        with self.assertRaises(SystemExit):
            new_task.main(["t", "--card", "c", "--component", "bot", "--kind", "bug"])

    def test_old_invocation_refused(self):
        with self.assertRaises(SystemExit):
            new_task.main(["t", "--card", "c", "--owns", "a", "-l", "G-C"])

    def test_old_labels_refused(self):
        for bad in ("bot-defect", "tooling", "drills"):
            with self.assertRaises(SystemExit):
                new_task.main(["t", "--card", "c", "--owns", "a", "--component", "bot", "--kind", "bug", "-l", bad])
        with self.assertRaises(SystemExit):
            new_task.main(["t", "--card", "c", "--owns", "a", "--component", "bot", "--kind", "bug", "-l", "ops"])


if __name__ == "__main__":
    unittest.main()


class ServesTests(unittest.TestCase):
    ARGS = ["t", "--card", "c", "--owns", "a", "--component", "bot", "--kind", "bug", "--no-milestone", "x", "--branch", "agent/c"]

    def run_main(self, extra, day):
        with tempfile.TemporaryDirectory() as d:
            f = Path(d) / "task-9 - x.md"
            f.write_text(FM)
            run = lambda cmd, **kw: SimpleNamespace(returncode=0, stdout=f"File: {f}\n", stderr="")
            old = new_task.scheme.SERVES_FROM
            new_task.scheme.SERVES_FROM = "2026-12-28"
            try:
                err = io.StringIO()
                with contextlib.redirect_stderr(err):
                    try:
                        rc = new_task.main(self.ARGS + extra, run=run, tasks_dir=d, alloc=lambda _r: 0, today=lambda: __import__("datetime").date.fromisoformat(day))
                    except SystemExit as e:
                        rc = e.code
                return rc, err.getvalue(), f.read_text()
            finally:
                new_task.scheme.SERVES_FROM = old

    def test_required_after_cutover(self):
        rc, err, _ = self.run_main([], "2026-12-28")
        self.assertEqual(rc, 2)
        self.assertIn("--serves is required", err)
        self.assertIn("bot-pilot", err)

    def test_optional_before_cutover(self):
        rc, _, text = self.run_main([], "2026-12-27")
        self.assertEqual(rc, 0)
        self.assertNotIn("serves:", text)

    def test_invalid_refused(self):
        for bad in ("player:", "player:  ", "bot", "Player:x"):
            rc, err, _ = self.run_main(["--serves", bad], "2026-12-28")
            self.assertEqual(rc, 2, bad)
            self.assertIn("not allowed", err)

    def test_valid_written(self):
        for ok in ("infra", "player:hero drinks potions"):
            rc, _, text = self.run_main(["--serves", ok], "2026-12-28")
            self.assertEqual(rc, 0, ok)
            self.assertIn(f'serves: "{ok}"', text)


class InferTests(unittest.TestCase):
    BASE = ["t", "--card", "c", "--no-milestone", "x", "--branch", "agent/c", "--serves", "infra"]

    def run_main(self, extra, files=()):
        with tempfile.TemporaryDirectory() as d:
            for name, body in files:
                (Path(d) / name).write_text(body)
            f = Path(d) / "task-9 - x.md"
            f.write_text(FM)
            cmds = []

            def run(cmd, **kw):
                cmds.append(cmd)
                return SimpleNamespace(returncode=0, stdout=f"File: {f}\n", stderr="")
            err = io.StringIO()
            with contextlib.redirect_stderr(err):
                try:
                    rc = new_task.main(self.BASE + extra, run=run, tasks_dir=d, alloc=lambda _r: 0)
                except SystemExit as e:
                    rc = e.code
            return rc, err.getvalue(), cmds

    def labels(self, cmds):
        c = cmds[0]
        return [c[i + 1] for i, x in enumerate(c) if x == "-l"]

    def test_infers_lane_component_kind(self):
        rc, err, cmds = self.run_main(["--owns", "tools/backlog/x.py"])
        self.assertEqual(rc, 0, err)
        self.assertEqual(self.labels(cmds), ["ops", "chore", "lane-ops"])
        self.assertIn("inferred lane-ops", err)

    def test_infers_docs_component(self):
        rc, err, cmds = self.run_main(["--owns", "docs/a.md"])
        self.assertEqual(self.labels(cmds)[0], "docs")

    def test_explicit_wins(self):
        rc, err, cmds = self.run_main(["--owns", "tools/x.py", "--component", "bot", "--kind", "bug", "-l", "lane-lab"])
        self.assertEqual(self.labels(cmds), ["bot", "bug", "lane-lab"])
        self.assertNotIn("inferred", err)

    def test_spans_lanes_no_label(self):
        rc, err, cmds = self.run_main(["--owns", "tools/x.py", "--owns", "ui/lib/a.dart"])
        self.assertNotIn("lane-ops", self.labels(cmds))
        self.assertIn("spans lanes", err)

    def test_cannot_infer(self):
        rc, err, _ = self.run_main(["--owns", "nowhere/x"])
        self.assertEqual(rc, 2)
        self.assertIn("could not infer", err)

    def test_lane_in_l_with_kind_word(self):
        rc, err, _ = self.run_main(["--owns", "a", "-l", "lane-ops", "-l", "chore"])
        self.assertEqual(rc, 2)
        self.assertIn("component and kind go in --component and --kind", err)

    def test_bare_lane_word_in_l(self):
        rc, err, _ = self.run_main(["--owns", "a", "-l", "ui"])
        self.assertEqual(rc, 2)
        self.assertIn("lane-ui", err)

    def test_lane_as_component(self):
        rc, err, _ = self.run_main(["--owns", "a", "--component", "lane-ui"])
        self.assertEqual(rc, 2)
        self.assertIn("-l lane-ui", err)

    def test_host_token_warning_does_not_print_token(self):
        tok = "ori" + "on"
        rc, err, _ = self.run_main(["--owns", "tools/x.py", "--branch", f"agent/{tok}-fix"])
        self.assertIn("private host-name token", err)
        self.assertNotIn(tok, err)

    def test_clean_names_no_host_warning(self):
        rc, err, _ = self.run_main(["--owns", "tools/x.py"])
        self.assertNotIn("host-name", err)

    def test_missing_serves_warns_before_cutover(self):
        old = new_task.scheme.SERVES_FROM
        new_task.scheme.SERVES_FROM = "9999-12-31"
        try:
            args = [x for x in self.BASE if x not in ("--serves", "infra")]
            with tempfile.TemporaryDirectory() as d:
                f = Path(d) / "task-9 - x.md"
                f.write_text(FM)
                err = io.StringIO()
                with contextlib.redirect_stderr(err):
                    new_task.main(args + ["--owns", "tools/x.py"], run=lambda c, **k: SimpleNamespace(returncode=0, stdout=f"File: {f}\n", stderr=""), tasks_dir=d, alloc=lambda _r: 0)
            self.assertIn("no --serves", err.getvalue())
        finally:
            new_task.scheme.SERVES_FROM = old

    def test_branch_collision_warns(self):
        other = "---\nid: TASK-5\ntitle: o\nstatus: To Do\ncard: other\nbranch: agent/c\n---\n"
        rc, err, _ = self.run_main(["--owns", "tools/x.py"], files=[("task-5 - o.md", other)])
        self.assertIn("already used by open card(s) TASK-5", err)

    def test_branch_done_or_same_card_no_collision_warning(self):
        done = "---\nid: TASK-5\ntitle: o\nstatus: Done\ncard: other\nbranch: agent/c\n---\n"
        same = "---\nid: TASK-6\ntitle: o\nstatus: To Do\ncard: c\nbranch: agent/c\n---\n"
        rc, err, _ = self.run_main(["--owns", "tools/x.py"], files=[("task-5 - o.md", done), ("task-6 - o.md", same)])
        self.assertNotIn("already used", err)
