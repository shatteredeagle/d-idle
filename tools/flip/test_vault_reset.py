"""Tests for the vault clear of a flip (vault_reset.py): a fake docker over a temp directory, no container, no host.
Run: python3 -I tools/flip/test_vault_reset.py"""
import fcntl
import json
import os
import re
import shlex
import shutil
import subprocess
import sys
import tempfile
import unittest

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import flip as F  # noqa: E402
import test_flip as T  # noqa: E402
import vault_reset as VR  # noqa: E402

BIN = "/data/didle/current/bin/d2bot"


class FakeDocker:
    """The commands the vault clear sends, played over a temp tree: self.vol is the container's /data."""

    def __init__(self, root, heroes):
        self.vol = tempfile.mkdtemp(dir=root)
        self.log = []
        self.running = True
        self.verb_known = True
        for h, files in heroes.items():
            d = os.path.join(self.vol, "vaults", h, "vault")
            os.makedirs(d)
            for n, txt in files.items():
                with open(os.path.join(d, n), "w") as f:
                    f.write(txt)
        save = os.path.join(self.vol, "instances/main/d2d/config/d2d/save")
        os.makedirs(save)
        self.put(os.path.join(save, "Hero.d2s"), "save")
        os.makedirs(os.path.join(self.vol, "instances/main/state"))
        self.put(os.path.join(self.vol, "instances/main/state/tuning.json"), "{}")
        os.makedirs(os.path.join(self.vol, "didle"))
        self.put(os.path.join(self.vol, "didle/state.json"), "{}")

    @staticmethod
    def put(path, text):
        with open(path, "w") as f:
            f.write(text)

    def host(self, p):
        assert p == "/data" or p.startswith("/data/"), p
        return self.vol + p[len("/data"):]

    def x(self, args, stdin=None, timeout=120):
        self.log.append(args[:3] if args[0] != "sh" else ["sh", args[2][:60]])
        if args[0] == "docker":
            if args[1] == "inspect":
                return "d2dbot:test|vol-data|\n"
            if args[1] == "exec" and args[3] == "ls":
                return "\n".join(sorted(os.listdir(self.host(args[5])))) + "\n"
            if args[1] == "exec":  # the verb probe, without --confirm
                if not self.verb_known:
                    return "usage: d2bot ops ..."
                return "refusing without --confirm"
            if args[1] == "stop":
                self.running = False
                return ""
            if args[1] == "start":
                self.running = True
                return ""
        if args[0] == "sh":
            script = args[2]
            if script.startswith("docker cp"):
                return self.cp(shlex.split(script))
            if script.startswith("docker run"):
                return self.run(shlex.split(script))
            return subprocess.run(["sh", "-c", script], capture_output=True, text=True, check=True).stdout
        raise AssertionError(args)

    def cp(self, t):
        src, dst = t[2], t[3]
        container_path = src.split(":", 1)[1]
        assert not self.running, "backup must come from a stopped container"
        path = self.host(container_path.rstrip("/."))
        if not os.path.exists(path):
            raise F.FlipError("no such path " + src)
        if os.path.isdir(path):
            os.makedirs(dst, exist_ok=True)
            shutil.copytree(path, dst, dirs_exist_ok=True)
        else:
            shutil.copy(path, dst)
        return ""

    def run(self, t):
        assert not self.running, "an ephemeral run needs the container stopped"
        inner = t[t.index("-c") + 1]
        if inner.startswith("find /data/vaults"):
            n = sum(len(fs) for _, _, fs in os.walk(os.path.join(self.vol, "vaults")))
            return f"{n}\n"
        if "ops vault clear" in inner:
            m = re.search(r"--dir (\S+) ", inner)
            d = self.host(m.group(1))
            os.rename(d, d + ".cleared-20261129T000000Z")
            os.mkdir(d)
            return '{"event":"vault-clear"}\n'
        if inner.startswith("set -e; rm -rf"):
            backup = [a for a in t if a.endswith(":/backup:ro")][0].split(":")[0]
            for m in re.finditer(r"rm -rf (\S+) && cp -a /backup/(\S+) ", inner):
                shutil.rmtree(self.host(m.group(1)))
                shutil.copytree(os.path.join(backup, m.group(2)), self.host(m.group(1)))
            return ""
        raise AssertionError(inner)

    def vault(self, hero):
        d = os.path.join(self.vol, "vaults", hero, "vault")
        return sorted(os.listdir(d)) if os.path.isdir(d) else None


