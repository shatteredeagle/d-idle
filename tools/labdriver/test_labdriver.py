import json
import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import compare  # noqa: E402
import core  # noqa: E402
import hosts  # noqa: E402
from core import Driver, Host, Progress, Row  # noqa: E402


class Clock:
    def __init__(self):
        self.t = 1000.0

    def __call__(self):
        return self.t


def results_json(row, cls="Paladin", seed=1, killed=True, rowhash="r1", tree="abc"):
    return {"results": [{"id": row, "class": cls, "seed": seed, "status": "GREEN", "virtual_min": 500.0, "wall_sec": 1200,
                         "official": {"bot_commit": tree, "row_sha256": rowhash, "label": "Earned"},
                         "asserts": [{"kind": "boss_killed", "ok": killed}], "state": {"level": 18, "writes_after_start": 0}}]}


class Fake(Host):
    """A fake host: a script of what each poll sees."""

    def __init__(self, name, trust_alive=True, cap=1):
        self.name, self.trust_alive, self.cap = name, trust_alive, cap
        self.n = 0
        self.alive_ = {}
        self.rc_ = {}
        self.prog = {}
        self.res = {}
        self.cfg = {}
        self.killed, self.signals, self.starts, self.orph = [], [], [], []

    def capacity(self): return self.cap
    def orphans(self): return self.orph

    def start(self, row, cap_s):
        self.n += 1
        h = f"{self.name}{self.n}"
        self.starts.append((row.key, cap_s))
        self.alive_[h] = True
        return h

    def alive(self, h): return self.alive_.get(h, False)
    def rc(self, h): return self.rc_.get(h)
    def progress(self, h): return self.prog.get(h)
    def config_hash(self, h): return self.cfg.get(h)
    def fetch(self, h): return self.res.get(h)
    def kill(self, h): self.killed.append(h); self.alive_[h] = False
    def signal(self, h, s): self.signals.append((h, s))


def make(rows, hs, **kw):
    clock, logs = Clock(), []
    d = Driver(hs, core.parse_queue(rows), {}, clock, logs.append, **kw)
    return d, clock, logs


Q = "level.a Paladin 1\n"


class Queue(unittest.TestCase):
    def test_parse(self):
        rs = core.parse_queue("# c\n[m4]\nlevel.a Paladin 1 nofloor\n[worker]\nlevel.b Sorceress 2\n")
        self.assertEqual([(r.host, r.arm, r.key) for r in rs], [("m4", "nofloor", "level.a@1"), ("worker", "control", "level.b@2")])

    def test_polluted_row_names(self):
        for bad in ("level.a@2742 Paladin 1", "level.a;rm Paladin 1", "20261208-081339-916eb-a42dcf/level Paladin 1", "x Paladin one"):
            with self.assertRaises(core.QueueError, msg=bad):
                core.parse_queue(bad)
        with self.assertRaises(core.QueueError):
            core.parse_queue("a Paladin 1\na Paladin 1")


class Watchdog(unittest.TestCase):
    def setUp(self):
        self.o = Fake("worker")
        self.d, self.c, self.log = make(Q, [self.o])

    def test_progress_keeps_a_long_run_alive_past_any_ttl(self):
        self.d.tick()
        for i in range(1, 40):   # 40 x 30 min = 20 h, under the 24 h cap, never idle for 45 min
            self.c.t += 1800
            self.o.prog["worker1"] = Progress(10, 1000 * i, i * 30.0)
            self.d.tick()
        self.assertEqual(self.d.job("level.a@1")["state"], "running")
        self.assertEqual(self.o.killed, [])

    def test_stall_kills_and_counts_a_try(self):
        self.d.tick()
        self.o.prog["worker1"] = Progress(5, 10, 10)
        self.c.t += 600; self.d.tick()
        self.c.t += core.DEFAULTS["stall_s"] + 1; self.d.tick()
        j = self.d.job("level.a@1")
        self.assertEqual((self.o.killed, j["tries"], j["state"]), (["worker1"], 1, "running"))   # killed, requeued and restarted at once
        self.assertTrue(any("STALL" in l and "counted as a try" in l for l in self.log))

    def test_hard_cap_is_logged_as_ttl_and_not_a_try(self):
        self.d.tick()
        for i in range(1, 60):
            self.c.t += 1800
            self.o.prog["worker1"] = Progress(10, i, i)
            self.d.tick()
            if self.o.killed:
                break
        j = self.d.job("level.a@1")
        self.assertEqual((j["tries"], j["ttl_kills"]), (0, 1))
        self.assertTrue(any(l.startswith("TTL") and "not a try" in l for l in self.log))

    def test_ttl_giveup_after_three(self):
        d, c, log = make(Q, [Fake("worker")], cfg={"cap_s": {"worker": 100, "m4": 100}, "stall_s": 10**9})
        for _ in range(8):
            d.tick(); c.t += 101; d.tick()
        self.assertEqual(d.job("level.a@1")["state"], "giveup")
        self.assertEqual(d.job("level.a@1")["tries"], 0)

    def test_cap_passed_to_the_host_start(self):
        self.d.tick()
        self.assertEqual(self.o.starts, [("level.a@1", 24 * 3600)])

    def test_paused_time_does_not_age_a_job(self):
        self.d.tick()
        self.d.pause()
        self.assertEqual(self.o.signals, [("worker1", "STOP")])
        for _ in range(100):
            self.c.t += 1800; self.d.tick()   # 50 h paused
        self.assertEqual(self.o.killed, [])
        self.d.resume()
        self.assertEqual(self.o.signals[-1], ("worker1", "CONT"))
        self.c.t += 600; self.d.tick()
        self.assertEqual(self.o.killed, [])

    def test_no_new_starts_while_paused(self):
        d, c, log = make("a Paladin 1\nb Paladin 2\n", [Fake("worker", cap=1)], cfg={"slots": {"worker": 1, "m4": 1}})
        d.pause(); d.tick()
        self.assertEqual(d.hosts["worker"].starts, [])


