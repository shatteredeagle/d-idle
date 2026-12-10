"""compare: arm tables from the driver's results.json records (replaces ~/.cache/earnedrun/compare.py).

A kill is the results.json `boss_killed` assert (record field boss_killed), never a log line. Every row of every table shows
host, build (tree) and config hash. Arms are never pooled: one table per (class, row, arm). A treatment whose runs sit on a
different host or build than its control gets a CONFOUND warning; a row name that carries two different row hashes is
reported as POLLUTED (the same name was used for different data).
"""
import json
import os
import statistics


def load(paths):
    recs = []
    for p in paths:
        f = p if p.endswith(".json") and os.path.isfile(p) else os.path.join(p, "results.json")
        recs += json.load(open(f))
    return recs


def _killed(r):
    return {True: "KILL", False: "no kill", None: "UNKNOWN"}[r.get("boss_killed")]


def _fmt(v, p=0):
    return "-" if v is None else f"{v:.{p}f}"


def confounds(recs):
    out = []
    ctl = {}
    for r in recs:
        if r["arm"] == "control":
            c = ctl.setdefault(r["class"], {"host": set(), "tree": set()})
            c["host"].add(r["host"]); c["tree"].add(r["tree"])
    arms = {}
    for r in recs:
        if r["arm"] != "control":
            a = arms.setdefault((r["class"], r["arm"]), {"host": set(), "tree": set()})
            a["host"].add(r["host"]); a["tree"].add(r["tree"])
    for (cls, arm), a in sorted(arms.items()):
        c = ctl.get(cls)
        if c is None:
            out.append(f"CONFOUND: {cls} arm {arm} has no control runs")
            continue
        for what in ("host", "tree"):
            if a[what] != c[what]:
                out.append(f"CONFOUND: {cls} arm {arm} ran on {what} {sorted(a[what])} but the control on {sorted(c[what])}")
    return out


def _groups(recs, *keys):
    g = {}
    for r in recs:
        g.setdefault(tuple(r.get(k) for k in keys), []).append(r)
    return g


def polluted(recs):
    out = []
    for (row,), rs in sorted(_groups(recs, "row").items()):
        hs = sorted({r["row_sha256"] for r in rs if r.get("row_sha256")})
        if len(hs) > 1:
            out.append(f"POLLUTED: row name {row} carries {len(hs)} different row hashes ({', '.join(h[:8] for h in hs)}); do not pool")
    return out


def mixed(recs):
    out = []
    for (cls, arm), rs in sorted(_groups(recs, "class", "arm").items()):
        for what in ("host", "tree"):
            v = sorted({r[what] for r in rs})
            if len(v) > 1:
                out.append(f"MIXED: {cls} arm {arm} pools {what} {v}; read the per-row {what} column before comparing")
    return out


def render(recs):
    lines = []
    for (cls, arm, row), rs in sorted(_groups(recs, "class", "arm", "row").items(), key=lambda kv: (kv[0][0], kv[0][1] != "control", kv[0][1], kv[0][2])):
        k = sum(1 for r in rs if r.get("boss_killed") is True)
        vm = [r["vmin"] for r in rs if r.get("boss_killed") is True and r.get("vmin")]
        cheated = [str(r["seed"]) for r in rs if (r.get("writes_after_start") or 0) > 0]
        lines.append(f"\n[{cls} / {arm} / {row}] n={len(rs)} kill={k}/{len(rs)} median vmin to kill={_fmt(statistics.median(vm) if vm else None)}"
                     + (f" CHEATED seeds {','.join(cheated)}" if cheated else ""))
        for r in sorted(rs, key=lambda r: r["seed"]):
            lines.append(f"   seed {r['seed']} {r['status']} {_killed(r)} vmin={_fmt(r.get('vmin'))} clvl={r.get('clvl')} "
                         f"host={r['host']} build={r['tree']} cfg={r.get('config_hash') or '-'} job={r.get('job')}")
    warn = polluted(recs) + confounds(recs) + mixed(recs)
    return "\n".join(lines + [""] + warn) + "\n"


def main(paths):
    print(render(load(paths)), end="")
    return 0
