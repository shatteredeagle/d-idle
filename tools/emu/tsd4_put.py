"""tsd4: cs2_put.py's `put` switch table with REAL state lengths only (covstates2-trace Q4, D): Taunt 137 and Howl 130 put
with length 0 (no auralencalc), every other skill with a length >= 43 frames. Mode A (mix): all 17 skills. Mode B (focus):
only 137 / 130, so every sequence reaches the D4 cell.
  tools/emu/run-on-worker.sh --ttl 1800 tsd4_put.py mix N SEED     |    ... tsd4_put.py focus N SEED
Game side = game.exe's FUN_0056e970 under the emulator (as cs2_put.py game); model rows = cs2_put.Model variants (d2d's put
rule as read, transcribed floor `max(length, 25)` of strike.cpp:2109); the d2d-real binary of cs2_run.sh is NOT used (it no
longer builds: Monster::cry was removed upstream)."""
import random, sys
import cs2_put as c

REAL0 = {137, 130}


def make_cases(n, seed, focus):
    rng = random.Random(seed)
    ids = sorted(REAL0) if focus else [s[0] for s in c.SKILLS]
    for _ in range(n):
        seq, prev = [], None
        for _ in range(rng.choice((1, 2, 2, 3, 3, 4))):
            if prev and rng.random() < 0.35:
                sid = prev[0]
                lvl = rng.choice((prev[1], prev[1], max(prev[1] - rng.randint(1, 5), 1), prev[1] + rng.randint(1, 5)))
            else:
                sid, lvl = rng.choice(ids), rng.randint(1, 30)
            ln = 0 if sid in REAL0 else rng.choice((rng.randint(43, 2000), rng.randint(43, 400), 43, 175, 200))
            seq.append((sid, lvl, ln)); prev = (sid, lvl)
        yield seq


mode, n, seed = sys.argv[1], int(sys.argv[2]), int(sys.argv[3])
c.make_cases = lambda n_, s_: make_cases(n_, s_, mode == "focus")
c.run_put(n, seed)