class SB(T.FakeSandbox):
    """The flip tests' fake sandbox plus the three things the vault clear needs from the real one."""
    instance = "d2play-test"
    bin = BIN

    def __init__(self, docker):
        super().__init__()
        self._x = docker.x
        self.docker = docker
        self.tuning = T.ENVELOPE

    def probe(self):
        pass

    def restart(self):
        super().restart()


class ClearTest(unittest.TestCase):
    def setUp(self):
        self.d = tempfile.TemporaryDirectory()
        self.addCleanup(self.d.cleanup)
        self.env = {"D2_FLIP_VERIFY_S": "10", "D2_FLIP_RESCUE_ROOT": os.path.join(self.d.name, "home"),
                    "D2_FLIP_LOCK": os.path.join(self.d.name, "lock", "autodeploy.lock")}
        os.makedirs(self.env["D2_FLIP_RESCUE_ROOT"])
        lp = os.path.join(self.d.name, "dl.json")
        row = {"name": VR.KNOB, "built_by": "x", "dark_since": "2026-11-20", "why_off": "w", "enable_criteria": "c",
               "owner": "coordinator", "review_by": "2026-12-09", "status": "dark", "criteria_met": "U"}
        with open(lp, "w") as f:
            json.dump({"version": 1, "items": [row]}, f)
        self.lp = lp
        self.out = []

    def build(self, heroes, **kw):
        self.docker = FakeDocker(self.d.name, heroes)
        self.sb = SB(self.docker)
        self.sb.restart()
        self.sb.restarts = 0
        dry = kw.pop("dry", False)
        self.f = F.Flipper(lambda i: self.sb, F.Store(tempfile.mkdtemp(dir=self.d.name)), F.Ledger(self.lp), clock=T.Clock(),
                           out=self.out.append, env=self.env, sleep=lambda s: None, dry_run=dry)
        return self

    def go(self, force=False, knobs=None):
        return VR.run(self.f, lambda i: self.sb, "sb1", knobs or {VR.KNOB: 1.0}, "vault tabs graduation", 7200, "sb", self.env,
                      force_clear=force, out=self.out.append, sleep=lambda s: None)

    def rescue(self):
        root = self.env["D2_FLIP_RESCUE_ROOT"]
        return [os.path.join(root, n) for n in os.listdir(root) if n.startswith("d2play-rescue6-sb-")]

    def test_clears_after_backup_on_two_heroes(self):
        for hero in ("Sorbox", "Palbox"):
            with self.subTest(hero=hero):
                self.build({hero: {"log.jsonl": "x\n", "index.json": "{}", "sale.json": "{}", "carried.json": "{}"}})
                self.go()
                self.assertEqual(self.docker.vault(hero), [])  # the bot recreates its files
                self.assertTrue(self.docker.running)
                r = self.rescue()[-1]
                self.assertEqual(sorted(os.listdir(os.path.join(r, "vaults", hero, "vault"))), ["carried.json", "index.json", "log.jsonl", "sale.json"])
                for n in ("Hero.d2s", "tuning.json", "didle-state.json", "container.txt"):
                    self.assertTrue(os.path.exists(os.path.join(r, n)), n)
                self.assertEqual(json.loads(self.sb.tuning)["data"]["overrides"][VR.KNOB], 1.0)  # the flip happened
                self.assertIsNotNone(self.f.store.get("d2play-test") or self.f.store.get("sb1"))  # a window is open
                names = [a[1] for a in self.docker.log if a[0] == "docker" and a[1] in ("stop", "start")]
                self.assertEqual(names, ["stop", "start"])
                shutil.rmtree(r)

    def test_dry_run_changes_nothing(self):
        self.build({"Sorbox": {"log.jsonl": "x\n"}}, dry=True)
        self.assertIsNone(self.go())
        self.assertEqual(self.docker.vault("Sorbox"), ["log.jsonl"])
        self.assertTrue(self.docker.running)
        self.assertEqual(self.rescue(), [])
        self.assertTrue(any("step 5" in l for l in self.out))
        self.assertEqual(self.sb.restarts, 0)

    def test_refuses_when_tabs_already_on_unless_forced(self):
        self.build({"Sorbox": {"log.jsonl": "x\n"}})
        self.sb.tuning = json.dumps({"version": 1, "data": {"overrides": {VR.KNOB: 1}}})
        with self.assertRaises(VR.ResetError) as e:
            self.go()
        self.assertIn("already has", str(e.exception))
        self.assertEqual(self.docker.vault("Sorbox"), ["log.jsonl"])
        self.assertTrue(self.docker.running)
        self.go(force=True)
        self.assertEqual(self.docker.vault("Sorbox"), [])

    def test_needs_the_tabs_knob_and_a_name(self):
        self.build({"Sorbox": {"log.jsonl": "x\n"}})
        with self.assertRaises(VR.ResetError):
            self.go(knobs={"town.plan": 2.0})
        with self.assertRaises(VR.ResetError):
            VR.run(self.f, lambda i: self.sb, "", {VR.KNOB: 1.0}, "w", 60, "", self.env)

    def test_old_binary_refused_before_stop(self):
        self.build({"Sorbox": {"log.jsonl": "x\n"}})
        self.docker.verb_known = False
        with self.assertRaises(VR.ResetError) as e:
            self.go()
        self.assertIn("no `ops vault clear`", str(e.exception))
        self.assertTrue(self.docker.running)

    def test_flip_failure_restores_the_vault_from_the_backup(self):
        self.build({"Sorbox": {"log.jsonl": "x\n", "index.json": "{}"}})
        self.sb.fail_restart = 9  # the flip's restart fails, so the flip fails after the vault was cleared
        with self.assertRaises(VR.ResetError) as e:
            self.go()
        self.assertIn("restored from", str(e.exception))
        self.assertEqual(self.docker.vault("Sorbox"), ["index.json", "log.jsonl"])
        self.assertTrue(self.docker.running)
        self.assertEqual(len(self.rescue()), 1)

    def test_backup_failure_restarts_nothing_cleared(self):
        self.build({"Sorbox": {"log.jsonl": "x\n"}})
        shutil.rmtree(os.path.join(self.docker.vol, "instances/main/d2d/config/d2d/save"))  # a required source is gone
        with self.assertRaises(VR.ResetError) as e:
            self.go()
        self.assertIn("vault untouched", str(e.exception))
        self.assertFalse([a for a in self.docker.log if a[0] == "sh" and a[1].startswith("docker run")])  # nothing cleared or restored
        self.assertEqual(self.docker.vault("Sorbox"), ["log.jsonl"])
        self.assertTrue(self.docker.running)  # started again

    def test_lock_held_refuses_before_any_change(self):
        self.build({"Sorbox": {"log.jsonl": "x\n"}})
        os.makedirs(os.path.dirname(self.env["D2_FLIP_LOCK"]))
        held = open(self.env["D2_FLIP_LOCK"], "a+")
        fcntl.flock(held, fcntl.LOCK_EX)
        self.addCleanup(held.close)
        old, VR.LOCK_WAIT_S = VR.LOCK_WAIT_S, 0
        self.addCleanup(setattr, VR, "LOCK_WAIT_S", old)
        with self.assertRaises(VR.ResetError) as e:
            self.go()
        self.assertIn("lock", str(e.exception))
        self.assertTrue(self.docker.running)
        self.assertEqual(self.docker.vault("Sorbox"), ["log.jsonl"])


