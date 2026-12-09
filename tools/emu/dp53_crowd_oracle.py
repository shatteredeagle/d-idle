# SPDX-License-Identifier: GPL-3.0-or-later
"""decomp53 oracle (d2lod-bot): the crowd rule in game.exe: units' stamps in a room's grid and a mover's next-subtile test.

    dp53_crowd_oracle.py game N SEED CASES [--one-probe] [--clear] > game.tsv   # writes CASES (for tests/game/test_dp53_crowd) and game's answers
    dp53_cmp.py crowd CASES game.tsv d2d.tsv               # d2d.tsv = test_dp53_crowd < CASES

A scene in a fake room (collisn_point.py's: a room record, its collision record, a u16 grid; 80 x 80 subtiles at origin 1000):
random wall words (0x01 / 0x04 / 0x08 / 0x400 / 0x800 / 0x806 / 0x804 / 0x8000 / 0x200 / 0x27 on single cells), N other units stamped by
FUN_0064ea90 (room, x, y, pattern, own bits 0x100 or 0x80: the pattern's plus / 3x3 square and its 0x1000 / 0x2000 footprint), the mover
stamped the same way, then a chain of up to 3 probes: the mover asks its next subtile (a step of -3..3). Two game.exe asks, same scene:
  eda0  FUN_0064eda0 (lift the mover's stamp, FUN_0064d870 under the mask, put the stamp back or forward): the path-time test under
        path +0x50 as it is (FUN_00649970's pather asks FUN_0064d910 with it);
  ff90  FUN_0064ff90 on a path record (esi): the walker's step test, which maps mask 0x3401 to 0x3c01 first (0x650003..0x65000d, V read).
A free probe moves the mover's stamp (as the game does), a blocked one leaves it; the next probe starts from where it stands. d2d's side
(test_dp53_crowd) is Level::unit_blocked + Crowd::at on the same scene with the mover excluded; it keeps no bits, so a footprint cell that
the mover's lift cleared from another unit's stamp (the stamps are OR'd, not counted) is still there for it.
Patterns used are the real ones: pattern from SizeX (0 -> 0, 1 / 2 -> 1, 3 -> 2; npc / inTown / pet 1 -> 3, 2 -> 4), plus 5 (class 0x26).
"""
import random
import sys

try:
    import emu
except ImportError:
    emu = None

SIDE = 80
OX = OY = 1000
WORDS = (0x01, 0x04, 0x08, 0x400, 0x800, 0x806, 0x804, 0x8000, 0x200, 0x27)
SHAPES = ((0, 0), (1, 1), (1, 2), (3, 1), (3, 2), (2, 3), (4, 3), (5, 1))     # (pattern, SizeX): the real pairs
MASKS = (0x3c01, 0x3c01, 0x3401, 0x1804, 0x1c09)


def make_room(e):
    words = e.alloc(SIDE * SIDE * 2)
    coll = e.alloc(0x40)
    room = e.alloc(0x100)
    e.w32(room + 0x20, coll)
    e.w32(coll + 0x20, words)
    for base in (room + 0x4C, coll):
        e.w32(base + 0, OX); e.w32(base + 4, OY); e.w32(base + 8, SIDE); e.w32(base + 0xC, SIDE)
    return room, words


def d2d_step_mask(mask):
    return 0x3c01 if mask == 0x3401 else mask      # ai.cpp:199-200, the harness's reading of 0x650003


def footprint(pattern, x, y):
    """The cells FUN_0064ea90 gives the 0x1000 / 0x2000 footprint: the subtile (1 / 3), the plus (2 / 4); 0 and 5 none (collision.md)."""
    if pattern in (1, 3):
        return {(x, y)}
    if pattern in (2, 4):
        return {(x, y), (x - 1, y), (x + 1, y), (x, y - 1), (x, y + 1)}
    return set()


