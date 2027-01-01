#!/usr/bin/env python3
"""Offline test of tools/g1impact.py on a synthetic git repo (no network, no go): python3 -I tools/g1impact_test.py"""
import json
import os
import shutil
import subprocess
import sys
import tempfile
import unittest
import warnings

sys.dont_write_bytecode = True
HERE = os.path.dirname(os.path.abspath(__file__))
TOOL = os.path.join(HERE, "g1impact.py")
GATE = os.path.join(HERE, "didle-gate-check.sh")
LANES = os.path.join(HERE, "lanes", "lanes.tsv")
ENV = dict(os.environ, G1IMPACT_EFFCFG="cat effcfg.json", GIT_AUTHOR_NAME="t", GIT_AUTHOR_EMAIL="t@t", GIT_COMMITTER_NAME="t", GIT_COMMITTER_EMAIL="t@t")


def git(repo, *a):
    return subprocess.run(("git",) + a, cwd=repo, env=ENV, capture_output=True, text=True, check=True).stdout.strip()


def dump(knobs, h):
    return json.dumps({"schema": 1, "row": "r", "knobs": knobs, "plan": {"tables_hash": "t1"}, "hash": h})


class Fixture(unittest.TestCase):
    def setUp(self):
        self.d = tempfile.mkdtemp(prefix="g1impact-test-")
        self.addCleanup(shutil.rmtree, self.d, True)
        git(self.d, "init", "-q", "-b", "main")
        os.makedirs(os.path.join(self.d, "tools", "lanes"))
        shutil.copy(LANES, os.path.join(self.d, "tools", "lanes", "lanes.tsv"))
        self.knobs = {"a.on": {"value": 1, "source": "default"}, "combat.old": {"value": 0, "source": "default"}}
        self.write("effcfg.json", dump(self.knobs, "aaaaaaaaaaaa"))
        self.write("internal/combat/fight.go", "package combat\n")
        self.commit("pin")
        self.pin = git(self.d, "rev-parse", "HEAD")

    def write(self, rel, text):
        p = os.path.join(self.d, rel)
        os.makedirs(os.path.dirname(p), exist_ok=True)
        open(p, "w").write(text)

    def commit(self, msg):
        git(self.d, "add", "-A")
        git(self.d, "commit", "-q", "-m", msg)

    def draft(self, **kw):
        cmd = [sys.executable, "-I", TOOL, "draft", "--class", "Necromancer", "--pin", self.pin, "--main", "HEAD", "--repo", self.d, "--date", "2026-12-28"]
        r = subprocess.run(cmd, env=ENV, capture_output=True, text=True)
        self.assertEqual(r.returncode, 0, r.stderr)
        self.assertEqual(subprocess.run(["git", "worktree", "list"], cwd=self.d, capture_output=True, text=True).stdout.count("\n"), 1, "throwaway worktree left behind")
        return r.stdout

    def verdict_line(self, out):
        return [l for l in out.splitlines() if l.lower().startswith("verdict:")]

    def check(self, text, *extra, name="note.md"):
        p = os.path.join(self.d, name)
        open(p, "w").write(text)
        return subprocess.run([sys.executable, "-I", TOOL, "check", p, *extra], capture_output=True, text=True)


