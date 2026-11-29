#!/usr/bin/env python3
"""itemoracle-probe (G0a): game.exe 1.14d's own quality roll on a prepared item, one line per seed.

Builds on upstream's drops.Oracle(items=True) (the fake item unit, the stat hooks, the seeds off a game seed {seed, 666}
as FUN_00555230 takes them). For each job FUN_00557ab0 runs with its "quality too" argument 1, so the asked quality
goes through game.exe's own dispatcher (magic, rare, crafted: whichever routine game.exe picks), the finishing tail
(ethereal, sockets, automagic) included. Nothing of the roll is re-implemented here; the line only reads the item back.

    python igo_probe.py ITEMS QUALITY ILVL FIRST-LAST [diff]     e.g.  rin,amu,jew 6 30 1-100
    python igo_probe.py layout                                     item data words of one magic, rare, crafted item

QUALITY: 4 magic, 6 rare, 8 crafted (2 normal, 3 superior, 1 low). The line (the twin G0b prints the same):
  SEED CODE iILVL qASKED: seeds UNIT OWN | qMADE rare RP/RS auto A pre P1,P2,P3 suf S1,S2,S3 eth E sock N def D
  dur C/M [stat:param=value,...] -> OWN_AFTER
"""
import sys
import time

import drops

Q = {"low": 1, "normal": 2, "sup": 3, "magic": 4, "rare": 6, "crafted": 8}


class Probe(drops.Oracle):
    def __init__(self):
        super().__init__(items=True)

    def roll(self, seed, code, ilvl, quality, diff=0):
        e = self.e
        item, data, args, gs = self.item, self.data, self.args, self.seed
        for a, n in ((item, 0x200), (data, 0x200), (args, 0x100)): e.mu.mem_write(a, b"\0" * n)
        e.w32(item, 4)
        e.w32(item + 4, self.codes.index(code))
        e.w32(item + 0x14, data)
        e.w32(gs, seed)
        e.w32(gs + 4, 666)
        e.call(0x552df0, ecx=item, edx=gs)
        e.call(0x552e90, ecx=item, edx=gs)
        unit_seed, own_seed = e.r32(item + 0x20), e.r32(data + 4)
        e.call(0x62a6c0, item, 101)
        e.call(0x628220, item, ilvl)
        e.w32(args + 0xc, ilvl)
        e.w32(args + 0x30, quality)
        e.w32(args + 0xfc, item)
        self.stats, self.mods, self.sets = {}, {}, {}
        e.mu.mem_write(self.game + 0x6d, bytes([diff]))
        e.call(0x557ab0, args, 1, ecx=self.game, edx=args + 0xfc)
        st = self.stats
        props = ",".join(f"{s}:{p}={((v & 0xffffffff ^ 0x80000000) - 0x80000000) >> self.shift.get(s, 0)}"
                         for (s, p), v in sorted(self.mods.items()) if v)
        words = [e.r16(data + off) for off in (0x32, 0x34, 0x36, 0x38, 0x3a, 0x3c, 0x3e, 0x40, 0x42)]
        auto = max(words[2] - self.auto0, 0)
        return (f"{seed:08x} {code} i{ilvl} q{quality}: seeds {unit_seed:08x} {own_seed:08x} | q{e.r32(data)}"
                f" rare {words[0]}/{words[1]} auto {auto} pre {words[3]},{words[4]},{words[5]} suf {words[6]},{words[7]},{words[8]}"
                f" eth {int(bool(e.r32(data + 0x18) & 0x400000))} sock {st.get(0xc2, 0)} def {st.get(0x1f, 0)}"
                f" dur {st.get(0x48, 0)}/{st.get(0x49, 0)} [{props}] -> {e.r32(data + 4):08x}")


def main():
    if sys.argv[1] == "layout":
        p = Probe()
        for q in (4, 6, 8):
            print(p.roll(0x1234567, "rin", 40, q))
            print("  data words 0x28..0x50:", " ".join(f"{p.e.r16(p.data + o):04x}" for o in range(0x28, 0x50, 2)))
        return
    codes = sys.argv[1].split(",")
    quality = Q.get(sys.argv[2]) or int(sys.argv[2])
    ilvl = int(sys.argv[3])
    first, last = (int(v, 0) for v in sys.argv[4].split("-"))
    diff = int(sys.argv[5]) if len(sys.argv) > 5 else 0
    p = Probe()
    t0, n = time.time(), 0
    for s in range(first, last + 1):
        for code in codes:
            print(p.roll((s * 0x9E3779B1) & 0xFFFFFFFF, code, ilvl, quality, diff))
            n += 1
    print(f"# {n} items in {time.time() - t0:.1f} s", file=sys.stderr)


if __name__ == "__main__":
    main()
