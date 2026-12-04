#!/usr/bin/env python3
"""Fight time series of one clipstap frames.jsonl (card clips): hero life and the watched boss's life every 0.2 s.

usage: series.py FRAMEDIR   -> JSON summary on stdout; add --csv to print the series.
Fight window = first frame where the boss has lost life until the hero's life reaches 0 or the boss's does.
Life drops are summed per frame; a rise (potion, portal heal) is not counted as damage taken.
"""
import json, os, re, sys

def rows(d):
    for l in open(os.path.join(d, "frames.jsonl")):
        r = json.loads(l)
        s = " ".join(r["state"] or [])
        m = re.search(r"\blife=(\d+)/(\d+) mana=(\d+)/(\d+)", s)
        lv = re.search(r"\blevel=(\d+)", s)
        hp = mx = None
        for x in (r["mon"] or []):
            f = x.split("\t")
            if len(f) > 5 and "/" in f[5]:
                hp, mx = map(int, f[5].split("/"))
        yield dict(f=r["f"], tick=r["tick"], life=int(m.group(1)) if m else None, maxlife=int(m.group(2)) if m else None,
                   mana=int(m.group(3)) if m else None, maxmana=int(m.group(4)) if m else None, bhp=hp, bmax=mx,
                   clvl=int(lv.group(1)) if lv else None)

def summary(d):
    R = list(rows(d))
    start = next((i for i, r in enumerate(R) if r["bhp"] is not None and r["bmax"] and r["bhp"] < r["bmax"]), None)
    if start is None:
        return {"fight": None, "frames": len(R)}
    end = len(R) - 1
    for i in range(start, len(R)):
        if R[i]["life"] == 0 or R[i]["bhp"] in (0, None):
            end = i
            break
    W = R[start:end + 1]
    dt = (W[-1]["tick"] - W[0]["tick"]) * 0.04
    taken = 0
    heals = 0
    bursts = []
    for a, b in zip(W, W[1:]):
        dl = a["life"] - b["life"]
        if dl > 0:
            taken += dl
        elif dl < 0:
            heals += -dl
    # worst 2 s (10 frames) of life loss
    worst = 0
    for i in range(len(W) - 10):
        loss = sum(max(0, W[j]["life"] - W[j + 1]["life"]) for j in range(i, i + 10))
        worst = max(worst, loss)
    b0 = W[0]
    return {"fight": {"clvl": b0["clvl"], "t_s": round(dt, 1), "boss_max": b0["bmax"], "boss_end": W[-1]["bhp"],
                      "dealt": (b0["bmax"] - (W[-1]["bhp"] or 0)), "dealt_dps": round((b0["bmax"] - (W[-1]["bhp"] or 0)) / dt, 1) if dt else None,
                      "hero_max": b0["maxlife"], "hero_start": b0["life"], "hero_min": min(r["life"] for r in W), "hero_end": W[-1]["life"],
                      "taken": taken, "taken_dps": round(taken / dt, 1) if dt else None, "heal_gain": heals, "worst_2s_loss": worst,
                      "mana_start": b0["mana"], "mana_end": W[-1]["mana"], "maxmana": b0["maxmana"],
                      "died": W[-1]["life"] == 0, "boss_dead": W[-1]["bhp"] == 0}, "frames": len(R)}

if __name__ == "__main__":
    d = sys.argv[1]
    if "--csv" in sys.argv:
        for r in rows(d):
            print(",".join(str(r[k]) for k in ("f", "tick", "life", "mana", "bhp")))
    else:
        print(json.dumps(summary(d), indent=1))
