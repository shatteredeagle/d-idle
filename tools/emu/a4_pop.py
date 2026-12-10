#!/usr/bin/env python3
"""act4fid: per-class population of the Act 4 Normal levels from tools/emu/ms_spawn.py lines (am_batch.sh run with LIDS=104,...,108).

    LIDS=104,105,106,107,108 tools/emu/am_batch.sh OUT 1 6 2 ; python3 -I tools/emu/a4_pop.py OUT monstats.txt
Prints per level the mean unit count per seed, the mean count per class, flagged units (flags != 0: unique / champion / minion bits, as
ms_spawn writes them) and the unit level (statlvl); then the pooled class share over the five levels with a mean unit weight per level
(the population share is V run: game.exe's own room fill, seeds as the file holds)."""
import collections
import csv
import sys


def main(pop, monstats):
    rows = list(csv.reader(open(monstats, encoding="latin1"), delimiter="\t"))
    ids = {r[1]: r[0] for r in rows[1:] if len(r) > 1 and r[1].strip()}
    per = collections.defaultdict(lambda: collections.defaultdict(collections.Counter))
    flagged = collections.defaultdict(collections.Counter)
    lvl = collections.defaultdict(collections.Counter)
    seeds = collections.defaultdict(set)
    for l in open(pop):
        t = l.split()
        if not t or t[0] != "U":
            continue
        lid, seed, cls, flags, statlvl = int(t[1]), int(t[2]), t[4], int(t[5], 16), int(t[6])
        seeds[lid].add(seed)
        per[lid][seed][ids.get(cls, cls)] += 1
        lvl[lid][statlvl] += 1
        if flags:
            flagged[lid][(ids.get(cls, cls), flags)] += 1
    pooled = collections.Counter()
    units = collections.Counter()
    for lid in sorted(per):
        n = len(seeds[lid])
        tot = collections.Counter()
        for s in per[lid].values():
            tot.update(s)
        print(f"level {lid}: {sum(tot.values()) / n:.1f} units per seed ({n} seeds); unit levels {dict(sorted(lvl[lid].items()))}")
        for c, k in tot.most_common():
            print(f"    {c:16s} {k / n:6.2f}")
            pooled[c] += k / n
            units[c] += k
        if flagged[lid]:
            print("    flagged (class, flags): " + ", ".join(f"{c} {f}: {k / n:.2f}" for (c, f), k in flagged[lid].most_common(8)))
    tot = sum(pooled.values())
    print("pooled over the five levels (equal level weight not applied: unit counts summed):")
    for c, k in pooled.most_common():
        print(f"    {c:16s} {100 * k / tot:5.1f} %")
    print("units over all seeds and levels:")
    for c, k in units.most_common():
        print(f"    {c:16s} {k}")


if __name__ == "__main__":
    main(*sys.argv[1:3])
