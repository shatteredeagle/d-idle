"""labdriver core: queue, per-host slots, progress watchdog, finished detection, result binding.

Pure logic with injected hosts and clock, so the tests run with fakes and no wall clock (docs/process/timing-tests.md).
Real hosts are in hosts.py. Design: docs/process/lab-driver.md.
"""
import hashlib
import json
import re
import time
from dataclasses import dataclass, field

# Defaults. Measured durations (docs/research/setup-failures-fable-review-2026-12-09.md, results.json wall_sec of the 12-08/12-09 runs):
# Worker Sorceress earned runs 12,401 to 19,982 s wall (3.4 to 5.5 h; the review quotes 5 to 8 h on a loaded host),
# M4 Paladin 380 to 590 virtual minutes (20 to 50 wall minutes), M4 Sorceress 1,560 to 2,550 virtual minutes.
# The hard cap is 3x the longest wall time seen, a backstop for a hung job and never the normal way a run ends.
# The stall window (no progress) is U: a bot logs a minute line every few wall seconds at 5 to 13x, so 45 minutes is hundreds of lines.
DEFAULTS = {
    "stall_s": 45 * 60,
    "cap_s": {"worker": 24 * 3600, "m4": 16 * 3600},
    "slots": {"worker": 4, "m4": 1},
    "max_infra_tries": 3,       # first attempt plus two retries
    "max_ttl_kills": 3,
    "config_wait_s": 10 * 60,   # post-start: the run must report its config hash within this long
    "ttl_slack_s": 300,         # a run that ended without results this close to its cap was ended by the cap (phase2b: ttl - 300)
    "busy_backoff_s": 600,      # a host that refuses a start with rc 75 (busy) is not asked again for this long (phase2b: M4 probe every 10 min)
    "start_fail_s": 300,        # any other refused start: wait this long (wave13c: sleep 300); never a try
    "ledger": "",               # optional path of the jobs ledger (one line per start / TTL / infra fail / done, like jobs15.txt)
}

ROW_RE = re.compile(r"^[A-Za-z0-9][A-Za-z0-9._-]*$")
CLASS_RE = re.compile(r"^[A-Za-z]+$")
HOST_NAMES = ("worker", "m4", "any")


@dataclass
class Row:
    row: str
    cls: str
    seed: int
    arm: str = "control"
    host: str = "any"

    @property
    def key(self):
        return f"{self.row}@{self.seed}"


class QueueError(ValueError):
    pass


def parse_queue(text):
    """`row class seed [arm]` per line; `[worker]` / `[m4]` / `[any]` headers pick the host; # comments.

    A polluted row name (spaces, '@', a job id glued on, shell characters) is an error, not a new row.
    """
    rows, host, seen = [], "any", set()
    for n, line in enumerate(text.splitlines(), 1):
        line = line.split("#", 1)[0].strip()
        if not line:
            continue
        if line.startswith("[") and line.endswith("]"):
            host = line[1:-1].strip()
            if host not in HOST_NAMES:
                raise QueueError(f"line {n}: unknown host section {line}")
            continue
        f = line.split()
        if len(f) not in (3, 4):
            raise QueueError(f"line {n}: want 'row class seed [arm]', got {line!r}")
        row, cls, seed = f[0], f[1], f[2]
        if not ROW_RE.match(row):
            raise QueueError(f"line {n}: polluted row name {row!r}")
        if not CLASS_RE.match(cls):
            raise QueueError(f"line {n}: bad class {cls!r}")
        if not seed.isdigit():
            raise QueueError(f"line {n}: bad seed {seed!r}")
        r = Row(row, cls, int(seed), f[3] if len(f) == 4 else "control", host)
        if r.key in seen:
            raise QueueError(f"line {n}: duplicate {r.key}")
        seen.add(r.key)
        rows.append(r)
    return rows


@dataclass
class Progress:
    clvl: int = 0
    xp: int = 0
    age: float = 0.0   # virtual minutes

    def tup(self):
        return (self.clvl, self.xp, self.age)


def parse_progress(text):
    """The last bot-log `minute` line as Progress, or None."""
    last = None
    for line in text.splitlines():
        if '"msg":"minute"' not in line:
            continue
        try:
            x = json.loads(line)
        except ValueError:
            continue
        last = Progress(int(x.get("clvl") or 0), int(x.get("xp") or 0), float(x.get("age") or 0))
    return last


