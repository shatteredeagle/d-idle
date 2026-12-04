#!/usr/bin/env python3
"""Per-run numbers for the dark-launch readiness test (card readycombat, TASK-1603).

Reads the files a Proving Ground run leaves next to results.json:
  <id>_<class>_<seed>.json     the verdict (status, virtual_min, wall_sec, writes after start)
  <id>_<class>_<seed>.bot.log  the bot's JSON log (one object per line)
  <id>_<class>_<seed>.jnl      the d2dctl journal (tab separated: '>' tick verb reply-hash caller)

and prints one TSV row per run, or an arm summary with --summary. Pure stdlib, read only.

  readycombat_stats.py DIR [DIR ...]            one row per run
  readycombat_stats.py --summary LABEL=DIR ...  rows grouped by scenario and label, medians over seeds

Metrics (V = read from the files named; the uptime is a PROXY, see state_uptime):
  ticks          last journal tick (25 per virtual second)
  deaths         max `deaths` of the `minute` lines, and lines that say the hero died
  potions        potionsUsed of the last `minute` line
  kills          kills of the last `minute` line
  damage         sum of `damage` of the `combat fight` summary lines (life drops, healing not netted)
  minlife        lowest `minlife` percent of the fight lines
  buff_casts     `combat buff` lines (by skill in buffs)
  state_uptime   share of journal ticks at which the `debug states` reply differs from the first reply of the
                 run (the hero starts with no state). It is "any state on", not one buff: S for a one-buff
                 hero (Sorceress Frozen Armor), a lower bound of the union for a hero with several buffs.
  sidesteps, reversals  `combat sidestepping missile` lines, and how often the target flips back to a point
                 seen two sidesteps earlier within a fight (a dance)
  evid           `combat evidence` outcomes by rule (attribute order is alphabetical in the line)
  shadow         `upkeep shadow` lines (mode 1) by `what`
  ckpt           `checkpoint` transitions (from>to) and `checkpoint retreat` lines
"""
import collections
import glob
import json
import os
import re
import statistics
import sys


def load_log(path):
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


def journal_states(path):
    """(ticks, uptime) from the debug states replies of the journal; uptime is None when none were read."""
    last_tick, series = 0, []
    try:
        with open(path, errors="replace") as f:
            for line in f:
                if not line.startswith(">"):
                    continue
                p = line.rstrip("\n").split("\t")
                if len(p) < 4:
                    continue
                try:
                    t = int(p[1])
                except ValueError:
                    continue
                last_tick = max(last_tick, t)
                if p[2] == "debug states":
                    series.append((t, p[3]))
    except OSError:
        return 0, None
    if not series:
        return last_tick, None
    base = series[0][1]
    on, total = 0, 0
    for (t0, h0), (t1, _) in zip(series, series[1:] + [(last_tick, "")]):
        d = max(0, t1 - t0)
        total += d
        if h0 != base:
            on += d
    return last_tick, (on / total if total else None)


