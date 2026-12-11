# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp75 Q1: which NPC line sets quest 14 (Seven Tombs) bit 0, the Meshif "Sail East" gate.

Entry: FUN_0059cb20, the Seven Tombs record's said slot (record +0xcc), as the 0x31 fan-out FUN_005438e0 calls it:
ECX = record {+4 game, +9 open, +0x18 data, +0xf0}, EDX = event {+0 game, +8 NPC unit, +0xc player, +0x14 NPC class u16, +0x18 line u16}.
Native: all branches, the bit tests FUN_0065c310 and the writes FUN_0065c360 (set) / FUN_0065c3a0 (clear) on a real 96-byte quest
object. Hooked (recorded, not the claim): player data FUN_006221a0, voice/state/log helpers FUN_00544350 / 544300 / 544720 /
545200 / 545780, client update FUN_005455b0 (S->C 0x28), item take FUN_00544160, the town portal FUN_0056d130, the player walk
FUN_005537d0 (its callbacks are RECORDED, then run natively by `callbacks()` below with ECX = game, EDX = player).
    python d75_q14.py
"""
import struct
import emu

HELP = {0x544350: 2, 0x544300: 3, 0x544720: 1, 0x545200: 0, 0x545780: 1, 0x544160: 1, 0x45ae20: 1, 0x45adf0: 1, 0x5531c0: 2,
        0x538680: 0, 0x545920: 1, 0x554630: 0, 0x540510: 2, 0x620bb0: 1}


class O:
    def __init__(self):
        self.e = e = emu.Emu()
        self.game, self.rec, self.ev = e.alloc(0x400), e.alloc(0x400), e.alloc(0x40)
        self.player, self.npc, self.data = e.alloc(0x200), e.alloc(0x100), e.alloc(0x80)
        self.pcdata, self.qobj, self.qbuf = e.alloc(0x400), e.alloc(16), e.alloc(0x60)
        e.mu.mem_write(self.qobj, struct.pack("<I", self.qbuf))
        for d in range(3): e.w32(self.pcdata + 0x10 + 4 * d, self.qobj)
        e.w32(self.rec + 4, self.game); e.w32(self.rec + 0x18, self.data); stub = e.alloc(16); e.mu.mem_write(stub, b"\x31\xc0\xc3"); e.w32(self.rec + 0xf0, stub)   # a ret stub: the record's +0xf0 slot (Jerhyn 430 calls another record's)
        e.w32(self.ev, self.game); e.w32(self.ev + 8, self.npc); e.w32(self.ev + 0xc, self.player)
        e.w32(self.player + 0xc, 1)
        self.out, self.cbs = [], []
        self.portal = 1
        e.hook(0x6221a0, lambda _e: self.pcdata, 1)
        for a, n in HELP.items():
            e.hook(a, lambda _e, a=a: self.out.append(a) or 0x4000, n)
        e.hook(0x5455b0, lambda _e: self.out.append(0x5455b0) or 0, 0)
        e.hook(0x56d130, lambda _e: self.portal, 1)
        e.hook(0x5537d0, lambda _e: self.cbs.append(_e.arg(1)) or 0, 2)
        e.hook(0x61a1b0, lambda _e: self.lvl, 1)
        e.hook(0x543640, lambda _e: self.rec, 0)       # record lookup for the callbacks (same record is fine: only the data is read)
        self.lvl = 0x49

    def set(self, cls, line, word, rec_open=1, data0xf=0):
        e = self.e
        e.mu.mem_write(self.qbuf, b"\0" * 0x60)
        e.mu.mem_write(self.qbuf + 28, struct.pack("<H", word))        # word 14 at byte 28
        e.mu.mem_write(self.data, b"\0" * 0x80); e.mu.mem_write(self.data + 0xf, bytes([data0xf]))
        e.mu.mem_write(self.rec + 9, bytes([rec_open]))
        e.mu.mem_write(self.npc + 4, struct.pack("<H", cls))
        e.mu.mem_write(self.ev + 0x14, struct.pack("<H", cls)); e.mu.mem_write(self.ev + 0x18, struct.pack("<H", line))
        self.out.clear(); self.cbs.clear()

    def word(self): return self.e.r16(self.qbuf + 28)

    def say(self, cls, line, word, **kw):
        self.set(cls, line, word, **kw)
        self.e.call(0x59cb20, ecx=self.rec, edx=self.ev)
        return self.word(), tuple(self.out), tuple(self.cbs)

    def callbacks(self, word, cbs):
        """run the recorded per-player callbacks natively (ECX = game, EDX = player), at level self.lvl"""
        self.e.mu.mem_write(self.qbuf + 28, struct.pack("<H", word))
        self.out.clear()
        for cb in cbs:
            self.e.call(cb, 0, ecx=self.game, edx=self.player)
        return self.word(), tuple(self.out)


def summarize(name, trans):
    sets0 = sorted({(hex(b & 0x401f), hex(a & 0x401f)) for b, a in trans if a & 1 and not b & 1})
    print(f"{name}: bit 0 rises in {sum(1 for b, a in trans if a & 1 and not b & 1)} of {len(trans)} words; "
          f"transitions (before&0x401f -> after&0x401f), bit-0-rise only, first 4: {sets0[:4]}")


def main():
    o = O()
    mask = {0: 1, 2: 4, 3: 8, 4: 16, 5: 32, 13: 0x2000, 14: 0x4000}
    # 1. which (class, line) pairs ever change bit 0 of quest 14, over all 65536 words
    pairs = [(210, 450, "Meshif 450"), (201, 442, "Jerhyn 442"), (201, 430, "Jerhyn 430"), (251, 302, "Tyrael 302"),
             (210, 302, "Meshif 302"), (251, 450, "Tyrael 450"), (198, 450, "Greiz 450"), (155, 450, "Warriv 450")]
    for cls, line, name in pairs:
        rises = clears = changed = 0
        for w in range(65536):
            a, out, cbs = o.say(cls, line, w)
            if cbs:
                a, _ = o.callbacks(a, cbs)           # the Tyrael walk: its callbacks run natively at level 0x49 (the Lair)
            changed += a != w
            rises += bool(a & 1) and not w & 1
            clears += bool(w & 1) and not a & 1
        print(f"{name:13s}: words changed {changed:5d}, bit 0 set in {rises:5d}, bit 0 cleared in {clears:5d}")
    # 2. the exact conditions of the Meshif rule
    tr = []
    for w in range(65536):
        a, out, cbs = o.say(210, 450, w)
        tr.append((w, a))
    rule_bad = 0
    for w, a in tr:
        want = ((w & ~16 & ~0) | 1) if w & 16 else w
        # with bit 4: bit 13 may stay, bit 0 set, bit 4 cleared
        if a != want: rule_bad += 1
    print("Meshif 450: after = (bit 4 ? (w & ~0x10) | 1 : w); mismatches", rule_bad)
    a, out, _ = o.say(210, 450, 0x2010)
    print("Meshif 450, word 0x2010 (bit 4, bit 13): after", hex(a), "calls", [hex(x) for x in out], "(0x5455b0 = S->C 0x28 resend)")
    a, out, _ = o.say(210, 450, 0x0010)
    print("Meshif 450, word 0x0010 (bit 4 only): after", hex(a), "calls", [hex(x) for x in out])
    # 3. the Jerhyn chain and Tyrael: bit sequence
    a1, _, cbs = o.say(251, 302, 0x4020)     # Tyrael 302 heard in the Lair, bit 5 (Duriel died), not 13 / 3 / 4
    a1c, c = o.callbacks(a1, cbs)
    print("Tyrael 302 from 0x4020/0x0020 (portal ok, Lair, bit 5): said ->", hex(a1), "callbacks", [hex(x) for x in cbs], "-> after callbacks", hex(a1c), [hex(x) for x in c])
    a1, _, cbs = o.say(251, 302, 0x0020)
    a1c, c = o.callbacks(a1, cbs)
    print("  from 0x0020 ->", hex(a1c), "(bit 0 set?", bool(a1c & 1), "bit 3?", bool(a1c & 8), "bit 13?", bool(a1c & 0x2000), "bit 14?", bool(a1c & 0x4000), ")")
    a2, out, _ = o.say(201, 442, 0x2008)     # Jerhyn after Tyrael
    print("Jerhyn 442 from bits 13+3 (0x2008) ->", hex(a2), "(bit 0?", bool(a2 & 1), "bit 4?", bool(a2 & 16), "bit 3?", bool(a2 & 8), ")")
    a3, out, _ = o.say(210, 450, a2)
    print("Meshif 450 from", hex(a2), "->", hex(a3), "(bit 0?", bool(a3 & 1), "bit 4?", bool(a3 & 16), ")", "resend 0x28:", 0x5455b0 in out)
    # bit 0 from the Tyrael-only path never: all words, Tyrael and callbacks, show bit 0 rises = 0 (printed above)
    # 4. Sail East needs only bit 0 (hp_caravan.py, decomp67): chain Tyrael -> Jerhyn -> Meshif gives it
    print("chain 0x0020 -> Tyrael 302 -> Jerhyn 442 -> Meshif 450:", hex(a1c), "->", hex(a2) if False else hex(o.say(201, 442, a1c)[0]), "->", hex(o.say(210, 450, o.say(201, 442, a1c)[0])[0]))


if __name__ == "__main__":
    main()
