import json, os, subprocess, sys, tempfile, unittest

HERE = os.path.dirname(os.path.abspath(__file__))


RR = {"seeds_per_class": 10, "min_kills": 8, "attempts": "one per class per pin per set of fresh seeds", "judge": "runner"}


def run(doc, *flags):
    doc = dict(doc)
    doc.setdefault("release_rule", RR)
    with tempfile.TemporaryDirectory() as d:
        p = os.path.join(d, "r.json")
        json.dump(doc, open(p, "w"))
        return subprocess.run([sys.executable, "-I", os.path.join(HERE, "check.py"), *flags, p], capture_output=True, text=True)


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

    def with_d(self, base, files):
        with tempfile.TemporaryDirectory() as d:
            os.makedirs(os.path.join(d, "heldout.d"))
            json.dump(dict(base, release_rule=RR), open(os.path.join(d, "heldout.json"), "w"))
            for n, doc in files.items():
                json.dump(doc, open(os.path.join(d, "heldout.d", n), "w"))
            return subprocess.run([sys.executable, "-I", os.path.join(HERE, "check.py"), os.path.join(d, "heldout.json")], capture_output=True, text=True)

    def test_branch_files_merge_and_two_branches_do_not_collide(self):
        base = {"seeds": [1, 2]}
        r = self.with_d(base, {"a.json": {"a_recert": {"seeds": [1000]}}, "b.json": {"b_recert": {"seeds": [1001]}}})
        self.assertEqual(r.returncode, 0, r.stdout)

    def test_branch_file_results_are_checked_and_dup_keys_fail(self):
        base = {"seeds": [1, 2], "x": 1}
        bad = {"results": [{"build": "b", "tier": "smoke", "per_seed": {"1": "killed", "2": "died"}, "outcome": "2 of 2"}]}
        self.assertEqual(self.with_d(base, {"a.json": bad}).returncode, 1)
        self.assertEqual(self.with_d(base, {"a.json": {"x": 2}}).returncode, 1)
        self.assertEqual(self.with_d(base, {"a.json": {"seeds": [5]}}).returncode, 1)
        self.assertEqual(self.with_d(base, {"a.json": {"y": 1}, "b.json": {"y": 2}}).returncode, 1)
        self.assertEqual(self.with_d(base, {"a.json": [1]}).returncode, 1)


    def test_release_attempts_and_carry_forward(self):
        ps = {str(i): "killed" for i in range(1, 11)}
        rel = {"build": "b", "tier": "release", "per_seed": ps, "outcome": "10 of 10", "attempts": 1, "pin": "aaa"}
        doc = lambda *rs: {"seeds": [1], "results": list(rs)}
        self.assertEqual(run(doc(rel)).returncode, 0)
        # a fresh set on a new pin is recordable; the same class, pin and set twice is not
        ps2 = {str(i): "killed" for i in range(11, 21)}
        self.assertEqual(run(doc(rel, dict(rel, pin="bbb"), dict(rel, per_seed=ps2))).returncode, 0)
        self.assertEqual(run(doc(rel, dict(rel))).returncode, 1)
        self.assertEqual(run(doc(dict(rel, attempts=2))).returncode, 1)
        self.assertEqual(run(doc(dict(rel, outcome="9 of 10"))).returncode, 1)
        # carry-forward needs an older pin and an existing impact note named docs/probes/g1-impact-<class>-<date>.md
        note = "docs/probes/g1-impact-testclass-2099-01-01.md"
        npath = os.path.join(os.path.dirname(os.path.dirname(HERE)), note)
        open(npath, "w").write("test impact note\n")
        self.addCleanup(os.remove, npath)
        cf = dict(rel, pin="bbb", evidence_pin="aaa", carried_forward=True, impact_note=note)
        self.assertEqual(run(doc(cf)).returncode, 0)
        self.assertEqual(run(doc(dict(cf, impact_note="docs/process/variable-control.md"))).returncode, 1)  # not the convention
        self.assertEqual(run(doc(dict(cf, impact_note=None))).returncode, 1)
        self.assertEqual(run(doc(dict(cf, impact_note="docs/nope-missing.md"))).returncode, 1)
        self.assertEqual(run(doc(dict(cf, impact_note="README.md"))).returncode, 1)
        self.assertEqual(run(doc(dict(cf, evidence_pin="bbb"))).returncode, 1)

    def test_stale_and_met_carry_forward_by_channel(self):
        ps = {str(i): "killed" for i in range(1, 11)}
        note = "docs/probes/g1-impact-testclass-2099-01-02.md"
        npath = os.path.join(os.path.dirname(os.path.dirname(HERE)), note)
        self.addCleanup(lambda: os.path.exists(npath) and os.remove(npath))
        cf = {"build": "b", "tier": "release", "per_seed": ps, "outcome": "10 of 10", "attempts": 1, "pin": "bbb",
              "evidence_pin": "aaa", "carried_forward": True, "impact_note": note}
        doc = {"seeds": [1], "results": [cf]}
        open(npath, "w").write("> status: verdict: must be re-run; confirmation pending.\n")
        r = run(doc)
        self.assertEqual(r.returncode, 0, r.stdout)  # rc: STALE warns only
        self.assertIn("G1 b: STALE", r.stdout)
        r = run(doc, "--channel", "stable")
        self.assertEqual(r.returncode, 1)  # stable: STALE blocks
        self.assertIn("STABLE release blocked", r.stdout)
        open(npath, "w").write("verdict: stays valid\n")
        for ch in ("rc", "stable"):
            r = run(doc, "--channel", ch)
            self.assertEqual(r.returncode, 0, r.stdout)
            self.assertIn("G1 b: MET", r.stdout)
        open(npath, "w").write("no verdict\n")
        r = run(doc, "--channel", "stable")
        self.assertEqual(r.returncode, 0, r.stdout)  # no verdict line: unchanged from before, no G1 line
        self.assertNotIn("G1 b", r.stdout)
        self.assertEqual(run(doc, "--channel", "bogus").returncode, 2)


if __name__ == "__main__":
    unittest.main()
