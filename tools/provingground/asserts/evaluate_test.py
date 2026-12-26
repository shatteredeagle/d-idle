#!/usr/bin/env python3
"""Offline test of evaluate.py on synthetic arms in a throwaway git repo (no game, no real logs), plus a read of stored arms when present.

  python3 -I tools/provingground/asserts/evaluate_test.py
"""
import glob
import json
import os
import re
import subprocess
import sys
import tempfile
import unittest

here = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, here)
import evaluate as ev  # noqa: E402

GIT = ["git", "-c", "user.name=T", "-c", "user.email=noreply@anthropic.com", "-c", "commit.gpgsign=false"]


def git(repo, *a):
    return subprocess.run(GIT + ["-C", repo] + list(a), check=True, capture_output=True, text=True).stdout.strip()


def minute(age):
    return json.dumps({"msg": "minute", "age": age, "clvl": 5, "kills": age, "deaths": 0, "lifeLost": 0, "gold": 10, "life": 100, "maxLife": 100}, separators=(",", ":"))


def make_arm(root, name, pin, lines, label="Earned", writes=0, verdict="GREEN", knobs="bot.deathPauseResumeMin=30", effknobs=None,
             cls="Paladin", rowid="level.x", reason="", botlog=True):
    top = os.path.join(root, name)
    out = os.path.join(top, "row-1", "out")
    os.makedirs(out)
    with open(os.path.join(top, "ARM.txt"), "w") as f:
        f.write("arm %s\ncell C\nrow %s\npin %s\nknobs %s\n" % (name, rowid, pin, knobs))
    with open(os.path.join(top, "row-1", "RUN.txt"), "w") as f:
        f.write("tip %s\nrow %s class %s seed 7\n" % (pin, rowid, cls))
    led = {"v": 1, "scenario": rowid, "class": cls, "seed": 7, "verdict": verdict, "reason": reason, "bot_commit": pin[:10]}
    if label is not None:
        led["run_label"] = label
    if writes is not None:
        led["writes_after_start"] = writes
    with open(os.path.join(out, "ledger.jsonl"), "w") as f:
        f.write(json.dumps(led) + "\n")
    with open(os.path.join(out, "x.effcfg.json"), "w") as f:
        json.dump({"schema": 1, "hash": "h", "knobs": {k: {"value": v, "source": "t"} for k, v in (effknobs or {}).items()}}, f)
    if botlog:
        with open(os.path.join(out, "x.bot.log"), "w") as f:
            f.write("\n".join(lines) + "\n")
    return top


def line(msg, **kw):
    d = {"time": "t", "level": "INFO", "msg": msg}
    d.update(kw)
    return json.dumps(d, separators=(",", ":"))


def row(card, a, **kw):
    r = {"card": card, "name": card.lower(), "merge": None, "label": "Earned", "min_arms": 1, "assert": a, "outcome": False}
    r.update(kw)
    return r