def parse_rc(text):
    """The `rc N` line of a RUN.txt (the only finished signal for the M4), or None. A partial dir has none."""
    for line in reversed(text.splitlines()):
        m = re.match(r"^rc (-?\d+)\s*$", line)
        if m:
            return int(m.group(1))
    return None


def config_hash(cfg):
    return hashlib.sha256(json.dumps(cfg, sort_keys=True).encode()).hexdigest()[:16]


@dataclass
class Check:
    ok: bool
    reason: str = ""
    hash: str = ""
    available: bool = True


def assert_treatment(row, arms, resolved):
    """Refuse a start whose declared treatment knob is not applied.

    arms: {arm: {"knob": k, "value": v}}; the control has no entry. resolved: the effective config dump of the bot for this row
    (flat dict) or None while card effcfg is not built (stub: unavailable, the start is allowed with a warning).
    """
    if resolved is None:
        return Check(True, "effective config unavailable (stub)", "", False)
    h = config_hash(resolved)
    spec = arms.get(row.arm)
    if row.arm != "control" and spec is None:
        return Check(False, f"arm {row.arm!r} of {row.key} is not declared in arms.json", h)
    if spec:
        k = spec["knob"]
        if k not in resolved:
            return Check(False, f"treatment knob {k} is not in the resolved config of {row.key}", h)
        if resolved[k] != spec["value"]:
            return Check(False, f"treatment knob {k} resolves to {resolved[k]!r}, arm {row.arm} declares {spec['value']!r}", h)
    else:
        for a, s in arms.items():
            if resolved.get(s["knob"]) == s["value"]:
                return Check(False, f"control {row.key} already has {s['knob']}={s['value']!r} of arm {a}", h)
    return Check(True, "", h)


class Host:
    """Interface. handle is whatever start() returns (a pid, a job id); the driver only stores it in the state file."""
    name = "?"
    trust_alive = True   # False: a missing process is not proof of an end (the M4 listing is flaky); only the rc line is

    def capacity(self):  # extra jobs the host can take now (load check), >= 0
        raise NotImplementedError

    def orphans(self):  # leftover lab processes that must block a start; [] when none
        return []

    def start(self, row, cap_s):
        raise NotImplementedError

    def alive(self, handle):
        raise NotImplementedError

    def rc(self, handle):
        raise NotImplementedError

    def progress(self, handle):
        raise NotImplementedError

    def config_hash(self, handle):  # the hash the run reports in its first log lines, or None
        return None

    def fetch(self, handle):  # parsed results.json (dict) of the finished run, or None
        raise NotImplementedError

    def kill(self, handle):
        raise NotImplementedError

    def signal(self, handle, sig):  # sig "STOP" or "CONT"
        raise NotImplementedError


def bind(row, host, results, rc_info=None):
    """results.json -> the record bound to {row, class, seed, arm, tree, host, config hash}; (record, problem)."""
    try:
        r = results["results"][0]
    except (KeyError, IndexError, TypeError):
        return None, "results.json has no results[0]"
    if r.get("id") != row.row or r.get("class") != row.cls or r.get("seed") != row.seed:
        return None, f"BINDING MISMATCH: job {row.row}/{row.cls}/{row.seed} produced {r.get('id')}/{r.get('class')}/{r.get('seed')}"
    off = r.get("official", {})
    killed = next((a.get("ok") for a in r.get("asserts", []) if a.get("kind") == "boss_killed"), None)
    return {
        "key": row.key, "row": row.row, "class": row.cls, "seed": row.seed, "arm": row.arm, "host": host,
        "tree": off.get("bot_commit") or r.get("prov", {}).get("bot_commit", ""),
        "row_sha256": off.get("row_sha256", ""), "d2d_sha256": off.get("d2d_sha256", ""),
        "config_hash": (rc_info or {}).get("config_hash", ""),
        "status": r.get("status"), "label": off.get("label", ""), "boss_killed": killed,
        "vmin": r.get("virtual_min"), "wall_s": r.get("wall_sec"),
        "clvl": r.get("state", {}).get("level"),
        "writes_after_start": r.get("state", {}).get("writes_after_start"),
    }, ""


