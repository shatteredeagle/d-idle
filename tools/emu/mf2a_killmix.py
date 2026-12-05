#!/usr/bin/env python3
"""monfid2a: kills of Act 2 desert classes per monster name in bot logs ("combat kill" lines, one JSON object per line).

    python3 -I tools/emu/mf2a_killmix.py monstats.txt LIST_FILE_OR_LOG...

A path ending in .lst is a file of log paths (one per line). Maps the log's `class` (hcIdx) to the monstats id; prints, for the
desert ids that spawn in Levels 41-46 Normal (argument is the id list in the module), kills, share of ALL kills in the logs that
hold at least one such kill, and the XP the log credits. Read only. Used by act2-monster-fidelity-a-desert-2026-12-05.md."""
import csv, json, sys, collections

DESERT = set("zombie5 foulcrow3 brute4 sandraider2 sandmaggot1 sandmaggot3 clawviper2 clawviper3 sandleaper1 sandleaper2 sandleaper3 "
             "pantherwoman1 pantherwoman2 pantherwoman3 pantherwoman4 swarm1 scarab1 scarab2 scarab4 mummy3 unraveler2 vulture1 vulture2 "
             "crownest3 slinger1 slinger4 slinger5 slinger6".split())


def main(ms_path, args):
    rows = list(csv.reader(open(ms_path, encoding="latin1"), delimiter="\t"))
    ids = {r[rows[0].index("hcIdx")]: r[0] for r in rows[1:] if len(r) > 3}
    logs = []
    for a in args:
        logs += [l.strip() for l in open(a)] if a.endswith(".lst") else [a]
    per_all, per_log, used = collections.Counter(), collections.Counter(), 0
    xp = collections.Counter()
    for p in logs:
        c, x = collections.Counter(), collections.Counter()
        for l in open(p, errors="replace"):
            if '"combat kill"' not in l:
                continue
            try:
                d = json.loads(l)
            except ValueError:
                continue
            k = ids.get(str(d.get("class")), "?")
            c[k] += 1
            x[k] += d.get("xp", 0)
        if any(k in DESERT for k in c):
            used += 1
            per_all.update(c)
            xp.update(x)
    tot = sum(per_all.values())
    print("logs with a desert kill", used, "kills in them", tot)
    des = sum(v for k, v in per_all.items() if k in DESERT)
    print("desert-class kills", des, round(100 * des / max(tot, 1), 1), "% of those kills")
    for k, v in per_all.most_common():
        if k in DESERT:
            print(k, v, round(100 * v / max(des, 1), 1), "% of desert kills", xp[k])


if __name__ == "__main__":
    if len(sys.argv) < 3:
        sys.exit(__doc__)
    main(sys.argv[1], sys.argv[2:])