class Finished(unittest.TestCase):
    def test_m4_partial_dir_is_not_finished(self):
        m = Fake("m4", trust_alive=False)
        d, c, log = make(Q, [m])
        d.tick()
        m.alive_["m41"] = False                      # the flaky listing says "not running"
        m.res["m41"] = {"results": []}               # and a partial dir is fetchable but has no rc line
        c.t += 60; m.prog["m41"] = Progress(3, 5, 3); d.tick()
        self.assertEqual(d.job("level.a@1")["state"], "running")
        self.assertEqual(d.job("level.a@1")["tries"], 0)
        self.assertTrue(any("partial-dir" in l for l in log))
        m.rc_["m41"] = 0; m.res["m41"] = results_json("level.a")
        c.t += 60; d.tick()
        self.assertEqual(d.job("level.a@1")["state"], "done")

    def test_m4_unlisted_job_still_hits_the_watchdog(self):
        m = Fake("m4", trust_alive=False)
        d, c, log = make(Q, [m], cfg={"stall_s": 100})
        d.tick(); m.alive_["m41"] = False
        c.t += 101; d.tick()
        self.assertEqual(m.killed, ["m41"])

    def test_worker_process_gone_without_rc_is_infra_fail_with_retries(self):
        o = Fake("worker")
        d, c, log = make(Q, [o])
        for i in range(1, 4):
            d.tick()
            o.alive_[f"worker{i}"] = False
            d.tick()
        j = d.job("level.a@1")
        self.assertEqual((j["tries"], j["state"]), (3, "giveup"))   # first attempt plus two retries
        self.assertEqual(len(o.starts), 3)

    def test_results_json_is_final_even_when_red(self):
        o = Fake("worker")
        d, c, log = make(Q, [o])
        d.tick(); o.rc_["worker1"] = 0; o.res["worker1"] = results_json("level.a", killed=False); d.tick()
        self.assertEqual(d.job("level.a@1")["state"], "done")
        self.assertTrue(d.done())
        self.assertEqual(len(o.starts), 1)
        self.assertFalse(d.s["results"][0]["boss_killed"])

    def test_result_bound_to_row_class_seed_host_tree(self):
        o = Fake("worker")
        d, c, log = make(Q, [o])
        d.tick(); o.rc_["worker1"] = 0; o.res["worker1"] = results_json("level.a", tree="t9", rowhash="h"); d.tick()
        r = d.s["results"][0]
        self.assertEqual((r["row"], r["class"], r["seed"], r["arm"], r["host"], r["tree"], r["row_sha256"]),
                         ("level.a", "Paladin", 1, "control", "worker", "t9", "h"))

    def test_binding_mismatch_is_rejected(self):
        o = Fake("worker")
        d, c, log = make(Q, [o])
        d.tick(); o.rc_["worker1"] = 0; o.res["worker1"] = results_json("level.OTHER"); d.tick()
        self.assertEqual(d.s["results"], [])
        self.assertTrue(any("REJECTED" in l and "BINDING MISMATCH" in l for l in log))

    def test_rc_line_parse(self):
        self.assertEqual(core.parse_rc("tip x\nrc 124\n"), 124)
        self.assertIsNone(core.parse_rc("tip x\nhost m4\n"))
        self.assertIsNone(core.parse_rc("tip x\nrcx 1\n"))


