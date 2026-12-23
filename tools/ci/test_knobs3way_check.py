import os, subprocess, sys, tempfile, unittest

HERE = os.path.dirname(os.path.abspath(__file__))
REPO = os.path.dirname(os.path.dirname(HERE))
CHECK = os.path.join(HERE, "knobs3way_check.py")
A3 = "".join("dropped %s\n" % k for k in ("bot.castGuardMode", "route.brokeWaiveMin", "quests.autoRetryNoCap")) + "allow bot.deathPauseResumeMin\n"


def run(repo):
    return subprocess.run([sys.executable, "-I", CHECK, repo], capture_output=True, text=True)


def tree(arms):
    d = tempfile.mkdtemp()
    os.makedirs(os.path.join(d, "tools/provingground/scenarios"))
    open(os.path.join(d, "tools/provingground/scenarios/a.json"), "w").write(
        '{"scenarios":[{"id":"r","trigger":{"knobs":{"combat.x":1}}}]}')
    open(os.path.join(d, "tools/provingground/arms.txt"), "w").write(arms)
    return d


class T(unittest.TestCase):
    def setUp(self):
        os.environ["KNOBS3WAY_SH"] = os.path.join(REPO, "tools/provingground/knobs3way.sh")

    def test_real_repo_clean(self):
        r = run(REPO)
        self.assertEqual(r.returncode, 0, r.stdout)

    def test_declared_passes(self):
        self.assertEqual(run(tree(A3 + "arm a r combat.x=1\n")).returncode, 0)

    def test_undeclared_fails(self):
        r = run(tree(A3 + "arm a r combat.x=1,zz.k=2\n"))
        self.assertEqual(r.returncode, 1)
        self.assertIn("zz.k", r.stdout)

    def test_dropped_line_removed_fails(self):
        r = run(tree("arm a r combat.x=1\n"))
        self.assertEqual(r.returncode, 1)
        self.assertIn("bot.castGuardMode", r.stdout)

    def test_new_arm_with_only_pause_knob_passes(self):
        self.assertEqual(run(tree(A3 + "arm a r bot.deathPauseResumeMin=30\n")).returncode, 0)

    def test_new_arm_with_cast_guard_fails(self):
        r = run(tree(A3 + "arm a r bot.castGuardMode=0\n"))
        self.assertEqual(r.returncode, 1)
        self.assertIn("bot.castGuardMode", r.stdout)

    def test_new_arm_with_dropped_knob_fails(self):
        r = run(tree(A3 + "arm a - route.brokeWaiveMin=30 declared=route.brokeWaiveMin\n"))
        self.assertEqual(r.returncode, 1)


if __name__ == "__main__":
    unittest.main()
