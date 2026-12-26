#!/usr/bin/env python3
"""Replay stall detectors over stored arm logs (card stallv2, phase 1).

Reads ~/.cache/andyrecert/night-*/SX*/*/out/*.bot.log[.zst], caches the per-minute rows of every arm under
~/.cache/stallreplay/ (small JSON, first run only; zstd is slow) and, for a grid of windows, reports per window which arms
the detector fires on, the class, the delay from the true start of the stall, and false fires (the arm killed Andariel
after the fire). Stdlib only.

  python3 -I tools/provingground/stallreplay.py [--root DIR] [--cache DIR] [--windows 30,45,60,300] [--nights GLOB]
                                                [--clock lines|age] [--min-lines 0] [--list-false] [--arm SUBSTR]

--clock lines: window counted in played minute lines (the v1 clock). --clock age: window counted in virtual game minutes
(the `age` field of the minute line, which jumps while a hero waits).
"""
import argparse, glob, json, os, statistics, subprocess, sys
from concurrent.futures import ProcessPoolExecutor

KEEP = ("age", "clvl", "xp", "kills", "gold", "area", "state", "step", "rstate", "deaths", "restarts", "input",
        "arrivals", "bounces", "explored", "potions", "refusedHoldEp", "refusedHold", "refusedStep", "goal", "time")


def open_log(path):
    if path.endswith(".zst"):
        p = subprocess.Popen(["zstd", "-dc", path], stdout=subprocess.PIPE, stderr=subprocess.DEVNULL)
        return p, p.stdout
    return None, open(path, "rb")


def extract(path):
    """One arm: minute rows, Andariel kill ages, stall dumps. Row index i is the i-th minute line."""
    rows, kills, dumps = [], [], []
    p, fh = open_log(path)
    for raw in fh:
        if b'"msg":"minute"' in raw:
            try:
                d = json.loads(raw)
            except ValueError:
                continue
            row = {k: d[k] for k in KEEP if k in d}
            ins = str(row.get("input", "0")).split("/")
            row["input"] = int(ins[0]) if ins[0].isdigit() else 0
            rows.append(row)
        elif b'"msg":"combat kill"' in raw and b'"boss":true' in raw and b"Andariel" in raw:
            kills.append(len(rows) - 1)  # index of the last minute row before the kill
        elif b'"msg":"stall dump"' in raw:
            try:
                d = json.loads(raw)
                dumps.append({"row": len(rows) - 1, "hotLoop": d.get("hotLoop"), "stalledSec": d.get("stalledSec")})
            except ValueError:
                pass
    fh.close()
    if p:
        p.wait()
    return {"rows": rows, "kill_rows": kills, "dumps": dumps}


def arm_id(path):
    parts = path.split(os.sep)
    i = [j for j, s in enumerate(parts) if s.startswith("night-")][0]
    return parts[i] + "/" + parts[i + 1] + "/" + parts[i + 2]


def load_one(args):
    path, cache = args
    aid = arm_id(path)
    cf = os.path.join(cache, aid.replace("/", "__") + ".json")
    if os.path.exists(cf) and os.path.getmtime(cf) >= os.path.getmtime(path):
        with open(cf) as f:
            return aid, json.load(f)
    d = extract(path)
    d["verdict"] = verdict(os.path.dirname(path))
    os.makedirs(cache, exist_ok=True)
    with open(cf + ".tmp", "w") as f:
        json.dump(d, f)
    os.replace(cf + ".tmp", cf)
    return aid, d


def verdict(outdir):
    try:
        with open(os.path.join(outdir, "results.json")) as f:
            r = json.load(f)["results"][-1]
        return r.get("status", "?") + ":" + str(r.get("reason", ""))[:60]
    except (OSError, ValueError, KeyError, IndexError):
        return "?"


def load_all(root, cache, nights, workers):
    paths = []
    for pat in ("*.bot.log.zst", "*.bot.log"):
        paths += glob.glob(os.path.join(root, nights, "SX*", "*", "out", pat))
    paths = sorted(set(paths))
    # a plain log wins over nothing; a .zst of the same stem is the same arm
    seen, uniq = set(), []
    for p in paths:
        k = p[:-4] if p.endswith(".zst") else p
        if k not in seen:
            seen.add(k)
            uniq.append(p)
    with ProcessPoolExecutor(workers) as ex:
        return dict(ex.map(load_one, [(p, cache) for p in uniq], chunksize=1))


# ---- the detector under test -------------------------------------------------------------------------------------
# Progress = a new high-water of xp (with clvl), gold or kills. The area is NOT a progress signal: a stuck hero cycling
# between town and the field changes area all the time (SXRA6815: 5,800 minutes of it). Waiting rows (state "waiting":
# "Waiting: <area> banned", "Paused" self-pause backoff) do not advance the active clock; they have their own bound.

def progress_key(r):
    return ((r.get("clvl", 0) << 40) | r.get("xp", 0), r.get("gold", 0), r.get("kills", 0))


def is_wait(r):
    return r.get("state") == "waiting"


def detect(rows, window, wait_bound, mode, min_lines, signals):
    """Return (fire_index, last_progress_index, why) or None. window counts active rows (or virtual minutes of active rows
    when mode is age) since the last progress; wait_bound counts waiting rows since the last progress."""
    hi = [-1, -1, -1]
    last = 0
    act = wt = 0
    for i, r in enumerate(rows):
        k = progress_key(r)
        moved = False
        for j in range(3):
            if j in signals and k[j] > hi[j]:
                hi[j], moved = k[j], True
        if moved:
            last, act, wt = i, 0, 0
            continue
        step = 1
        if mode == "age" and i > 0:
            step = max(1, rows[i].get("age", 0) - rows[i - 1].get("age", 0))
        if is_wait(r):
            wt += step
        else:
            act += step
        if i + 1 < min_lines:
            continue
        if act >= window:
            return i, last, "active"
        if wait_bound and wt >= wait_bound:
            return i, last, "wait"
    return None


