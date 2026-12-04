#!/usr/bin/env python3
"""Engagement numbers of the arena pack rows (card engagefix, docs/probes/engagement-fix-2026-12-04.md).

Reads the bot logs a Proving Ground run leaves (<id>_<class>_<seed>.bot.log, one JSON object per line) and prints one
TSV row per run, or with --summary an arm summary (LABEL=DIR ...) per class with medians over seeds. Stdlib only, read only.

Per run (V = a named log line):
  kills        `combat kill` lines
  ttc10        virtual seconds from the first `tick` line of the run to the 10th kill (the pack of the row has 10 monsters), ''
               if fewer. NOT from the first fight.tick: that line is logged when a fight ENDS, after its kills (it came out negative)
  kpm          kills per virtual minute over the run (last `tick` vtMs)
  fights       `combat fight.tick` lines
  left_pct     share of fights whose `remaining` is above 0 (fights that ended with hostiles in scope)
  timeout_pct  share of fights with end=timeout (the 4 s walk round); error_pct end=error (cancelled from outside)
  dropped      `combat ignoring target` lines with why time or no-progress (45 s or 12 s drops); requeues are NOT drops (a
               requeue puts the unit last for a few seconds and it comes back, card engagetune)
  requeued     `combat requeue target` lines
  idle_ticks   engage ticks that neither attacked nor moved: sum of ticks - attacks - moves of the fight.tick lines (PROXY
               for idle-with-hostiles: a tick is one poll that picked a target)
  replans      `action cancelled: re-plan` lines
"""
import calendar
import collections
import glob
import json
import os
import re
import statistics
import sys


def load(path):
    rows = []
    try:
        with open(path, errors="replace") as f:
            for line in f:
                if line.startswith("{"):
                    try:
                        rows.append(json.loads(line))
                    except ValueError:
                        pass
    except OSError:
        pass
    return rows


def wall(r):
    m = re.match(r"(\d+)-(\d+)-(\d+)T(\d+):(\d+):(\d+)(\.\d+)?", r.get("time", ""))
    if not m:
        return 0.0
    y, mo, d, h, mi, se = map(int, m.groups()[:6])
    return calendar.timegm((y, mo, d, h, mi, se)) + float(m.group(7) or 0)


def vt_of(rows):
    pts = sorted((wall(r), r["vtMs"] / 1000.0) for r in rows if r.get("msg") == "tick" and "vtMs" in r)

    def f(w):
        if not pts:
            return 0.0
        if w <= pts[0][0]:
            return pts[0][1]
        for (w0, v0), (w1, v1) in zip(pts, pts[1:]):
            if w0 <= w <= w1:
                return v0 + (v1 - v0) * ((w - w0) / (w1 - w0) if w1 > w0 else 0)
        return pts[-1][1]
    return f, (pts[-1][1] if pts else 0.0)


def run_stats(path):
    rows = load(path)
    vt, end_s = vt_of(rows)
    ticks = [r for r in rows if r.get("msg") == "combat fight.tick"]
    kills = [r for r in rows if r.get("msg") == "combat kill"]
    out = {"kills": len(kills), "fights": len(ticks)}
    out["ttc10"] = ""
    t0 = next((r["vtMs"] / 1000.0 for r in rows if r.get("msg") == "tick" and "vtMs" in r), None)
    if t0 is not None and len(kills) >= 10:
        out["ttc10"] = round(vt(wall(kills[9])) - t0, 1)
    out["kpm"] = round(len(kills) / (end_s / 60.0), 2) if end_s > 0 else ""
    n = max(len(ticks), 1)
    out["left_pct"] = round(100.0 * sum(1 for r in ticks if int(r.get("remaining", 0)) > 0) / n, 1)
    out["timeout_pct"] = round(100.0 * sum(1 for r in ticks if r.get("end") == "timeout") / n, 1)
    out["error_pct"] = round(100.0 * sum(1 for r in ticks if r.get("end") == "error") / n, 1)
    ign = [r for r in rows if r.get("msg") == "combat ignoring target" and r.get("why") in ("time", "no-progress")]
    out["dropped"] = len(ign)
    out["requeued"] = sum(1 for r in rows if r.get("msg") == "combat requeue target")
    out["idle_ticks"] = sum(max(0, int(r.get("ticks", 0)) - int(r.get("attacks", 0)) - int(r.get("moves", 0))) for r in ticks)
    out["replans"] = sum(1 for r in rows if r.get("msg") == "action cancelled: re-plan")
    return out


COLS = ["kills", "ttc10", "kpm", "fights", "left_pct", "timeout_pct", "error_pct", "dropped", "requeued", "idle_ticks", "replans"]


def runs(d):
    for p in sorted(glob.glob(os.path.join(d, "**", "*.bot.log"), recursive=True)):
        base = os.path.basename(p)[: -len(".bot.log")]
        yield base, run_stats(p)


def main(argv):
    if argv and argv[0] == "--summary":
        arms = collections.OrderedDict()
        for a in argv[1:]:
            label, _, d = a.partition("=")
            for base, st in runs(d):
                cls = base.split("_")[1] if "_" in base else base
                arms.setdefault((cls, label), []).append(st)
        print("class\tarm\tn\t" + "\t".join(COLS))
        for (cls, label), sts in sorted(arms.items()):
            cells = []
            for c in COLS:
                vals = [s[c] for s in sts if s[c] != ""]
                cells.append(str(round(statistics.median(vals), 2)) if vals else "")
            print(f"{cls}\t{label}\t{len(sts)}\t" + "\t".join(cells))
        return 0
    print("run\t" + "\t".join(COLS))
    for d in argv:
        for base, st in runs(d):
            print(base + "\t" + "\t".join(str(st[c]) for c in COLS))
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