class Driver:
    """One tick() = poll every running job, then start what the slots allow. State is a plain dict (saved as state.json by the CLI)."""

    def __init__(self, hosts, rows, state, clock, log, arms=None, cfg=None, probe=None):
        self.hosts = {h.name: h for h in hosts}
        self.rows = {r.key: r for r in rows}
        self.order = [r.key for r in rows]
        self.s = state
        self.s.setdefault("jobs", {})
        self.s.setdefault("results", [])
        self.s.setdefault("paused", False)
        self.now = clock
        self.log = log
        self.arms = arms or {}
        self.cfg = {**DEFAULTS, **(cfg or {})}
        self.probe = probe or (lambda row: None)   # effective-config hook; None = card effcfg not built yet
        self.backoff = {}   # host name -> time before which no start is attempted

    def note(self, msg):
        """Driver log line, and the same line in the ledger (jobs15.txt style) when a path is configured."""
        self.log(msg)
        p = self.cfg.get("ledger")
        if p:
            with open(p, "a") as f:
                f.write(f"{time.strftime('%F %T', time.localtime(self.now()))} {msg}\n")

    def set_rows(self, rows):
        """Replace the queue while running (phase2b re-read queue.txt every loop, so a trim or an added row took effect at once).

        Job state is kept by key. A running job whose row vanished from the file keeps its Row until it ends, then is ignored.
        """
        new = {r.key: r for r in rows}
        for k, j in self.s["jobs"].items():
            if j["state"] == "running" and k not in new:
                new[k] = self.rows[k]
        if [r.key for r in rows] != self.order:
            self.log(f"queue reloaded: {len(rows)} rows")
        self.rows, self.order = new, [r.key for r in rows]

    def last_info(self, j):
        p = j.get("progress")
        return f"last clvl {p[0]} age {p[2]:.0f}min" if p else "last clvl ?"

    def _ended_by_cap(self, j, host):
        run = self.now() - j["start"] - j.get("paused_s", 0)
        return run >= self.cfg["cap_s"][host.name] - self.cfg["ttl_slack_s"]

    def job(self, key):
        return self.s["jobs"].setdefault(key, {"state": "queued", "tries": 0, "ttl_kills": 0})

    # -- polling -------------------------------------------------------------------------------------------------------
    def tick(self):
        for key in list(self.s["jobs"]):
            if self.s["jobs"][key]["state"] == "running":
                self._poll(key)
        if not self.s["paused"]:
            self._start()
        return self.done()

    def done(self):
        return all(self.job(k)["state"] in ("done", "giveup", "refused") for k in self.order)

    def _poll(self, key):
        j, row = self.job(key), self.rows[key]
        host = self.hosts[j["host"]]
        h, now = j["handle"], self.now()
        if self.s["paused"]:   # a stopped job makes no progress and does not age
            j["paused_s"] = j.get("paused_s", 0) + now - j.get("last_poll", now)
            j["last_poll"], j["progress_ts"] = now, now
            return
        j["last_poll"] = now
        rc = host.rc(h)
        if rc is not None:
            return self._finish(key, host, rc)
        if host.trust_alive and not host.alive(h):
            return self._fail(key, host, "process ended without an rc line")
        if not host.trust_alive and not host.alive(h) and not j.get("unlisted_logged"):
            j["unlisted_logged"] = True
            self.log(f"{key} not listed as running but no rc line yet: still treated as running (the 12-08 partial-dir case)")
        p = host.progress(h)
        if p is not None and p.tup() != j.get("progress"):
            j["progress"], j["progress_ts"] = p.tup(), now
        cap = self.cfg["cap_s"][host.name]
        if now - j["start"] - j.get("paused_s", 0) >= cap:
            return self._kill(key, host, "TTL", f"hard cap {cap}s", counted=False)
        if now - j.get("progress_ts", j["start"]) > self.cfg["stall_s"]:
            return self._kill(key, host, "STALL", f"no progress for {now - j.get('progress_ts', j['start']):.0f}s, last {j.get('progress')}", counted=True)
        want = j["config_hash"] if j.get("config_pending") else ""
        if want:
            got = host.config_hash(h)
            if got and got != want:
                return self._kill(key, host, "CONFIG", f"config hash {got} differs from expected {want}", counted=False, final=True)
            if not got and now - j["start"] > self.cfg["config_wait_s"]:
                return self._kill(key, host, "CONFIG", "run did not report its config hash in time", counted=False, final=True)
            if got:
                j["config_pending"] = False   # verified once

    def _finish(self, key, host, rc):
        j, row = self.job(key), self.rows[key]
        res = host.fetch(j["handle"])
        if res is not None:
            rec, problem = bind(row, host.name, res, j)
            if rec:
                rec["job"] = j["handle"]
                self.s["results"].append(rec)
                j["state"] = "done"
                self.note(f"done {key} on {host.name} rc={rc} killed={rec['boss_killed']} status={rec['status']}")
                return
            self.log(f"REJECTED {key}: {problem}")
        return self._fail(key, host, f"rc {rc} without usable results.json")

    def _fail(self, key, host, why):
        j = self.job(key)
        if self._ended_by_cap(j, host):   # the host's own ttl (labmac --ttl, agentrun --ttl) ended it: a TTL, not an infra failure
            j["ttl_kills"] += 1
            j["state"] = "giveup" if j["ttl_kills"] >= self.cfg["max_ttl_kills"] else "queued"
            self.note(f"TTL {key} on {host.name} ended by the cap ({why}), ttl-kill #{j['ttl_kills']}, not a try, {self.last_info(j)} -> {j['state']}")
            return
        j["tries"] += 1
        j["state"] = "queued" if j["tries"] < self.cfg["max_infra_tries"] else "giveup"
        self.note(f"INFRA FAIL {key} on {host.name} try {j['tries']}/{self.cfg['max_infra_tries']}: {why}, {self.last_info(j)}" + ("" if j["state"] == "queued" else " -> giveup"))

    def _kill(self, key, host, kind, why, counted, final=False):
        j = self.job(key)
        host.kill(j["handle"])
        if kind == "TTL":
            j["ttl_kills"] += 1
        if counted:
            j["tries"] += 1
        if final:
            j["state"] = "refused"
        elif j["tries"] >= self.cfg["max_infra_tries"] or j["ttl_kills"] >= self.cfg["max_ttl_kills"]:
            j["state"] = "giveup"
        else:
            j["state"] = "queued"
        self.note(f"{kind} {key} on {host.name}: {why}; {'counted as a try' if counted else 'not a try'}; {self.last_info(j)} -> {j['state']}")

    # -- starting ------------------------------------------------------------------------------------------------------
    def _start(self):
        running = {n: sum(1 for j in self.s["jobs"].values() if j["state"] == "running" and j["host"] == n) for n in self.hosts}
        for key in self.order:
            j = self.job(key)
            if j["state"] != "queued":
                continue
            row = self.rows[key]
            names = [row.host] if row.host != "any" else list(self.hosts)
            for n in names:
                host = self.hosts.get(n)
                if host is None or running[n] >= self.cfg["slots"][n] or self.now() < self.backoff.get(n, 0) or host.capacity() <= 0:
                    continue
                if host.orphans():
                    self.log(f"start of {key} on {n} blocked by leftover lab processes {host.orphans()}")
                    continue
                chk = assert_treatment(row, self.arms, self.probe(row))
                if not chk.ok:
                    j["state"] = "refused"
                    self.log(f"REFUSED {key}: {chk.reason}")
                    break
                if not chk.available:
                    self.log(f"WARN {key}: {chk.reason}")
                try:
                    handle = host.start(row, self.cfg["cap_s"][n])
                except RuntimeError as e:   # a refused start (the M4 exits 75 when busy) starts nothing and is never a try
                    wait = self.cfg["busy_backoff_s"] if "rc 75" in str(e) else self.cfg["start_fail_s"]
                    self.backoff[n] = self.now() + wait
                    self.log(f"start of {key} on {n} refused, retry in {wait}s: {e}")
                    continue
                j.update(handle=handle, host=n, start=self.now(), progress_ts=self.now(), paused_s=0,
                         config_hash=chk.hash, config_pending=bool(chk.hash), state="running")
                running[n] += 1
                self.note(f"start {key} on {n} handle={handle} cap={self.cfg['cap_s'][n]}s")
                break

    # -- pause / resume ------------------------------------------------------------------------------------------------
    def pause(self):
        self.s["paused"] = True
        for key, j in self.s["jobs"].items():
            if j["state"] == "running":
                self.hosts[j["host"]].signal(j["handle"], "STOP")
                j["last_poll"] = self.now()
        self.log("PAUSED: running jobs SIGSTOPped, no new starts")

    def resume(self):
        self.s["paused"] = False
        for key, j in self.s["jobs"].items():
            if j["state"] == "running":
                self.hosts[j["host"]].signal(j["handle"], "CONT")
                j["progress_ts"] = self.now()
        self.log("RESUMED")
