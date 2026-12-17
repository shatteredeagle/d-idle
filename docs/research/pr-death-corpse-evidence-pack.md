# PR candidate evidence pack: death penalty, the corpse's experience (fid/death-corpse-exp-r2)

> status: current, 2026-12-17 (card mbrun, TASK-74962). Sources: the body [../upstream/bodies/death-corpse-exp-body.md](../upstream/bodies/death-corpse-exp-body.md), [dc36-lane-b.md](dc36-lane-b.md) section 7 (the first runs, base of 2026-11-16), the pack inventory `docs/upstream/pack-inventory-2026-12-17.md` (branch agent/packinv2). Nothing pushed to GitHub, posted or commented. Numbers marked V run were produced by this card in the emulator on the worker host (game.exe 1.14d real code against d2d), no live game. The fork branches are on the private remote only.

PROOF: incomplete

Reason: gates 1, 2 and 3 now hold on a current base (V run below), but gate 4 is open (presubmit has only a FAIL that main has too; no whole ctest on this branch: section 8), there is no independent verifier report on r2 (gate 5), and the held-back decision stands: the effect is at most one point of the corpse's experience, and the body itself says to hold it for a PR that also fixes the 75 percent step (section 7).

## 1. The claim (one sentence)

When a death's experience share reaches the level's start, game.exe tells the corpse `experience - start` (and leaves the player at `start + 1`); d2d told it `experience - (start + 1)`, one point less (`FUN_005359f0` `0x535a3b..0x535a95`, called through `FUN_00535ab0` from `FUN_00580ec0`).

## 2. What exists

| | |
|---|---|
| Fork branch | `fid/death-corpse-exp-r2` on the private remote, tip `11d2bdc82`, three commits on upstream main `d4533c915` (2026-12-17): `85ea57c85` the oracle (`tools/emu/death_penalty.py`, `tests/game/test_death_penalty.cpp`, a README row) `9e10b1df6` the claim (one line in `World::death_penalty`, `components/game/world/travel.cpp`, plus one pin in the test), and `11d2bdc82`, made after the first proof, no behaviour change: the test variable `o` renamed `outcome` (a presubmit short-names finding). The proof below ran on `9e10b1df6` and was rerun on `11d2bdc82` with the same numbers |
| Differences from r1 (`fid/death-corpse-exp-r1`, untouched, base 2026-11-16) | the rebase of the README row (merged by hand), and one added line in the oracle commit: `#include <level.hpp>` in `test_death_penalty.cpp`, because the test no longer compiled on current main (the type `Level` is incomplete through the other headers). The claim hunk applied with no conflict. I force-updated the branch once on the private remote after adding that include (it was my own new branch, pushed minutes before) |
| Upstream state | not posted; held on purpose (inventory row 2) |

## 3. Proof (V run, this card)

Commands, run in `tools/emu` of the branch with the emulator environment loaded (`PYTHONPATH` on the branch's `tools/emu` and the emulator's); the d2d side is `build/tests/test_death_penalty` built from the branch (Release, `ninja test_death_penalty`):

```sh
set -o pipefail
python death_penalty.py gen 120000 SEED > cases.tsv                 # SEED 1 and 7
python death_penalty.py game cases.tsv > game.tsv                   # game.exe's FUN_00535ab0, 120,000 lines
build/tests/test_death_penalty --death-penalty cases.tsv | grep -E '^c[0-9]+( -?[0-9]+){6}$' > d2d.tsv
diff game.tsv d2d.tsv | grep -c '^<'                                # rows that differ
build/tests/test_death_penalty                                      # the pins
```

| Tree | Seed 1: rows differing of 120,000 | Seed 7: rows differing of 120,000 | Pins |
|---|---|---|---|
| claim (r2 tip `11d2bdc82`, same on `9e10b1df6`) | **0** | **0** | `OK: a death takes the purse's toll and the experience share`, rc 0 |
| parent (oracle commit `85ea57c85` alone, built apart) | **31,792** | **31,750** | same line, rc 0 (the parent has no new pin) |

Both game.tsv files have 120,000 lines and both d2d outputs 120,000 rows. The numbers equal the first run on the old base (31,792 and 31,750, dc36 section 7), so neither the case generator nor the rule moved under it. The compared fields are the id, gold, bank, experience, the experience told to the corpse, gold lost and the pile (the body); only the experience told to the corpse differs on the parent.

### 3.1 Mutants of the claim line (V run; the line in `travel.cpp` rebuilt per mutant, same compare)

| Mutant (one change to `actor->exp_lost = ...`) | Rows differing seed 1 / seed 7 | Pins |
|---|---|---|
| d1 the parent rule (`stat - experience`) | 31,792 / 31,750 | abort |
| d2 always the loss (the condition dropped) | 31,838 / 31,776 | abort |
| d3 `> low` becomes `>= low` | 0 / 0 | pass: **equivalent** (at equality both branches give the same number) |
| d4 `stat - low - 1` in the other branch | 31,792 / 31,750 | abort |
| d5 `stat - low + 1` in the other branch | 39,649 / 39,482 | abort |
| control, claim restored and rebuilt | 0 / 0 | rc 0 |

