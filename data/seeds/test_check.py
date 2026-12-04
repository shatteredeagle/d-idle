import json, os, subprocess, sys, tempfile, unittest

HERE = os.path.dirname(os.path.abspath(__file__))


def run(doc):
    with tempfile.TemporaryDirectory() as d:
        p = os.path.join(d, "r.json")
        json.dump(doc, open(p, "w"))
        return subprocess.run([sys.executable, "-I", os.path.join(HERE, "check.py"), p], capture_output=True, text=True)


class T(unittest.TestCase):
    def test_real_register_is_clean(self):
        self.assertEqual(subprocess.run([sys.executable, "-I", os.path.join(HERE, "check.py")]).returncode, 0)

    def test_ok(self):
        r = run({"seeds": [1, 2], "results": [{"build": "b", "per_seed": {"1": "killed", "2": "died"}, "outcome": "1 of 2"}]})
        self.assertEqual(r.returncode, 0, r.stdout)

    def test_bad_outcome_and_seed13(self):
        self.assertEqual(run({"seeds": [1, 13]}).returncode, 1)
        r = run({"seeds": [1], "results": [{"build": "b", "per_seed": {"1": "killed"}, "outcome": "0 of 1"}]})
        self.assertEqual(r.returncode, 1)

    def test_duplicate_seeds(self):
        self.assertEqual(run({"seeds": [1, 1]}).returncode, 1)


if __name__ == "__main__":
    unittest.main()
