# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp75 Q2: when does Tyrael's menu play line 20000 (the line whose hearing makes the Harrogath portal)?

Entry: FUN_005b4790, the Terror's End record's block selector (record slot +0xa0, called when an NPC menu opens, like Warriv's
greeting): ECX = record {+4 game, +9 open, +0xc state, +0xe0 word index 0x1a}, EDX = event {+0 game, +8 NPC unit (+4 class),
+0xc player, +0x14 listener}. Native: the branch tests and the bit tests FUN_0065c310 on a real 96-byte quest object.
Hooked (recorded, not the claim): player data FUN_006221a0, the block sender FUN_00543790(class, block) which reads the speech
table at 0x73dbb8 (the table rows are dumped from the image: block 4 = {0x16f: 20000 greeting, 0xf6: 20001}, block 5 = flag 2 copies).
    python d75_block.py
"""
import itertools, random, struct
import emu

BITS = (0, 6, 7, 8, 9, 13)


class O:
    def __init__(self):
        self.e = e = emu.Emu()
        self.game, self.rec, self.ev = e.alloc(0x400), e.alloc(0x400), e.alloc(0x40)
        self.player, self.npc = e.alloc(0x200), e.alloc(0x100)
        self.pcdata, self.qobj, self.qbuf = e.alloc(0x400), e.alloc(16), e.alloc(0x60)
        e.mu.mem_write(self.qobj, struct.pack("<I", self.qbuf))
        for d in range(3): e.w32(self.pcdata + 0x10 + 4 * d, self.qobj)
        e.w32(self.rec + 4, self.game); e.w32(self.rec + 0xe0, 0x1a)
        e.w32(self.ev, self.game); e.w32(self.ev + 8, self.npc); e.w32(self.ev + 0xc, self.player); e.w32(self.ev + 0x14, 1)
        self.out = []
        e.hook(0x6221a0, lambda _e: self.pcdata, 1)
        e.hook(0x543790, lambda _e: self.out.append((_e.arg(0), _e.arg(1))) or 0, 2)

    def run(self, exp, cls, word, state, openf, diff=0):
        e = self.e
        e.mu.mem_write(self.game + 0x70, struct.pack("<I", exp)); e.mu.mem_write(self.game + 0x6d, bytes([diff]))
        e.w32(self.npc + 4, cls)
        e.mu.mem_write(self.rec + 9, bytes([openf])); e.mu.mem_write(self.rec + 0xc, bytes([state]))
        e.mu.mem_write(self.qbuf, b"\0" * 0x60)
        e.mu.mem_write(self.qbuf + 0x34, struct.pack("<H", word))        # word 26 at byte 52
        self.out.clear()
        e.call(0x5b4790, ecx=self.rec, edx=self.ev)
        return tuple(self.out)


def main():
    o = O()
    seen = {}
    for exp, cls in itertools.product((0, 1), (0x16f, 0xf6, 0x200)):
        for combo in range(1 << len(BITS)):
            w = sum(1 << b for i, b in enumerate(BITS) if combo >> i & 1)
            for state in (0, 1, 2, 4):
                for openf in (0, 1):
                    r = o.run(exp, cls, w, state, openf)
                    seen.setdefault((exp, cls, w, r), []).append((state, openf))
    for exp in (1, 0):
        print("== expansion", exp, "class 0x16f (Tyrael): bits of word 26 -> (class, block) sent  [state/open vary: shown if it matters]")
        rows = {}
        for (e_, cls, w, r), so in seen.items():
            if e_ == exp and cls == 0x16f:
                rows.setdefault(w, {})[r] = len(so)
        for w in sorted(rows):
            bits = [b for b in BITS if w >> b & 1]
            print("  bits %-16s -> %s" % (bits, {tuple((hex(c), b) for c, b in r): n for r, n in rows[w].items()}))
    # blocks 4 and 5 contain class 0x16f message 20000 (greeting) / 20000 (plain): dump from the image rows
    for blk in (4, 5):
        base = 0x73dbb8 + blk * 0xc4
        print("table block %d:" % blk, [(hex(o.e.r32(base + 12 * i)), o.e.r16(base + 12 * i + 4), o.e.r32(base + 12 * i + 8)) for i in range(o.e.r32(base + 0xc0))])
    # random full words, LoD: rule bit0 & !bit9 -> block 4 for Tyrael
    rng = random.Random(5); bad = 0
    for _ in range(4000):
        w = rng.randrange(65536); st = rng.randrange(7)
        r = o.run(1, 0x16f, w, st, 1)
        b0, b9, b8 = w & 1, w >> 9 & 1, w >> 8 & 1
        if b0 and not b9:
            ok = (0x16f, 4) in r
        else:
            ok = (0x16f, 4) not in r or not b0
        if (0x16f, 4) in r and not (b0 and not b9): ok = False
        bad += not ok
    print("random LoD words: Tyrael block 4 (line 20000 greeting) iff word 26 bit 0 set and bit 9 clear; mismatches", bad)


if __name__ == "__main__":
    main()
