# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp53 oracle (d2lod-bot): a monster's walk on a REAL level grid, in game.exe, for the fixed pairs
tools/emu/dp53_harness/test_dp53_path.cpp wrote with d2d's answer.

    dp53_path_oracle.py game DUMP > game.tsv     # DUMP = test_dp53_path SEEDS PAIRS DUMP
    dp53_cmp.py path DUMP game.tsv               # the comparison

What runs for real (game.exe 1.14d under the emulator, upstream tools/emu/emu.py on PYTHONPATH, D2_MPQ_DIR set):
FUN_00648cf0 (path type 0xd, then 0xf: its PATHTYPEFLAGS), FUN_00649970 (the path request: the 100-subtile limit,
the blocked-end test, the pather 0x6eb6d8[type], FUN_00649ef0/FUN_0064fe40 dropping the leading points), FUN_006498a0
(the end: a spot's SP1, or a target unit's own subtile), FUN_00679c80 (toward), FUN_0067c2d0 (wall), FUN_00650840
(a walker's frame, until it ends) and FUN_006488c0 / FUN_00648900 (the path words).
Hooked (the oracle's inputs, not claims): FUN_00463740 answers a room record of the dump's level (FUN_006483a0's town test reads its level id: 2 and 9 are no town), FUN_0064d910 and FUN_0064ff90 answer from the dump's blocked bits (the bits d2d's
own Level::unit_blocked gives for the same unit shape: that the grid itself equals game.exe's is the drlg differential's claim, not
this one's), FUN_00649560 / FUN_00649400 (stamps: none, no crowd here), FUN_00620510 (size: the
mover's shape size, a target unit 2), FUN_006503f0 (the chase check: go on).
Read, not run: FUN_005a6290's retry order (toward 0xd, then 0xf when no point: collision.md "A monster's walk"; only for types
2 / 7 / 9 / 0xd, table at 0x5a6368) is done here by hand: a request with type 0xd, and with type 0xf when it came back empty.
The walk's frame count ignores re-paths (the chase check is hooked to "go on", as in d2d's harness).
"""
import sys

try:
    import emu
except ImportError:
    emu = None

BASE = 1 << 14          # the dump's subtiles are level-local (0 at the map edge); game.exe's are absolute (a 0 coordinate reads as 'unset'), so every coordinate is shifted by BASE
SIZES = {0: 1, 1: 3, 2: 1}
PATTERN = {0: 1, 1: 2, 2: 1}
MASK = {0: 0x3c01, 1: 0x3c01, 2: 0x1804}


class Rig:
    def __init__(self):
        self.e = e = emu.Emu()
        self.g = None
        self.size = 1
        self.outside = 0
        e.hook(0x64d910, self._wall5, 5)
        e.hook(0x64ff90, self._wall_frame, 2)
        e.hook(0x463740, lambda cur: self.fake_room, 1)
        self.fake_room = 1
        e.hook(0x649560, lambda cur: 0, 2)
        e.hook(0x649400, lambda cur: 0, 1)
        e.hook(0x620510, lambda cur: self.size if cur.r32(cur.arg(0)) == 1 else 2, 1)
        e.hook(0x6503f0, lambda cur: 1, 0)
        self.mark = e.brk

    def blocked(self, x, y):
        w, h, raw = self.g
        x, y = x - BASE, y - BASE
        if not (0 <= x < w and 0 <= y < h):
            self.outside += 1
            return True
        i = y * w + x
        return bool((raw[i >> 3] >> (7 - (i & 7))) & 1)

    def _wall5(self, cur):
        return int(self.blocked(cur.arg(1) & 0xffff, cur.arg(2) & 0xffff))

    def _wall_frame(self, cur):
        v = cur.arg(0)
        return 0 if self.blocked(v & 0xffff, v >> 16) else 1

    def run(self, shape, sx, sy, tx, ty, to_unit, steps, vel, level_id):
        e = self.e
        sx, sy, tx, ty = sx + BASE, sy + BASE, tx + BASE, ty + BASE
        e.brk = self.mark
        self.size = SIZES[shape]
        # FUN_006483a0 (a non-town monster may not path in a town: FUN_00649970 at 0x649ae5) reads room +0x10 -> +0x58 -> +0x1d0, the level id
        # through FUN_006426a0; the oracle gives it a room of the dump's level (2 Blood Moor, 9 Cave Level 1: not town levels)
        lvd, lv, rm = e.alloc(0x200), e.alloc(0x100), e.alloc(0x100)
        e.w32(lvd + 0x1d0, level_id); e.w32(lv + 0x58, lvd); e.w32(rm + 0x10, lv)
        self.fake_room = rm
        unit, p = e.alloc(0x100), e.alloc(0x200)
        e.w32(unit, 1); e.w32(unit + 0x2c, p)
        room = e.alloc(0x100)
        e.w32(room + 0x4c, 0); e.w32(room + 0x50, 0); e.w32(room + 0x54, 0x10000); e.w32(room + 0x58, 0x10000)
        e.w32(p + 0x30, unit); e.w32(p + 0x1c, room)
        e.w32(p + 0x50, MASK[shape]); e.w32(p + 0x48, PATTERN[shape]); e.w32(p + 0x44, self.size)
        e.w32(p + 0, (sx << 16) | 0x8000); e.w32(p + 4, (sy << 16) | 0x8000)
        e.w32(p + 0x7c, vel)
        target = 0
        if to_unit:
            target, tpath = e.alloc(0x100), e.alloc(0x200)
            e.w32(target, 0); e.w32(target + 0x2c, tpath)
            e.w32(tpath, (tx << 16) | 0x8000); e.w32(tpath + 4, (ty << 16) | 0x8000)
            e.w32(p + 0x58, target); e.w32(p + 0x5c, 0)
        self.outside = 0
        n = 0
        used = 0xd
        for ptype in (0xd, 0xf):
            used = ptype
            e.w32(p + 0x28, 0)
            e.mu.mem_write(p + 0x91, bytes((steps,)))
            e.call(0x648cf0, p, ptype)
            if not to_unit:
                e.w32(p + 0x10, (ty << 16) | tx)
            n = e.call(0x649970, p, unit, 0, limit=4000000) & 0xffffffff
            cnt = e.r32(p + 0x28)
            if cnt:
                break
        pts = [((e.r32(p + 0x9c + 4 * i) & 0xffff) - BASE, (e.r32(p + 0x9c + 4 * i) >> 16) - BASE) for i in range(e.r32(p + 0x28))]
        frames = 0
        if pts:
            for k in range(600):
                if not e.call(0x650840, unit, 0x400, limit=4000000) & 1:
                    break
                frames += 1
        return used, pts, frames


def parse(path):
    grids, cases = {}, []
    for line in open(path):
        f = line.split()
        if not f:
            continue
        if f[0] == "G":
            w, h = int(f[4]), int(f[5])
            raw = bytes.fromhex(f[6] + ("0" if len(f[6]) % 2 else ""))
            grids[(f[1], f[2], f[3])] = (w, h, raw)
        elif f[0] == "D":
            cases.append(f)
    return grids, cases


def game(dump):
    grids, cases = parse(dump)
    rig = Rig()
    for f in cases:
        seed, level, shape, pid = f[1:5]
        sx, sy, tx, ty, to_unit, steps, vel = (int(v) for v in f[5:12])
        rig.g = grids[(seed, level, shape)]
        try:
            used, pts, frames = rig.run(int(shape), sx, sy, tx, ty, to_unit, steps, vel, int(level))
        except Exception as error:      # a fault of the rig (reported, never silently dropped)
            print("\t".join([seed, level, shape, pid, "FAULT", "0", "", "0", "0"]))
            print(f"fault {seed} {level} {shape} {pid}: {error}"[:200], file=sys.stderr)
            rig = Rig()
            continue
        print("\t".join([seed, level, shape, pid, str(used), str(len(pts)), " ".join(f"{a},{b}" for a, b in pts), str(frames), str(rig.outside)]))


if __name__ == "__main__":
    if len(sys.argv) == 3 and sys.argv[1] == "game":
        game(sys.argv[2])
    else:
        sys.exit(__doc__)
