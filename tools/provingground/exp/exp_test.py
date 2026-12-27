#!/usr/bin/env python3
"""Tests for manifest.py and launch.sh: fake slots (agentrun), fake load, no game. Run: python3 -I tools/provingground/exp/exp_test.py"""
import copy
import json
import os
import stat
import subprocess
import sys
import tempfile
import unittest

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
import manifest as mf  # noqa: E402

ARMS = """allow bot.deathPauseResumeMin
arm ctl ROW bot.deathPauseResumeMin=30 declared=bot.deathPauseResumeMin
arm trt ROW bot.deathPauseResumeMin=30,new.knob=1 declared=new.knob
"""
BASE = {
    "version": "didle.manifest/1", "experiment": "t-exp1", "claim": "does new.knob reduce life lost per kill; stop if not",
    "pin": "a" * 40,
    "start": {"load_max": 30, "max_arms": 1, "hidden": True, "nice": 19, "ttl_s": 600},
    "stop": {"read_min": 600, "enforce": True},
    "env": {"ANDY_LONG_RUN": "yes"},
    "arms": [
        {"arm": "ctl", "row": "ROW", "class": "Sorceress", "knobs": {"bot.deathPauseResumeMin": 30}, "seeds": 1, "cap_vmin": 4500, "sentinel": True},
        {"arm": "trt", "row": "ROW", "class": "Sorceress", "knobs": {"bot.deathPauseResumeMin": 30, "new.knob": 1}, "seeds": 2, "cap_vmin": 4500},
    ],
}

FAKE_AGENTRUN = r"""#!/bin/bash
# fake slot: logs the call and the cap env, registers a record for a short sleeper (the "arm")
echo "$* | cap=${ANDY_CAP_VMIN:-} knobs=${D2SCEN_KNOBS:-} out=$ANDY_OUT sha=$(cat "$ANDY_OUT/MANIFEST.sha256" 2>/dev/null) arm1=$(grep -c '^arm ' "$ANDY_OUT/ARM.txt" 2>/dev/null) running=$FAKE_RUNNING" >> "$FAKE_LOG"
agent=$1
mkdir -p "$D2D_PROCS_DIR/$agent"
sleep 0.4 &
echo "$! x" > "$D2D_PROCS_DIR/$agent/$!"
wait
"""

# arm that keeps a run folder with a bot log whose newest pace line is at $FAKE_PACE_MIN game minutes (seed 102 already has its signals)
FAKE_AGENTRUN_LOG = r"""#!/bin/bash
agent=$1; seed=${agent##*-}; d=$ANDY_OUT/run-$seed
mkdir -p "$d/out" "$D2D_PROCS_DIR/$agent"
echo "seed $seed" > "$d/RUN.txt"
echo "{\"msg\":\"pace\",\"virtual\":$((FAKE_PACE_MIN * 60000000000))}" > "$d/out/x.bot.log"
[ "$seed" != 102 ] || echo '{}' > "$d/SIGNALS.min600.json"
sleep 1.5 &
echo "$! x" > "$D2D_PROCS_DIR/$agent/$!"
wait
"""


