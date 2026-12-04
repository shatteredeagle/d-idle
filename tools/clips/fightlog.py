#!/usr/bin/env python3
"""Per-fight numbers of one Proving Ground arena attempt from its bot log (card clips).

usage: fightlog.py RUNDIR   (RUNDIR holds one *.bot.log; searched recursively)
Prints one JSON object: hero kit at the boss level, each `boss run` line, and counters between the pull and the end.
Tags in the doc that uses it: V = read from these log lines.
"""
import glob, json, os, re, sys

def lines(path):
    for l in open(path, errors="replace"):
        try:
            yield json.loads(l)
        except ValueError:
            pass

def analyze(d):
    logs = sorted(glob.glob(os.path.join(d, "**", "*.bot.log"), recursive=True))
    if not logs:
        return None
    out = {"log": logs[0], "runs": [], "potions": [], "backoffs": 0, "merc_died": 0, "deaths": [], "fights": [], "kills": {}}
    zone = None
    pull = None
    for r in lines(logs[0]):
        m = r.get("msg", "")
        if m == "zone entry" and r.get("area") == 37 and zone is None:
            zone = {k: r.get(k) for k in ("clvl", "life", "mana", "def", "block", "dmg", "dmgpct", "ar", "merc")}
            out["zone37"] = zone
        if m.startswith("quest board: step Kill Andariel") and pull is None:
            pull = r["time"]
            out["pull_time"] = pull
        if pull is None:
            continue
        if m == "boss run":
            out["runs"].append({k: r.get(k) for k in ("killed", "elapsed", "bossMaxLife", "err", "notes", "phases", "time")})
        elif m == "combat potion":
            out["potions"].append({"kind": r.get("kind"), "life": r.get("life"), "t": r["time"]})
        elif m == "combat melee: backing off":
            out["backoffs"] += 1
        elif m == "merc: died":
            out["merc_died"] += 1
        elif m.startswith("death autopsy"):
            out["deaths"].append(m[:300])
        elif m.startswith("combat fight area=37"):
            out["fights"].append(m[:400])
        elif m == "combat kill":
            k = r.get("monster")
            out["kills"][k] = out["kills"].get(k, 0) + 1
        elif m == "minute" and r.get("area") == 37:
            out.setdefault("minutes", []).append({k: r.get(k) for k in ("life", "maxLife", "hpMinPct", "dmgTaken", "hitsTaken", "potionsUsed", "mp", "maxMana")})
        if m == "boss run" and r.get("killed"):
            break
    return out

if __name__ == "__main__":
    print(json.dumps(analyze(sys.argv[1]), indent=1))