def main_game(count, seed, cases_path, probes=3, clear=False):
    rng = random.Random(seed)
    e = emu.Emu()
    room, words = make_room(e)
    mark = e.brk
    path = e.alloc(0x200)
    unit = e.alloc(0x100)
    e.w32(unit, 1)
    cases = open(cases_path, "w")
    nid = 0
    for scene in range(count):
        e.mu.mem_write(words, bytes(SIDE * SIDE * 2))
        ux, uy = rng.randint(30, 50), rng.randint(30, 50)
        mp, ms = rng.choice(SHAPES)
        mask = rng.choice(MASKS)
        via = rng.choice(("eda0", "ff90"))
        others = []
        for _ in range(rng.choice((0, 1, 1, 2, 3, 5, 8))):
            op, os_ = rng.choice(SHAPES)
            ox, oy = ux + rng.randint(-5, 5), uy + rng.randint(-5, 5)
            if (ox, oy) != (ux, uy):
                others.append((op, os_, ox, oy, rng.choice((0x100, 0x100, 0x80))))
        if clear:     # control: no other unit's footprint touches a cell the mover's own lift clears (both kinds of footprint bit)
            mine = footprint(mp, ux, uy)
            others = [o for o in others if not (footprint(o[0], o[2], o[3]) & mine)]
        walls = {}
        for _ in range(rng.choice((0, 0, 3, 10, 30))):
            c = (ux + rng.randint(-6, 6), uy + rng.randint(-6, 6))
            if c != (ux, uy):
                walls[c] = rng.choice(WORDS)
        for (x, y), word in walls.items():
            off = ((y) * SIDE + (x)) * 2
            e.mu.mem_write(words + off, word.to_bytes(2, "little"))
        for op, os_, ox, oy, bits in others:
            e.call(0x64EA90, room, OX + ox, OY + oy, op, bits)
        mbits = 0x100
        e.call(0x64EA90, room, OX + ux, OY + uy, mp, mbits)
        for probe in range(probes):
            tx, ty = ux + rng.randint(-3, 3), uy + rng.randint(-3, 3)
            if (tx, ty) == (ux, uy):
                continue
            if via == "eda0":
                got = e.call(0x64EDA0, OY + uy, OX + tx, OY + ty, mp, mbits, mask, ecx=room, edx=OX + ux) & 0xFFFF
                blocked = int(got != 0)
                dmask = mask
            else:
                e.mu.mem_write(path, bytes(0x200))
                e.w32(path + 0x34, 0x20); e.w32(path + 0x30, unit); e.w32(path + 0x1c, room)
                e.w32(path + 0x50, mask); e.w32(path + 0x4c, mbits); e.w32(path + 0x48, mp); e.w32(path + 0x44, ms)
                new = (OX + tx) | ((OY + ty) << 16)
                old = (OX + ux) | ((OY + uy) << 16)
                got = e.call(0x64FF90, new, old, regs={"esi": path}) & 0xFFFFFFFF
                blocked = int(got == 0)
                dmask = d2d_step_mask(mask)
            cases.write(f"{nid} {mp} {ms} {dmask} {ux} {uy} {tx} {ty} {len(others)} " + " ".join(f"{op} {os_} {ox} {oy}" for op, os_, ox, oy, b in others)
                        + f" {len(walls)} " + " ".join(f"{x} {y} {w}" for (x, y), w in walls.items()) + "\n")
            print(f"{nid}\t{blocked}\t{via}\t{mp}\t{mask:#x}\t{len(others)}")
            nid += 1
            if not blocked:
                ux, uy = tx, ty
    cases.close()


if __name__ == "__main__":
    flags = [a for a in sys.argv[1:] if a.startswith("--")]
    args = [a for a in sys.argv[1:] if not a.startswith("--")]
    if len(args) == 4 and args[0] == "game":
        main_game(int(args[1]), int(args[2]), args[3], probes=1 if "--one-probe" in flags else 3, clear="--clear" in flags)
    else:
        sys.exit(__doc__)