class T(unittest.TestCase):
    def setUp(self):
        self.d = tempfile.mkdtemp()
        self.p = lambda n: os.path.join(self.d, n)
        open(self.p("arms.txt"), "w").write(ARMS)
        json.dump({"pool": {"registered_before_any_run": True, "seeds": [101, 102, 103, 104, 105]}}, open(self.p("pool.json"), "w"))
        self.tree = self.p("tree")
        os.makedirs(os.path.join(self.tree, "data/seeds"))
        json.dump({"x": {"seeds": [900]}}, open(os.path.join(self.tree, "data/seeds/heldout.json"), "w"))
        for c in (["init", "-q"], ["add", "-A"], ["-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qm", "x"]):
            subprocess.run(["git", "-C", self.tree] + c, check=True, capture_output=True)
        self.pin = subprocess.run(["git", "-C", self.tree, "rev-parse", "HEAD"], capture_output=True, text=True).stdout.strip()
        self.m = copy.deepcopy(BASE)
        self.m["pin"] = self.pin
        self.m["tree"] = self.tree
        for n, body in (("agentrun", FAKE_AGENTRUN), ("stopread", "#!/bin/bash\necho \"$*\" >> \"$FAKE_LOG.stop\"\n"),
                        ("andyrecert", "#!/bin/bash\n")):
            open(self.p(n), "w").write(body)
            os.chmod(self.p(n), 0o755)
        pin8 = mf.re.search(r'"commit": *"([0-9a-f]{8})', open(os.path.join(HERE, "..", "..", "..", "release", "fork-pins.json")).read()).group(1)
        self.engine = self.p("d2d.t-%s-linuxbuild" % pin8)
        open(self.engine, "w").write("#!/bin/sh\n")
        os.chmod(self.engine, 0o755)
        os.makedirs(self.p("pgdata"))
        open(self.p("reap"), "w").write("#!/bin/bash\necho \"$*\" >> \"$FAKE_LOG.reap\"\n")
        os.chmod(self.p("reap"), 0o755)
        open(self.p("load.txt"), "w").write("40\n10\n")
        open(self.p("load.sh"), "w").write('#!/bin/bash\nf=%s\nl=$(head -1 "$f"); [ "$(wc -l < "$f")" -le 1 ] || sed -i 1d "$f"; echo "$l"\n' % self.p("load.txt"))
        os.chmod(self.p("load.sh"), 0o755)

    def bad(self, m=None):
        return mf.validate(m or self.m, self.p("arms.txt"))

    def write(self, m=None):
        json.dump(m or self.m, open(self.p("m.json"), "w"))
        return self.p("m.json")

    def run_launch(self, *args, **kw):
        env = dict(os.environ, EXP_AGENTRUN=self.p("agentrun"), EXP_STOPREAD=self.p("stopread"), EXP_ANDYRECERT=self.p("andyrecert"),
                   EXP_LOAD_CMD=self.p("load.sh"), EXP_SLEEP="sleep", EXP_POLL="0.1", EXP_POOL=self.p("pool.json"), EXP_ARMS=self.p("arms.txt"),
                   EXP_LEDGER=self.p("ledger.jsonl"), D2D_PROCS_DIR=self.p("procs"), FAKE_LOG=self.p("log.txt"), EXP_MAX_WAIT_S="60",
                   EXP_AGENTREAP=self.p("reap"), EXP_START_WAIT="3", PG_D2D_BIN=self.engine, PG_DATA=self.p("pgdata"))
        env.pop("ANDY_WIN_END", None)
        env.update(kw)
        return subprocess.run(["bash", os.path.join(HERE, "launch.sh"), self.write()] + list(args), capture_output=True, text=True, env=env, timeout=60)

    def test_valid_manifest(self):
        self.assertEqual(self.bad(), [])

    def test_refuses_unenforceable(self):
        cases = [
            ("no cap", lambda m: m["arms"][0].pop("cap_vmin")),
            ("float cap", lambda m: m["arms"][0].__setitem__("cap_vmin", 10.5)),
            ("fresh 6000", lambda m: m["arms"][0].__setitem__("cap_vmin", 6000)),
            ("read at 300", lambda m: m["stop"].__setitem__("read_min", 300)),
            ("gate 50", lambda m: m["start"].__setitem__("load_max", 50)),
            ("not hidden", lambda m: m["start"].__setitem__("hidden", False)),
            ("nice 0", lambda m: m["start"].__setitem__("nice", 0)),
            ("no max_arms", lambda m: m["start"].pop("max_arms")),
            ("unknown key", lambda m: m.__setitem__("gpu", 1)),
            ("two sentinels", lambda m: m["arms"][1].__setitem__("sentinel", True)),
            ("no sentinel", lambda m: m["arms"][0].__setitem__("sentinel", False)),
            ("undeclared arm", lambda m: m["arms"][0].__setitem__("arm", "nope")),
            ("knobs differ", lambda m: m["arms"][1]["knobs"].__setitem__("other.knob", 1)),
            ("owned env", lambda m: m["env"].__setitem__("ANDY_CAP_VMIN", "9")),
            ("no claim", lambda m: m.__setitem__("claim", "")),
            ("bad pin", lambda m: m.__setitem__("pin", "HEAD")),
            ("zero seeds", lambda m: m["arms"][0].__setitem__("seeds", 0)),
        ]
        for name, mut in cases:
            m = copy.deepcopy(self.m)
            mut(m)
            self.assertTrue(self.bad(m), name)

    def test_stall_block_refusals(self):
        cases = [
            ("unknown key", {"lines": 60, "bogus": 1}),
            ("lines low", {"lines": 5}),
            ("lines high", {"lines": 301}),
            ("lines missing", {"v2": True}),
            ("lines float", {"lines": 60.5}),
            ("v2 string", {"lines": 60, "v2": "yes"}),
            ("bad signal", {"lines": 60, "signals": "xp,mana"}),
            ("zero wait", {"lines": 60, "wait_lines": 0}),
        ]
        for name, sb in cases:
            m = copy.deepcopy(self.m)
            m["stall"] = sb
            self.assertTrue(self.bad(m), name)
        m = copy.deepcopy(self.m)
        m["stall"] = {"v2": True, "lines": 120, "signals": "xp,gold,kills", "min_lines": 60, "wait_lines": 180, "silent_min": 8}
        self.assertEqual(self.bad(m), [])
        for k in ("D2SCEN_STALL_V2", "D2SCEN_STALL_LINES", "D2SCEN_STALL_SIGNALS", "D2SCEN_STALL_MIN_LINES",
                  "D2SCEN_STALL_WAIT_LINES", "D2SCEN_STALL_SILENT_MIN"):
            m = copy.deepcopy(self.m)
            m["env"][k] = "1"
            self.assertTrue(self.bad(m), k)

    def test_stall_env_only_with_block(self):
        r = self.run_launch()
        self.assertEqual(r.returncode, 0, r.stderr)
        self.assertNotIn("STALL", r.stdout)
        self.m["stall"] = {"v2": True, "lines": 120, "signals": "xp,gold", "min_lines": 50, "wait_lines": 170, "silent_min": 9}
        r = self.run_launch()
        self.assertEqual(r.returncode, 0, r.stderr)
        for kv in ("D2SCEN_STALL_V2=1", "D2SCEN_STALL_LINES=120", "D2SCEN_STALL_SIGNALS=xp,gold", "D2SCEN_STALL_MIN_LINES=50",
                   "D2SCEN_STALL_WAIT_LINES=170", "D2SCEN_STALL_SILENT_MIN=9"):
            self.assertEqual(r.stdout.count(kv), 3, kv)  # one env line per arm run (3 seeds)
        self.m["stall"] = {"lines": 90}
        r = self.run_launch()
        self.assertIn("D2SCEN_STALL_LINES=90", r.stdout)
        self.assertNotIn("D2SCEN_STALL_V2", r.stdout)

    def test_dry_run_prints_and_changes_nothing(self):
        r = self.run_launch()
        self.assertEqual(r.returncode, 0, r.stderr)
        self.assertIn("DRY RUN", r.stdout)
        self.assertEqual(r.stdout.count("ANDY_CAP_VMIN=4500"), 3)
        self.assertIn("nice -n 19", r.stdout)
        self.assertIn("D2SCEN_KNOBS=bot.deathPauseResumeMin=30,new.knob=1", r.stdout)
        self.assertIn("ANDY_LONG_RUN=yes", r.stdout)
        self.assertIn("andyrecert-ROW-101", r.stdout)
        self.assertFalse(os.path.exists(self.p("ledger.jsonl")))
        self.assertFalse(os.path.exists(self.p("log.txt")))

    def test_sentinel_is_one_run_not_one_arm(self):
        self.m["arms"][0]["seeds"] = 3
        self.m["arms"][1]["seeds"] = 1
        r = self.run_launch("--go", "--out", self.p("out"))
        self.assertEqual(r.returncode, 0, r.stdout + r.stderr)
        arm = open(os.path.join(self.p("out"), "ARM.txt")).read()
        self.assertEqual(arm.count("sentinel yes"), 1)
        self.assertEqual(open(os.path.join(self.p("out"), "SENTINEL")).read().strip(), "ROW-101")

    def test_dry_run_sentinel_printed_once(self):
        self.m["arms"][0]["seeds"] = 3
        self.m["arms"][1]["seeds"] = 1
        r = self.run_launch()
        self.assertEqual(r.returncode, 0, r.stderr)
        self.assertEqual(r.stdout.count("sentinel=1"), 1)
        self.assertEqual(r.stdout.count("sentinel=0"), 3)
        self.assertIn("arm ctl seed 101 sentinel=1", r.stdout)

    def test_refused_manifest_starts_nothing(self):
        self.m["arms"][0].pop("cap_vmin")
        r = self.run_launch("--go")
        self.assertEqual(r.returncode, 1)
        self.assertIn("REFUSED", r.stderr)
        self.assertFalse(os.path.exists(self.p("ledger.jsonl")) or os.path.exists(self.p("log.txt")))

    def test_go_hash_before_first_arm_cap_and_arm_limit(self):
        out = self.p("out")
        r = self.run_launch("--go", "--out", out)
        self.assertEqual(r.returncode, 0, r.stdout + r.stderr)
        log = open(self.p("log.txt")).read().splitlines()
        self.assertEqual(len(log), 3)
        h = mf.manifest_hash(self.m)
        for l in log:
            self.assertIn("sha=" + h, l)  # MANIFEST.sha256 existed when the arm started
            self.assertIn("arm1=3", l)  # ARM.txt already listed every arm
            self.assertIn("cap=4500", l)
        self.assertIn("ARM.txt", os.listdir(out))
        self.assertIn(h, open(os.path.join(out, "ARM.txt")).read())
        self.assertEqual(open(os.path.join(out, "SENTINEL")).read().strip(), "ROW-101")
        ledger = [json.loads(x) for x in open(self.p("ledger.jsonl"))]
        self.assertEqual([x["seed"] for x in ledger], [101, 102, 103])
        self.assertTrue(all(x["manifest"] == h for x in ledger))
        self.assertTrue(os.path.exists(self.p("log.txt.stop")))  # stopread enforce ran
        self.assertIn("cap-min 4500", open(self.p("log.txt.stop")).read().replace("--cap-min ", "cap-min "))
        self.assertIn("gate: load 40", r.stdout)  # the load gate waited once
        self.assertIn("andyrecert-ROW-101", log[0])
        self.assertIn("knobs=bot.deathPauseResumeMin=30,new.knob=1", log[1])

    def test_max_arms_limits_concurrency(self):
        # arm lifetime 0.4 s, poll 0.1 s: with max_arms 1 the next arm cannot start while the first sleeps
        import time
        t = time.time()
        r = self.run_launch("--go", "--out", self.p("out"))
        self.assertEqual(r.returncode, 0, r.stderr)
        self.assertGreater(time.time() - t, 0.4 * 2)  # three arms in series

    def test_double_draw_refused(self):
        self.assertEqual(self.run_launch("--go", "--out", self.p("o1")).returncode, 0)
        r = self.run_launch("--go", "--out", self.p("o2"))
        self.assertEqual(r.returncode, 1)
        self.assertIn("already drew seeds", r.stderr)
        self.assertEqual(len(open(self.p("log.txt")).read().splitlines()), 3)  # no second start

    def test_wrong_tree_pin_refused(self):
        self.m["pin"] = "b" * 40
        r = self.run_launch("--go", "--out", self.p("o"))
        self.assertEqual(r.returncode, 1)
        self.assertIn("not at the pin", r.stderr)

    def test_explicit_unregistered_seed_refused(self):
        self.m["arms"][1]["seeds"] = [77]
        r = self.run_launch("--out", self.p("o"))
        self.assertEqual(r.returncode, 1)
        self.assertIn("not registered", r.stderr)

    def test_engine_env_refused_naming_the_variable(self):
        good = {"PG_D2D_BIN": self.engine, "PG_DATA": self.p("pgdata")}
        self.assertEqual(mf.engine_check(self.m, good), [])
        r = mf.engine_check(self.m, {"PG_DATA": self.p("pgdata")})
        self.assertTrue(r and "PG_D2D_BIN" in r[0], r)
        r = mf.engine_check(self.m, dict(good, PG_D2D_BIN=self.p("d2d.deadbeef")))
        self.assertTrue(any("PG_D2D_BIN" in x and "shipped engine" in x for x in r), r)
        r = mf.engine_check(self.m, dict(good, PG_D2D_BIN=self.engine + "x"))
        self.assertTrue(any("existing executable" in x for x in r), r)
        r = mf.engine_check(self.m, dict(good, PG_DATA=self.p("nope")))
        self.assertTrue(any("PG_DATA" in x for x in r), r)
        r = mf.engine_check(self.m, dict(good, ANDY_WIN_END="12:00", ANDY_LONG_RUN="yes"))
        self.assertTrue(any("ANDY_I_HAVE_OWNER_GO" in x for x in r), r)
        self.m["env"]["ANDY_I_HAVE_OWNER_GO"] = "yes"
        self.assertEqual(mf.engine_check(self.m, dict(good, ANDY_WIN_END="12:00")), [])
        os.makedirs(self.p("bin"))
        os.rename(self.engine, os.path.join(self.p("bin"), os.path.basename(self.engine)))
        self.assertEqual(mf.engine_check(self.m, {"LABFORK": self.d, "PG_DATA": self.p("pgdata")}), [])

    def test_launch_refuses_without_engine(self):
        r = self.run_launch("--go", "--out", self.p("o"), PG_D2D_BIN="")
        self.assertEqual(r.returncode, 1)
        self.assertIn("PG_D2D_BIN", r.stderr)
        self.assertFalse(os.path.exists(self.p("log.txt")) or os.path.exists(self.p("ledger.jsonl")))

    def test_arm_failing_at_start_stops_the_night(self):
        # fake slot that registers, prints the andyrecert: error like the real arm 1 of the first night, and exits at once
        open(self.p("agentrun"), "w").write(FAKE_AGENTRUN.replace("sleep 0.4 &", 'echo "andyrecert: PG_D2D_BIN must be a build of the shipped engine x, got \'\'" >&2\nsleep 0.2 &'))
        import time
        t = time.time()
        r = self.run_launch("--go", "--out", self.p("o"))
        self.assertEqual(r.returncode, 1, r.stdout + r.stderr)
        self.assertLess(time.time() - t, 20)
        self.assertIn("failed to start: andyrecert: PG_D2D_BIN must be", r.stderr)
        self.assertEqual(len(open(self.p("log.txt")).read().splitlines()), 1)  # arm 2 never started
        reaped = open(self.p("log.txt.reap")).read().split()
        self.assertEqual(reaped, ["andyrecert-ROW-101", "andyrecert-ROW-102", "andyrecert-ROW-103"])

    def signals_run(self, pace):
        open(self.p("agentrun"), "w").write(FAKE_AGENTRUN_LOG)
        open(self.p("rm"), "w").write('#!/bin/bash\necho "$*" >> "$FAKE_LOG.rm"; echo {} > "${@: -1}/SIGNALS.min600.json"\n')
        os.chmod(self.p("rm"), 0o755)
        return self.run_launch("--go", "--out", self.p("out"), EXP_ROWMETRICS_CMD=self.p("rm"), FAKE_PACE_MIN=str(pace), EXP_START_WAIT="5")

    def test_signals_written_once_per_arm_at_minute_600(self):
        r = self.signals_run(601)
        self.assertEqual(r.returncode, 0, r.stdout + r.stderr)
        calls = open(self.p("log.txt.rm")).read().splitlines()
        self.assertEqual(len(calls), 2, calls)  # seeds 101 and 103; 102 already has SIGNALS.min600.json
        self.assertTrue(all(c.startswith("--panel --write-signals ") for c in calls))
        self.assertFalse(any("run-102" in c for c in calls))

    def test_signals_not_written_below_minute_600(self):
        r = self.signals_run(599)
        self.assertEqual(r.returncode, 0, r.stdout + r.stderr)
        self.assertFalse(os.path.exists(self.p("log.txt.rm")))


if __name__ == "__main__":
    unittest.main()
