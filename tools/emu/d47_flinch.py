#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp47 (L10): how often does a Sorceress bolt flinch a Normal Act 1 monster, and for how many ticks.

    python3 -I d47_flinch.py TABDIR [N]

TABDIR holds monstats.txt, monstats2.txt, skills.txt (patched 1.14d, docs/process/mpq-data-reading.md) and
data/global/animdata.d2 (mpq-cat -d). Life ranges are game.exe's own (tools/emu/d47_life.py, V run); the rule is
rules::get_hit as proven against FUN_0057cb00 by hit_rule.py (S): element class -> divisor 16, none under 1 point
or max/16, 37.5 percent from max/16, 75 percent from max/8, sure from max/4; damage after resistance; mGH needed.
Damage per bolt = (EMin + level brackets) << HitShift, in 256ths (D); no synergy, no mastery, no damage bonus.
The length is hit_len.py's rule (S): rate = speed x (50 + FHR)/100, held = (frames x 256 - 1)/rate, ticks = held + 1.
"""
import csv
import random
import struct
import sys

LIFE = {  # d47_life.py output, Normal, the row's own level (V run)
    "fallen1": (1, 4), "fallen2": (4, 9), "fallen3": (4, 12), "fallen4": (8, 19), "zombie1": (7, 12), "brute1": (11, 19),
    "quillrat1": (1, 5), "quillrat2": (4, 14), "corruptrogue1": (5, 9), "corruptrogue2": (10, 17), "cr_archer1": (13, 19),
    "cr_lancer1": (7, 11), "fallenshaman1": (5, 9), "fallenshaman2": (12, 20), "skeleton1": (7, 11), "skeleton2": (17, 25),
    "bighead1": (26, 50), "bighead3": (10, 21), "skmage_fire1": (15, 22), "wraith1": (19, 37), "arach1": (55, 69),
    "fetish1": (22, 38), "vampire5": (61, 84), "vulture1": (32, 51),
}


def rd(path):
    rows = list(csv.reader(open(path, encoding="latin-1"), delimiter="\t"))
    return [dict(zip(rows[0], r)) for r in rows[1:]]


def bracket(base, levs, lvl):
    steps = (8, 16, 22, 28)
    total, prev = base, 1
    for i, top in enumerate(steps):
        n = min(lvl, top) - prev
        if n > 0:
            total += n * levs[i]
        prev = max(prev, min(lvl, top))
    if lvl > 28:
        total += (lvl - 28) * levs[4]
    return total


def bolt_fine(sk, lvl):
    lo = bracket(int(sk["EMin"] or 0), [int(sk["EMinLev%d" % i] or 0) for i in range(1, 6)], lvl)
    hi = bracket(int(sk["EMax"] or 0), [int(sk["EMaxLev%d" % i] or 0) for i in range(1, 6)], lvl)
    sh = int(sk["HitShift"] or 0)
    return lo << sh, hi << sh


def gh_ticks(frames, speed, fhr=0):
    rate = min(speed * (50 + (120 * fhr // (120 + fhr) if fhr else 0)) // 100, 0x7FFF)
    return 1 if rate <= 0 else max((frames * 256 - 1) // rate, 1) + 1


def animdata(path):
    d = open(path, "rb").read()
    pos, out = 0, {}
    for _ in range(256):
        n, = struct.unpack_from("<I", d, pos); pos += 4
        for _ in range(n):
            name = d[pos:pos + 8].split(b"\0")[0].decode()
            frames, speed = struct.unpack_from("<II", d, pos + 8)
            out[name] = (frames, speed); pos += 0x10 + 144
    return out


def flinch(life, fine, res, rng, n):
    die = fl = 0
    for _ in range(n):
        m = rng.randint(*life); lo, hi = fine
        dmg = rng.randint(lo, hi) if hi > lo else lo
        dmg = dmg * (100 - res) // 100
        if dmg >= m * 256:
            die += 1; continue
        mx = m * 256
        if dmg < 256 or dmg < mx // 16:
            continue
        if dmg < mx // 8 and rng.randrange(2) == 0:
            continue
        if dmg < mx // 4 and rng.randrange(4) == 0:
            continue
        fl += 1
    return die / n, fl / n


def main():
    d, n = sys.argv[1], int(sys.argv[2]) if len(sys.argv) > 2 else 20000
    ms = {r["Id"].lower(): r for r in rd(d + "/monstats.txt")}
    sk = {r["skill"]: r for r in rd(d + "/skills.txt")}
    ad = animdata(d + "/data/global/animdata.d2")
    rng = random.Random(4701)
    print("GH length (AnimData xxGHHTH, FHR 0): id code frames speed ticks | zombie check Sorc SOGHHTH")
    sc = ad.get("SOGHHTH"); print("  SOGHHTH", sc, gh_ticks(*sc))
    for i in LIFE:
        c = ms[i]["Code"].upper(); a = ad.get(c + "GHHTH")
        print("  %-14s %s %s %s" % (i, c, a, gh_ticks(*a) if a else "-"))
    print("\nbolt (skill level): per-family P(dies) / P(flinch) on the first bolt, N=%d" % n)
    for bolt, col in (("Fire Bolt", "ResFi"), ("Charged Bolt", "ResLi"), ("Ice Bolt", "ResCo")):
        for lvl in (1, 6, 12):
            fine = bolt_fine(sk[bolt], lvl)
            cells = []
            for i, life in LIFE.items():
                res = int(ms[i][col] or 0)
                p = flinch(life, fine, res, rng, n)
                cells.append("%s %.2f/%.2f" % (i, p[0], p[1]))
            print("%s %d (%.1f-%.1f pts): %s" % (bolt, lvl, fine[0] / 256, fine[1] / 256, "; ".join(cells)))


if __name__ == "__main__":
    main()