class Slots(unittest.TestCase):
    def test_slot_caps_per_host_and_host_sections(self):
        o, m = Fake("worker", cap=1), Fake("m4", cap=1)
        d, c, log = make("[worker]\na Paladin 1\nb Paladin 2\nc Paladin 3\n[m4]\nd Paladin 4\ne Paladin 5\n", [o, m], cfg={"slots": {"worker": 2, "m4": 1}})
        d.tick()
        self.assertEqual([k for k, _ in o.starts], ["a@1", "b@2"])
        self.assertEqual([k for k, _ in m.starts], ["d@4"])

    def test_zero_capacity_and_orphans_block_a_start(self):
        o = Fake("worker", cap=0)
        d, c, log = make(Q, [o]); d.tick()
        self.assertEqual(o.starts, [])
        o.cap = 1; o.orph = ["d2d pid 7"]; d.tick()
        self.assertEqual(o.starts, [])
        o.orph = []; d.tick()
        self.assertEqual(len(o.starts), 1)


ARMS = {"nofloor": {"knob": "potion.floor", "value": 0}}


class Assertions(unittest.TestCase):
    def test_refuses_treatment_not_applied(self):
        o = Fake("worker")
        d, c, log = make("a Paladin 1 nofloor\n", [o], arms=ARMS, probe=lambda r: {"potion.floor": 3})
        d.tick()
        self.assertEqual((o.starts, d.job("a@1")["state"]), ([], "refused"))
        self.assertTrue(any("REFUSED" in l and "potion.floor" in l for l in log))

    def test_refuses_control_that_already_carries_the_treatment(self):
        o = Fake("worker")
        d, c, log = make("a Paladin 1\n", [o], arms=ARMS, probe=lambda r: {"potion.floor": 0})
        d.tick()
        self.assertEqual(d.job("a@1")["state"], "refused")

    def test_stub_hook_warns_and_starts(self):
        o = Fake("worker")
        d, c, log = make("a Paladin 1 nofloor\n", [o], arms=ARMS)
        d.tick()
        self.assertEqual(len(o.starts), 1)
        self.assertTrue(any("WARN" in l for l in log))

    def test_post_start_hash_mismatch_aborts(self):
        o = Fake("worker")
        d, c, log = make("a Paladin 1 nofloor\n", [o], arms=ARMS, probe=lambda r: {"potion.floor": 0})
        d.tick()
        o.cfg["worker1"] = "deadbeef"; c.t += 60; d.tick()
        self.assertEqual(o.killed, ["worker1"])
        self.assertEqual((d.job("a@1")["state"], d.job("a@1")["tries"]), ("refused", 0))

    def test_post_start_hash_match_is_verified_once(self):
        o = Fake("worker")
        d, c, log = make("a Paladin 1 nofloor\n", [o], arms=ARMS, probe=lambda r: {"potion.floor": 0})
        d.tick()
        o.cfg["worker1"] = core.config_hash({"potion.floor": 0}); c.t += 60; d.tick()
        self.assertEqual(o.killed, [])
        self.assertFalse(d.job("a@1")["config_pending"])

    def test_post_start_missing_hash_aborts_after_the_wait(self):
        o = Fake("worker")
        d, c, log = make("a Paladin 1 nofloor\n", [o], arms=ARMS, probe=lambda r: {"potion.floor": 0})
        d.tick(); o.prog["worker1"] = Progress(1, 1, 1)
        c.t += core.DEFAULTS["config_wait_s"] + 1; d.tick()
        self.assertEqual(o.killed, ["worker1"])


class Adapters(unittest.TestCase):
    def test_m4_start_parses_job_id_and_busy_is_an_error(self):
        h = hosts.M4Host({"m4_ssh": "x"}, run=lambda cmd, t=60: (0, "20261209-090021-24c2f2-f9e22a\nmore\n"))
        self.assertEqual(h.start(Row("a", "Paladin", 1), 100), "20261209-090021-24c2f2-f9e22a")
        busy = hosts.M4Host({"m4_ssh": "x"}, run=lambda cmd, t=60: (75, "m4 busy"))
        with self.assertRaises(RuntimeError):
            busy.start(Row("a", "Paladin", 1), 100)

    def test_m4_rc_only_from_the_rc_line(self):
        h = hosts.M4Host({"m4_ssh": "x"}, run=lambda cmd, t=60: (0, "tip abc\nhost m4\n"))
        self.assertIsNone(h.rc("j"))
        h = hosts.M4Host({"m4_ssh": "x"}, run=lambda cmd, t=60: (0, "tip abc\nrc 0\n"))
        self.assertEqual(h.rc("j"), 0)

    def test_progress_parse_takes_the_last_minute_line(self):
        t = '{"msg":"minute","clvl":3,"xp":10,"age":5}\nnoise\n{"msg":"minute","clvl":4,"xp":99,"age":6}\n{"msg":"other"}\n'
        self.assertEqual(core.parse_progress(t).tup(), (4, 99, 6.0))
        self.assertIsNone(core.parse_progress("nothing"))