def classify(rows, a, b):
    """Class of the stalled stretch rows[a:b], from rates per row (calibrated on the 17 true stalls of the stored arms:
    relaunch churn shows 0.25-0.45 restarts and 0.6-1.5 arrivals per row, a pause shows 0 inputs and 50-100 percent
    waiting rows). Needs at least 20 rows of the stretch, so b may be extended by the caller."""
    seg = rows[a:b + 1]
    n = max(1, len(seg) - 1)
    waits = sum(1 for r in seg if is_wait(r)) / len(seg)
    d = lambda k: (seg[-1].get(k, 0) - seg[0].get(k, 0)) / n
    if waits >= 0.5:
        return "POVERTY" if seg[-1].get("gold", 0) < 200 else "FROZEN"
    if d("restarts") >= 0.1 or d("arrivals") >= 0.3:
        return "CHURN"
    if d("input") >= 5:
        return "LIVELOCK"
    return "FROZEN"


def last_xp_row(rows):
    hi, last = -1, 0
    for i, r in enumerate(rows):
        k = (r.get("clvl", 0) << 40) | r.get("xp", 0)
        if k > hi:
            hi, last = k, i
    return last


def table(arms, windows, wait_bound, mode, min_lines, signals, show_false):
    print(f"clock={mode} wait_bound={wait_bound} min_lines={min_lines} signals={sorted(signals)} (0=xp 1=gold 2=kills) arms={len(arms)}")
    print("| window | fired | true stalls | false fires | benign (later xp, no kill) | delay med/max virt min | classes (true) |")
    print("|---|---|---|---|---|---|---|")
    falses = {}
    for w in windows:
        fired = true = false = benign = 0
        delays, classes = [], {}
        for aid, d in sorted(arms.items()):
            rows = d["rows"]
            if not rows:
                continue
            r = detect(rows, w, wait_bound, mode, min_lines, signals)
            if not r:
                continue
            fired += 1
            i, lp, why = r
            cls = classify(rows, lp, i)
            if any(k > i for k in d["kill_rows"]):
                false += 1
                falses.setdefault(w, []).append((aid, i, rows[i], cls, why))
            elif last_xp_row(rows) > i:
                benign += 1
                falses.setdefault(("benign", w), []).append((aid, i, rows[i], cls, why))
            else:
                true += 1
                classes[cls] = classes.get(cls, 0) + 1
                # delay from the TRUE start of the stall: the arm's last xp gain
                t0 = last_xp_row(rows)
                delays.append(rows[i].get("age", i) - rows[t0].get("age", t0))
        med = f"{statistics.median(delays):.0f}/{max(delays):.0f}" if delays else "-"
        print(f"| {w} | {fired} | {true} | {false} | {benign} | {med} | {dict(sorted(classes.items()))} |")
    if show_false:
        print("\nper arm at the first window (fire row/age, via, class, rows after the last xp gain, ended with kill):")
        w = windows[0]
        for aid, d in sorted(arms.items()):
            rows = d["rows"]
            if not rows:
                continue
            r = detect(rows, w, wait_bound, mode, min_lines, signals)
            tail = len(rows) - 1 - last_xp_row(rows)
            if r or tail >= 60:
                f = f"fire row {r[0]} age {rows[r[0]].get('age')} via {r[2]} {classify(rows, r[1], r[0])}" if r else "NO FIRE"
                print(f"  {aid}: {f}; tail after last xp {tail} rows; killed={bool(d['kill_rows'])}; {d['verdict']}")
        for w, lst in falses.items():
            print(f"\nfires that are not true stalls, {w}:")
            for aid, i, r, cls, why in lst:
                print(f"  {aid} row {i} age {r.get('age')} via {why} class {cls} state={r.get('state')!r} step={r.get('step')!r} "
                      f"gold={r.get('gold')} xp={r.get('xp')} area={r.get('area')}")


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--root", default=os.path.expanduser("~/.cache/andyrecert"))
    ap.add_argument("--cache", default=os.path.expanduser("~/.cache/stallreplay"))
    ap.add_argument("--windows", default="30,45,60,300")
    ap.add_argument("--nights", default="night-2026-12-2*")
    ap.add_argument("--clock", default="lines", choices=["lines", "age"])
    ap.add_argument("--signals", default="xp,gold,kills", help="subset of xp,gold,kills")
    ap.add_argument("--wait-bound", type=int, default=0, help="waiting rows since the last progress that fire (0: waits never fire)")
    ap.add_argument("--min-lines", type=int, default=60)
    ap.add_argument("--list-false", action="store_true")
    ap.add_argument("--arm", default="")
    ap.add_argument("--workers", type=int, default=8)
    a = ap.parse_args()
    arms = load_all(a.root, a.cache, a.nights, a.workers)
    if a.arm:
        arms = {k: v for k, v in arms.items() if a.arm in k}
    sig = {"xp": 0, "gold": 1, "kills": 2}
    signals = {sig[s] for s in a.signals.split(",") if s}
    table(arms, [int(x) for x in a.windows.split(",")], a.wait_bound, a.clock, a.min_lines, signals, a.list_false)


if __name__ == "__main__":
    main()