class ProbeBannerTest(unittest.TestCase):
    """The real Sandbox._x with a fake transport that prints a long banner before the verb's own text."""

    def probe(self, tail, banner=600, to_stdout=False):
        sb = F.Sandbox("sb1", {"D2_FLIP_RUN": "true"}, names=type("N", (), {"container": lambda s, i: "c"})())
        err = "labrun banner " * (banner // 14) + "\n" + tail
        done = subprocess.CompletedProcess([], 2, tail, err[:-len(tail)]) if to_stdout else subprocess.CompletedProcess([], 2, "", err)
        orig = subprocess.run
        subprocess.run = lambda *a, **k: done
        try:
            vr = VR.VaultReset(sb._x, "c", "sb", BIN, {}, out=lambda *_: None, sleep=lambda s: None)
            vr.heroes = ["Hero"]
            vr.probe_verb()
        finally:
            subprocess.run = orig

    def test_verb_found_behind_long_banner(self):
        for banner in (0, 170, 250, 2000):
            self.probe("d2bot: refusing without --confirm", banner)
            self.probe("d2bot: refusing without --confirm", banner, to_stdout=True)

    def test_old_release_still_refused_behind_long_banner(self):
        with self.assertRaises(VR.ResetError):
            self.probe("d2bot: unknown ops command vault (usage: d2bot ops status)")


if __name__ == "__main__":
    unittest.main()
