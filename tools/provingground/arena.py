#!/usr/bin/env python3
"""Single reader of a door-bench arena directory (card arenareport; the arena is calibration, not evidence about play).

A run folder is DIR/KEY-VARIANT-SEED/ with RUN.txt (a `row ... key K variant V seed N` line and a final `rc N` line) and
out/results.json (results[0].status, results[0].prov.bot_sha256 / d2d_sha256).

Definitions (agreed 2026-12-26):
  KILL          runner status GREEN. Rate = kills per STARTED run (intention to treat).
  leveler-kill  status VOID whose reason says the leveler cleared it ("killed by the leveler"): non-kill, listed with a
                sensitivity line (the rate if it counted as a kill).
  no-engage     any other VOID: non-kill, counted.
  harness fault no results.json, or RUN.txt rc other than 0 or 3: excluded from started, listed.
  An arm is a variant name; VARIANT@BLOCK is a seed block, pooled by the part before @ (per-block line printed).
  DIFFERENT iff Fisher two-sided p < 0.05 and the pooled difference >= 20 points, else NOT SEPARATED.
  compare refuses (exit 2) when the runs carry different bot_sha256 or d2d_sha256, unless --allow-mixed.

  arena.py report DIR
  arena.py compare DIR ARM_A ARM_B [--expect lower|higher|none] [--allow-mixed]
  arena.py trustset DIR --control ARM --must-fail ARM [--allow-mixed]
"""
import glob
import json
import math
import os
import re
import sys

HEADER = "calibration only, not evidence about play"
OK_RC = ("0", "3")
ROW = re.compile(r"^row \S+ class (\S+) seed (\d+) key (\S+) variant (\S+)", re.M)
MIN_POINTS = 20.0
ALPHA = 0.05


def wilson(k, n, z=1.96):
    if n == 0:
        return (0.0, 0.0)
    p = k / n
    d = 1 + z * z / n
    c = p + z * z / (2 * n)
    a = z * math.sqrt(p * (1 - p) / n + z * z / (4 * n * n))
    return ((c - a) / d, (c + a) / d)


def fisher_two_sided(k1, n1, k2, n2):
    """Exact two-sided p: total probability of tables no more likely than the observed one."""
    k = k1 + k2
    lo, hi = max(0, k - n2), min(k, n1)
    denom = math.comb(n1 + n2, k)
    probs = {i: math.comb(n1, i) * math.comb(n2, k - i) for i in range(lo, hi + 1)}
    obs = probs[k1]
    tot = sum(v for v in probs.values() if v <= obs * (1 + 1e-9))
    return min(1.0, tot / denom)


def classify(res):
    """res is results[0] of results.json: 'kill', 'leveler-kill', 'no-engage' or 'lost'."""
    st = res.get("status")
    if st == "GREEN":
        return "kill"
    if st == "VOID":
        if "killed by the leveler" in json.dumps(res).lower():
            return "leveler-kill"
        return "no-engage"
    return "lost"


class Run:
    def __init__(self, name, key, variant, seed, cls, shas=None, fault=None):
        self.name, self.key, self.variant, self.seed = name, key, variant, seed
        self.cls, self.shas, self.fault = cls, shas or {}, fault

    @property
    def arm(self):
        return self.variant.split("@", 1)[0]

    @property
    def block(self):
        return self.variant.split("@", 1)[1] if "@" in self.variant else ""


