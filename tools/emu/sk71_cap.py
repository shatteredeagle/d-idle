#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp71: the server's skill-point spend (packet 0x3b) run from its real entry. Never runs a game.

Copy next to mm_launch.py in a checkout of upstream tools/emu and run there (sk71_run.sh does):
    sk71_cap.py game TABLES_DIR OUT          # game.exe 1.14d: FUN_0054bd90 for each case
    sk71_cap.py d2d  TABLES_DIR OUT          # d2d's can_learn rule, ported line for line (clvl < req + points, in_game, max, stats, prereqs)

A case is `skill L n prereq`: the unit is a real spawned unit (FUN_00555230) made a player of class = the skill's class (unit +0 = 0, +4 = class), its
level (stat 0xc) set to L and its unspent points (stat 5) to 5 with the stat setter FUN_006272b0, the skill's own level set to n with FUN_00647280,
prereq = 1: each prerequisite skill given 1 point, 0: none. Then game.exe's own packet handler FUN_0054bd90 (ECX game, EDX player, a 3 byte packet
`3b skill_lo skill_hi`, size 3) runs from its entry. Line of OUT: `skill L n prereq ret pts_after skill_after`.
ret: 0 accepted, 2 invalid / at max (the handler's own message), 3 refused silently.
"""
import csv
import os
import struct
import sys

from mm_launch import G, rows

RECORD, ROW = 0x23C, 0xB98
SK = ("Fire Bolt", "Warmth", "Meteor", "Hydra", "Frozen Orb", "Cold Mastery", "Teleport")


def skills(tables):
    rs = list(csv.DictReader(open(os.path.join(tables, "skills.txt"), encoding="latin-1"), delimiter="\t"))
    return {r["skill"]: r for r in rs if r["skill"] and r["skill"] != "Expansion"}


def num(s):
    try:
        return int(s)
    except (TypeError, ValueError):
        return 0


def cases(sk):
    ids = {n: r for n, r in sk.items()}
    out = []
    for name in SK:
        r = ids[name]
        req = num(r["reqlevel"])
        has_pre = any(r[f"reqskill{i}"] for i in (1, 2, 3))
        for n in range(0, 21):
            lv = sorted({1, req - 1, req, req + n - 2, req + n - 1, req + n, req + n + 1, req + n + 2, 98, 99} - {0} | {x for x in (req + n,) if 0 < x < 100})
            for L in lv:
                if 0 < L < 100:
                    for pre in ((1,) if not has_pre else (0, 1)):
                        out.append((name, L, n, pre))
    return out


def game(tables, out):
    sk = skills(tables)
    mons = {m["Id"]: m for m in rows(tables, "monstats.txt")}
    cls_of = {"ama": 0, "sor": 1, "nec": 2, "pal": 3, "bar": 4, "dru": 5, "ass": 6}
    g = G(0)
    e = g.e
    u, _, _ = g.unit(int(mons["fallen1"]["hcIdx"]), 0)
    e.w32(u, 0)                                      # a player unit
    pkt = e.alloc(16)
    f = open(out, "w")

    def setstat(stat, target):
        cur = e.s32(e.call(0x625480, u, stat, 0)) if False else (e.call(0x625480, u, stat, 0) & 0xFFFFFFFF)
        cur = cur - (1 << 32) if cur & 0x80000000 else cur
        e.call(0x6272B0, u, stat, (target - cur) & 0xFFFFFFFF, 0)

    def setsk(sid, level):
        e.call(0x647280, u, sid, level, 1, 0x6dab88, 0x112a)

    f.write("# skill L n prereq ret pts_after skill_after\n")
    for name, L, n, pre in cases(sk):
        r = sk[name]
        sid = int(r["Id"])
        e.w32(u + 4, cls_of[r["charclass"]])
        for s2 in sk.values():                       # a clean skill list: every row of this class at 0, then the case
            pass
        for i in (1, 2, 3):
            p = r[f"reqskill{i}"]
            if p:
                setsk(int(sk[p]["Id"]), 1 if pre else 0)
        setstat(0xC, L)
        setstat(5, 5)
        setsk(sid, n)
        e.w32(pkt, 0)
        e.mu.mem_write(pkt, bytes([0x3B]) + struct.pack("<H", sid))
        try:
            ret = e.call(0x54BD90, pkt, 3, ecx=g.g, edx=u) & 0xFFFFFFFF
            err = ""
        except Exception as ex:  # noqa: BLE001
            ret, err = -1, f" ERR {type(ex).__name__}"
        pts = e.call(0x625480, u, 5, 0) & 0xFFFFFFFF
        rec = e.call(0x6439B0, -1 & 0xFFFFFFFF, ecx=u, edx=sid) if False else 0
        lvl = e.call(0x6447B0, ecx=u, edx=sid) & 0xFFFFFFFF
        f.write(f"{name.replace(' ', '_')} {L} {n} {pre} {ret} {pts} {lvl}{err}\n")
    f.close()


def fns(tables, out):
    """The three callees alone at the same cases: FUN_00644750 (reqlevel + points), FUN_006447d0 (the prerequisite check), FUN_00644920 (stats)."""
    sk = skills(tables)
    mons = {m["Id"]: m for m in rows(tables, "monstats.txt")}
    cls_of = {"ama": 0, "sor": 1, "nec": 2, "pal": 3, "bar": 4, "dru": 5, "ass": 6}
    g = G(0)
    e = g.e
    u, _, _ = g.unit(int(mons["fallen1"]["hcIdx"]), 0)
    e.w32(u, 0)
    f = open(out, "w")
    f.write("# skill L n prereq FUN_00644750 FUN_006447d0 FUN_00644920\n")
    for name, L, n, pre in cases(sk):
        r = sk[name]
        sid = int(r["Id"])
        e.w32(u + 4, cls_of[r["charclass"]])
        for i in (1, 2, 3):
            p = r[f"reqskill{i}"]
            if p:
                e.call(0x647280, u, int(sk[p]["Id"]), 1 if pre else 0, 1, 0x6dab88, 0x112a)
        cur = e.call(0x625480, u, 0xC, 0)
        cur = cur - (1 << 32) if cur & 0x80000000 else cur
        e.call(0x6272B0, u, 0xC, (L - cur) & 0xFFFFFFFF, 0)
        e.call(0x647280, u, sid, n, 1, 0x6dab88, 0x112a)
        a, b, c = (e.call(x, u, sid) & 0xFFFFFFFF for x in (0x644750, 0x6447D0, 0x644920))
        f.write(f"{name.replace(' ', '_')} {L} {n} {pre} {a} {b} {c}\n")
    f.close()


def casefile(tables, out):
    """Input of tools/emu/sk71_d2d.cpp: `skill cls idx L n prereq req1 req2 req3` (idx = the skill's row order within its class, d2d's class_skills index; req = the
    prerequisite indices, -1 none). The C++ driver runs d2d's rules::can_learn on the real loaded tables and prints the game side's line format."""
    sk = skills(tables)
    code = ("ama", "sor", "nec", "pal", "bar", "dru", "ass")
    rows_ = [r for r in csv.DictReader(open(os.path.join(tables, "skills.txt"), encoding="latin-1"), delimiter="\t") if r["skill"] and r["skill"] != "Expansion"]
    f = open(out, "w")
    for name, L, n, pre in cases(sk):
        c = sk[name]["charclass"]
        mine = [r["skill"] for r in rows_ if r["charclass"] == c]
        req = [mine.index(sk[name][f"reqskill{i}"]) if sk[name][f"reqskill{i}"] else -1 for i in (1, 2, 3)]
        f.write(f"{name.replace(' ', '_')} {code.index(c)} {mine.index(name)} {L} {n} {pre} {req[0]} {req[1]} {req[2]}\n")
    f.close()


def bot(tables, out):
    """Our bot's rule (internal/skilltree/skilltree.go:165 CanAdd: h.Level < s.ReqLevel, no points term), ported the same way, for the mutation count."""
    sk = skills(tables)
    f = open(out, "w")
    f.write("# skill L n prereq ret pts_after skill_after\n")
    for name, L, n, pre in cases(sk):
        r = sk[name]
        ok = n < (num(r["maxlvl"]) or 20) and L >= num(r["reqlevel"])
        if any(r[f"reqskill{i}"] for i in (1, 2, 3)) and not pre:
            ok = False
        f.write(f"{name.replace(' ', '_')} {L} {n} {pre} {0 if ok else 3} {4 if ok else 5} {n + 1 if ok else n}\n")
    f.close()


def d2d(tables, out):
    sk = skills(tables)
    f = open(out, "w")
    f.write("# skill L n prereq ret pts_after skill_after\n")
    for name, L, n, pre in cases(sk):
        r = sk[name]
        mx = num(r["maxlvl"]) or 20
        ok = n < mx and L >= num(r["reqlevel"]) + n                  # rules.cpp can_learn: points >= max, clvl < req + points
        has_pre = any(r[f"reqskill{i}"] for i in (1, 2, 3))
        if has_pre and not pre:
            ok = False
        f.write(f"{name.replace(' ', '_')} {L} {n} {pre} {0 if ok else 3} {4 if ok else 5} {n + 1 if ok else n}\n")
    f.close()


if __name__ == "__main__":
    {"game": game, "d2d": d2d, "fns": fns, "cases": casefile, "bot": bot}[sys.argv[1]](sys.argv[2], sys.argv[3])
