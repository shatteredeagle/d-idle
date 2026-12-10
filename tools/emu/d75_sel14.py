# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp75 Q1: which lines Meshif / Jerhyn / Tyrael offer as GREETINGS (menu-open lines) for the Seven Tombs record.

Entry: FUN_0059c3c0, the record's block selector (slot +0xa0), ECX = record {+4 game, +9 open, +0xc state, +0x18 data, +0xdc table
0x73b288, +0xe0 word index 14}, EDX = event {+0 game, +8 NPC unit (+4 class), +0xc player, +0x14 listener}.  Native: the branch tests
and the bit tests on a real quest object.  Hooked: FUN_006221a0, and FUN_00543790(class, block) which reads the speech table: recorded
as (class, block) and mapped to lines with the table rows dumped from the image (12-byte rows, count at +0xc0 of each 0xc4 block).
    python d75_sel14.py
"""
import itertools, struct
import emu

TABLE = 0x73b288


class O:
    def __init__(self):
        self.e = e = emu.Emu()
        self.game, self.rec, self.ev = e.alloc(0x400), e.alloc(0x400), e.alloc(0x40)
        self.player, self.npc, self.data = e.alloc(0x200), e.alloc(0x100), e.alloc(0x80)
        self.pcdata, self.qobj, self.qbuf = e.alloc(0x400), e.alloc(16), e.alloc(0x60)
        e.mu.mem_write(self.qobj, struct.pack("<I", self.qbuf))
        for d in range(3): e.w32(self.pcdata + 0x10 + 4 * d, self.qobj)
        e.w32(self.rec + 4, self.game); e.w32(self.rec + 0x18, self.data); e.w32(self.rec + 0xdc, TABLE); e.w32(self.rec + 0xe0, 14)
        e.w32(self.ev, self.game); e.w32(self.ev + 8, self.npc); e.w32(self.ev + 0xc, self.player); e.w32(self.ev + 0x14, 1)
        self.out = []
        e.hook(0x6221a0, lambda _e: self.pcdata, 1)
        e.hook(0x543790, lambda _e: self.out.append((_e.arg(0), _e.arg(1))) or 0, 2)

    def lines(self, cls, blk):
        e = self.e
        base = TABLE + blk * 0xc4
        return [(e.r16(base + 12 * i + 4), e.r32(base + 12 * i + 8)) for i in range(e.r32(base + 0xc0)) if e.r32(base + 12 * i) == cls]

    def run(self, cls, word, state, tyr=0, openf=1):
        e = self.e
        e.mu.mem_write(self.qbuf, b"\0" * 0x60); e.mu.mem_write(self.qbuf + 28, struct.pack("<H", word))
        e.mu.mem_write(self.rec + 9, bytes([openf])); e.mu.mem_write(self.rec + 0xc, bytes([state]))
        e.mu.mem_write(self.data, b"\0" * 0x80); e.w32(self.data + 0x18, tyr)
        e.w32(self.npc + 4, cls); self.out.clear()
        e.call(0x59c3c0, ecx=self.rec, edx=self.ev)
        return tuple(self.out)


def main():
    o = O()
    bits = (0, 3, 4, 13)
    for cls, name in ((210, "Meshif"), (201, "Jerhyn"), (251, "Tyrael")):
        print("==", name)
        seen = {}
        for combo in range(1 << len(bits)):
            w = sum(1 << b for i, b in enumerate(bits) if combo >> i & 1)
            for st in range(8):
                r = o.run(cls, w, st, tyr=2 if cls == 251 else 0)
                if not any(c == cls for c, _ in r): continue
                key = tuple((c, b, tuple(o.lines(c, b))) for c, b in r if c == cls)
                seen.setdefault(key, []).append((w, st))
        for key, ws in seen.items():
            bw = sorted({tuple(b for b in bits if w >> b & 1) for w, _ in ws})
            sts = sorted({s for _, s in ws})
            print("  offers", [(hex(c), "block", b, "lines(msg,flag)", l) for c, b, l in key], "| states", sts, "| word bit sets", bw[:6], "..." if len(bw) > 6 else "")
        if not seen: print("  no greeting/line in any case")


if __name__ == "__main__":
    main()