def run_metrics(base):
    log = load_log(base + ".bot.log")
    try:
        res = json.load(open(base + ".json"))
    except (OSError, ValueError):
        res = {}
    m = {"id": res.get("id", os.path.basename(base)), "class": res.get("class", ""), "seed": res.get("seed", ""),
         "status": res.get("status", "?"), "wall_s": res.get("wall_sec", 0)}
    ticks, up = journal_states(base + ".jnl")
    m["ticks"], m["state_uptime"] = ticks, up
    minute = [r for r in log if r.get("msg") == "minute"]
    m["minutes"] = len(minute)
    m["deaths"] = max([r.get("deaths", 0) for r in minute] or [0])
    m["died_lines"] = sum(1 for r in log if re.search(r"character died|hero died|you died", str(r.get("msg", "")), re.I))
    m["potions"] = minute[-1].get("potionsUsed", 0) if minute else 0
    m["kills"] = minute[-1].get("kills", 0) if minute else 0
    fights = [r for r in log if str(r.get("msg", "")).startswith("combat fight area=")]
    dmg = mn = 0
    mn = 100
    for r in fights:
        mm = re.search(r"damage=(\d+) minlife=(\d+)", r["msg"])
        if mm:
            dmg += int(mm.group(1))
            mn = min(mn, int(mm.group(2)))
    m["fights"], m["damage"], m["minlife"] = len(fights), dmg, (mn if fights else None)
    ticks_ = [r for r in log if r.get("msg") == "combat fight.tick"]
    m["fight_moves"] = sum(r.get("moves", 0) for r in ticks_)
    m["fight_attacks"] = sum(r.get("attacks", 0) for r in ticks_)
    m["fight_dodges"] = sum(r.get("dodges", 0) for r in ticks_)
    buffs = collections.Counter(r.get("skill") for r in log if r.get("msg") == "combat buff")
    m["buff_casts"], m["buffs"] = sum(buffs.values()), dict(buffs)
    side = [r for r in log if r.get("msg") == "combat sidestepping missile"]
    m["sidesteps"] = len(side)
    pts = [tuple((r.get("to") or {}).values()) for r in side]
    m["reversals"] = sum(1 for i in range(2, len(pts)) if pts[i] == pts[i - 2] and pts[i] != pts[i - 1])
    ev = collections.Counter()
    for r in log:
        if r.get("msg") == "combat evidence":
            ev["%s/%s" % (r.get("rule"), r.get("outcome"))] += 1
    m["evid"] = dict(ev)
    m["never_in_range"] = sum(1 for r in log if "never in range" in json.dumps(r))
    sh = collections.Counter(str(r.get("what")) for r in log if "upkeep shadow" in str(r.get("msg")))
    m["shadow"] = dict(sh)
    ck = collections.Counter()
    for r in log:
        if r.get("msg") == "checkpoint":
            ck["%s>%s" % (r.get("from"), r.get("to"))] += 1
        elif r.get("msg") == "checkpoint retreat":
            ck["retreat"] += 1
    m["ckpt"] = dict(ck)
    m["nav_stuck"] = sum(1 for r in log if r.get("msg") in ("nav stuck",))
    return m


def runs(d):
    for p in sorted(glob.glob(os.path.join(d, "*.bot.log"))):
        yield run_metrics(p[: -len(".bot.log")])


COLS = ["id", "class", "seed", "status", "wall_s", "ticks", "deaths", "potions", "kills", "fights", "damage", "minlife",
        "buff_casts", "state_uptime", "sidesteps", "reversals", "fight_moves", "fight_attacks", "never_in_range", "nav_stuck"]


def fmt(v):
    if isinstance(v, float):
        return "%.2f" % v
    return "" if v is None else str(v)


def main(argv):
    summary = "--summary" in argv
    args = [a for a in argv if a != "--summary"]
    if not args:
        print(__doc__)
        return 2
    if not summary:
        print("\t".join(COLS + ["evid", "shadow", "ckpt"]))
        for d in args:
            for m in runs(d):
                print("\t".join([fmt(m.get(c)) for c in COLS] + [json.dumps(m["evid"]), json.dumps(m["shadow"]), json.dumps(m["ckpt"])]))
        return 0
    groups = collections.OrderedDict()
    for a in args:
        label, _, d = a.partition("=")
        for m in runs(d):
            groups.setdefault((m["id"], m["class"], label), []).append(m)
    num = ["deaths", "potions", "kills", "damage", "minlife", "buff_casts", "state_uptime", "sidesteps", "reversals",
           "fight_moves", "fight_attacks", "never_in_range", "nav_stuck", "ticks"]
    print("scenario\tclass\tarm\tn\tgreen\t" + "\t".join(num) + "\tevid\tckpt")
    for (sid, cls, label), ms in groups.items():
        row = [sid, cls, label, str(len(ms)), str(sum(1 for m in ms if m["status"] == "GREEN"))]
        for c in num:
            vals = [m[c] for m in ms if m.get(c) is not None]
            if c in ("deaths", "sidesteps", "reversals", "never_in_range", "nav_stuck"):
                row.append("%d/%d" % (sum(vals), len(ms)) if vals else "")
            else:
                row.append(fmt(statistics.median(vals)) if vals else "")
        ev = collections.Counter()
        ck = collections.Counter()
        for m in ms:
            ev.update(m["evid"])
            ck.update(m["ckpt"])
        row += [json.dumps(dict(ev)), json.dumps(dict(ck))]
        print("\t".join(row))
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