def read_arena(path):
    runs, unfinished = [], []
    for rt in sorted(glob.glob(os.path.join(path, "*", "RUN.txt"))):
        d = os.path.dirname(rt)
        name = os.path.basename(d)
        try:
            with open(rt) as f:
                txt = f.read()
        except OSError:
            continue
        m = ROW.search(txt)
        rc = re.search(r"^rc (\d+)", txt, re.M)
        if not m or not rc:
            unfinished.append(name)
            continue
        _, seed, key, variant = m.groups()
        run = Run(name, key, variant, seed, None)
        res = None
        rj = os.path.join(d, "out", "results.json")
        if os.path.exists(rj):
            try:
                with open(rj) as f:
                    doc = json.load(f)
                res = (doc.get("results") or [None])[0]
                if not isinstance(res, dict):
                    res = None
            except (OSError, ValueError):
                res = None
        if res is None:
            run.fault = "no results.json"
        elif rc.group(1) not in OK_RC:
            run.fault = "rc " + rc.group(1)
        else:
            run.cls = classify(res)
            prov = res.get("prov") or doc.get("prov") or {}
            run.shas = {k: prov.get(k) for k in ("bot_sha256", "d2d_sha256") if prov.get(k)}
        runs.append(run)
    return runs, unfinished


class Tally:
    def __init__(self, runs):
        self.runs = runs
        ok = [r for r in runs if not r.fault]
        self.started = len(ok)
        self.kills = sum(r.cls == "kill" for r in ok)
        self.noengage = sum(r.cls == "no-engage" for r in ok)
        self.leveler = sum(r.cls == "leveler-kill" for r in ok)
        self.faults = [r for r in runs if r.fault]

    def rate(self):
        return 100.0 * self.kills / self.started if self.started else 0.0

    def ci(self):
        lo, hi = wilson(self.kills, self.started)
        return 100 * lo, 100 * hi


def arms(runs):
    out = {}
    for r in runs:
        out.setdefault(r.arm, []).append(r)
    return out


def line(label, t):
    lo, hi = t.ci()
    return ("%-26s started %3d  kills %3d  rate %3.0f%%  Wilson95 %3.0f-%3.0f%%  no-engage %d  leveler-kill %d  harness faults %d"
            % (label, t.started, t.kills, t.rate(), lo, hi, t.noengage, t.leveler, len(t.faults)))


def sensitivity(t):
    if not t.leveler:
        return None
    k = t.kills + t.leveler
    lo, hi = wilson(k, t.started)
    return "  sensitivity: if %d leveler-kill counted as kill: %d/%d = %.0f%% (Wilson95 %.0f-%.0f%%)" % (
        t.leveler, k, t.started, 100.0 * k / t.started, 100 * lo, 100 * hi)


def report(runs, unfinished, w):
    w(HEADER)
    for arm, rs in sorted(arms(runs).items()):
        t = Tally(rs)
        w(line(arm, t))
        s = sensitivity(t)
        if s:
            w(s)
        blocks = {}
        for r in rs:
            blocks.setdefault(r.block, []).append(r)
        if len(blocks) > 1 or "" not in blocks:
            for b, brs in sorted(blocks.items()):
                w("  " + line("block " + (b or "-"), Tally(brs)))
        keys = {}
        for r in rs:
            keys.setdefault(r.key, []).append(r)
        for k, krs in sorted(keys.items()):
            kt = Tally(krs)
            w("  hero %-30s started %3d  kills %3d  rate %3.0f%%  no-engage %d  leveler-kill %d  faults %d" % (
                k, kt.started, kt.kills, kt.rate(), kt.noengage, kt.leveler, len(kt.faults)))
        for r in sorted((r for r in rs if r.cls == "leveler-kill"), key=lambda r: r.name):
            w("  leveler-kill: " + r.name)
        for r in t.faults:
            w("  harness fault (excluded): %s (%s)" % (r.name, r.fault))
    for n in unfinished:
        w("unfinished (no rc yet, skipped): " + n)


def sha_mismatch(runs, arm_names=None):
    seen = {}
    for r in runs:
        if arm_names is not None and r.arm not in arm_names:
            continue
        for k, v in r.shas.items():
            seen.setdefault(k, {}).setdefault(v, []).append(r.name)
    return {k: v for k, v in seen.items() if len(v) > 1}


