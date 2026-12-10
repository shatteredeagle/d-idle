# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp73 A4-2 (the Act V log tab): game.exe's client function FUN_0049c760 (EAX = the act index asked for; it clamps it
into global 0x7bf086) run from its entry with the real bit reader FUN_0065c310 / FUN_00410b30 over a real quest bit array
(0x7c0d43 -> struct -> bits).  Prints which quest words/bits move the result.
    python3 d73_tab.py
"""
import itertools, os, sys
EMU = os.environ.get("D2_UP_EMU", os.path.expanduser("~/d2d-lab/emu/upstream/tools/emu"))
sys.path.insert(0, EMU); os.chdir(EMU)
import drlg

def main():
    e = drlg.boot()
    bits = e.alloc(0x100); st = e.alloc(0x10); e.w32(st, bits)
    e.w32(0x7c0d43, st); e.w32(0x7224e4, 5)
    FN = {"waypoint-panel FUN_0049c760 -> [0x7bf086]": (0x49c760, 0x7bf086, (7, 15, 23, 28)),
          "quest-log FUN_004a2220 -> [0x7c0255]": (0x4a2220, 0x7c0255, (7, 15, 23, 26))}
    which = sys.argv[1] if len(sys.argv) > 1 else "0"
    name, (fn, out, key) = list(FN.items())[int(which)]
    print("# " + name)
    def run(words, act):
        e.mu.mem_write(bits, bytes(0x100))
        for w, v in words.items(): e.mu.mem_write(bits + 2 * w, v.to_bytes(2, "little"))
        e.w32(out, 99)
        e.call(fn, regs={"eax": act})
        return e.s32(out)
    # every act-done word (7, 15, 23, 28) bit 0 combination, every asked act 0..5
    table = {}
    for combo in itertools.product((0, 1), repeat=4):
        words = dict(zip(key, combo))
        table[combo] = [run(words, a) for a in range(6)]
        print(f"w7={combo[0]} w15={combo[1]} w23={combo[2]} w{key[3]}={combo[3]} -> asked 0..5 gives {table[combo]}")
    # what else moves it: every other word 0..47 set to 0xffff with the four act-done words all bit0 clear, and with word 28 = 1
    base_off = {7: 1, 15: 1, 23: 1}
    for name, base in ((f"w7,15,23 set, w{key[3]} clear", {7: 1, 15: 1, 23: 1}), ("all four set", dict.fromkeys(key, 1))):
        ref = [run(base, a) for a in range(6)]
        movers = []
        for w in range(48):
            if w in key: continue
            if [run({**base, w: 0xffff}, a) for a in range(6)] != ref: movers.append(w)
        print(f"{name}: baseline {ref}; other words (any bit) that change it: {movers or 'none'}")
    # the bits of word 28 and of 26 and 27 one at a time, with w7,15,23 set
    for w in (26, 27, 28):
        if w == key[3] and False: pass
        res = {}
        for b in range(16):
            r = [run({7: 1, 15: 1, 23: 1, w: 1 << b}, a) for a in range(6)]
            res[b] = r[4]
        print(f"word {w}, one bit at a time (w7,15,23 bit0 set): result for asked act 4 = {res}")

main()
