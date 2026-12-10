#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp61: a Sand Raider's Fire Hit swing, game.exe's own code, from the entry the think uses.

Copy next to mm_launch.py in a checkout of upstream tools/emu (d61_run.sh does) and run there:
    d61_run.sh d61_fh_game.py TABLES_DIR OUT [SWINGS] [MONSTER_ID..]

Per difficulty a fresh game; the real monster (FUN_00555230) and a real second unit (a Zombie, class zombie1) one cell away as its target.
Exactly what FUN_005f0700 (the SandRaider think) does when the target is in reach: FUN_005dead0(game, unit, Sk1mode byte, Skill1 id, target, 0, 0)
(mode byte 14 = SQ for a seq_ skill); then the game's per-frame event runner FUN_005414d0 for 24 frames (game +0xa8 + 1). Nothing else is written
except the target's life and maximum life (set large so it never dies; stats 6 and 7).
Hooked (not the claim): FUN_00554200 (the relation test "may unit attack target": monsters of the same side say no, a hero would say yes) -> 1;
FUN_0057ec10 (the to-hit roll and reach) -> a hit (the roll is proven by monster-attack-trace); everything else is native: FUN_005dead0 and what it
calls, the mode overlay FUN_005a4f50, the skill dispatcher FUN_0056f640, FUN_005cae40, the record builder FUN_0057dbf0 and the apply step.
A hook on FUN_0057ca80 (apply a record) reads the record game.exe applies: its 28 words, plus the unit's stats 0x15 / 0x16 (physical min / max, points)
and 0x30 / 0x31 (fire min / max, 256ths) at that moment. The target's life (stat 6, 256ths) is read before and after each frame.
Line: diff mon swing frame words... (apply) or  diff mon swing frame life before after."""
import sys
from unicorn import UC_HOOK_CODE
from unicorn.x86_const import UC_X86_REG_ESP
from mm_launch import G, rows


def s32(v): return v - (1 << 32) if v & 0x80000000 else v


def run(tables, out, swings, ids):
    mons = {m["Id"]: m for m in rows(tables, "monstats.txt")}
    sk = {s["skill"]: s for s in rows(tables, "skills.txt")}
    if not ids:
        ids = [m["Id"] for m in mons.values() if m.get("Skill1") == "Fire Hit"]
    f = open(out, "w")
    f.write("# monsters: " + " ".join(ids) + "\n")
    for diff in (0, 1, 2):
        g = G(diff); e = g.e
        cur = {"mon": "", "swing": 0, "frame": 0, "unit": 0}
        e.hook(0x554200, lambda e: 1, 1)
        e.hook(0x57ec10, lambda e: 1, 3)
        calls = []

        def on_apply(mu, a, s, _):
            sp = mu.reg_read(UC_X86_REG_ESP); p = e.r32(sp + 4); u = cur["unit"]
            calls.append([cur["frame"], [e.r32(p + 4 * k) for k in range(28)], None])   # stats are read after the call returns (no nested emu_start in a hook)
        e.mu.hook_add(UC_HOOK_CODE, on_apply, begin=0x57ca80, end=0x57ca80)
        def fill(u):
            for c in calls:
                if c[2] is None: c[2] = [s32(e.call(0x625480, u, k, 0)) for k in (0x15, 0x16, 0x30, 0x31)]

        for n, mid in enumerate(ids):
            m = mons[mid]
            skill = sk[m["Skill1"]]
            u, x, y = g.unit(int(m["hcIdx"]), n)
            r_, x_, y_ = g.spot(n)
            t = e.call(0x555230, x_ + 1, y_, g.g, r_, 1, 1, 0, ecx=1, edx=int(mons["zombie1"]["hcIdx"]))
            assert u and t
            for stat in (7, 6):
                e.call(0x627260, t, stat, 0x7ffff00, 0)
            mode = 14 if m["Sk1mode"].startswith("seq_") else {"A1": 4, "A2": 5, "S1": 8, "SC": 7}[m["Sk1mode"]]
            ulvl = s32(e.call(0x6447b0, ecx=u, edx=int(skill["Id"])))
            for k in range(swings):
                cur.update(mon=mid, swing=k, unit=u, frame=0)
                calls.clear()
                e.w32(g.g + 0xa8, e.r32(g.g + 0xa8) + 30)          # let the previous swing's mode end
                fr0 = e.r32(g.g + 0xa8)
                l0 = e.call(0x625480, t, 6, 0)
                r = e.call(0x5dead0, mode, int(skill["Id"]), t, 0, 0, ecx=g.g, edx=u)
                fill(u)
                lives = [(0, l0, e.call(0x625480, t, 6, 0))]
                for fr in range(1, 25):
                    cur["frame"] = fr
                    before = e.call(0x625480, t, 6, 0)
                    e.w32(g.g + 0xa8, fr0 + fr)
                    e.call(0x5414d0, ecx=g.g)
                    fill(u)
                    after = e.call(0x625480, t, 6, 0)
                    if after != before: lives.append((fr, before, after))
                for fr, w, st in calls:
                    f.write("\t".join(str(v) for v in (diff, mid, k, fr, "apply", "lvl", ulvl, "mode", mode, "start", r, "stats", *st,
                                                       "w", " ".join(f"{i:x}:{v:x}" for i, v in enumerate(w) if v))) + "\n")
                for fr, b, a in lives:
                    f.write("\t".join(str(v) for v in (diff, mid, k, fr, "life", b, a)) + "\n")
        print("difficulty", diff, "done", flush=True)
    f.close()


if __name__ == "__main__":
    a = sys.argv[1:]
    run(a[0], a[1], int(a[2]) if len(a) > 2 else 20, a[3:])
