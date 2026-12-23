# SPDX-License-Identifier: GPL-3.0-or-later
"""piercepack: Pierce rows (arrows, javelins, ...) through game.exe's own collision filter and hit.

    bash tools/emu/run-py.sh pp_arrow.py trace.txt > game.txt          (game.exe side; trace from the d2d side or pp_gen.py)

Per contact, game.exe's own code runs: the unit filter at 0x5a8850 (-> FUN_005a8730: FUN_0064a470 not the missile's
last unit, hostility, state 0x56 for NextHit) and the hit FUN_005adf10 (FUN_0064a400 last unit := this one,
FUN_005ada80 the pierce charge at missile stat 0x148, the ToHit roll FUN_0057d9b0, CollideKill at 0x5ae193, the
missile's death 0x5ae1a5). Hooked, not the claim: the owner (FUN_00552fd0), hostility (FUN_00554200), the stat
getters 0x625480 / 0x625500 / setter 0x627260 (one dict), the ToHit roll 0x57d9b0 (its outcome is the trace's),
the state store, the event 0x5c0c30, the damage roll 0x5a89a0 (counts the hit), 0x5adcd0 (apply), the death 0x620bb0.

Trace lines:  C tag row nunits charges owner_pierce   (a new missile of that row, owner stat 0xa6 = owner_pierce)
              X unit tohit                            (the missile touches unit `unit`; tohit 0 / 1 = the roll's outcome, ignored by a row with no ToHit)
Output:       S tag i unit=u struck=0|1 hit=0|1|- dead=0|1 left=n
  struck: the filter passed and FUN_005adf10 ran; hit: it dealt the damage (0x5a89a0 ran); dead: the missile was ended
  (0x620bb0); left: the missile's stat 0x148 after. After a dead missile the case's contacts stop.
"""
import sys

import emu
from drops import Oracle, txt_rows
from unicorn.x86_const import UC_X86_REG_EDX

BASE_FRAME = 1000
ROW_COLS = ("LastCollide", "Explosion", "Pierce")


