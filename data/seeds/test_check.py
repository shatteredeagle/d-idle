import json, os, subprocess, sys, tempfile, unittest

HERE = os.path.dirname(os.path.abspath(__file__))


RR = {"seeds_per_class": 10, "min_kills": 8, "attempts": "one per code version", "judge": "runner"}


def run(doc):
    doc = dict(doc)
    doc.setdefault("release_rule", RR)
    with tempfile.TemporaryDirectory() as d:
        p = os.path.join(d, "r.json")
        json.dump(doc, open(p, "w"))
        return subprocess.run([sys.executable, "-I", os.path.join(HERE, "check.py"), p], capture_output=True, text=True)


class T(unittest.TestCase):
    def test_real_register_is_clean(self):
        self.assertEqual(subprocess.run([sys.executable, "-I", os.path.join(HERE, "check.py")]).returncode, 0)

    def test_ok(self):
        r = run({"seeds": [1, 2], "results": [{"build": "b", "tier": "smoke", "per_seed": {"1": "killed", "2": "died"}, "outcome": "1 of 2"}]})
        self.assertEqual(r.returncode, 0, r.stdout)

    def test_bad_outcome_and_seed13(self):
        self.assertEqual(run({"seeds": [1, 13]}).returncode, 1)
        r = run({"seeds": [1], "results": [{"build": "b", "tier": "smoke", "per_seed": {"1": "killed"}, "outcome": "0 of 1"}]})
        self.assertEqual(r.returncode, 1)

    def test_release_rule_and_tiers(self):
        self.assertEqual(subprocess.run([sys.executable, "-I", os.path.join(HERE, "check.py"), "/dev/null"], capture_output=True).returncode, 1)
        r = run({"seeds": [1], "release_rule": {}})
        self.assertEqual(r.returncode, 1)
        self.assertIn("release_rule", r.stdout)
        res = {"build": "b", "per_seed": {"1": "killed"}, "outcome": "1 of 1"}
        self.assertEqual(run({"seeds": [1], "results": [res]}).returncode, 1)  # no tier
        self.assertEqual(run({"seeds": [1], "results": [dict(res, tier="void")]}).returncode, 1)  # void with a pass count
        self.assertEqual(run({"seeds": [1], "results": [dict(res, tier="void", outcome="void")]}).returncode, 0)
        self.assertEqual(run({"seeds": [1], "results": [dict(res, tier="release")]}).returncode, 1)  # 1 seed is not a release set
        ten = {str(i): ("killed" if i < 1009 else "failed") for i in range(1000, 1010)}
        ok = {"build": "b", "tier": "release", "per_seed": ten, "outcome": "9 of 10", "attempts": 1}
        self.assertEqual(run({"seeds": [1], "results": [ok]}).returncode, 0)
        self.assertEqual(run({"seeds": [1], "results": [dict(ok, attempts=2)]}).returncode, 1)

    def test_duplicate_seeds(self):
        self.assertEqual(run({"seeds": [1, 1]}).returncode, 1)


if __name__ == "__main__":
    unittest.main()