def rec(row, arm="control", seed=1, host="worker", tree="t1", killed=True, rowhash="h", cls="Paladin", writes=0):
    return {"row": row, "arm": arm, "seed": seed, "host": host, "tree": tree, "boss_killed": killed, "row_sha256": rowhash, "class": cls,
            "status": "GREEN", "vmin": 500.0, "clvl": 18, "writes_after_start": writes, "job": "j", "config_hash": ""}


class Compare(unittest.TestCase):
    def test_kill_comes_from_boss_killed_not_a_log_line(self):
        out = compare.render([rec("a", killed=True), rec("a", seed=2, killed=False), rec("a", seed=3, killed=None)])
        self.assertIn("kill=1/3", out)
        self.assertIn("UNKNOWN", out)
        self.assertIn("host=worker build=t1", out)

    def test_confound_host_and_build(self):
        out = compare.render([rec("a"), rec("a-x", arm="x", host="m4", tree="t2")])
        self.assertIn("CONFOUND: Paladin arm x ran on host ['m4']", out)
        self.assertIn("CONFOUND: Paladin arm x ran on tree ['t2']", out)

    def test_no_confound_when_same_host_and_build(self):
        self.assertNotIn("CONFOUND", compare.render([rec("a"), rec("a-x", arm="x")]))

    def test_mixed_hosts_inside_one_arm(self):
        out = compare.render([rec("a"), rec("a", seed=2, host="m4", tree="t2")])
        self.assertIn("MIXED: Paladin arm control pools host ['m4', 'worker']", out)

    def test_polluted_row_name(self):
        out = compare.render([rec("a", rowhash="h1"), rec("a", seed=2, rowhash="h2")])
        self.assertIn("POLLUTED: row name a carries 2", out)

    def test_cheated_flag_and_arms_not_pooled(self):
        out = compare.render([rec("a", writes=3), rec("a-x", arm="x")])
        self.assertIn("CHEATED seeds 1", out)
        self.assertEqual(out.count("[Paladin /"), 2)


