"""Real hosts for labdriver: Worker (local to the driver, jobs under agentrun) and the M4 (tools/labmac.sh over ssh).

Everything host-specific comes from the environment or the config json (no hostnames in the repo). The commands go through one
injectable `run(cmd, timeout) -> (rc, stdout)` so the adapters are testable with a fake. Not exercised live by this card (U).
"""
import glob
import json
import os
import re
import shlex
import subprocess

from core import Host, parse_progress, parse_rc


def sh(cmd, timeout=60, cwd=None, env=None):
    try:
        p = subprocess.run(cmd, capture_output=True, text=True, timeout=timeout, stdin=subprocess.DEVNULL, cwd=cwd,
                           env={**os.environ, **env} if env else None)
        return p.returncode, p.stdout
    except (OSError, subprocess.TimeoutExpired) as e:
        return 255, str(e)


def _hash_from_log(text):
    h = None
    for line in text.splitlines():
        if '"msg":"effcfg"' in line or '"msg":"effective_config"' in line:   # name of the card effcfg line is U until it merges
            try:
                h = json.loads(line).get("hash") or h
            except ValueError:
                pass
    return h


def _env(cfg):
    return {k: os.path.expanduser(v) for k, v in cfg.get("env", {}).items()} or None


def _runner(cfg, run):
    """The injectable command runner, bound to the config's `cwd` (the worktree the old drivers cd'd into) and `env` (LABMAC_STATE, D2D_AGENT)."""
    if run is not None:
        return run
    cwd, env = os.path.expanduser(cfg["cwd"]) if cfg.get("cwd") else None, _env(cfg)
    return lambda cmd, timeout=60: sh(cmd, timeout, cwd, env)


class WorkerHost(Host):
    name = "worker"

    def __init__(self, cfg, run=None):
        self.cfg, self.run = cfg, _runner(cfg, run)
        self.dir = os.path.expanduser(cfg.get("worker_runs_dir", "~/d2d-lab/labdriver/runs"))
        self.procs = {}

    def _w(self, handle):   # handle is "<run dir name>:<pid>", so a restarted driver still finds the process
        return os.path.join(self.dir, handle.rsplit(":", 1)[0])

    def capacity(self):
        try:
            load = float(open("/proc/loadavg").read().split()[0])
        except OSError:
            return 0
        return 1 if load < self.cfg.get("load_max", 14) else 0

    def start(self, row, cap_s):
        handle = f"{row.row}-{row.seed}"
        w = self._w(handle)
        os.makedirs(w, exist_ok=True)
        cmd = [self.cfg.get("agentrun", "tools/agentrun.sh"), self.cfg.get("agent", "labdriver"), "--ttl", str(cap_s + 6 * 3600), "--"]
        cmd += [a.format(row=row.row, cls=row.cls, seed=row.seed, dir=w) for a in shlex.split(self.cfg["worker_run_cmd"])]
        p = subprocess.Popen(cmd, stdin=subprocess.DEVNULL, stdout=open(os.path.join(w, "run.log"), "ab"), stderr=subprocess.STDOUT,
                             start_new_session=True, cwd=os.path.expanduser(self.cfg["cwd"]) if self.cfg.get("cwd") else None,
                             env={**os.environ, **(_env(self.cfg) or {})})
        self.procs[p.pid] = p
        return f"{handle}:{p.pid}"

    def alive(self, handle):
        pid = int(handle.rsplit(":", 1)[1])
        p = self.procs.get(pid)
        if p is not None:
            return p.poll() is None
        try:   # adopted after a driver restart: a zombie or missing process is dead
            return open(f"/proc/{pid}/stat").read().rsplit(")", 1)[1].split()[0] not in ("Z", "X")
        except (OSError, IndexError):
            return False

    def _read(self, handle, name):
        try:
            return open(os.path.join(self._w(handle), name), errors="replace").read()
        except OSError:
            return ""

    def rc(self, handle):
        return parse_rc(self._read(handle, "RUN.txt"))

    def _log(self, handle):
        fs = sorted(glob.glob(os.path.join(self._w(handle), "out", "*.bot.log")))
        return open(fs[0], errors="replace").read() if fs else ""

    def progress(self, handle):
        return parse_progress(self._log(handle))

    def config_hash(self, handle):
        return _hash_from_log(self._log(handle))

    def fetch(self, handle):
        try:
            return json.loads(self._read(handle, "out/results.json"))
        except ValueError:
            return None

    def kill(self, handle):
        if self.alive(handle):
            self.run(["tools/agentreap.sh", self.cfg.get("agent", "labdriver")])   # reaps by record, never pkill

    def signal(self, handle, sig):
        import signal as s
        if self.alive(handle):
            os.killpg(int(handle.rsplit(":", 1)[1]), s.SIGSTOP if sig == "STOP" else s.SIGCONT)   # agentrun makes pid == pgid