class Game:
    def __init__(self):
        o = Oracle()
        e = self.e = o.e
        self.rows_txt = {r["Missile"]: r for r in txt_rows(e, "Missiles") if r.get("Missile")}
        self.tables = e.alloc(0x1000)
        e.w32(0x744304, self.tables)
        e.w32(self.tables + 0xc4, 0x200)
        self.names = sorted(n for n, r in self.rows_txt.items() if r.get("Pierce") == "1")
        block = e.alloc(0x1a4 * len(self.names))
        e.w32(self.tables + 0xb64, block); e.w32(self.tables + 0xb6c, len(self.names))
        self.rows = {}
        for k, name in enumerate(self.names):
            r = self.rows_txt[name]
            def n(col, r=r): return int(r.get(col) or 0)
            at = block + k * 0x1a4
            e.w32(at + 4, n("LastCollide") | n("Explosion") << 1 | n("Pierce") << 2)
            e.mu.mem_write(at + 0xe, n("pSrvHitFunc").to_bytes(2, "little"))
            e.mu.mem_write(at + 0x10, n("pSrvDmgFunc").to_bytes(2, "little"))
            e.mu.mem_write(at + 0x186, bytes([n("CollideKill"), n("CollideFriend"), n("NextHit"), n("NextDelay"), 0, n("ToHit"), n("AlwaysExplode")]))
            self.rows[name] = (k, at)
        self.masks = tuple(e.r32(a) & 0xff for a in (0x6ce268, 0x6ce26c, 0x6ce270))   # LastCollide / Explosion / Pierce bit masks (read, not assumed)
        self.game = e.alloc(0x200)
        self.owner = e.alloc(0x200); e.w32(self.owner + 0xc, 1)
        self.ctx = e.alloc(0x10)
        self.stats = {}
        self.states = set()
        self.hits = 0
        self.dead = 0
        self.tohit = 1
        e.hook(0x552fd0, lambda e: self.owner, 0)
        e.hook(0x554200, lambda e: 1, 1)
        e.hook(0x554010, lambda e: self.game, 0)
        e.hook(0x625480, lambda e: self.stats.get((e.arg(0), e.arg(1)), 0), 3)
        e.hook(0x625500, lambda e: self.stats.get((e.arg(0), e.arg(1)), 0), 3)
        e.hook(0x627260, lambda e: self.stats.__setitem__((e.arg(0), e.arg(1)), e.arg(2)) or 0, 4)
        e.hook(0x639db0, lambda e: self.set_state(e.arg(0), e.arg(1), e.arg(2)), 3)
        e.hook(0x625b70, lambda e: int((e.arg(0), e.arg(1)) in self.states), 2)
        e.hook(0x6251f0, lambda e: self.e.alloc(0x40), 5)
        e.hook(0x57d9b0, lambda e: self.tohit, 2)
        e.hook(0x620bb0, lambda e: self.kill(), 1)
        e.hook(0x5417d0, lambda e: 0, 4)
        for addr, nst in ((0x6252d0, 2), (0x625ce0, 2), (0x626e10, 3), (0x5c0c30, 3), (0x5adcd0, 0)):
            e.hook(addr, lambda e: 0, nst)
        e.hook(0x5a89a0, lambda e: self.hit(), 3)

    def set_state(self, unit, state, on):
        (self.states.add if on else self.states.discard)((unit, state))
        return 0

    def hit(self):
        self.hits += 1
        return 0

    def kill(self):
        self.dead += 1
        return 0

    def case(self, row, count, charges, owner_pierce):
        e = self.e
        self.states.clear(); self.stats.clear()
        self.row_index, self.row = self.rows[row]
        self.monsters = []
        for i in range(count):
            unit = e.alloc(0x200)
            e.w32(unit, 1); e.w32(unit + 4, 0); e.w32(unit + 0xc, 100 + i); e.w32(unit + 0xc4, 0xc)
            self.monsters.append(unit)
        unit = self.missile = e.alloc(0x200)
        data = e.alloc(0x40)
        e.w32(unit, 3); e.w32(unit + 4, self.row_index); e.w32(unit + 0xc, 5000); e.w32(unit + 0x10, 3)
        e.w32(unit + 0x14, data)
        e.w32(data + 0x18, 0); e.w32(data + 0x1c, 1)                          # last unit: the owner
        self.stats[(unit, 0x148)] = charges
        self.stats[(self.owner, 0xa6)] = owner_pierce
        self.frame = BASE_FRAME
        self.over = False

    def contact(self, index, tohit):
        e = self.e
        self.frame += 1
        e.w32(self.game + 0xa8, self.frame)
        e.w32(self.ctx, self.game); e.w32(self.ctx + 4, self.missile); e.w32(self.ctx + 8, self.owner); e.w32(self.ctx + 0xc, self.row)
        self.hits = 0; self.dead = 0; self.tohit = tohit
        unit = self.monsters[index]
        struck = 0
        if e.call(0x5a8850, ecx=unit, edx=self.ctx):
            e.call(0x5adf10, unit, 0, ecx=self.game, edx=self.missile)
            struck = 1
        return struck, self.hits, self.dead, self.stats.get((self.missile, 0x148), 0)


def main():
    g = Game()
    tag, i, has_tohit = None, 0, 0
    print("# masks LastCollide/Explosion/Pierce", *g.masks, file=sys.stderr)
    for line in open(sys.argv[1]):
        f = line.split()
        if not f: continue
        if f[0] == "C":
            tag, i = f[1], 0
            g.case(f[2], int(f[3]), int(f[4]), int(f[5]))
            has_tohit = int(g.rows_txt[f[2]].get("ToHit") or 0)
        elif f[0] == "X" and not g.over:
            struck, hits, dead, left = g.contact(int(f[1]), int(f[2]))
            print(f"S{tag} {i} unit={f[1]} struck={struck} hit={hits if has_tohit or struck else '-'} dead={dead} left={left}")
            i += 1
            if dead: g.over = True


if __name__ == "__main__": main()