class Phase2bParity(unittest.TestCase):
    """The behaviours of phase2b.sh and the wave scripts that the first labdriver lacked (docs/process/labdriver-migration.md)."""

    def test_host_ttl_end_without_results_is_a_ttl_not_a_try(self):
        o = Fake("worker")
        d, c, log = make(Q, [o], cfg={"cap_s": {"worker": 1000, "m4": 1000}, "stall_s": 10**9})
        d.tick()
        c.t += 800; o.prog["worker1"] = Progress(12, 5, 300); d.tick()
        c.t += 150; o.rc_["worker1"] = 143; d.tick()   # ended at 950 s, past cap - 300 s
        j = d.job("level.a@1")
        self.assertEqual((j["tries"], j["ttl_kills"]), (0, 1))
        self.assertTrue(any(l.startswith("TTL") and "last clvl 12" in l for l in log))

    def test_early_end_without_results_is_still_an_infra_try(self):
        o = Fake("worker")
        d, c, log = make(Q, [o], cfg={"cap_s": {"worker": 1000, "m4": 1000}, "stall_s": 10**9})
        d.tick()
        c.t += 100; o.rc_["worker1"] = 1; d.tick()
        self.assertEqual((d.job("level.a@1")["tries"], d.job("level.a@1")["ttl_kills"]), (1, 0))

    def test_third_host_ttl_gives_up(self):
        o = Fake("worker")
        d, c, log = make(Q, [o], cfg={"cap_s": {"worker": 1000, "m4": 1000}, "stall_s": 10**9})
        for i in range(1, 4):
            d.tick(); c.t += 1000; o.rc_[f"worker{i}"] = 143; d.tick()
        self.assertEqual((d.job("level.a@1")["state"], d.job("level.a@1")["tries"]), ("giveup", 0))

    def test_busy_m4_start_is_backed_off_and_never_a_try(self):
        class Busy(Fake):
            def start(self, row, cap_s):
                raise RuntimeError("start refused (rc 75, a busy M4 exits 75): busy")
        m = Busy("m4", trust_alive=False)
        d, c, log = make("a Paladin 1\n", [m])
        d.tick()
        self.assertEqual((d.job("a@1")["state"], d.job("a@1")["tries"]), ("queued", 0))
        ref = lambda: sum(1 for l in log if "refused" in l)
        self.assertEqual(ref(), 1)
        c.t += 599; d.tick()
        self.assertEqual(ref(), 1)   # inside the 10 min backoff: not asked again
        c.t += 2; d.tick()
        self.assertEqual(ref(), 2)

    def test_other_start_failure_backs_off_300s(self):
        class Bad(Fake):
            def start(self, row, cap_s):
                raise RuntimeError("no job id")
        d, c, log = make("a Paladin 1\n", [Bad("worker")])
        ref = lambda: sum(1 for l in log if "refused" in l)
        d.tick()
        c.t += 299; d.tick()
        self.assertEqual(ref(), 1)
        c.t += 2; d.tick()
        self.assertEqual(ref(), 2)

    def test_queue_reload_adds_and_trims_rows_and_keeps_state(self):
        o = Fake("worker")
        d, c, log = make("a Paladin 1\n", [o], cfg={"slots": {"worker": 1, "m4": 1}})
        d.tick()
        d.set_rows(core.parse_queue("a Paladin 1\nb Paladin 2\n"))
        self.assertEqual(d.order, ["a@1", "b@2"])
        self.assertEqual(d.job("a@1")["state"], "running")
        d.set_rows(core.parse_queue("b Paladin 2\n"))   # a vanished while running: kept until it ends
        o.rc_["worker1"] = 0; o.res["worker1"] = results_json("a", seed=1); d.tick()
        self.assertEqual(d.job("a@1")["state"], "done")
        self.assertEqual(d.order, ["b@2"])

    def test_ledger_line_per_event(self):
        import os, tempfile
        p = os.path.join(tempfile.mkdtemp(), "jobs.txt")
        o = Fake("worker")
        d, c, log = make(Q, [o], cfg={"ledger": p})
        d.tick(); o.rc_["worker1"] = 0; o.res["worker1"] = results_json("level.a"); d.tick()
        lines = open(p).read().splitlines()
        self.assertTrue(lines[0].endswith("handle=worker1 cap=86400s") and "start level.a@1" in lines[0])
        self.assertIn("done level.a@1", lines[1])

    def test_adapters_run_in_cwd_with_env_and_m4_pre(self):
        calls = []
        def run(cmd, timeout=60):
            calls.append(cmd)
            return 0, "20261210-120000-abc-def started\n"
        m = hosts.M4Host({"m4_pre": "tools/mirrorfacts.sh", "labmac": "tools/labmac.sh"}, run)
        m.start(Row("a", "Paladin", 1), 28800)
        self.assertEqual(calls[0], ["tools/mirrorfacts.sh"])
        self.assertEqual(calls[1][:6], ["tools/labmac.sh", "run", "--host", "m4", "--ttl", "28800"])
        rc, out = hosts._runner({"cwd": "/", "env": {"LABMAC_STATE": "x"}}, None)(["sh", "-c", "pwd; echo $LABMAC_STATE"], 10)
        self.assertEqual(out.split(), ["/", "x"])

    def test_migrate_keeps_ttl_kills_and_giveups(self):
        import argparse, os, tempfile, migrate
        t = tempfile.mkdtemp()
        old, sumd, new = (os.path.join(t, n) for n in ("old", "sum", "new"))
        os.makedirs(os.path.join(old, "state")); os.makedirs(sumd)
        open(os.path.join(old, "queue.txt"), "w").write("a Paladin 1\nb Paladin 2\nc Paladin 3\n")
        st = os.path.join(old, "state")
        open(os.path.join(st, "a" + "@1.ttlkills"), "w").write("2")
        open(os.path.join(st, "b" + "@2.state"), "w").write("ttlgiveup")
        open(os.path.join(st, "c" + "@3.tries"), "w").write("3")
        migrate.main(argparse.Namespace(old_state=old, old_sum=sumd, state=new, arms=None))
        j = json.load(open(os.path.join(new, "state.json")))["jobs"]
        self.assertEqual((j["a@1"]["ttl_kills"], j["a@1"]["state"]), (2, "queued"))
        self.assertEqual((j["b@2"]["state"], j["c@3"]["state"]), ("giveup", "giveup"))


if __name__ == "__main__":
    unittest.main()
