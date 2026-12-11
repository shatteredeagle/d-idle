# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp79: the three Horadric Staff part chests of Act 2 (objects.txt 354 Cube in Halls of the Dead 3, 355 Horadric Scroll in Sewers 3,
356 Staff of Kings shaft in Maggot Lair 3), game.exe's real code under the emulator on the decomp74 rig (real 1.14d tables booted).
Starts at the object dispatcher FUN_00584420 (OperateFn index from the objects.txt row: 39 / 40 / 41 -> FUN_00599df0 / 00599c10 /
00599cf0), so the generic open prelude FUN_00545850 runs too. Never runs a game.

    $PY d79_chest.py --exe $GAMEEXE

Hooked (not the claim): gold piles 0x585970, the chest's own treasure class 0x585b90, the part drop 0x559a30 (recorded with the drop code
at unit +0xb8), the "player carries code" test 0x558110 (python table), the identify call 0x6280d0 (recorded), the quest-bit test 0x65c310
(the rig's python bit set; quest word 10 = the Horadric Staff record). Native: dispatcher, prelude, the three chest functions, the three
per-player callbacks 599700 (scroll) / 599750 (shaft) / 5997c0 (Cube), the record lookup 0x543640 (record type 9), the seed step 0x5438b0.
Line: chest | case | per operate: (drops, gold piles, obj mode, record counts) | rule check."""
import argparse
import itertools
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import d74_orb as d74  # noqa: E402

CHESTS = {354: ("cube", "box", 0x20, 0x29), 355: ("scroll", "tr1", 0x14, 0x14), 356: ("shaft", "msf", 0x18, 0x28)}
GOLD, REC = 0x585970, 9


def rec9(rig, open_=1):
    """Quest record 9 (the Horadric Staff): data +0x14 players needing the part (recounted by each chest function), +0x18 shaft drops,
    +0x20 Cube drops, byte +0x28 / +0x29 the shaft / Cube 'dropped' marks (all read back after the operate)."""
    e = rig.e
    r = e.alloc(0x100)
    d = e.alloc(0x80)
    e.w32(r, REC)
    e.w32(r + 4, rig.game)
    e.mu.mem_write(r + 9, bytes([open_]))
    e.mu.mem_write(r + 0xC, bytes([5]))
    e.w32(r + 0x18, d)
    ql = e.r32(rig.game + 0x10F4)
    e.w32(ql, r)
    e.w32(ql + 8, 1)
    return r, d


# (chest class) -> case -> (players needing a part). Rule from the three per-player callbacks 599700 / 599750 / 5997c0:
#   scroll 355: counted unless word 10 bit 0 is set or bit 3 is set (carrying the scroll changes nothing)
#   shaft  356: counted unless word 10 bit 0 is set or the player carries `msf` (shaft) or `hst` (the Staff)
#   cube   354: counted unless the player carries `box` (no quest bit read)
# no record 9 in the game's list: no part; a shut record (+9 = 0) is not read
NEED = {
    355: {"alone": 1, "has_part": 1, "has_other": 1, "word10bit0": 0, "word10bit3": 0, "two_players": 2, "two_one_bit3": 1, "no_record": 0, "record_shut": 1},
    356: {"alone": 1, "has_part": 0, "has_other": 0, "word10bit0": 0, "word10bit3": 1, "two_players": 2, "two_one_has_part": 1, "no_record": 0, "record_shut": 1},
    354: {"alone": 1, "has_part": 0, "has_other": 1, "word10bit0": 1, "word10bit3": 1, "two_players": 2, "two_one_has_part": 1, "no_record": 0, "record_shut": 1},
}


def run(exe):
    rig = d74.Rig(exe)
    e = rig.e
    gold = []
    ident = []
    e.hook(GOLD, lambda c: gold.append(1) or 0, 2)
    tc = []
    e.hook(0x585B90, lambda c: tc.append(1) or 0, 0)       # the chest's own treasure class (not the claim)
    e.hook(0x6280D0, lambda c: ident.append(c.arg(0)) or 0, 3)   # item flag set (identified 0x10) on the dropped part: recorded
    print("# act 2 chests: dispatcher FUN_00584420 -> OperateFn of objects.txt rows 354 / 355 / 356")
    bad = 0
    for cls, (name, code, off, flagoff) in CHESTS.items():
        for case, need in NEED[cls].items():
            rig.reset()
            gold.clear()
            ident.clear()
            flags = {}
            if case == "word10bit0":
                flags = {0: [(10, 0)]}
            if case in ("word10bit3", "two_one_bit3"):
                flags = {0: [(10, 3)]}
            p = d74.player_with(rig, flags=flags)
            people = [p]
            if case.startswith("two"):
                people.append(d74.player_with(rig, pid=2))
            rig.link_players(people)
            other = "hst" if code == "msf" else ("tr1" if code == "box" else "box")
            if case in ("has_part", "two_one_has_part"):
                rig.has[(p, rig.code(code))] = 1
            if case == "has_other":
                rig.has[(p, rig.code(other))] = 1
            if case == "no_record":
                d = None
                ql = e.r32(rig.game + 0x10F4)
                e.w32(ql, 0)
                e.w32(ql + 8, 0)
            else:
                rec, d = rec9(rig, open_=0 if case == "record_shut" else 1)
            obj = rig.object_unit(cls, 0)
            e.w32(obj + 0x2C, e.alloc(0x40))
            row = e.r32(e.r32(obj + 0x14))
            fn_idx = e.read(row + 0x1B3, 1)[0]
            per = []
            for _ in range(2):
                n0, g0 = len(rig.log), len(gold)
                d74.dispatch(rig, p, obj)
                seg = rig.log[n0:]
                per.append(([x[2] for x in seg if x[0] == "drop"], len(gold) - g0, e.r32(obj + 0x10),
                            (e.r32(d + 0x14), e.r32(d + 0x18), e.r32(d + 0x20), e.read(d + 0x28, 2).hex()) if d else None))
            drops1, g1, mode1, st1 = per[0]
            drops2, g2, mode2, st2 = per[1]
            ok = (len(drops1) == need and 5 <= g1 <= 9 and mode1 in (1, 2)
                  and not drops2 and g2 == 0 and mode2 == mode1 and all(x == rig.code(code) for x in drops1)
                  and (st1 is None or st1[0] == need))
            if cls == 356 and need:
                ok = ok and len(ident) == need                # the shaft is identified (flag 0x10) once per drop
            if not ok:
                bad += 1
            print(f"{name}({cls}) fn{fn_idx} | {case} | op1 drops {len(drops1)} gold {g1} mode {mode1} rec {st1} ident {len(ident)} ; op2 drops {len(drops2)} "
                  f"gold {g2} mode {mode2} | want drops {need}" + ("" if ok else " MISMATCH"))
    seen = set()
    for lo in range(0, 40):
        rig.reset()
        gold.clear()
        p = d74.player_with(rig)
        rig.link_players([p])
        rec9(rig)
        ql = e.r32(rig.game + 0x10F4)
        e.w32(ql + 0x18, lo * 7 + 1)
        e.w32(ql + 0x1C, lo)
        obj = rig.object_unit(355, 0)
        e.w32(obj + 0x2C, e.alloc(0x40))
        d74.dispatch(rig, p, obj)
        seen.add(len(gold))
    print(f"# gold piles over 40 seeds: {sorted(seen)}")
    print(f"# mismatches {bad}")


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--exe", required=True)
    a = ap.parse_args()
    run(a.exe)


main()