def compare(runs, a, b, w, allow_mixed=False, expect=None):
    """Returns (exit code, verdict, direction); direction is 'lower'/'higher'/'none' for B relative to A."""
    w(HEADER)
    ar = arms(runs)
    for n in (a, b):
        if n not in ar:
            w("no such arm: " + n)
            return 2, None, None
    mm = sha_mismatch(runs, (a, b))
    if mm:
        for k, v in sorted(mm.items()):
            w("MIXED %s: %s" % (k, "; ".join("%s (%d runs)" % (s[:12], len(n)) for s, n in sorted(v.items()))))
        if not allow_mixed:
            w("refusing to compare runs of different binaries (use --allow-mixed to override)")
            return 2, None, None
        w("--allow-mixed: comparing across different binaries")
    ta, tb = Tally(ar[a]), Tally(ar[b])
    w(line(a, ta))
    w(line(b, tb))
    if not ta.started or not tb.started:
        w("verdict: NOT SEPARATED (an arm has no started runs)")
        return 0, "NOT SEPARATED", "none"
    diff = tb.rate() - ta.rate()
    p = fisher_two_sided(ta.kills, ta.started, tb.kills, tb.started)
    verdict = "DIFFERENT" if p < ALPHA and abs(diff) >= MIN_POINTS else "NOT SEPARATED"
    direction = "none" if verdict != "DIFFERENT" else ("lower" if diff < 0 else "higher")
    w("difference %s - %s: %+.1f points, Fisher two-sided p = %.4g" % (b, a, diff, p))
    w("rule: DIFFERENT iff p < %.2f and |difference| >= %.0f points; else NOT SEPARATED" % (ALPHA, MIN_POINTS))
    w("verdict: %s%s" % (verdict, (", %s %s" % (b, direction)) if direction != "none" else ""))
    rc = 0
    if expect:
        ok = direction == expect
        w("expect %s: %s" % (expect, "PASS" if ok else "FAIL"))
        rc = 0 if ok else 1
    return rc, verdict, direction


def main(argv):
    w = print
    if len(argv) < 3 or argv[1] not in ("report", "compare", "trustset"):
        sys.stderr.write(__doc__)
        return 2
    cmd, path, rest = argv[1], argv[2], argv[3:]
    allow = "--allow-mixed" in rest
    rest = [x for x in rest if x != "--allow-mixed"]
    opts = {}
    pos = []
    i = 0
    while i < len(rest):
        if rest[i].startswith("--"):
            if i + 1 >= len(rest):
                sys.stderr.write("missing value for %s\n" % rest[i])
                return 2
            opts[rest[i]] = rest[i + 1]
            i += 2
        else:
            pos.append(rest[i])
            i += 1
    runs, unfinished = read_arena(path)
    if cmd == "report":
        report(runs, unfinished, w)
        return 0
    if cmd == "compare":
        if len(pos) != 2:
            sys.stderr.write("compare DIR ARM_A ARM_B\n")
            return 2
        exp = opts.get("--expect")
        if exp not in (None, "lower", "higher", "none"):
            sys.stderr.write("--expect lower|higher|none\n")
            return 2
        return compare(runs, pos[0], pos[1], w, allow, exp)[0]
    ctl, bad = opts.get("--control"), opts.get("--must-fail")
    if not ctl or not bad:
        sys.stderr.write("trustset DIR --control ARM --must-fail ARM\n")
        return 2
    report(runs, unfinished, w)
    w("")
    w("trust set: must-fail %s against control %s (want DIFFERENT, treatment lower)" % (bad, ctl))
    rc, verdict, direction = compare(runs, ctl, bad, w, allow)
    if rc == 2:
        w("trust set: FAIL (not comparable)")
        return 2
    ok = verdict == "DIFFERENT" and direction == "lower"
    w("trust set %s: %s" % (bad, "PASS" if ok else "FAIL"))
    return 0 if ok else 1


if __name__ == "__main__":
    sys.exit(main(sys.argv))