So four of five mutants are caught by both the compare and the pin; d3 is equivalent and not counted. The mutants were my own list of one-line changes, not an independent verifier's (gate 5 stays open).

## 4. Chain links

| # | Link | Tag |
|---|---|---|
| L1 | `FUN_005359f0`: told `experience - low` when the share reaches the level's start, else the loss | V read (body) and V run (game.exe's real `FUN_00535ab0`, 120,000 x 2 cases) |
| L2 | d2d's `World::death_penalty` gives the same after the claim | V run (0 of 120,000, both seeds, on current main) |
| L3 | the effect: at most one point of the corpse's experience, only in a 5 or 10 percent band after a level start (Nightmare, Hell); the corpse returns 75 percent of it | body Limits (S); the grid over-samples that band |
| L4 | the second step, `FUN_0057f700` `0x57f81c..0x57f86c`: `(told / 100) x 75` above 1,048,576 points, d2d `told x 75 / 100` | V read only, **U**, not in this change; a different deviation (dc36 D2) |
| L5 | game types other than single player (stash overflow, a killing player) | not modelled by d2d, not touched (dc36 D5) |

## 5. Gates (docs/process/upstream-pr-standard.md section 7) and what is missing

1 differential: pass on a current base (3). 2 addresses: the two addresses are read and the function is run; L4 is outside the claim: pass for the claim. 3 statistics: none used: pass. 4 their tests: pr_guard 0/0, the one ctest target passes, `presubmit --quick` has one FAIL that is the same on main (section 8); the whole ctest was run once on the monster-block branch only (its result is in that pack, 13.4): **open**. 5 independent verifier on r2: **none**. 6 limits: in the body. 7 their rules: commits made on the noreply identity with `Agent: Claude Code` (V read of the commit trailers is not repeated here: U for the exact text). 8 spacing: one slot.

## 6. Bot finding

None for the bot: the experience told to the corpse is a one-point effect inside `World::death_penalty`; the bot reads its own experience and the corpse's 75 percent return only through the game. No `internal/` file models it (U: not grepped for this pack beyond the bot's death handling named in dc36 section 6).

## 7. Recommendation

**Hold, as before.** The claim is true on current main and one line. The body says to bundle it with a PR that also fixes the 75 percent step (L4, V read only): that needs its own differential (clvl 60 and up, experience above 1,048,576) before anything is asked. Decision for the owner: bundle (needs the L4 differential first) or post alone (tiny effect, a cheap first PR with a clean proof).

## 8. Checks of the branch (V run)

Run by card mbrun, 2026-12-17, on the worker host through the process wrapper at nice 19, one job at a time; base `upstream/main` = `d4533c915`. First run on `9e10b1df6`: `presubmit: 3 FAIL` (variable `o` too short, reported twice by two checks, and the gcc error below); the commit `11d2bdc82` renamed it; the table is the run on the tip `11d2bdc82`.

| Check | Command | Result |
|---|---|---|
| pr_guard | `python3 tools/pr_guard.py upstream/main fid/death-corpse-exp-r2` | `pr_guard: 0 FAIL, 0 WARN against upstream/main` |
| presubmit --quick | `python3 tools/presubmit.py --quick --base upstream/main -C <checkout>` | `presubmit: 1 FAIL, 2 WARN`: the FAIL is the gcc error in `tests/test_d2s.cpp:425` |
| ctest, one target | `ctest -R '^test_death_penalty$' --output-on-failure` | `100% tests passed out of 1` |
| whole ctest | not run on this branch | U (run once on the monster-block branch, same base: 950 tests, 20 not passing, none of this claim; see its pack, 13.4) |

The gcc FAIL is **the same FAIL on main** (V run): `test_d2s.cpp:425:28 error: memset offset [0, 3] is out of the bounds [0, 0] [-Werror=array-bounds=]` compiles the same way on a clean checkout of upstream `d4533c915` with the presubmit's GCC flags; this branch does not touch the file; not fixed. The WARNs: the test reads game data (data-gating: 1.14d only; the oracle is for the 1.14d tables, as the body says) and the `--quick` build skip.

## 9. What is still missing for `PROOF: complete`

`PROOF: incomplete` stays. Each with its command:

1. The whole ctest on this branch and on a clean main, to show the failures are the baseline: `ninja -j6 -k 0 && ctest -j4` in each build directory (U; the monster-block pack 13.4 lists the 20 failures seen there).
2. Det state hashes (nothing else moved on main since the old base): the det harness of `docs/d2d-determinism.md`, r2 against main, same seeds (U: not run).
3. An independent verifier report on r2 (Opus, own harness): the mutants of 3.1 with the verifier's own list, commit hygiene (gate 5).
4. The decision on bundling with the 75 percent step, and its differential if bundled: `FUN_0057f700` called under the emulator for experience 1,048,577 and up, against `told x 75 / 100` (U).

## Shared-file lines for the merger
Generated from the task card at merge.
