#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp61d: an independent reader of the attack rating behind each Fire Hit roll, game.exe's own code under upstream's emulator.

Run with upstream's tools/emu on the path (not copied into it):
    PYTHONPATH=<upstream>/tools/emu D2_MPQ_DIR=.. D2_PATCH_INSTALLER=.. python d61d_reader.py TABLES MODE OUT
MODE: pattern | nostate | chain | two | block

Differences from decomp61b / decomp61c (on purpose):
- The rating is read at the ENTRY of FUN_0057ec10 (only the call from Fire Hit's start, return address 0x5caed8) by a nested call of
  game.exe's own FUN_00625480(attacker, 0x13, 0), not from eax inside FUN_0057d9b0.
- The hit / miss history is forced at the to-hit roll itself (0x57ecd2, FUN_0057d9b0's result), not at bit 0 of FUN_0057ec10's result:
  everything after the roll (FUN_0057dfb0's block / avoid test, the bit 0 clears) runs natively and bit 0 is read, not written.
- The think's own preceding call is made: FUN_005f0700 turns state 0x5a (aip6 = 1) or 0x5b on (FUN_00639db0 at 0x5f07cf) before it casts
  Skill1 at 0x5f08e3; MODE nostate leaves it out, to show whether it matters.
- Per frame the unit's stat 0x13 and mode (+0x10) are read, so the overlay's lifetime is seen, and chain / two test it across swings and units.
- block: the target is a monster class whose block chance FUN_00622720 grants (row flag), its stat 0x14 (block) set to 100 (setup write on a
  probe unit; the game caps it at 75), no hook on FUN_00622720. Every to-hit roll is forced to pass, so bit 0 is the block test's alone.
Native: FUN_005dead0 (cast), FUN_005414d0 (events), FUN_0057ec10 and everything it calls, FUN_005a4f50. Hooked: FUN_00554200 -> 1 (relation).
"""
import sys
from unicorn import UC_HOOK_CODE
from unicorn.x86_const import UC_X86_REG_EAX, UC_X86_REG_ESP, UC_X86_REG_EDX
import emu as E
from mm_launch import G, rows


def s32(v): return v - (1 << 32) if v & 0x80000000 else v


def main(tables, mode, out):
    mons = {m["Id"]: m for m in rows(tables, "monstats.txt")}
    sk = {s["skill"]: s for s in rows(tables, "skills.txt")}
    f = open(out, "w")
    st = {"force": {}, "rolls": {}, "frame": 0, "e": None, "last": None}

    def nested_stat(mu, unit, stat):
        ctx = mu.context_save()
        sp = (mu.reg_read(UC_X86_REG_ESP) - 0x4000) & ~0xf
        for i, v in enumerate((E.RET_MAGIC, unit, stat, 0)): st["e"].w32(sp + 4 * i, v)
        mu.reg_write(UC_X86_REG_ESP, sp)
        mu.emu_start(0x625480, E.RET_MAGIC)
        v = s32(mu.reg_read(UC_X86_REG_EAX))
        mu.context_restore(ctx)
        return v

    def at_entry(mu, a, s, _):          # FUN_0057ec10(ecx game, edx attacker, [esp+4] target, [esp+8] bonus)
        e = st["e"]; sp = mu.reg_read(UC_X86_REG_ESP)
        if e.r32(sp) != 0x5caed8: st["last"] = None; return
        u = mu.reg_read(UC_X86_REG_EDX)
        rec = {"k": len(st["rolls"].setdefault(u, [])), "fr": st["frame"], "ar": nested_stat(mu, u, 0x13), "bonus": s32(e.r32(sp + 8)),
               "tohit": None, "dfb0": None, "bit": None}
        st["rolls"][u].append(rec); st["last"] = rec

    def at_tohit(mu, a, s, _):          # 0x57ecd2: eax = FUN_0057d9b0's to-hit result
        r = st["last"]
        if r is None: return
        u = [k for k, v in st["rolls"].items() if v and v[-1] is r][0]
        want = st["force"].get(u)
        if want is not None:
            b = want(r["k"]); mu.reg_write(UC_X86_REG_EAX, b)
        r["tohit"] = mu.reg_read(UC_X86_REG_EAX) & 1

    def at_dfb0(mu, a, s, _):           # 0x57eced: FUN_0057dfb0's result (block 1, other avoid flags 2 / 4 / 0x10)
        if st["last"] is not None: st["last"]["dfb0"] = mu.reg_read(UC_X86_REG_EAX)

    def at_ret(mu, a, s, _):            # 0x5caed8: FUN_0057ec10's result back in Fire Hit's start (read only)
        if st["last"] is not None: st["last"]["bit"] = mu.reg_read(UC_X86_REG_EAX) & 1; st["last"] = None

    def fmt(rs): return " ".join(f"{r['k']}:f{r['fr']}:AR{r['ar']}:b{r['bonus']}:th{r['tohit']}:av{r['dfb0']}:bit{r['bit']}" for r in rs)

    diffs = (0, 1, 2) if mode in ("pattern", "nostate") else (1,)
    ids = [m["Id"] for m in mons.values() if m.get("Skill1") == "Fire Hit"]
    for diff in diffs:
        g = G(diff); e = st["e"] = g.e
        if diff == diffs[0]:
            e.hook(0x554200, lambda e: 1, 1)
            e.mu.hook_add(UC_HOOK_CODE, at_entry, begin=0x57ec10, end=0x57ec10)
            e.mu.hook_add(UC_HOOK_CODE, at_tohit, begin=0x57ecd2, end=0x57ecd2)
            e.mu.hook_add(UC_HOOK_CODE, at_dfb0, begin=0x57eced, end=0x57eced)
            e.mu.hook_add(UC_HOOK_CODE, at_ret, begin=0x5caed8, end=0x5caed8)
        slot = [0]

        def spawn(mid, target="zombie1"):
            n = slot[0]; slot[0] += 1
            u, x, y = g.unit(int(mons[mid]["hcIdx"]), n)
            r_, x_, y_ = g.spot(n)
            t = e.call(0x555230, x_ + 1, y_, g.g, r_, 1, 1, 0, ecx=1, edx=int(mons[target]["hcIdx"]))
            assert u and t, (mid, target)
            for stat in (7, 6): e.call(0x627260, t, stat, 0x7ffff00, 0)     # setup write on the probe target: life
            return u, t

        def cast(u, t, mid, state=True):
            m = mons[mid]
            if state: e.call(0x639db0, u, 0x5a if m.get("aip6") == "1" else 0x5b, 1)   # the think's FUN_00639db0 at 0x5f07cf
            e.call(0x5dead0, int(m["Sk1mode"] and 14), int(sk[m["Skill1"]]["Id"]), t, 0, 0, ecx=g.g, edx=u)

        def frames(n, units, targets, fr0, start=1, extra=None):
            losses = {t: [] for t in targets}; trace = {u: [] for u in units}
            for fr in range(start, n + 1):
                st["frame"] = fr
                if extra and fr in extra: extra[fr]()
                before = {t: e.call(0x625480, t, 6, 0) for t in targets}
                e.w32(g.g + 0xa8, fr0 + fr); e.call(0x5414d0, ecx=g.g)
                for t in targets:
                    if e.call(0x625480, t, 6, 0) < before[t]: losses[t].append(fr)
                for u in units: trace[u].append((fr, e.r32(u + 0x10), s32(e.call(0x625480, u, 0x13, 0))))
            return losses, trace

        def tick():
            e.w32(g.g + 0xa8, e.r32(g.g + 0xa8) + 40); return e.r32(g.g + 0xa8)

        def trace_txt(tr):
            out, prev = [], None
            for fr, md, ar in tr:
                if (md, ar) != prev: out.append(f"f{fr}:m{md}:AR{ar}"); prev = (md, ar)
            return " ".join(out)

        if mode in ("pattern", "nostate"):
            for mid in ids:
                u, t = spawn(mid)
                flurry = "flurry" in mons[mid]["Sk1mode"]
                for pat in (range(8) if flurry else range(2)):
                    st["rolls"] = {}; st["force"] = {u: (lambda k, pat=pat: (pat >> k) & 1 if k < 3 else 0)}
                    fr0 = tick(); st["frame"] = 0
                    ar0 = s32(e.call(0x625480, u, 0x13, 0))
                    cast(u, t, mid, mode == "pattern")
                    losses, tr = frames(40, [u], [t], fr0)
                    f.write(f"{diff}\t{mid}\tpat{pat}\tAR_before {ar0}\t{fmt(st['rolls'].get(u, []))}\tloss {','.join(map(str, losses[t]))}\ttrace {trace_txt(tr[u])}\n")
        elif mode == "chain":
            for mid in ("sandraider6", "sandraider1"):
                u, t = spawn(mid)
                # A: a swing whose first roll hits, re-cast at frame 10 (a new mode start in the middle of the swing): the new swing's first roll.
                st["rolls"] = {}; st["force"] = {u: lambda k: 1 if k == 0 else 0}
                fr0 = tick(); st["frame"] = 0; cast(u, t, mid)
                losses, tr = frames(60, [u], [t], fr0, extra={10: lambda: cast(u, t, mid)})
                f.write(f"recast10\t{mid}\t{fmt(st['rolls'][u])}\tloss {','.join(map(str, losses[t]))}\ttrace {trace_txt(tr[u])}\n")
                # B: back to back: a hit swing, then a new cast on the first frame its mode is no longer 14.
                st["rolls"] = {}; st["force"] = {u: lambda k: 1 if k == 0 else 0}
                fr0 = tick(); st["frame"] = 0; cast(u, t, mid)
                done = [False]
                def again():
                    if not done[0] and e.r32(u + 0x10) != 14: done[0] = True; st["force"][u] = lambda k: 0; cast(u, t, mid)
                losses, tr = frames(80, [u], [t], fr0, extra={fr: again for fr in range(2, 81)})
                f.write(f"backtoback\t{mid}\t{fmt(st['rolls'][u])}\tloss {','.join(map(str, losses[t]))}\ttrace {trace_txt(tr[u])}\n")
        elif mode == "two":
            u1, t1 = spawn("sandraider7"); u2, t2 = spawn("sandraider7")
            st["rolls"] = {}; st["force"] = {u1: lambda k: 1, u2: lambda k: 0}
            fr0 = tick(); st["frame"] = 0
            cast(u1, t1, "sandraider7"); cast(u2, t2, "sandraider7")
            losses, tr = frames(40, [u1, u2], [t1, t2], fr0)
            for u, t, name in ((u1, t1, "u1_allhit"), (u2, t2, "u2_allmiss")):
                f.write(f"two\t{name}\t{fmt(st['rolls'][u])}\tloss {','.join(map(str, losses[t]))}\ttrace {trace_txt(tr[u])}\n")
        elif mode == "block":
            # Find a target class whose block chance the game grants: FUN_00622720(target, expansion) > 0 after stat 0x14 = 100.
            cands = []
            for tid in ("skeleton1", "fallen1", "goatman1", "zombie1", "sandraider1", "skmage_pois1", "corruptrogue1", "fallenshaman1"):
                if tid not in mons: continue
                u0, t0 = spawn("sandraider1", tid)
                e.call(0x627260, t0, 0x14, 100, 0)
                cands.append((tid, s32(e.call(0x622720, t0, 1))))
            f.write("block_chance " + " ".join(f"{a}:{b}" for a, b in cands) + "\n")
            tid = next((a for a, b in cands if b > 0), None)
            if tid is None: f.write("no blocking target\n"); return
            for mid in ("sandraider1", "sandraider6"):
                for rep in range(15):
                    u, t = spawn(mid, tid); e.call(0x627260, t, 0x14, 100, 0)
                    st["rolls"] = {}; st["force"] = {u: lambda k: 1}
                    fr0 = tick(); st["frame"] = 0; cast(u, t, mid)
                    losses, tr = frames(40, [u], [t], fr0)
                    f.write(f"block\t{mid}\tvs {tid}\t{fmt(st['rolls'][u])}\tloss {','.join(map(str, losses[t]))}\ttrace {trace_txt(tr[u])}\n")
        print("difficulty", diff, "done", flush=True)
    f.close()


if __name__ == "__main__":
    main(*sys.argv[1:4])
