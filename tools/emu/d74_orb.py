# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp74: Act 3 Compelling Orb, the Council's death slot and the Durance stairs, game.exe's real code under the
emulator on the decomp62 rig with the real 1.14d tables booted (so object rows, item classes and item types are the
game's own). Never runs a game.

    D62_EMU=$EMU $PY d74_orb.py --exe $GAMEEXE orb | council | stairs | mist

  orb      the object dispatcher FUN_00584420 (the table call at 0x58450e, OperateFn index from objects.txt row 404 = 53 ->
           FUN_005bb980) with: the cursor test (FUN_0063c1e0), the weapon search FUN_0063bef0 (inventory grid 0, slots 4 and 5,
           item type 0x2d, the current-weapon id at inventory +0x1c), the item code FUN_00628590, the record lookup
           FUN_00543640; operate 1..3 times; Council record counter and open flag varied
  council  the monster-died event FUN_00543a30 -> record 0x13's death slot FUN_005bbc00 (the Flail / Cube drops) for every
           order of the three Council classes (345, 345, 346) and the orb monster (366), with a player that needs the Flail
           and one that does not (FUN_005bb7b0 native)
  stairs   FUN_005bbb70 (InitFn of object 386) and FUN_00582180 (OperateFn 50) through the dispatcher, modes 0 / 1 / 2
  mist     the orb mist's hit function FUN_005abee0 (missile hit 35) on object 386, then the queued event FUN_00581490

Hooked (infrastructure, not the claim): bit test / set 0x65c310 / 0x65c360 (a python bit set), unit to player data 0x6221a0,
unit lookup 0x552f60, room and level of a unit 0x620bb0 / 0x61a1b0, mode set 0x624690 (recorded and written to the unit),
event add 0x5417d0 (recorded), the drop 0x559a30, the take-item 0x544160, the "player carries item" test 0x558110, the
monster kill 0x5ddfc0 / 0x5dfee0, the party walk 0x540510 and the party-id 0x554630 (solo = 0xffff), the unit event 0x553380.
Native: the dispatcher, the operate and init functions, the death dispatcher, the death slot, the per-player walk 0x5537d0,
FUN_005bb7b0, the item code and type tests, the weapon search, the quest record lookup, FUN_005bb410 (the chain slot).
"""
import argparse
import itertools
import os
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE))
os.environ.setdefault("D62_EMU", str(Path.home() / "d2d-lab/emu/upstream/tools/emu"))
os.environ.setdefault("D2_MPQ_DIR", str(Path.home() / "d2d-lab/emu/mpq"))
os.environ.setdefault("D2_PATCH_INSTALLER", str(Path.home() / "d2d-lab/emu/patch/LODPatch_114d.exe"))
import d62_mephisto_death as d62  # noqa: E402  (chdirs into the emulator checkout)
import emu  # noqa: E402
import skill_tips  # noqa: E402
from unicorn.x86_const import UC_X86_REG_ECX, UC_X86_REG_EDX  # noqa: E402

DISPATCH, STAIRS_HIT, STAIRS_EVENT = 0x584420, 0x5ABEE0, 0x581490
COUNCIL_DEATH = 0x5BBC00
TRAVINCAL, DURANCE1, ORB_CLASS, STAIRS_CLASS, ORB_MON = 83, 100, 404, 386, 366
FRAME = 5000
Q_ACT3 = 0x12


class Rig(d62.Rig):
    def __init__(self, exe):
        e = skill_tips.boot()
        self._orig_row = e.read(0x640E90, 5)
        real = emu.Emu
        emu.Emu = lambda *a, **k: e
        try:
            super().__init__(exe)
        finally:
            emu.Emu = real
        e.mu.mem_write(0x640E90, self._orig_row)     # the real objects.txt row lookup, not the rig's one row
        e.mu.ctl_remove_cache(0x640E90, 0x640E95)
        self.cls = {}
        for c in range(e.r32(0x96CA58)):
            rec = e.call(0x6335F0, c)
            self.cls.setdefault(e.read(rec + 0x80, 4).decode("latin1").strip(), c)
        self.has = {}                                # (player, code) -> 1 for FUN_00558110
        self.nextid = 0x9000
        e.hook(0x624690, self.set_mode, 2)
        e.hook(0x554630, lambda c: 0xFFFF, 0)
        e.hook(0x558110, self.carries, 1)
        e.hook(0x544160, lambda c: self.rec("take", c.mu.reg_read(UC_X86_REG_EDX), c.arg(0)), 1)
        e.hook(0x5DDFC0, lambda c: self.rec("kill", c.mu.reg_read(UC_X86_REG_EDX)), 3)
        e.hook(0x5DFEE0, lambda c: self.rec("mist_from", c.mu.reg_read(UC_X86_REG_EDX)), 0)
        e.hook(0x581F60, lambda c: self.rec("warp_use"), 0)
        e.hook(0x61AED0, lambda c: self.rec("roomflag", c.arg(1)), 2)
        for a in (0x5BAE20, 0x5BB6C0, 0x5BB710, 0x5BB770, 0x5BAF70):    # the last-death marks (per player / per unit), logged only
            e.hook(a, lambda c, a=a: self.rec("lastdeath_cb", a), 1)

    def reset(self):
        """A fresh case on the same booted rig: clear the python side (the game's own tables stay)."""
        self.log.clear()
        self.bits.clear()
        self.pdata.clear()
        self.room_of.clear()
        self.level_of.clear()
        self.units.clear()
        self.has.clear()
        self.e.w32(self.game + 0x1120, 0)
        self.e.w32(self.game + 0xA8, FRAME)

    def set_mode(self, c):
        u, m = c.arg(0), c.arg(1)
        self.e.w32(u + 0x10, m)
        self.log.append(("mode", u, m))
        return 0

    def carries(self, c):
        return self.has.get((c.mu.reg_read(UC_X86_REG_EDX), c.arg(0)), 0)

    def kinds(self, k):
        return [x[1:] for x in self.log if x[0] == k]

    def cues(self):
        return [x[1] for x in self.log if x[0] == "cue"]

    # ---- fixtures
    def code(self, text):
        return int.from_bytes(text.ljust(4).encode(), "little")

    def item(self, code):
        e = self.e
        u = e.alloc(0x40)
        e.w32(u, 4)
        e.w32(u + 4, self.cls[code])
        self.nextid += 1
        e.w32(u + 0xC, self.nextid)
        return u

    def inventory(self, player, right=None, left=None, current=None, cursor=0):
        """Grid 0 = the body (13 slots, right arm slot 4 = +0x10, left arm slot 5 = +0x14 of the item array as FUN_0063bef0
        indexes them); `current` is the item whose id is the inventory's current-weapon id (+0x1c)."""
        e = self.e
        body = e.alloc(13 * 4)
        grids = e.alloc(0x10)
        e.mu.mem_write(grids + 8, bytes([13, 1]))
        e.w32(grids + 0xC, body)
        inv = e.alloc(0x40)
        e.w32(inv, 0x1020304)
        e.w32(inv + 0x14, grids)
        e.w32(inv + 0x18, 1)
        e.w32(inv + 0x1C, 0xFFFFFFFF if current is None else e.r32(current + 0xC))
        e.w32(inv + 0x20, cursor)
        if right:
            e.w32(body + 4 * 4, right)
        if left:
            e.w32(body + 5 * 4, left)
        e.w32(player + 0x60, inv)
        return inv

    def object_unit(self, cls, mode):
        e = self.e
        o = e.alloc(0x200)
        e.w32(o, 2)
        e.w32(o + 4, cls)
        e.w32(o + 0xC, 0x555)
        e.w32(o + 0x10, mode)
        od = e.alloc(0x40)
        e.w32(od, e.call(0x640E90, cls))             # the object's objects.txt row (real)
        e.w32(o + 0x14, od)
        self.units[(2, 0x555)] = o
        room = self.handle()
        self.room_of[o] = room
        self.level_of[room] = TRAVINCAL
        return o

    def rec13(self, open_=1, members=3, hit=0, broken=0, orb=None):
        """Quest record 0x13 (the Blackened Temple record the orb and the Council share): data +0xc broken, +0x2c the orb
        monster's unit id, +0x34 Council members left, +0x38 the orb hit counter, +0xd / +0xe flail / cube drops done."""
        e = self.e
        r = e.alloc(0x100)
        d = e.alloc(0x80)
        e.w32(r, 0x13)
        e.w32(r + 4, self.game)
        e.mu.mem_write(r + 9, bytes([open_]))
        e.mu.mem_write(r + 0xA, bytes([1]))
        e.mu.mem_write(r + 0xC, bytes([5]))
        e.w32(r + 0x18, d)
        e.w32(r + 0xC0, COUNCIL_DEATH)
        e.w32(r + 0xF0, 0x5BB410)                    # the record's chain slot, native
        e.w32(r + 0xE0, 0x15)
        e.w32(d + 0x34, members)
        e.w32(d + 0x38, hit)
        e.mu.mem_write(d + 0xC, bytes([broken]))
        if orb is not None:
            e.w32(d + 0x2C, e.r32(orb + 0xC))
        ql = e.r32(self.game + 0x10F4)
        e.w32(ql, r)
        e.w32(ql + 8, 1)
        return r, d

    def monster_unit(self, cls, rec=None, uid=None):
        e = self.e
        m = e.alloc(0x200)
        e.w32(m, 1)
        e.w32(m + 4, cls)
        self.nextid += 1
        e.w32(m + 0xC, uid or self.nextid)
        e.w32(m + 8, e.r32(m + 0xC))
        if rec:
            node = e.alloc(8)
            e.w32(node, rec)
            e.w32(m + 0x74, node)
        room = self.handle()
        self.room_of[m] = room
        self.level_of[room] = TRAVINCAL
        self.units[(1, e.r32(m + 0xC))] = m
        return m


def player_with(rig, diff=0, flags=None, level=TRAVINCAL, pid=1):
    u = rig.player(pid, level, diff, flags=flags or {})
    e = rig.e
    big = e.alloc(0x100)                         # the rig's player data is 0x40 bytes; the dispatcher reads +0x4c (zero = may act)
    e.mu.mem_write(big, e.read(rig.pdata[u], 0x40))
    rig.pdata[u] = big
    return u


def dispatch(rig, player, obj):
    out = rig.e.alloc(4)
    r = rig.e.call(DISPATCH, 2, rig.e.r32(obj + 0xC), out, ecx=rig.game, edx=player, limit=600000)
    return r


def orb(exe):
    print("# orb: dispatcher FUN_00584420 -> table[objects.txt OperateFn of row 404] ; line: case | per operate: "
          "(hit counter, obj mode, cue 0x13, took Will, kills, bits set, events) ; final")
    bad = 0
    weapons = {
        "none": dict(),
        "qf2 right arm, current": dict(right="qf2", cur="right"),
        "qf2 left arm, current": dict(left="qf2", cur="left"),
        "qf2 right arm, current is the other hand's axe": dict(right="qf2", left="hax", cur="left"),
        "qf2 equipped but no current id": dict(right="qf2", cur=None),
        "qf2 only in the pack": dict(right="hax", cur="right", pack_will=True),
        "qf1 (the Flail) current": dict(right="qf1", cur="right"),
        "hax current": dict(right="hax", cur="right"),
        "qf2 on the cursor, axe current": dict(right="hax", cur="right", cursor="qf2"),
        "qf2 current, any item on the cursor": dict(right="qf2", cur="right", cursor="hax"),
    }
    rig = Rig(exe)
    e = rig.e
    for (wname, w), ops, members, open_ in itertools.product(weapons.items(), (1, 2, 3), (3, 0), (1, 0)):
        rig.reset()
        p = player_with(rig)
        items = {}
        for side in ("right", "left"):
            if w.get(side):
                items[side] = rig.item(w[side])
        cur = items.get(w.get("cur")) if w.get("cur") else None
        cursor = rig.item(w["cursor"]) if w.get("cursor") else 0
        rig.inventory(p, right=items.get("right"), left=items.get("left"), current=cur, cursor=cursor)
        mon = rig.monster_unit(ORB_MON)
        obj = rig.object_unit(ORB_CLASS, 0)
        rec, d = rig.rec13(open_=open_, members=members, orb=mon)
        row = e.r32(e.r32(obj + 0x14))
        fn_idx = e.read(row + 0x1B3, 1)[0]
        per = []
        for _ in range(ops):
            n0 = len(rig.log)
            dispatch(rig, p, obj)
            seg = rig.log[n0:]
            per.append((e.r32(d + 0x38), e.r32(obj + 0x10), [x[1] for x in seg if x[0] == "cue"], sum(1 for x in seg if x[0] == "take"),
                        str(sum(1 for x in seg if x[0] == "kill")) + "+mist" + str(sum(1 for x in seg if x[0] == "mist_from")) + "+broken" + str(e.read(d + 0xC, 1)[0]), [(x[2], x[3]) for x in seg if x[0] == "bitset"],
                        [(x[3] - FRAME) for x in seg if x[0] == "event"]))
        # the rule read from the disassembly: valid weapon = qf2 as the current weapon (either arm); every valid operate on
        # an object in mode 0 counts; at 2 the orb breaks; a refused click sends cue 0x13; mode != 0 returns at once;
        # a cursor item blocks the dispatcher (63c1e0)
        valid = w.get("cur") is not None and w.get(w["cur"]) == "qf2" and not cursor
        blocked = bool(cursor)
        count = broke = 0
        want = []
        mode = 0
        for i in range(ops):
            if blocked or mode != 0:
                want.append((count, mode, [])); continue
            if not valid:
                want.append((count, mode, [0x13])); continue
            count += 1
            if count >= 2:
                mode = 1
            want.append((count, mode, []))
        got = [(a, b, c) for (a, b, c, *_r) in per]
        ok = got == want and fn_idx == 53
        if not ok:
            bad += 1
        print(f"{wname} | operates {ops} council_left {members} record_open {open_} | fn_idx {fn_idx} | "
              + " ; ".join(f"[cnt {a} mode {b} cue {c} take {t} kill {k} bits {bs} ev {ev}]" for (a, b, c, t, k, bs, ev) in per)
              + ("" if ok else " MISMATCH vs rule"))
    print(f"# rule: OperateFn index of row 404 is 53; a click counts only when object mode 0, no item on the cursor and the "
          f"current weapon (either arm) is qf2; count 2 breaks the orb; refused click = unit event 0x13; the Council counter "
          f"(+0x34) and the record's open flag are not read; mismatches {bad}")


def council(exe):
    print("# council: FUN_00543a30 -> record 0x13 slot FUN_005bbc00 ; line: order of deaths | per death (drop code, copies, "
          "flail_done, cube_done, members_left, record state, marks)")
    bad = 0
    classes = {"A345": 345, "B345": 345, "C346": 346, "D347": 347, "ORB": 366}
    sequences = [("A345", "B345", "C346"), ("C346", "A345", "B345"), ("B345", "C346", "A345"), ("A345", "C346", "B345"),
                 ("ORB", "A345", "B345", "C346"), ("A345", "ORB", "B345", "C346"), ("A345", "B345", "ORB", "C346"),
                 ("D347", "D347", "D347")]
    rig = Rig(exe)
    e = rig.e
    for seq, need, open_ in itertools.product(sequences, ("needs", "has_flail", "has_will", "word12bit0", "two_players", "two_one_has"), (1, 0)):
        rig.reset()
        flags = {0: [(Q_ACT3, 0)]} if need == "word12bit0" else {}
        k = player_with(rig, flags=flags)
        people = [k]
        if need.startswith("two"):
            people.append(player_with(rig, pid=2))
        rig.link_players(people)
        if need == "has_flail":
            rig.has[(k, rig.code("qf1"))] = 1
        if need == "has_will":
            rig.has[(k, rig.code("qf2"))] = 1
        if need == "two_one_has":
            rig.has[(k, rig.code("qf1"))] = 1
        rec, d = rig.rec13(open_=open_, members=3)
        mons = {}
        for name in set(seq):
            cnt = seq.count(name)
            mons[name] = [rig.monster_unit(classes[name], rec) for _ in range(cnt)]
        lines = []
        want_flail = want_cube = 0
        flail_done = cube_done = False
        members = 3
        nplayers_need = {"needs": 1, "has_flail": 0, "has_will": 0, "word12bit0": 0, "two_players": 2, "two_one_has": 1}[need]
        # the "needs" count the game recounts while neither drop is done (FUN_005bbc00 at 5bbc52), per player: no word 0x12 bit 0,
        # no qf1, no qf2 for the flail; no box for the cube (the rig never gives box)
        cube_need = 2 if need.startswith("two") else 1
        got_seq = []
        want_seq = []
        for name in seq:
            m = mons[name].pop()
            n0 = len(rig.log)
            e.call(d62.DEATH, k, ecx=rig.game, edx=m, limit=600000)
            drops = [x for x in rig.log[n0:] if x[0] == "drop"]
            code = e.read(m + 0xB8, 4).decode("latin1") if e.r32(m + 0xB8) else ""
            dflag, cflag = e.read(d + 0xD, 1)[0], e.read(d + 0xE, 1)[0]
            left = e.r32(d + 0x34)
            got_seq.append((code.strip(), len(drops), dflag, cflag, left))
            lines.append(f"{name}: drop '{code.strip()}' x{len(drops)} flail_done {dflag} cube_done {cflag} members_left {left}")
            # the rule from the disassembly (FUN_005bbc00): the orb monster (class 366) only gets a mark; otherwise, while neither
            # drop is done the players are recounted; the dying unit's code is set to qf1 whenever the flail is not done (drops =
            # players who need one, zero drops leave flail_done clear); then box x players once; then nothing
            if name == "ORB":
                want_seq.append(("", 0, int(flail_done), int(cube_done), members)); continue
            if not flail_done:
                want_code, copies = "qf1", nplayers_need
                if copies:
                    flail_done = True
            elif not cube_done:
                cube_done = True
                want_code, copies = "box", cube_need
            else:
                want_code, copies = "", 0
            if open_ and members > 0:
                members -= 1
            want_seq.append((want_code, copies, int(flail_done), int(cube_done), members))
        # compare only drop code and copies, flail/cube flags, members left
        ok = got_seq == want_seq
        if not ok:
            bad += 1
        st = [x[1] for x in rig.log if x[0] == "state"]
        print(f"{'+'.join(seq)} | {need} open{open_} | " + " ; ".join(lines) + f" | state {st}" + ("" if ok else f" MISMATCH vs rule: want {want_seq}"))
    print(f"# rule: first counted death with a needy player drops qf1 x players-who-need (set flail_done), the next drops box x players "
          f"(cube_done); class 366 (the orb monster) never drops and is not counted; the record's open flag gates only the member "
          f"countdown; mismatches {bad}")


def stairs(exe):
    print("# stairs: InitFn 0x5bbb70 and OperateFn via the dispatcher; line: broken-flag / mode | result")
    bad = 0
    rig = Rig(exe)
    e = rig.e
    for broken in (0, 1):
        rig.reset()
        rig.rec13(broken=broken)
        obj = rig.object_unit(STAIRS_CLASS, 0)
        ctx = e.alloc(0x20)
        e.w32(ctx, rig.game)
        e.w32(ctx + 4, obj)
        e.call(0x5BBB70, ecx=ctx)
        m = e.r32(obj + 0x10)
        row = e.r32(e.r32(obj + 0x14))
        print(f"init: broken {broken} -> mode {m} | fn_idx {e.read(row + 0x1b3, 1)[0]} ")
        if m != (2 if broken else 0):
            bad += 1
    for mode in (0, 1, 2):
        rig.reset()
        p = player_with(rig)
        rig.inventory(p)
        rig.rec13()
        obj = rig.object_unit(STAIRS_CLASS, mode)
        # a warp tile unit (type 5) in the object's room, as FUN_00581f60 looks for
        n0 = len(rig.log)
        dispatch(rig, p, obj)
        seg = rig.log[n0:]
        print(f"operate in mode {mode} -> modes_set {[x[2] for x in seg if x[0]=='mode']} cues {[x[1] for x in seg if x[0]=='cue']} "
              f"events {[(x[3]-FRAME) for x in seg if x[0]=='event']} warp_use {sum(1 for x in seg if x[0]=='warp_use')}")
    print(f"# mismatches {bad}")


def mist(exe):
    print("# mist: the missile hit FUN_005abee0 on object 386 (as the orb mist ends), then the queued event FUN_00581490")
    rig = Rig(exe)
    e = rig.e
    obj = rig.object_unit(STAIRS_CLASS, 0)
    row = e.r32(e.r32(obj + 0x14))
    fc1 = e.r32(row + 0xDC) >> 8
    print(f"objects.txt 386: FrameCnt1 {fc1}, row +0x141 (mode-2 selectable) {e.read(row + 0x141, 1)[0]}, +0x122 {e.read(row + 0x122, 1)[0]}")
    print("(FUN_005abee0 asks FUN_0064a730 for the missile's target id; hooked to the stairs' id)")
    e.hook(0x64A730, lambda c: 0x555, 1)
    miss = e.alloc(0x100)
    n0 = len(rig.log)
    e.call(STAIRS_HIT, 0, ecx=rig.game, edx=miss, limit=300000)
    seg = rig.log[n0:]
    print(f"hit: mode now {e.r32(obj + 0x10)}, modes set {[x[2] for x in seg if x[0]=='mode']}, events (kind, frames after now) {[(x[2], x[3]-FRAME) for x in seg if x[0]=='event']}")
    e.call(STAIRS_EVENT, ecx=rig.game, edx=obj, limit=300000)
    print(f"event handler: mode now {e.r32(obj + 0x10)}")


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--exe", required=True)
    ap.add_argument("mode", choices=["orb", "council", "stairs", "mist"])
    a = ap.parse_args()
    {"orb": orb, "council": council, "stairs": stairs, "mist": mist}[a.mode](a.exe)


if __name__ == "__main__":
    main()
