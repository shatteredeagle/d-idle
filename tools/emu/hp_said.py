# SPDX-License-Identifier: GPL-3.0-or-later
"""Act hop: what hearing Warriv's caravan line does to quest 6 in game.exe (card decomp67).

Entry: the quest record's talk handler FUN_00595c60(rec, event) as the 0x31 fan-out FUN_005438e0 calls it
(event: game +0, player unit +0xc, NPC class u16 +0x14, string u16 +0x18). Native: the branch tests, the bit
tests FUN_0065c310 and the writes FUN_0065c360 / FUN_0065c3a0 on a real 96-byte quest object. Hooked (recorded,
not the claim): the player data FUN_006221a0 (gives the quest object), the voice/event helpers FUN_00545780,
FUN_00544300, FUN_00544350, FUN_00544720, FUN_00545200 and the client update FUN_005455b0 (S->C 0x28 type 6).

    python hp_said.py        # Warriv (155) string 183, then other strings and classes, quest 6 word 0..65535
"""
import struct

import emu

CALLS = (0x545780, 0x544300, 0x544350, 0x544720, 0x545200)


class Oracle:
    def __init__(self):
        self.e = e = emu.Emu()
        self.game, self.rec, self.ev, self.player = (e.alloc(0x2000), e.alloc(0x400), e.alloc(0x40), e.alloc(0x200))
        self.pcdata, self.qobj, self.qbuf, self.data = e.alloc(0x400), e.alloc(16), e.alloc(0x60), e.alloc(0x400)
        e.mu.mem_write(self.qobj, struct.pack("<I", self.qbuf))
        e.w32(self.rec + 0x18, self.data); e.w32(self.rec + 4, self.game)
        e.w32(self.ev, self.game); e.w32(self.ev + 0xc, self.player); e.w32(self.player + 0xc, 1)
        e.w32(self.pcdata + 0x10, self.qobj)
        self.out = []
        e.hook(0x6221a0, lambda _e: self.pcdata, 1)
        for a, n in ((0x545780, 1), (0x544300, 3), (0x544350, 2), (0x544720, 1), (0x545200, 0)):
            e.hook(a, lambda _e, a=a: self.out.append(a) or 0, n)
        e.hook(0x5455b0, lambda _e: self.out.append(0x5455b0) or 0, 0)

    def run(self, cls, string, word):
        e = self.e
        e.mu.mem_write(self.qbuf, b"\0" * 0x60)
        e.mu.mem_write(self.qbuf + 12, struct.pack("<H", word))
        e.mu.mem_write(self.ev + 0x14, struct.pack("<H", cls))
        e.mu.mem_write(self.ev + 0x18, struct.pack("<H", string))
        self.out.clear()
        e.call(0x595c60, ecx=self.rec, edx=self.ev)
        return e.r16(self.qbuf + 12), tuple(self.out)


def main():
    o = Oracle()
    res = {}
    for cls, string in ((155, 183), (155, 177), (155, 171), (148, 183), (150, 183)):
        for w in range(65536):
            after, calls = o.run(cls, string, w)
            res.setdefault((cls, string, after != w, calls), []).append((w, after))
    for (cls, string, changed, calls), l in sorted(res.items()):
        ex = l[0]
        trans = {(w & 0x2003, a & 0x2003) for w, a in l}
        print(f"class {cls} string {string}: changed={changed} calls={[hex(c) for c in calls]} n={len(l)}"
              f" e.g. {ex[0]:#06x}->{ex[1]:#06x}; (bits 13,1,0) transitions {sorted((hex(a), hex(b)) for a, b in trans)[:8]}")
    # rule check: Warriv/183 acts iff bit 1 set; bit 13 only adds the voice/record calls; result clears bit 1, sets bit 0
    bad = 0
    for w in range(65536):
        after, calls = o.run(155, 183, w)
        want = ((w & ~2) | 1) if w & 2 else w
        if after != want or (0x5455b0 in calls) != bool(w & 2):
            bad += 1
    print("Warriv string 183: after = (bit1 ? (w & ~2) | 1 : w), 0x28 resend iff bit 1; mismatches", bad)


if __name__ == "__main__":
    main()
