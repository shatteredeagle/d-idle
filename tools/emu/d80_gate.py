# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp80: may a Barbarian cast Frenzy / Double Swing / Double Throw with these hands? game.exe's own skill-status function.

Run on the worker host (or locally, it is light) through ms_run.sh:

    tools/emu/ms_run.sh d80_gate.py run > d80.tsv
    tools/emu/ms_run.sh d80_gate.py sum d80.tsv

The oracle starts at the REAL entry of the status function FUN_00647960(unit, skill entry) (stdcall, ret 8), which the
server cast path (FUN_0055c4d0 -> FUN_00647960, status 2 and 7 refuse), the client picker colour (FUN_004d9fc0) and the
client cast stop (FUN_004610c0) all call. Inside it the calls BEFORE the gate run for real: the skill-flag tests, FUN_00647640
(Throw's own check; any other skill id returns 1), then FUN_00643f80 (the weapon-type gate) and FUN_00643d90 / FUN_00629bb0 /
the item-type tree under it. Hooked (the unit and inventory are fake, as in upstream's weapon_gate.py):
  FUN_0063bde0  the item in body cell 4 (right arm) / 5 (left arm): a unit whose +4 is the item class (FUN_00633640 on the code),
  FUN_0063bef0  the wielded weapon (none here), FUN_006280a0 item flags, FUN_00625500 stat 0x9d, FUN_00625480 quantity (50),
  FUN_006442a0  the unit's level of the skill (1: the skill is known),
  the AFTER-gate statuses FUN_00647540 / FUN_00644060 / FUN_006440f0 / FUN_00647840 / FUN_006478f0 (mana, delay, quantity, ...)
  forced to pass, so the status is 0 (usable) or the gate's 2.
Status 0 = usable now; 2 = refused by the weapon gate.
"""
import struct
import sys

import skill_tips

SKILLS = {0: "Attack", 133: "Double Swing", 139: "Stun", 140: "Double Throw", 147: "Frenzy", 151: "Whirlwind", 126: "Bash", 143: "Leap Attack", 5: "Left Hand Swing"}
# code, label: one of each weapon family the question names, plus the shield / quiver / bare cases
ITEMS = (("", "none"), ("ssd", "short sword 1h"), ("hax", "hand axe 1h"), ("clb", "club 1h"), ("mac", "mace 1h"), ("wnd", "wand 1h"),
         ("scp", "scepter 1h"), ("dgr", "dagger 1h"), ("2hs", "two-hand sword (1or2handed)"), ("gsd", "great sword (1or2handed)"),
         ("gax", "great axe 2h only"), ("mau", "maul 2h only"), ("spr", "spear 2h only"), ("bar", "bardiche 2h only"),
         ("sst", "short staff 2h only"), ("jav", "javelin"), ("tax", "throwing axe"), ("tkf", "throwing knife"), ("ktr", "katar (h2h)"),
         ("sbw", "short bow"), ("aqv", "arrow quiver"), ("buc", "buckler (shield)"), ("ob1", "orb"), ("gps", "gas potion (tpot)"),
         ("mpi", "military pick (arena T24 right hand)"), ("2ax", "double axe 1h (arena T18 right hand)"), ("lrg", "large shield (arena T18)"), ("kit", "kite shield (arena T24)"))


def main():
    mode = sys.argv[1]
    if mode == "sum":
        return summary(sys.argv[2])
    if mode == "pairs":
        return pairs()
    if mode == "flag":
        return flag()
    if mode == "psum":
        return pairs_summary(sys.argv[2])
    e = skill_tips.boot()
    tables = e.r32(0x744304)
    skills, count = e.r32(tables + 0xB98), e.r32(tables + 0xBA0)
    out_class = e.alloc(4)
    items = {"": 0}
    for code, _ in ITEMS[1:]:
        packed = struct.unpack("<I", code.encode().ljust(4, b" "))[0]
        if not e.call(0x633640, packed, out_class):
            raise SystemExit(f"d80_gate: no item {code}")
        item = e.alloc(0x100)
        e.w32(item, 4)
        e.w32(item + 4, e.r32(out_class))
        items[code] = item
    hands = {}
    e.hook(0x63BDE0, lambda h: hands.get(h.arg(1), 0), 2)
    e.hook(0x63BEF0, lambda h: 0, 1)
    e.hook(0x6280A0, lambda h: 0, 4)
    e.hook(0x625500, lambda h: 0, 3)
    e.hook(0x625480, lambda h: 50 if h.arg(1) == 0x46 else 0, 3)
    e.hook(0x6442A0, lambda h: 1, 3)
    for addr, n in ((0x647540, 0), (0x644060, 0), (0x6440F0, 0), (0x647840, 0), (0x6478F0, 1)):
        e.hook(addr, lambda h: 1, n)
    unit = e.alloc(0x100)
    e.w32(unit + 0x60, unit)
    holder = e.alloc(4)
    print("# skill_id name right left status   (status 0 usable, 2 refused by the weapon gate); 0x711ddc speech word per status:",
          [e.r16(0x711DDC + 4 * s) for s in range(9)])
    for sid, name in SKILLS.items():
        e.w32(holder, skills + sid * 0x23C)
        for rc, rl in ITEMS:
            for lc, ll in ITEMS:
                hands[4], hands[5] = items[rc], items[lc]
                status = e.call(0x647960, unit, holder)
                print(sid, name.replace(" ", "_"), rc or "-", lc or "-", status)


def flag():
    """FUN_004610c0 (client cast stop) swaps in plain Attack for status 1, 2 or 4 when `byte [record + 7] & byte [0x6ce278]` is set:
    print that test per skill next to Skills.txt's AttackNoMana column (read separately), and the 0x711ddc voice word per status."""
    e = skill_tips.boot()
    tables = e.r32(0x744304)
    skills = e.r32(tables + 0xB98)
    mask = e.read(0x6CE278, 1)[0]
    print("# mask byte at 0x6ce278 =", hex(mask))
    for sid, name in SKILLS.items():
        rec = skills + sid * 0x23C
        print(sid, name.replace(" ", "_"), "record+7 =", hex(e.read(rec + 7, 1)[0]), "swap_to_attack =", int(bool(e.read(rec + 7, 1)[0] & mask)))


def pairs():
    """FUN_0063dbc0 from its real entry (ESI, EDI the two items, EBX the unit): can the two items be held in the two hands
    together? It is the pairing test of the equip path FUN_0063dd90 (status 5 / 2 / 1 there). Unit: type 0 (player), class
    0..6 (EBX +0 / +4). One line per class and ordered pair: `class right left 0|1`."""
    e = skill_tips.boot()
    out_class = e.alloc(4)
    items = {}
    for code, _ in ITEMS[1:]:
        packed = struct.unpack("<I", code.encode().ljust(4, b" "))[0]
        if not e.call(0x633640, packed, out_class):
            raise SystemExit(f"d80_gate: no item {code}")
        item = e.alloc(0x100)
        e.w32(item, 4)
        e.w32(item + 4, e.r32(out_class))
        items[code] = item
    unit = e.alloc(0x100)
    print("# class right left ok   (FUN_0063dbc0; class 0 Amazon 1 Sorceress 2 Necromancer 3 Paladin 4 Barbarian 5 Druid 6 Assassin)")
    for cls in (0, 1, 2, 3, 4, 5, 6):
        e.w32(unit, 0)
        e.w32(unit + 4, cls)
        for rc, _ in ITEMS[1:]:
            for lc, _ in ITEMS[1:]:
                ok = e.call(0x63DBC0, regs={"esi": items[rc], "edi": items[lc], "ebx": unit})
                print(cls, rc, lc, ok & 0xFF)


def pairs_summary(path):
    rows = [l.split() for l in open(path) if not l.startswith("#")]
    weap = {c for c, _ in ITEMS if c not in ("", "buc", "aqv")}
    for cls in ("0", "4", "6"):
        ok = [(r[1], r[2]) for r in rows if r[0] == cls and r[3] == "1"]
        two_weap = [(a, b) for a, b in ok if a in weap and b in weap]
        print(f"class {cls}: {len(ok)} of {sum(1 for r in rows if r[0] == cls)} pairs can be worn; two-weapon pairs {len(two_weap)}")
        if cls == "4":
            print("  right hands in a two-weapon pair:", sorted({a for a, b in two_weap}))
            print("  left hands in a two-weapon pair:", sorted({b for a, b in two_weap}))
            print("  shield + weapon pairs:", len([1 for a, b in ok if "buc" in (a, b) and (a in weap or b in weap)]))
            print("  weapon + weapon not allowed (examples):", [(a, b) for a in weap for b in weap if (a, b) not in set(ok)][:6])


def summary(path):
    rows = [l.split() for l in open(path) if not l.startswith("#")]
    codes = {c: label for c, label in ITEMS}
    for sid, name in SKILLS.items():
        n = name.replace(" ", "_")
        ok = [(r[2], r[3]) for r in rows if r[1] == n and r[4] == "0"]
        bad_other = sorted({r[4] for r in rows if r[1] == n and r[4] not in ("0", "2")})
        print(f"{name} ({sid}): usable {len(ok)} of {sum(1 for r in rows if r[1] == n)} hand pairs; other statuses {bad_other}")
        if sid in (133, 139, 140, 147):
            right = sorted({a for a, b in ok})
            left = sorted({b for a, b in ok})
            print("   right hand can be:", right)
            print("   left hand can be:", left)
            print("   one hand only (other empty): ", [(a, b) for a, b in ok if a == "-" or b == "-"])
            print("   shield on a side:", [(a, b) for a, b in ok if "buc" in (a, b)])


if __name__ == "__main__":
    main()
