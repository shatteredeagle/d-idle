# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp63: game.exe's own search of the Greater Mummy think FUN_005f2b10 (Radament's, class 229, and the Unravelers')
against d2d's port of the same rule (upstream components/game/ai.cpp, the block under "Radament's (FUN_005f2b10 ...)").

Run (worker host or any box with the upstream emu checkout, see d63_run.sh):
    python3 d63_search.py [--quick] > OUT

Entries (decomp58c rule): the think FUN_005f2b10 is run from its first instruction, with the control block built the way
the AI tick builds it (U: +8 the target, +0x14 = 5 so the roll block is skipped, +0x18 = 0, +0x1c the MonStats row), in a
REAL booted game (drlg.boot + monsters.new_game, Sewers level 3 brought up so the unit's level is 49), with REAL spawned
monster units (FUN_00555230) and the real tables. NOT hooked: the think, FUN_00599420 (Radament's quest hook, its three
outputs 544350 / 544300 / 5537d0 are recorders), FUN_005dd0b0 -> FUN_005dcee0 (the search over the near rooms' units),
the callback FUN_005f2a00, FUN_00650d70, FUN_006259b0, FUN_0063a770 / 63a320 (state groups), FUN_005b0bd0, FUN_00625480 /
625d10 (stats), FUN_0063e990, FUN_005a0180. The run stops at 0x5f2c85 (the instruction after the search call): the ctx block
at ebp-0x40 is read there. Not covered: the think's choices after the search (the upstream differential tools/emu/mon_ais.py
covers those with the search result as an input).
Output: one line per case.
"""
import argparse
import itertools
import os
import sys

EMU = os.environ.get("D2_UP_EMU", os.path.expanduser("~/d2d-lab/emu/upstream/tools/emu"))
sys.path.insert(0, EMU)
os.chdir(EMU)
import drlg  # noqa: E402
import monsters  # noqa: E402
from unicorn.x86_const import UC_X86_REG_EBP  # noqa: E402
from unicorn import UC_HOOK_CODE  # noqa: E402

THINK = 0x5F2B10
CLS = {"radament": 229, "unraveler3": 103}                 # monstats hcIdx; unraveler3 is a Greater Mummy that is not Radament
CAND = {"skeleton4": 3, "vampire1": 131, "pantherwoman1": 83}   # lUndead, hUndead only, not undead
FLAGS = (0, 2, 4, 8, 0x10, 0xB)                            # monster data +0x16: 2 superunique, 4 champion, 8 unique, 0x10 minion; a real superunique is 0xb (V run, FUN_005a49b0), 2 alone is synthetic
STATE_FREEZE, STATE_NODRAW = 1, 104                        # groups 0xd4 / 0x150 (see the doc)
KINDS = ("full", "hurt", "corpse", "corpse_nodraw", "frozen_hurt")
DISTS = (10, 24, 25, 34, 35, 37, 38, 41, 42)               # subtiles apart (squared = d*d): the reach edges of Radament (aip5 + 10: 34 / 37 / 41) and of an Unraveler (aip5: 24 / 27 / 31)


def boot():
    e = drlg.boot()
    g = monsters.new_game(e, 3, 0)
    act = monsters.act_of(e, g, 49, 1)
    lvl = drlg.find_level(e, e.r32(act + 0x48), 49)
    drlg.bring_up(e, lvl, 3, "list")
    rooms = []
    r1 = e.call(0x61A180, act)
    while r1:
        c = e.r32(r1 + 0x20)
        rooms.append((r1, *(e.s32(c + 4 * i) for i in range(4))))
        r1 = e.r32(r1 + 0x7C)
    return e, g, rooms[0]


class Rig:
    def __init__(self):
        self.e, self.g, self.room = boot()
        e = self.e
        self.rows = e.r32(e.r32(0x744304) + 0xA78)
        self.cap = {}
        self.events = []
        e.hook(0x544350, lambda c: self.events.append(("state", c.arg(0), c.arg(1))) or 0, 2)
        e.hook(0x544300, lambda c: self.events.append(("timer",)) or 0, 3)
        e.hook(0x5537D0, lambda c: self.events.append(("players", c.arg(1))) or 0, 2)

        def at_pre(mu, addr, size, _):
            ebp = mu.reg_read(UC_X86_REG_EBP)
            self.cap["pre"] = [e.r32(ebp - 0x40 + 4 * i) for i in range(7)]

        def at_post(mu, addr, size, _):
            ebp = mu.reg_read(UC_X86_REG_EBP)
            self.cap["post"] = [e.r32(ebp - 0x40 + 4 * i) for i in range(7)]
            mu.emu_stop()

        e.mu.hook_add(UC_HOOK_CODE, at_pre, begin=0x5F2C80, end=0x5F2C80)
        e.mu.hook_add(UC_HOOK_CODE, at_post, begin=0x5F2C85, end=0x5F2C85)

    def mk(self, cls, dx):
        e = self.e
        r, x0, y0, w, h = self.room
        return e.call(0x555230, x0 + w // 2 + dx, y0 + h // 2, self.g, r, 1, 1, 0, ecx=1, edx=cls)

    def inert(self, *units):
        for u in units:
            self.e.w32(u + 0xC4, self.e.r32(u + 0xC4) & ~2)    # bit 1 of the unit flags is tested first by the callback

    def case(self, self_cls, diff, cand_cls, flags, kind, dist):
        e = self.e
        e.mu.mem_write(self.g + 0x6D, bytes([diff]))
        r_u = self.mk(self_cls, -15)
        c_u = self.mk(cand_cls, -15 + dist)
        data = e.r32(c_u + 0x14)
        e.mu.mem_write(data + 0x16, flags.to_bytes(2, "little"))
        maxhp = e.call(0x625D10, c_u)
        if kind in ("hurt", "frozen_hurt"):
            e.call(0x627260, c_u, 6, maxhp - 256, 0)
        if kind in ("corpse", "corpse_nodraw"):
            e.call(0x627260, c_u, 6, 0, 0)
            e.w32(c_u + 0x10, 12)
        if kind == "corpse_nodraw":
            e.call(0x639DB0, c_u, STATE_NODRAW, 1)
        if kind == "frozen_hurt":
            e.call(0x639DB0, c_u, STATE_FREEZE, 1)
        ctrl = e.alloc(0x40)
        e.w32(ctrl + 8, c_u)
        e.w32(ctrl + 0x14, 5)
        e.w32(ctrl + 0x18, 0)
        e.w32(ctrl + 0x1C, self.rows + self_cls * 0x1A8)
        self.cap.clear()
        self.events.clear()
        e.call(THINK, ctrl, ecx=self.g, edx=r_u)
        pre, post = self.cap["pre"], self.cap["post"]
        sq = e.call(0x5B0BD0, ecx=r_u, edx=c_u)
        out = dict(reach=pre[4], radflag=pre[5], uniq_ok=pre[6], corpse=int(post[0] == c_u), aid=int(post[1] == c_u),
                   ncorpse=post[2], inreach=post[3], sq=sq, ev=[ev[0] for ev in self.events])
        self.inert(r_u, c_u)
        return out


def d2d_model(self_cls, diff, cand_cls, flags, kind, dist, sq):
    """Port of upstream ai.cpp (the block 'if (mummy)' in the search loop) and ai.cpp's reach: line for line.
    Radament: reach = aip5 + 10 (aip5 24 / 27 / 31 by difficulty); a type counts when radament && difficulty 0 ? undead : low_undead;
    uniques / superuniques excluded unless radament. corpse = not alive, mode DD, not corpse_used; aid = alive and hit_points < max."""
    aip5 = {229: (24, 27, 31), 103: (24, 27, 31)}[self_cls][diff]
    rad = self_cls == 229
    undead = {3: (True, True), 131: (True, False), 83: (False, False)}[cand_cls]       # (undead = h or l, low_undead = l)
    if not (undead[0] if rad and diff == 0 else undead[1]):
        return dict(inreach=0, corpse=0, aid=0)
    uniq = bool(flags & 8)            # Boss::unique   (flag 8)
    sup = bool(flags & 2)             # Boss::superunique (flag 2)
    if not rad and (uniq or sup):
        return dict(inreach=0, corpse=0, aid=0)
    reach = aip5 + (10 if rad else 0)
    if sq > reach * reach:
        return dict(inreach=0, corpse=0, aid=0)
    corpse_used = kind == "corpse_nodraw"
    alive = kind in ("full", "hurt", "frozen_hurt")
    corpse = kind in ("corpse",) and not alive and not corpse_used
    aid = alive and kind in ("hurt", "frozen_hurt")
    return dict(inreach=1, corpse=int(corpse), aid=int(aid))


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--quick", action="store_true")
    a = ap.parse_args()
    rig = Rig()
    combos = itertools.product(CLS, (0, 1, 2), CAND, FLAGS, KINDS, DISTS if not a.quick else (10,))
    n = bad = 0
    groups = {}
    for who, diff, cname, flags, kind, dist in combos:
        o = rig.case(CLS[who], diff, CAND[cname], flags, kind, dist)
        m = d2d_model(CLS[who], diff, CAND[cname], flags, kind, dist, o["sq"])
        g = dict(inreach=o["inreach"], corpse=o["corpse"], aid=o["aid"])
        same = g == m
        n += 1
        bad += 0 if same else 1
        k = (who, diff, cname, flags, kind)
        groups.setdefault(k, [0, 0])[0 if same else 1] += 1
        if not same:
            print(f"DIFF {who} d{diff} {cname} f{flags:#x} {kind} dist{dist} sq{o['sq']} reach{o['reach']} game {g} d2d {m}")
    print("# per group (who diff cand flags kind): same / differ over the distances")
    for k, (a, b) in groups.items():
        if b:
            print("G", *k, a, b)
    print(f"cases {n} differ {bad}")


if __name__ == "__main__":
    main()