class M4Host(Host):
    name = "m4"
    trust_alive = False   # the 12-08 bug: `labrun jobs | grep running` flaked and a live job was treated as finished

    def __init__(self, cfg, run=None):
        self.cfg, self.run = cfg, _runner(cfg, run)
        self.ssh = cfg.get("m4_ssh") or os.environ.get("MACLAB_M4_SSH", "")
        self.labmac = cfg.get("labmac", "tools/labmac.sh")

    def _ssh(self, remote, timeout=30):
        return self.run(["ssh", "-o", "BatchMode=yes", "-o", "ConnectTimeout=15", self.ssh, remote], timeout)

    def capacity(self):
        rc, _ = self.run([self.labmac, "status", "--host", "m4"], 60)
        return 1 if rc == 0 else 0

    def start(self, row, cap_s):
        if self.cfg.get("m4_pre"):   # wave13c / phase2b ran tools/mirrorfacts.sh before every M4 start
            self.run(shlex.split(self.cfg["m4_pre"]), 300)
        rc, out = self.run([self.labmac, "run", "--host", "m4", "--ttl", str(cap_s), "run", "-id", row.row, "-class", row.cls,
                            "-seed", str(row.seed), "-parallel", "1"], 600)
        m = re.search(r"^(20\d{6}-[0-9a-f-]+)", out, re.M)
        if rc != 0 or not m:
            raise RuntimeError(f"labmac run refused (rc {rc}, a busy M4 exits 75): {out.strip()[-200:]}")
        return m.group(1)

    def alive(self, handle):
        rc, out = self.run(["labrun", "jobs"], 60)
        return rc == 0 and any(handle in l and "running" in l.lower() for l in out.splitlines())

    def rc(self, handle):
        rc, out = self._ssh(f"cat maclab/runs/{shlex.quote(handle)}/RUN.txt")
        return parse_rc(out) if rc == 0 else None

    def _log(self, handle):
        rc, out = self._ssh(f"tail -n 400 maclab/runs/{shlex.quote(handle)}/out/*.bot.log")
        return out if rc == 0 else ""

    def progress(self, handle):
        return parse_progress(self._log(handle))

    def config_hash(self, handle):
        rc, out = self._ssh(f"grep -h -m1 -E 'effcfg|effective_config' maclab/runs/{shlex.quote(handle)}/out/*.bot.log")
        return _hash_from_log(out) if rc == 0 else None

    def fetch(self, handle):
        rc, out = self._ssh(f"cat maclab/runs/{shlex.quote(handle)}/out/results.json", 120)
        try:
            return json.loads(out) if rc == 0 else None
        except ValueError:
            return None

    def kill(self, handle):
        self.run([self.labmac, "cancel", handle], 120)

    def signal(self, handle, sig):   # U: finds the job's process group by its id on the command line
        flag = "STOP" if sig == "STOP" else "CONT"
        self._ssh(f"ps -axo pgid=,command= | grep -F {shlex.quote(handle)} | grep -v grep | awk '{{print $1}}' | sort -u | xargs -I{{}} kill -{flag} -- -{{}}")
