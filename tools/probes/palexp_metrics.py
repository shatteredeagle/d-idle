#!/usr/bin/env python3
"""Per-arm metrics of the Paladin damage experiment (card palexp).

usage: palexp_metrics.py ARM=DIR [ARM=DIR ...]   DIR is a fetched labmac job (holds out/report.json and the bot logs)

Per cell: kill, death, trips (runner report); Andariel's lowest life percent seen; her attack events by hero skill
(journal `engage attack`); contact seconds = sum of gaps between her engage events that are 3 s or less; hero damage
dealt per second in contact = (100 - lowest life percent) x her life / contact seconds, her life being ANDARIEL_LIFE
(U: the Normal row, the audit used 1024); aura swaps per minute = `combat aura up` lines over the cell's virtual minutes.
Tags: V from the logs, I the arithmetic. Judge of the kill is the runner, not this script.
"""
import glob, json, os, sys, collections

ANDARIEL_LIFE = 1024


def cells(d):
    rep = json.load(open(os.path.join(d, "out", "report.json")))
    for c in rep["cells"]:
        for a in c["attempts"]:
            yield c["id"], a


def analyse(d):
    rows = []
    res = {}
    for r in glob.glob(os.path.join(d, "out", "*", "results.json")):
        try:
            for x in json.load(open(r)).get("results", []):
                res[x.get("seed")] = x
        except Exception:
            pass
    for cid, a in cells(d):
        log = os.path.join(d, "out", a["log"])
        sk = collections.Counter()
        times, low, aura, vmax, pull = [], 100, 0, 0, -1
        for l in open(log, errors="replace"):
            if '"msg":"combat aura up"' in l:
                aura += 1
            if '"boss view: unique"' in l and '"name":"Andariel"' in l:
                try:
                    low = min(low, json.loads(l)["lifePct"])
                except Exception:
                    pass
            if '"ev":"engage"' in l and '"mon":"Andariel"' in l:
                e = json.loads(l)
                times.append(e["vtMs"])
                if pull < 0 and e.get("code") == "attack":
                    pull = e.get("hp", -1)
                if e.get("code") == "attack":
                    sk[e.get("skill", "?")] += 1
        times.sort()
        contact = sum(b - a_ for a_, b in zip(times, times[1:]) if b - a_ <= 3000) / 1000.0
        att = sum(sk.values())
        dealt = (100 - low) * ANDARIEL_LIFE / 100.0
        vmin = 20.0
        for p in glob.glob(os.path.join(os.path.dirname(log), "*.json")):
            try:
                j = json.load(open(p))
                if isinstance(j, dict) and "virtual_min" in j:
                    vmin = j["virtual_min"] or vmin
            except Exception:
                pass
        rows.append(dict(cell=cid, seed=os.path.basename(log).split("_")[-1].split(".")[0], killed=a["killed"], died=a["died"],
                         trips=a["trips"], low=low, pull=pull, attacks=att, skills=dict(sk), contact=contact,
                         dps=(dealt / contact if contact > 0 else 0.0), zeal=(sk["Zeal"] / att if att else 0.0),
                         sac=(sk["Sacrifice"] / att if att else 0.0), aura_pm=aura / vmin, vmin=vmin))
    return rows


def main(argv):
    for arg in argv:
        arm, d = arg.split("=", 1)
        rows = analyse(d)
        print(f"== {arm}: cells {len(rows)}")
        for r in sorted(rows, key=lambda r: r["seed"]):
            print(f"  seed {r['seed']} kill {int(r['killed'])} died {int(r['died'])} trips {r['trips']} low {r['low']}% attacks {r['attacks']} {r['skills']} contact {r['contact']:.1f}s dps {r['dps']:.1f} aura/min {r['aura_pm']:.2f}")
        n = len(rows) or 1
        print(f"  TOTAL kills {sum(r['killed'] for r in rows)} deaths {sum(r['died'] for r in rows)} trips {sum(r['trips'] for r in rows)} "
              f"zeal {sum(r['zeal'] for r in rows)/n:.2f} sac {sum(r['sac'] for r in rows)/n:.2f} mean dps {sum(r['dps'] for r in rows)/n:.1f} "
              f"mean aura/min {sum(r['aura_pm'] for r in rows)/n:.2f} mean low {sum(r['low'] for r in rows)/n:.0f}%")


if __name__ == "__main__":
    main(sys.argv[1:])
