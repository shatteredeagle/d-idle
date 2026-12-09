# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp53 comparisons (d2lod-bot).

    dp53_cmp.py path  DUMP game.tsv     # test_dp53_path's dump (d2d's D lines) against dp53_path_oracle.py game's rows
    dp53_cmp.py crowd CASES game.tsv d2d.tsv
Prints the counts and the first examples; exit 1 when anything differs.
"""
import collections
import sys


def path(dump, gamefile, tag="D"):
    g = {}
    for line in open(gamefile):
        c = line.rstrip("\n").split("\t")
        g[tuple(c[:4])] = c
    n = same_pts = same_frames = faults = 0
    per = collections.Counter()
    ex = []
    for line in open(dump):
        f = line.split()
        if not f or f[0] != tag:
            continue
        key = (f[1], f[2], f[3], f[4])
        c = g.get(key)
        if not c or c[4] == "FAULT":
            faults += c is not None
            continue
        cnt = int(f[12])
        d_pts = f[13:13 + cnt]
        d_frames = int(f[14 + cnt])
        g_pts = c[6].split() if c[6] else []
        n += 1
        pe, fe = d_pts == g_pts, d_frames == int(c[7])
        same_pts += pe
        same_frames += fe
        sx, sy, tx, ty, tu, steps = (int(v) for v in f[5:11])
        dist = max(abs(tx - sx), abs(ty - sy))
        per[(f[2], "pts_ok" if pe else "pts_DIFF")] += 1
        per[("level" + f[2], "pts_ok" if pe else "pts_DIFF")] += 1
        per[("shape" + f[3], "pts_ok" if pe else "pts_DIFF")] += 1
        if (not pe or not fe) and len(ex) < 12:
            ex.append((key, (sx, sy, tx, ty, "unit" if tu else "spot", steps), "d2d", d_pts[:6], d_frames, "game", g_pts[:6], int(c[7]), "ptype", c[4]))
    print(f"[{'d2d as is' if tag == 'D' else 'near 1 always'}] path pairs {n}: points equal {same_pts}, differ {n - same_pts}; frames equal {same_frames}, differ {n - same_frames}; rig faults skipped {faults}")
    for k in sorted(per):
        print("  ", k, per[k])
    for e in ex:
        print("  e.g.", e)
    return 0 if same_pts == n and same_frames == n else 1


def crowd(cases, gamefile, d2dfile):
    g = {l.split("\t")[0]: l.rstrip("\n").split("\t") for l in open(gamefile)}
    d = {l.split()[0]: l.split() for l in open(d2dfile)}
    n = diff = 0
    per = collections.Counter()
    ex = []
    for line in open(cases):
        cid = line.split()[0]
        if cid not in g or cid not in d:
            continue
        n += 1
        gb, db = int(g[cid][1]), int(d[cid][1])
        via, mp, mask, nothers = g[cid][2], g[cid][3], g[cid][4], int(g[cid][5])
        per[(via, "n")] += 1
        if gb != db:
            diff += 1
            kind = "d2d_blocks_game_free" if db and not gb else "game_blocks_d2d_free"
            per[(via, kind, "grid" if int(d[cid][2]) else "crowd" if int(d[cid][3]) else "none")] += 1
            per[("others", min(nothers, 3), kind)] += 1
            if len(ex) < 10:
                ex.append((cid, via, "pattern", mp, "mask", mask, "others", nothers, "game", gb, "d2d", db, line.strip()[:160]))
    print(f"crowd probes {n}: differ {diff}")
    for k in sorted(per, key=str):
        print("  ", k, per[k])
    for e in ex:
        print("  e.g.", e)
    return 0 if diff == 0 else 1


if __name__ == "__main__":
    a = sys.argv[1:]
    if a and a[0] == "path" and len(a) == 3:
        sys.exit(path(a[1], a[2]) | path(a[1], a[2], "A"))
    if a and a[0] == "crowd" and len(a) == 4:
        sys.exit(crowd(a[1], a[2], a[3]))
    sys.exit(__doc__)
