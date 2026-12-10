# SPDX-License-Identifier: GPL-3.0-or-later
"""Act hop, client side: which rows does game.exe put in Warriv's and Meshif's menu (card decomp67).

Real code run natively, in the order of the real caller (S->C 0x28 handler FUN_004b6dd0, then the menu
open FUN_004b66b0):
  1. FUN_0065c4d0 copies the packet's 96 quest bytes into the client's quest object (DAT_007c0d43),
  2. FUN_004b2250 resets the dynamic rows of the NPC menu table (0x726c48),
  3. FUN_004b19a0(table 0x7253e0, count DAT_007253dc, npc class, quest object) patches the rows whose
     quest bit matches (Warriv 0x9b: quest 6 bit 0 -> FUN_004b65f0, Meshif 0xd2: quest 14 bit 0 -> FUN_004b6620).
Not hooked: the bit test FUN_0065c310 / FUN_00410b30, the table, the patch functions.
Only the quest object is built by hand (FUN_0065c430 allocates through the game's pool).

    python hp_menu.py            # all 65536 values of quest 6 and quest 14, other words 0 and noise
Output: the rule found, and `mismatch 0` when the travel row (count 3) appears iff bit 0 of the gating word.
FUN_004b2250 resets count to 2 but leaves string[1]/handler[1] of the patched row in place (harmless: count 2 draws only
entry 0); `patched records` shows the row the patch writes (string 0xd36 / 0xd38, handler 0x4b5140 / 0x4b51a0).
"""
import random
import struct
import sys

import emu

TABLE, COUNT, QOBJ = 0x7253e0, 0x7253dc, 0x7c0d43
WARRIV, MESHIF = 0x726c48 + 39 * 13, 0x726c48 + 39 * 15      # hcIdx 155, 210 records (count at +4, string[1] at +0xa, handler[1] at +0x16)


class Oracle:
    def __init__(self):
        self.e = e = emu.Emu()
        self.obj, self.buf, self.src = e.alloc(16), e.alloc(0x60), e.alloc(0x60)
        e.mu.mem_write(self.obj, struct.pack("<I", self.buf))
        e.w32(QOBJ, self.obj)

    def rec(self, base):
        e = self.e
        return (e.r32(base + 4), e.r16(base + 0xa), e.r32(base + 0x16))

    def run(self, words, npc):
        e = self.e
        data = bytearray(0x60)
        for q, w in words.items():
            data[2 * q:2 * q + 2] = struct.pack("<H", w)
        e.mu.mem_write(self.src, bytes(data))
        e.call(0x65c4d0, self.obj, self.src, 0x60, 0)           # the 0x28 handler's copy (FUN_004b6dd0)
        e.call(0x4b2250)                                         # and its menu reset
        e.call(0x4b19a0, npc, e.r32(QOBJ), ecx=TABLE, regs={"eax": e.r32(COUNT)})   # the menu open
        return self.rec(WARRIV), self.rec(MESHIF)


def main():
    o = Oracle()
    base_w, base_m = o.run({}, 155)
    print("default rows (count incl Cancel, string[1], handler[1]): warriv", base_w, "meshif", base_m)
    rng = random.Random(7)
    bad, east_rows = 0, {}
    for gate_q, npc, idx in ((6, 155, 0), (14, 210, 1)):
        yes = 0
        for w in range(65536):
            noise = {q: rng.randrange(65536) for q in range(41) if q != gate_q} if w % 7 == 0 else {}
            noise2 = dict(noise)
            noise2.pop(14 if gate_q == 6 else 6, None)
            res = o.run({gate_q: w, **noise}, npc)[idx]
            want = bool(w & 1)
            patched = res[0] == 3          # the menu builder draws count - 1 rows plus Cancel; the reset leaves string[1]/handler[1] stale at count 2
            if patched != want:
                bad += 1
            if patched:
                yes += 1
                east_rows[(gate_q, res)] = east_rows.get((gate_q, res), 0) + 1
        print(f"quest {gate_q} npc {npc}: patched in {yes} of 65536 values (those with bit 0 set: 32768)")
    print("patched records:", east_rows)
    print("mismatch", bad)


if __name__ == "__main__":
    main()
