# SPDX-License-Identifier: GPL-3.0-or-later
"""Act hop, server side: game.exe's C->S 0x38 (NPC action, kind 0) for Warriv and Meshif as the oracle (card decomp67).

Entry: the real dispatcher FUN_0054d750 (its busy gate FUN_0057eec0 runs natively), then FUN_0054bca0 and
FUN_00579d60 natively. The player's quest object is FUN_00543520's answer (hooked FUN_006221a0 gives it a
player-data block); the bit tests FUN_0065c310 / FUN_00410b30, the unit lookup FUN_00552f60, the range box
FUN_00548f80 / FUN_00548ef0 and the NPC class test (monstats row flag) run natively.

Hooked (not the claim): the act of a unit (FUN_00620bb0 / FUN_0061a1b0 / FUN_006427f0: same act), the consequences
FUN_0054b830 (the move: level, tile recorded), FUN_005467e0 (the act bookkeeping: recorded), FUN_00660e00 /
FUN_00547f50 / FUN_00660ec0 (the waypoint bit: recorded).

    python hp_caravan.py gate     # npc x quest word (all 65536 values) x kind: does it travel, where to
    python hp_caravan.py range    # the 0x38 distance box (Warriv class 155) around the player
"""
import struct
import sys

import emu

PKT = 0x38


class Oracle:
    def __init__(self):
        self.e = e = emu.Emu()
        self.out = []
        self.game = e.alloc(0x2000)
        self.player, self.ppath = e.alloc(0x200), e.alloc(0x40)
        self.npc, self.npath, self.ndata, self.nlist = e.alloc(0x200), e.alloc(0x40), e.alloc(0x100), e.alloc(16)
        self.pcdata, self.packet = e.alloc(0x400), e.alloc(16)
        self.qobj, self.qbuf = e.alloc(16), e.alloc(0x60)
        e.mu.mem_write(self.qobj, struct.pack("<I", self.qbuf))
        e.w32(self.game + 0x1dc4, 0)
        # the player: type 0, id 1, mode 1, path with x (+2) and y (+6) u16
        e.w32(self.player, 0); e.w32(self.player + 0xc, 1); e.w32(self.player + 0x10, 1); e.w32(self.player + 0x2c, self.ppath)
        # the NPC: type 1, id 900, in the game's unit table (type 1 chain by id & 0x7f)
        e.w32(self.npc, 1); e.w32(self.npc + 0xc, 900); e.w32(self.npc + 0x14, self.ndata)
        e.w32(self.ndata + 0x30, self.nlist); e.w32(self.npc + 0x2c, self.npath)
        e.w32(e.r32(0x6e10e0 + 4) + self.game + (900 & 0x7f) * 4, self.npc)
        # monstats rows: byte +0xd set for every class (an interactable NPC), 0x1a8 bytes a row
        g = e.alloc(0xb00)
        rows = e.alloc(0x1a8 * 700)
        for c in range(700):
            e.mu.mem_write(rows + 0x1a8 * c + 0xd, b"\xff")
        e.w32(g + 0xa80, 700); e.w32(g + 0xa78, rows)
        e.w32(0x744304, g)
        e.hook(0x6221a0, lambda _e: self.pcdata, 1)
        e.hook(0x620bb0, lambda _e: 0x1000, 1)           # room of a unit: any
        e.hook(0x61a1b0, lambda _e: 0x2000, 1)
        e.hook(0x6427f0, lambda _e: 0, 1)                # act of a level: 0 for both (same act)
        e.hook(0x54b830, lambda _e: self.out.append(("move", _e.arg(0), _e.arg(1))) or 0, 2)   # level, tile
        e.hook(0x5467e0, lambda _e: self.out.append(("act", _e.arg(1), _e.arg(2))) or 0, 3)    # dest level, from level
        e.hook(0x660e00, lambda _e: _e.w32(_e.arg(1), 7) or 1, 2)
        e.hook(0x547f50, lambda _e: 0x4444, 0)
        e.hook(0x660ec0, lambda _e: self.out.append(("wp", _e.arg(1))) or 0, 2)
        self.set_pos((100, 100), (100, 100))

    def set_pos(self, p, n):
        e = self.e
        e.mu.mem_write(self.ppath + 2, struct.pack("<H", p[0])); e.mu.mem_write(self.ppath + 6, struct.pack("<H", p[1]))
        e.mu.mem_write(self.npath + 2, struct.pack("<H", n[0])); e.mu.mem_write(self.npath + 6, struct.pack("<H", n[1]))

    def run(self, cls, words, kind=0, diff=0, npc_id=900):
        e = self.e
        e.mu.mem_write(self.game + 0x6d, bytes([diff]))
        e.w32(self.npc + 4, cls)
        for d in range(3):
            e.w32(self.pcdata + 0x10 + 4 * d, self.qobj)
        data = bytearray(0x60)
        for q, w in words.items():
            data[2 * q:2 * q + 2] = struct.pack("<H", w)
        e.mu.mem_write(self.qbuf, bytes(data))
        e.mu.mem_write(self.packet, bytes([PKT]) + struct.pack("<III", kind, npc_id, 0x28))
        self.out.clear()
        r = e.call(0x54d750, self.packet, 13, ecx=self.game, edx=self.player)
        return r, list(self.out)


