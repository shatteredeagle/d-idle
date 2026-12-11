# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp77: the three Khalim relic chests (objects.txt 405 heart, 407 eye, 406 brain), game.exe's real code under the
emulator on the decomp74 rig (real 1.14d tables booted). Starts at the object dispatcher FUN_00584420 (OperateFn index
from the objects.txt row: 57 / 58 / 59 -> FUN_005b8860 / 005b8940 / 005b8a20), so the generic open prelude FUN_00545850
runs too. Never runs a game.

    $PY d77_chest.py --exe $GAMEEXE

Hooked (not the claim): the gold pile drop 0x585970 (counted), the chest's own treasure-class drop 0x585b90 (counted), the part drop 0x559a30 (recorded with the unit's drop code at
+0xb8), the per-player "carries code" test 0x558110 (python table), the party walk is the native 0x5537d0 over the player list.
Native: dispatcher, prelude, the three chest functions, the three per-player callbacks 5b8810 / 5b8770 / 5b87c0, the quest
record lookup 0x543640, the seed step 0x5438b0.
Line: chest | case | per operate: (drops [(code,n)], gold piles, obj mode, record counts) | rule check."""
import argparse
import itertools
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import d74_orb as d74  # noqa: E402

CHESTS = {405: ("heart", "qhr", 0x18, 0x26), 407: ("eye", "qey", 0x10, 0x24), 406: ("brain", "qbr", 0x14, 0x25)}
GOLD, REC = 0x585970, 0x10


def rec10(rig, open_=1):
    """Quest record 0x10 (Khalim's Will): data +0xc players needing a part (recounted by each chest function), +0x10 eye
    drops, +0x14 brain, +0x18 heart, +0x24 / +0x25 / +0x26 the eye / brain / heart 'dropped' bytes."""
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


def run(exe):
    rig = d74.Rig(exe)
    e = rig.e
    gold = []
    e.hook(GOLD, lambda c: gold.append(1) or 0, 2)
    tc = []
    e.hook(0x585B90, lambda c: tc.append(1) or 0, 0)       # the chest's own treasure-class drop (not the claim)
    print("# chests: dispatcher FUN_00584420 -> OperateFn of objects.txt rows 405 / 407 / 406")
    bad = 0
    cases = ["alone", "has_part", "has_will", "has_other_part", "word12bit0", "two_players", "two_one_has_part", "no_record", "record_shut"]
    for cls, (name, code, off, flagoff) in CHESTS.items():
        for case in cases:
            rig.reset()
            gold.clear()
            flags = {0: [(d74.Q_ACT3, 0)]} if case == "word12bit0" else {}
            p = d74.player_with(rig, flags=flags)
            people = [p]
            if case.startswith("two"):
                people.append(d74.player_with(rig, pid=2))
            rig.link_players(people)
            other = "qey" if code != "qey" else "qbr"
            if case == "has_part":
                rig.has[(p, rig.code(code))] = 1
            if case == "has_will":
                rig.has[(p, rig.code("qf2"))] = 1
            if case == "has_other_part":
                rig.has[(p, rig.code(other))] = 1
            if case == "two_one_has_part":
                rig.has[(p, rig.code(code))] = 1
            if case != "no_record":
                rec, d = rec10(rig, open_=0 if case == "record_shut" else 1)
            else:
                d = None
                ql = e.r32(rig.game + 0x10F4)
                e.w32(ql, 0)                              # no record in the game's list
                e.w32(ql + 8, 0)
            obj = rig.object_unit(cls, 0)
            e.w32(obj + 0x2C, e.alloc(0x40))             # the static path FUN_00620870 reads for an object's position
            row = e.r32(e.r32(obj + 0x14))
            fn_idx = e.read(row + 0x1B3, 1)[0]
            per = []
            for _ in range(2):
                n0 = len(rig.log)
                g0 = len(gold)
                d74.dispatch(rig, p, obj)
                seg = rig.log[n0:]
                per.append(([e.read(x[2], 4).decode("latin1").strip() if False else x[2] for x in seg if x[0] == "drop"],
                            len(gold) - g0, e.r32(obj + 0x10),
                            (e.r32(d + off), e.read(d + flagoff, 1)[0]) if d else None))
            # rule from the disassembly: first operate (mode 0) only; 5 + rand(5) gold piles (5..9); the drop code is the part;
            # copies = players who carry neither the part nor Khalim's Will (no quest bit read: word 0x12 bit 0 and the record's
            # open flag change nothing); no record: gold only; a second operate does nothing
            need = {"alone": 1, "has_part": 0, "has_will": 0, "has_other_part": 1, "word12bit0": 1, "two_players": 2,
                    "two_one_has_part": 1, "no_record": 0, "record_shut": 1}[case]
            drops1, g1, mode1, st1 = per[0]
            drops2, g2, mode2, st2 = per[1]
            ok = (len(drops1) == need and 5 <= g1 <= 9 and mode1 in (1, 2) and not drops2 and g2 == 0 and mode2 == mode1
                  and all(x == rig.code(code) for x in drops1)
                  and (st1 is None or st1[0] == need or need == 0 and st1[0] == 0))
            if not ok:
                bad += 1
            print(f"{name}({cls}) fn{fn_idx} | {case} | op1 drops {len(drops1)} gold {g1} mode {mode1} rec {st1} ; op2 drops {len(drops2)} gold {g2} "
                  f"mode {mode2} | want drops {need}" + ("" if ok else " MISMATCH"))
    # gold piles: 5 + (seed word mod 5) for the first seed step; sweep the seed to see the range (heart chest, one player)
    seen = set()
    for lo in range(0, 40):
        rig.reset()
        gold.clear()
        p = d74.player_with(rig)
        rig.link_players([p])
        rec10(rig)
        ql = e.r32(rig.game + 0x10F4)
        e.w32(ql + 0x18, lo * 7 + 1)
        e.w32(ql + 0x1C, lo)
        obj = rig.object_unit(405, 0)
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