class Draft(Fixture):
    def test_identical_hash_no_gameplay_change(self):
        self.write("docs/x.md", "doc\n")
        self.write("internal/combat/fight_test.go", "package combat\n")  # test file does not gate
        self.commit("docs and test")
        out = self.draft()
        self.assertEqual(self.verdict_line(out), ["Verdict: stays valid"])
        self.assertIn("`aaaaaaaaaaaa` | `aaaaaaaaaaaa`", out)

    def test_hash_moved_and_gameplay_touched(self):
        self.write("effcfg.json", dump(self.knobs, "bbbbbbbbbbbb"))
        self.write("internal/combat/fight.go", "package combat\n// x\n")
        self.commit("combat change")
        out = self.draft()
        self.assertEqual(self.verdict_line(out), ["Verdict: must be re-run"])
        self.assertIn("(MOVED)", out)
        self.assertIn("combat: 1 changed, 1 non-test", out)
        self.assertIn("lane-hero: 1 files", out)

    def test_gameplay_touched_hash_identical_must_rerun(self):
        self.write("internal/combat/fight.go", "package combat\n// x\n")
        self.commit("combat change")
        self.assertEqual(self.verdict_line(self.draft()), ["Verdict: must be re-run"])

    def test_pure_default_off_retirement_is_stays_valid_j(self):
        knobs = {"a.on": self.knobs["a.on"]}
        self.write("effcfg.json", dump(knobs, "cccccccccccc"))
        self.write("internal/combat/fight.go", "package combat\n// retire\n")
        self.commit("retire combat.old")
        out = self.draft()
        self.assertEqual(self.verdict_line(out), ["Verdict: stays valid"])
        self.assertIn("Basis (J)", out)
        self.assertIn("`combat.old`", out)

    def test_removed_knob_with_nonzero_value_is_not_a_retirement(self):
        self.write("effcfg.json", dump({"combat.old": self.knobs["combat.old"]}, "dddddddddddd"))  # a.on (value 1) removed
        self.commit("drop a.on")
        self.assertEqual(self.verdict_line(self.draft()), ["Verdict: must be re-run"])

    def test_no_effcfg_cannot_prove(self):
        os.remove(os.path.join(self.d, "effcfg.json"))
        self.commit("no dump")
        out = self.draft()
        self.assertEqual(self.verdict_line(out), ["Verdict: must be re-run"])

    def test_draft_passes_check_and_reads_as_the_verdict_says(self):
        out = self.draft()
        r = self.check(out, "--pin", self.pin[:10])
        self.assertEqual(r.returncode, 0, r.stdout)
        self.assertIn("MET", r.stdout)
        self.assertIn("TODO(g1impact", r.stdout)  # a draft still carries placeholders: warned, not failed

    def test_draft_accepted_by_the_real_gate_check(self):
        if not shutil.which("jq"):
            self.skipTest("no jq")
        for verdict, want in (("stays valid", "MET"), ("must be re-run", "STALE")):
            if verdict == "must be re-run":
                self.write("internal/combat/fight.go", "package combat\n// x\n")
                self.commit("combat")
            note = self.draft()
            self.assertEqual(self.verdict_line(note), ["Verdict: " + verdict])
            g = tempfile.mkdtemp(prefix="g1gate-")
            self.addCleanup(shutil.rmtree, g, True)
            os.makedirs(os.path.join(g, "docs", "probes"))
            os.makedirs(os.path.join(g, "release"))
            open(os.path.join(g, "docs/probes/n.md"), "w").write(note)
            open(os.path.join(g, "docs/probes/ev.md"), "w").write("GATE G1: MET\n")
            json.dump({"schema": 1, "soaked_version": "0.1.6", "gates": [{"id": "G1", "title": "t", "marker": "^GATE G1: MET", "classes": [
                {"class": "Necromancer", "files": ["docs/probes/ev.md"], "impact_note": "docs/probes/n.md"}]}]}, open(os.path.join(g, "release/gates.json"), "w"))
            json.dump({"version": "0.1.7", "channel": "rc"}, open(os.path.join(g, "release/release.json"), "w"))
            r = subprocess.run(["bash", GATE, "didle-v0.1.7"], cwd=g, env=dict(os.environ, SHIP_DIGEST="aaaaaaaaaaaa"), capture_output=True, text=True)
            self.assertRegex(r.stdout, r"G1 +Necromancer +%s" % want, r.stdout + r.stderr)


class Check(Fixture):
    GOOD = "# n\n\nEvidence: row r, pin `d07a200e9c`.\n\n## Verdict\n\nVerdict: stays valid\n\n## Confirmation\n\nPending.\n"

    def test_good(self):
        self.assertEqual(self.check(self.GOOD).returncode, 0)

    def test_misworded_verdict_fails(self):
        for bad in ("Verdict - stays valid", "The verdict is that it stays valid", "Verdict: must be rerun"):
            text = self.GOOD.replace("Verdict: stays valid", bad)
            r = self.check(text)
            self.assertEqual(r.returncode, 1, bad)
            self.assertIn("no verdict line the gate check parses", r.stdout)

    def test_case_insensitive_like_the_gate(self):
        self.assertEqual(self.check(self.GOOD.replace("Verdict: stays valid", "VERDICT: STAYS VALID.")).returncode, 0)
        self.assertEqual(self.check(self.GOOD.replace("Verdict: stays valid", "Verdict: stands")).returncode, 0)

    def test_both_verdicts_fail(self):
        r = self.check(self.GOOD + "\nverdict: must be re-run\n")
        self.assertEqual(r.returncode, 1)
        self.assertIn("both", r.stdout)

    def test_no_confirmation_section_fails(self):
        r = self.check(self.GOOD.replace("## Confirmation", "## Something"))
        self.assertEqual(r.returncode, 1)
        self.assertIn("Confirmation", r.stdout)

    def test_pin_missing_or_wrong_fails(self):
        no_pin = self.GOOD.replace("pin `d07a200e9c`", "baseline")
        self.assertEqual(self.check(no_pin, name="plain.md").returncode, 1)
        self.assertEqual(self.check(self.GOOD, "--pin", "ffffffffff", name="plain.md").returncode, 1)
        self.assertEqual(self.check(self.GOOD, "--pin", "d07a200e9c", name="plain.md").returncode, 0)

    def test_pin_from_file_name(self):
        text = self.GOOD.replace("pin `d07a200e9c`", "baseline")
        self.assertEqual(self.check(text, name="g1-impact-necro-d07a200e9c-x.md").returncode, 0)


if __name__ == "__main__":
    warnings.simplefilter("ignore")
    unittest.main(verbosity=1)