def gate():
    o = Oracle()
    cases = ((155, 6, "Warriv A1"), (210, 14, "Meshif A2"), (175, 6, "Warriv A2"), (264, 14, "Meshif A3"))
    for cls, q, name in cases:
        seen = {}
        for kind in (0, 4):
            for w in range(65536):
                r, out = o.run(cls, {q: w}, kind=kind)
                key = (kind, tuple(out))
                seen.setdefault(key, []).append(w)
        print(f"== {name} (class {cls}, gating word {q})")
        for (kind, out), ws in sorted(seen.items(), key=lambda kv: (kv[0][0], len(kv[1]))):
            bit0 = {w & 1 for w in ws}
            print(f"  kind {kind}: {len(ws):6d} values (bit 0 in {sorted(bit0)}) -> {list(out)}")
    # the other words never matter: Warriv with quest 6 = 1 and every other word noisy
    import random
    rng = random.Random(3)
    bad = 0
    for _ in range(2000):
        words = {q: rng.randrange(65536) for q in range(41)}
        words[6] = rng.randrange(65536)
        _, out = o.run(155, words)
        if (bool(out)) != bool(words[6] & 1):
            bad += 1
    print("Warriv, other words random: travel iff quest 6 bit 0, mismatches", bad)
    # difficulty: each difficulty has its own quest object (pcdata +0x10 + 4 * game[0x6d]); only the current one is read
    e = o.e
    bufs = [e.alloc(0x60) for _ in range(3)]
    objs = [e.alloc(16) for _ in range(3)]
    for k in range(3):
        e.mu.mem_write(objs[k], struct.pack("<I", bufs[k]))
        e.w32(o.pcdata + 0x10 + 4 * k, objs[k])
    ok = True
    for done in range(3):                      # Andariel's reward taken in difficulty `done` only
        for k in range(3):
            e.mu.mem_write(bufs[k] + 12, struct.pack("<H", 1 if k == done else 0))
        for cur in range(3):
            e.mu.mem_write(o.game + 0x6d, bytes([cur]))
            e.w32(o.npc + 4, 155)
            e.mu.mem_write(o.packet, bytes([PKT]) + struct.pack("<III", 0, 900, 0x28))
            o.out.clear()
            e.call(0x54d750, o.packet, 13, ecx=o.game, edx=o.player)
            if bool(o.out) != (cur == done):
                ok = False
    print("difficulty: Warriv travels only when the CURRENT difficulty's quest 6 has bit 0 (9 cases):", "ok" if ok else "MISMATCH")


def rng_check():
    o = Oracle()
    print("player (100,100), NPC at offset (dx,dy): travels?")
    rows = []
    for dx in (0, 49, 50, 51, 52, 200):
        for dy in (0, 50, 51):
            o.set_pos((100, 100), (100 + dx, 100 + dy))
            _, out = o.run(155, {6: 1})
            rows.append((dx, dy, bool(out)))
    for dx, dy, t in rows:
        print(f"  dx {dx:3d} dy {dy:3d}: {'travel' if t else 'refused'}")


if __name__ == "__main__":
    {"gate": gate, "range": rng_check}[sys.argv[1] if len(sys.argv) > 1 else "gate"]()
