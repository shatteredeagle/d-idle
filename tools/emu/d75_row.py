# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp75 Q2: Tyrael's menu row and the server's answer, game.exe's own code from the real entries.

 A. client: S->C 0x28 copy (FUN_0065c4d0), menu reset (FUN_004b2250), menu open row patch FUN_004b19a0 over the real table
    0x7253e0 for NPC class 0x16f (Tyrael, record 0x726c48 + 39 * 21): is the "Travel to Harrogath" row (string 0x58d2, handler
    0x4b5200) present, as a function of quest word 26 / 28 and the expansion flag [0x7a04f4]?
 B. server: C->S 0x38 {kind 0, npc id, arg 0x6d} through the real dispatcher FUN_0054d750 for class 0x16f: does it travel,
    as a function of words 26 / 28 and game+0x70 (expansion)?
    python d75_row.py
"""
import struct, sys
import emu
import hp_caravan

TABLE, COUNT, QOBJ, EXPFLAG = 0x7253e0, 0x7253dc, 0x7c0d43, 0x7a04f4
TYR = 0x726c48 + 39 * 21


def client():
    e = emu.Emu()
    obj, buf, src = e.alloc(16), e.alloc(0x60), e.alloc(0x60)
    e.mu.mem_write(obj, struct.pack("<I", buf)); e.w32(QOBJ, obj)
    def run(words, exp):
        data = bytearray(0x60)
        for q, w in words.items(): data[2 * q:2 * q + 2] = struct.pack("<H", w)
        e.mu.mem_write(src, bytes(data)); e.w32(EXPFLAG, exp)
        e.call(0x65c4d0, obj, src, 0x60, 0); e.call(0x4b2250)
        e.call(0x4b19a0, 0x16f, e.r32(QOBJ), ecx=TABLE, regs={"eax": e.r32(COUNT)})
        return e.r32(TYR + 4), e.r16(TYR + 0xa), e.r32(TYR + 0x16)
    res = {}
    bad = 0
    for exp in (0, 1):
        for w in range(65536):
            for q in (28, 26):
                r = run({q: w}, exp)
                key = (q, exp, r[0] == 3)
                res.setdefault(key, []).append(w)
                if q == 28 and (r[0] == 3) != bool(exp and (w & 1)): bad += 1
                if q == 26 and r[0] == 3: bad += 1
    for k, v in sorted(res.items()):
        print("client word %d exp %d row=%s: %d values; bit0 in %s" % (k[0], k[1], k[2], len(v), sorted({x & 1 for x in v})))
    print("row patch record when present:", [hex(x) for x in run({28: 1}, 1)], "(count, string, handler)")
    print("client rule: row iff expansion and word 28 bit 0; word 26 never; mismatches", bad)


def server():
    o = hp_caravan.Oracle()
    e = o.e
    out = {}
    for exp in (0, 1):
        e.mu.mem_write(o.game + 0x70, struct.pack("<I", exp))
        for q in (26, 28):
            for kind in (0,):
                for w in range(65536):
                    r, ev = o.run(0x16f, {q: w}, kind=kind)
                    out.setdefault((exp, q, kind, tuple(ev)), []).append(w)
    for k, v in sorted(out.items()):
        print("server exp %d word %d kind %d: %6d values (bit0 in %s) -> %s" % (k[0], k[1], k[2], len(v), sorted({x & 1 for x in v}), list(k[3])))


if __name__ == "__main__":
    {"client": client, "server": server}[sys.argv[1]]()
