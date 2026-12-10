# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp73 A4-3 / E2: the seal chain on game.exe's own code in a booted game with the Chaos Sanctuary (level 108) built.

Real entries: the seal objects' OperateFns (objects.txt 54, 55, 56, 52: FUN_005b6b70 / 5b6bc0 / 5b6c10 / 5b5630's seal body), the
flash handler FUN_005b5750 (the class 131 object's event: matches the flash position with the three stored boss seal positions and
creates the super unique with FUN_00545c30), the monster-died event FUN_00543a30 (walks the dying unit's quest-record list and
calls each record's +0xc0 slot, FUN_005b52e0).  Not run: the game's event queue (the timer that fires the flash handler after its
animation) and the packet layer.
    python3 d73_seal.py [seed]
"""
import os, sys
EMU = os.environ.get("D2_UP_EMU", os.path.expanduser("~/d2d-lab/emu/upstream/tools/emu"))
sys.path.insert(0, EMU); os.chdir(EMU)
import drlg, monsters
from unicorn import UC_HOOK_CODE
from unicorn.x86_const import UC_X86_REG_ESP, UC_X86_REG_EDX, UC_X86_REG_EAX, UC_X86_REG_EIP

def units(e, rooms):
    for r in rooms:
        u = e.r32(r + 0x5c)
        while u:
            yield r, u
            u = e.r32(u + 0xc)

crowd = {"on": False}

def scenario(e, seed, name, plan):
    """plan: list of ('seal', class) | ('kill', superunique index) | ('killpack', n) | ('tick', n)"""
    g = monsters.new_game(e, seed, 0)
    act = monsters.act_of(e, g, 108, 3)
    lvl = drlg.find_level(e, e.r32(act + 0x48), 108)
    rooms = []
    r = e.r32(lvl + 0x10)
    while r:
        e.call(0x61b730, ecx=r); rooms.append(r); r = e.r32(r + 0x24)
    rs = set(rooms)
    room1 = e.call(0x61a180, act)
    while room1:
        if e.r32(room1 + 0x10) in rs: e.call(0x52d0f0, ecx=g, edx=room1)
        room1 = e.r32(room1 + 0x7c)
    def scan(t, hi=6000):
        out = {}
        for uid in range(0, hi):
            u = e.call(0x552F60, uid, ecx=g, edx=t)
            if u: out[uid] = u
        return out
    seal = {}
    for uid, u in scan(2).items():
        if 392 <= e.r32(u + 4) <= 396: seal[e.r32(u + 4)] = u
    rec = e.call(0x543640, ecx=g, edx=0x17); sub = e.r32(rec + 0x18)
    OPER = {392: 0x5B6B70, 394: 0x5B6BC0, 396: 0x5B6C10, 393: 0x5B5630, 395: 0x5B5630}
    lvlstate = e.call(0x546FA0, ecx=g)
    boss, pack = {}, []
    crowd["on"] = False; crowd["hits"] = 0
    def free_spot(mu, addr, size, _):    # code hook at FUN_00545340's entry (ECX room, EDX pos, 5 stack args, ret 0x14, arg 2 = &room out)
        if not crowd["on"]: return
        crowd["hits"] = crowd.get("hits", 0) + 1
        sp = mu.reg_read(UC_X86_REG_ESP)
        e.w32(e.r32(sp + 4 + 8), 0)      # out room = 0: "no free spot"
        mu.reg_write(UC_X86_REG_EAX, 0)
        mu.reg_write(UC_X86_REG_EIP, e.r32(sp)); mu.reg_write(UC_X86_REG_ESP, sp + 4 + 0x14)
    if not getattr(e, "_d73_hooked", False):
        e.mu.hook_add(UC_HOOK_CODE, free_spot, begin=0x545340, end=0x545340); e._d73_hooked = True
    mons0 = set(scan(1, 3000))
    def st(tag):
        mons = scan(1, 3000)
        diablo = [i for i, m in mons.items() if e.r32(m + 4) == 243]
        print(f"  [{tag}] seals {[e.read(sub + 12 + i, 1)[0] for i in range(5)]} kills {e.r32(sub + 0x48)} released {e.read(sub + 0x13, 1)[0]} timer-on {e.read(sub + 2, 1)[0]} diablo-units {diablo} star(+6,+8) {e.read(sub + 6, 1)[0]},{e.r32(sub + 8):#x}")
    print(f"== {name}")
    st("start")
    for step in plan:
        if step[0] == "seal" or step[0] == "seal-crowded":
            crowd["on"] = step[0] == "seal-crowded"
            cls = step[1]; ctx = e.alloc(0x20)
            e.w32(ctx, g); e.w32(ctx + 4, seal[cls]); e.w32(ctx + 0xc, lvlstate); e.w32(ctx + 0x10, cls)
            before2, before1 = set(scan(2)), set(scan(1, 3000))
            e.call(OPER[cls], ecx=ctx)
            for i, x in scan(2).items():
                if i not in before2 and e.r32(x + 4) == 131:
                    e.call(0x5B5750, ecx=g, edx=x)
            for i, m in scan(1, 3000).items():
                if i not in before1:
                    si = e.r16(e.r32(m + 0x14) + 0x26)
                    if si in (36, 37, 38): boss[si] = m
                    else: pack.append(m)
            crowd["on"] = False
            st(f"open seal {cls} ({step[0]}); free-spot searches answered none: {crowd.get('hits', 0)}, seal mode {e.r32(seal[cls] + 0x10)}, new flash objects {[i for i in scan(2) if i not in before2]}")
        elif step[0] == "kill":
            e.call(0x543A30, 0, ecx=g, edx=boss[step[1]]); st(f"boss {step[1]} died")
        elif step[0] == "killpack":
            for m in pack: e.call(0x543A30, 0, ecx=g, edx=m)
            st(f"{len(pack)} pack monsters died")
        elif step[0] == "tick":
            for _ in range(step[1]): e.call(0x5B4BE0, ecx=0, edx=rec)
            st(f"{step[1]} release timer runs")

def main():
    seed = int(sys.argv[1]) if len(sys.argv) > 1 else 3
    e = drlg.boot()
    S = [("seal", c) for c in (396, 394, 392, 393, 395)]
    scenario(e, seed, "A: all five seals, then the three bosses die one by one, then 12 timer runs", S + [("kill", 38), ("kill", 37), ("kill", 36), ("tick", 12)])
    scenario(e, seed, "B: the three boss seals, the three bosses die, then the two plain seals", [("seal", 396), ("seal", 394), ("seal", 392), ("kill", 38), ("kill", 37), ("kill", 36), ("seal", 393), ("seal", 395), ("tick", 12)])
    scenario(e, seed, "C: all five seals, only two bosses die and every pack monster dies", S + [("kill", 38), ("kill", 36), ("killpack", 0), ("tick", 12)])
    scenario(e, seed, "E: seal 396 clicked with no free flash spot (FUN_00545340 answers none), then clicked again with room", [("seal-crowded", 396), ("seal-crowded", 396), ("seal", 396)])
    scenario(e, seed, "D: all five seals, bosses die in the order Infector, De Seis, Vizier", S + [("kill", 36), ("kill", 37), ("kill", 38), ("tick", 12)])
main()
