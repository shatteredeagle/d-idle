#!/usr/bin/env python3
"""decomp51: d2d's Fallen Shaman raise reach against game.exe's, on the decomp49 E4 grid.

    tools/emu/run-on-worker.sh --ttl 1200 dp51_game_oracle.py 0          # game.exe's side; writes $D2_SCRATCH/dp51_oracle_grid.txt
    python3 -I tools/emu/dp51_d2d_raise.py GRID BIN [BIN_AFTER]          # d2d's side, offline, a second a minute

GRID: the oracle lines `aip4 dx dy game_found` (docs/research/data/decomp51-game-grid.txt: 3,844 grid cases + 4 far corpses).
BIN: a build of the scratch test `test_dp51_shaman_raise` (decomp51 section 3: a test in the fork's tests/game that runs the REAL
monster_update on real MonStats and the shaman's own dead minion at (dx, dy) subtiles; it prints 1 when the think picks the corpse).
It reads `aip4 dx dy` lines on stdin, so the game column is cut here. BIN_AFTER: the same test built with the draft patch.
Needs D2_MPQ_DIR and D2_PATCH_INSTALLER (the emulator env). Prints counts and the first differing cases; exit 1 on a mismatch of the last binary."""
import subprocess
import sys


def run(binary, cases):
    stdin = ''.join('%d %d %d\n' % c[:3] for c in cases)
    out = subprocess.run([binary], input=stdin, capture_output=True, text=True, timeout=600).stdout.split('\n')
    res = [int(x) for x in out if x in ('0', '1')]
    if len(res) != len(cases):
        sys.exit('%s: %d answers for %d cases' % (binary, len(res), len(cases)))
    return res


def main():
    if len(sys.argv) < 3:
        sys.exit(__doc__)
    cases = [tuple(int(x) for x in line.split()) for line in open(sys.argv[1]) if line.strip()]
    grid = [c for c in cases if abs(c[1]) <= 60 and abs(c[2]) <= 60]
    far = [c for c in cases if c not in grid]
    print('grid cases %d (aip4 10/24/26/40, dx and dy -60..60 step 4), far corpses %d' % (len(grid), len(far)))
    status = 0
    for name, binary in zip(('d2d before', 'd2d after'), sys.argv[2:4]):
        got = run(binary, cases)
        diff = [(c, g) for c, g in zip(cases, got) if c[3] != g]
        d2d_expr = sum(1 for c, g in zip(cases, got) if int(c[1] ** 2 + c[2] ** 2 <= c[0] ** 2) != g)
        gdiff = sum(1 for c, g in zip(cases, got) if c in grid and c[3] != g)
        print('%s (%s): game.exe vs d2d differ in %d of %d grid cases, %d of %d far corpses; d2d vs its expression dx^2 + dy^2 <= aip4^2 differ in %d of %d'
              % (name, binary, gdiff, len(grid), len(diff) - gdiff, len(far), d2d_expr, len(cases)))
        for aip4 in (10, 24, 26, 40):
            sub = [(c, g) for c, g in zip(cases, got) if c[0] == aip4 and c in grid]
            print('  aip4 %2d: game found %4d, d2d found %4d, differ %4d' % (aip4, sum(c[3] for c, _ in sub), sum(g for _, g in sub), sum(1 for c, g in sub if c[3] != g)))
        print('  first differing (aip4, dx, dy, game, d2d):', [c + (g,) for c, g in diff[:4]])
        reach = [c for c, g in zip(cases, got) if g and c[0] == 24 and c[2] == 0 and c[1] > 0]
        print('  aip4 24, dy 0: farthest dx d2d raises: %s' % (max(c[1] for c in reach) if reach else None))
        status = 1 if diff else 0
    sys.exit(status)


main()