class T(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.tmp = tempfile.TemporaryDirectory()
        cls.repo = os.path.join(cls.tmp.name, "repo")
        os.makedirs(cls.repo)
        git(cls.repo, "init", "-q", "-b", "main")
        for n in ("base", "feature", "later"):
            with open(os.path.join(cls.repo, n), "w") as f:
                f.write(n)
            git(cls.repo, "add", n)
            git(cls.repo, "commit", "-q", "-m", n)
        revs = git(cls.repo, "rev-list", "--reverse", "HEAD").split()
        cls.base, cls.feature, cls.later = revs
        cls.root = os.path.join(cls.tmp.name, "night")
        os.makedirs(cls.root)

    @classmethod
    def tearDownClass(cls):
        cls.tmp.cleanup()

    def run_one(self, r, arm_kw, lines, name=None, extra_arms=()):
        d = tempfile.mkdtemp(dir=self.root)
        top = make_arm(d, name or "A1", arm_kw.pop("pin", self.later), lines, **arm_kw)
        for nm, kw, ls in extra_arms:
            make_arm(d, nm, kw.pop("pin", self.later), ls, **kw)
        arms = ev.find_arms([d])
        res = ev.evaluate([r], arms, self.repo, frozenset({"bot.deathPauseResumeMin"}))
        return res, arms

    LOG = [minute(1), line("a thing"), minute(2), minute(3), line("a thing"), line("trig")]

    def test_pass_with_evidence_fields(self):
        r = row("T1", {"kind": "count", "pattern": "a thing", "op": ">=", "n": 2}, merge=self.feature)
        res, _ = self.run_one(r, {}, self.LOG)
        self.assertEqual([x["verdict"] for x in res], ["PASS"])
        x = res[0]
        self.assertEqual((x["count"], x["first_min"], x["arm"], x["pin"], x["seed"], x["label"], x["writes_after_start"]),
                         (2, 1, "A1", self.later, 7, "Earned", 0))
        txt = ev.render(ev.arm_stats(_), res, ev.card_verdicts([r], res))
        self.assertIn("first_min=1", txt)
        self.assertIn("seed=7", txt)
        self.assertIn("writes=0", txt)

    def test_pin_lacks_merge_is_not_exercised(self):
        r = row("T2", {"kind": "count", "pattern": "a thing", "op": ">=", "n": 1}, merge=self.later)
        res, _ = self.run_one(r, {"pin": self.feature}, self.LOG)
        self.assertEqual(res[0]["verdict"], "NOT-EXERCISED")
        self.assertIn("not an ancestor", res[0]["note"])
        self.assertEqual(ev.card_verdicts([r], res)[0]["verdict"], "NOT-EXERCISED")

    def test_unknown_pin_is_not_exercised(self):
        r = row("T2b", {"kind": "count", "pattern": "a thing", "op": ">=", "n": 1}, merge=self.feature)
        res, _ = self.run_one(r, {"pin": "0" * 40}, self.LOG)
        self.assertEqual(res[0]["verdict"], "NOT-EXERCISED")
        self.assertIn("not known", res[0]["note"])

    def test_knob_must_read_on(self):
        r = row("T3", {"kind": "count", "pattern": "a thing", "op": ">=", "n": 1}, merge=self.feature, knob="x.dark")
        res, _ = self.run_one(r, {"effknobs": {"x.dark": 0}}, self.LOG)
        self.assertEqual(res[0]["verdict"], "NOT-EXERCISED")
        self.assertIn("does not read on", res[0]["note"])
        res, _ = self.run_one(r, {}, self.LOG)
        self.assertEqual(res[0]["verdict"], "NOT-EXERCISED")
        res, _ = self.run_one(r, {"effknobs": {"x.dark": 1}}, self.LOG)
        self.assertEqual(res[0]["verdict"], "PASS")

    def test_zero_assert_needs_trigger(self):
        d = tempfile.mkdtemp(dir=self.root)
        p = os.path.join(d, "t.jsonl")
        with open(p, "w") as f:
            f.write(json.dumps({"card": "T4", "name": "n", "merge": self.feature, "assert": {"kind": "count", "pattern": "bad", "op": "==", "n": 0}}) + "\n")
        with self.assertRaises(ev.TableError):
            ev.load_table(p)
        zero = {"kind": "count", "pattern": "bad", "op": "==", "n": 0}
        r = row("T4", zero, merge=self.feature, trigger={"pattern": "trig", "n": 1})
        res, _ = self.run_one(r, {}, self.LOG)  # trigger fires, no bad: PASS
        self.assertEqual(res[0]["verdict"], "PASS")
        res, _ = self.run_one(r, {}, [minute(1), line("a thing")])  # trigger never fires: absence proves nothing
        self.assertEqual(res[0]["verdict"], "NOT-EXERCISED")
        self.assertIn("not reached", res[0]["note"])
        res, _ = self.run_one(r, {}, self.LOG + [line("bad")])  # reachable and bad present
        self.assertEqual(res[0]["verdict"], "FAIL")

    def test_shortfall_without_trigger_is_not_a_fail(self):
        r = row("T5", {"kind": "count", "pattern": "nothing here", "op": ">=", "n": 1}, merge=self.feature)
        res, _ = self.run_one(r, {}, self.LOG)
        self.assertEqual(res[0]["verdict"], "NOT-EXERCISED")
        r["trigger"] = {"pattern": "trig", "n": 1}
        res, _ = self.run_one(r, {}, self.LOG)
        self.assertEqual(res[0]["verdict"], "FAIL")

    def test_wall_time_refused(self):
        for a in ({"kind": "metric", "path": "engine_health.ledger.pace", "op": ">=", "value": 1},
                  {"kind": "metric", "path": "wall_min", "op": "<", "value": 5},
                  {"kind": "count", "pattern": "x", "op": ">=", "n": 1, "unit": "wall"}):
            with self.assertRaises(ev.TableError):
                ev._check_assert(a, "t")

    def test_bundle_outcome_not_attributed(self):
        a = {"kind": "metric", "path": "deaths.count", "op": "<=", "value": 99}
        r = row("T6", a, merge=self.feature, knob="x.dark", outcome=True)
        log = [minute(1), minute(2)]
        res, _ = self.run_one(r, {"effknobs": {"x.dark": 1}}, log)  # knob on but arm ARM.txt carries no knob: bundle
        self.assertEqual(res[0]["verdict"], "NOT-EXERCISED")
        self.assertIn("bundle, not attributed", res[0]["note"])
        res, _ = self.run_one(r, {"effknobs": {"x.dark": 1}, "knobs": "bot.deathPauseResumeMin=30,x.dark=1"}, log)
        self.assertEqual(res[0]["verdict"], "PASS")
        r2 = row("T6b", a, merge=self.feature, knob="x.dark", outcome=True)  # two extra knobs: still a bundle
        res, _ = self.run_one(r2, {"effknobs": {"x.dark": 1}, "knobs": "x.dark=1,y.other=1"}, log)
        self.assertIn("bundle, not attributed", res[0]["note"])

    def test_vs_control(self):
        a = {"kind": "vs_control", "path": "deaths.count", "worse": "higher", "band": 1}
        r = row("T7", a, merge=self.feature, knob="x.dark")
        r["outcome"] = True
        die = line("character died", killer="x", area="a", lifeTrail10s="9:80,8:70")
        lines_t = [minute(1), die, die, die, minute(2)]
        lines_c = [minute(1), die, minute(2)]
        kw = {"effknobs": {"x.dark": 1}, "knobs": "bot.deathPauseResumeMin=30,x.dark=1"}
        res, _ = self.run_one(r, dict(kw), lines_t, name="T", extra_arms=[("C", {}, lines_c)])
        self.assertEqual(res[0]["verdict"], "FAIL", res)
        res, _ = self.run_one(r, dict(kw), lines_c, name="T", extra_arms=[("C", {}, lines_c)])
        self.assertEqual(res[0]["verdict"], "PASS", res)
        res, _ = self.run_one(r, dict(kw), lines_c, name="T")
        self.assertIn("no control", res[0]["note"])

    def test_red_arms_are_evaluated_and_stats(self):
        d = tempfile.mkdtemp(dir=self.root)
        make_arm(d, "G", self.later, self.LOG)
        make_arm(d, "R", self.later, self.LOG + [line("bad")], verdict="RED")
        make_arm(d, "V", self.later, [minute(1)], verdict="VOID", label=None, writes=None, reason="no measured event: stopped by request (SIGTERM)")
        make_arm(d, "V2", self.later, [minute(1)], verdict="VOID", label=None, writes=None, reason="engine died")
        make_arm(d, "B", self.later, [], verdict="BLOCKED", label="Unverified", writes=None, botlog=False)
        arms = ev.find_arms([d])
        st = ev.arm_stats(arms)
        self.assertEqual((st["started"], st["judged"], st["green"], st["red"], st["void"], st["cut"], st["blocked"]), (5, 2, 1, 1, 2, 1, 1))
        zero = {"kind": "count", "pattern": "bad", "op": "==", "n": 0}
        r = row("T8", zero, merge=self.feature, trigger={"pattern": "trig", "n": 1})
        res = ev.evaluate([r], arms, self.repo)
        by = {x["arm"]: x["verdict"] for x in res}
        self.assertEqual(by["G"], "PASS")
        self.assertEqual(by["R"], "FAIL")  # the RED arm is read
        for k in ("V", "V2", "B"):
            self.assertEqual(by[k], "NOT-EXERCISED")
        self.assertEqual(ev.card_verdicts([r], res)[0]["verdict"], "FAIL")

    def test_min_arms(self):
        r = row("T9", {"kind": "count", "pattern": "a thing", "op": ">=", "n": 1}, merge=self.feature, min_arms=2)
        res, _ = self.run_one(r, {}, self.LOG)
        self.assertEqual(ev.card_verdicts([r], res)[0]["verdict"], "NOT-EXERCISED")
        res, _ = self.run_one(r, {}, self.LOG, extra_arms=[("A2", {}, self.LOG)])
        self.assertEqual(ev.card_verdicts([r], res)[0]["verdict"], "PASS")

    def test_cheated_or_unlabelled_arm_never_passes(self):
        r = row("T10", {"kind": "count", "pattern": "a thing", "op": ">=", "n": 1}, merge=self.feature)
        for kw in ({"writes": 3}, {"label": "Unverified"}):
            res, _ = self.run_one(r, dict(kw), self.LOG)
            self.assertEqual(res[0]["verdict"], "NOT-EXERCISED")

    def test_shipped_table_loads(self):
        rows = ev.load_table(os.path.join(here, "asserts.jsonl"))
        names = {r["name"] for r in rows}
        for n in ("manatriplog", "obsdps", "palrepl", "firesorcrows", "econstall", "panel2", "bossrunmetric", "ticklogfix", "necroslstart", "slsorcdefault"):
            self.assertIn(n, names)
        for r in rows:
            self.assertTrue(r["merge"] and len(r["merge"]) == 40, r["card"])

    # assertrows1: every == 0 row must be able to fail (its pattern matches a bad line and not a good one);
    # every >= row must match a line of the shape the code writes.
    ZERO_SAMPLES = {
        "leavefall": ('"msg":"combat leave-fall","from":"crowd-abandon","to":"none"', '"msg":"combat leave-fall","from":"none","to":"none"'),
        "causefields-bot": ('"msg":"town entry","area":1,"emitter":"world","cause":"game-start"', '"msg":"town entry","area":1,"emitter":"none"'),
        "causefields-hero": ('"msg":"combat potion","kind":"healing","emitter":"guard","cause":"reflex"', '"msg":"combat potion","kind":"healing"'),
        "w-rogue": ('merc: free rogue claim blocked","inst":"x","gate":"Blood Raven quest word below cleared"', 'merc: free rogue claim blocked","inst":"x"'),
        "drinkevents": ('"msg":"potion: drank","kind":"hp","life_pct":73,"mana_pct":100,"rule":"life-line"', '"msg":"potion: drank","kind":"hp","life_pct":73'),
        "refuselog": ('"msg":"portal cast refused: x","emitter":"fight","obsKnown":true,"obsDps":9', '"msg":"portal cast refused: x","emitter":"fight"'),
        "necroband": ("planner shadow: clvl=16 class=necromancer plan=a agree=true", "planner shadow: clvl=16 class=necromancer plan=a agree=false"),
        "bossrun-elapsed-clock": ('"msg":"boss run","boss":"Andariel","elapsed":"1m7s"', '"msg":"boss run","boss":"Andariel","elapsed":"4h9m51s"'),
        "bossrun-cancel-race": ('d2d portal: context dead, not clicking","inst":"x","try":1,"cause":"bot: safety town-portal"', 'd2d portal: context dead, not clicking","inst":"x","try":1,"cause":"bot: town trip due"'),
    }

    def test_zero_rows_can_fail(self):
        rows = {r["name"]: r for r in ev.load_table(os.path.join(here, "asserts.jsonl"))}
        for name, (good, bad) in self.ZERO_SAMPLES.items():
            pat = re.compile(rows[name]["assert"]["pattern"])
            self.assertEqual(rows[name]["assert"]["op"], "==")
            self.assertFalse(pat.search(good), name)
            self.assertTrue(pat.search(bad), name)

    def test_replanboard_bound(self):
        r = {x["name"]: x for x in ev.load_table(os.path.join(here, "asserts.jsonl"))}["replanboard"]
        self.assertTrue(re.search(r["assert"]["pattern"], '"msg":"action cancelled: re-plan","why":"character level changed"'))

    def test_stored_nights(self):
        base = os.path.expanduser("~/.cache/andyrecert")
        arms = [os.path.join(base, "night-2026-12-24-AF", "SXN26709"), os.path.join(base, "night-2026-12-23-V", "SXAM6214")]
        if not all(os.path.isdir(a) for a in arms):
            self.skipTest("stored arms absent")
        repo = os.path.abspath(os.path.join(here, "..", "..", ".."))
        rows = [r for r in ev.load_table(os.path.join(here, "asserts.jsonl")) if r["card"] == "TASK-75738"]
        if subprocess.run(["git", "-C", repo, "cat-file", "-e", rows[0]["merge"]], capture_output=True).returncode != 0:
            self.skipTest("merge commit not in this clone")
        res = ev.evaluate(rows, ev.find_arms(arms), repo)
        by = {x["arm"]: x for x in res}
        self.assertEqual(by["SXN26709"]["verdict"], "PASS")
        self.assertEqual(by["SXAM6214"]["verdict"], "NOT-EXERCISED")  # pre-fix pin


if __name__ == "__main__":
    unittest.main()
