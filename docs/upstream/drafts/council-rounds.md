# Draft (local, NOT posted): "The Council's drops count every player in Act 3 by their own level, and the flail round ends only when a flail dropped"

> status: draft r1, 2026-12-11 (card prnext3). Branch `didle/council-rounds-pr` on the private fork remote only, five commits on upstream `953ef361b` (test `38ebaf64f`, fix `d43fefa70`, tidy `c390c28e1`, recount `ed2382c48`, registration `1c2249909`), authored under the owner's GitHub noreply identity with the trailer `Agent: Claude Code`. Independent verifier not yet run. Nothing here is posted. Trace and the attack list: [../../research/prnext3-council-rounds-2026-12-11.md](../../research/prnext3-council-rounds-2026-12-11.md).

PR title: `The Council's flail and cube drops count every player in Act 3 by their own level`

## What changes

When a Council leader dies, record 0x13's slot `FUN_005bbc00` recounts (until both rounds are done) who needs a Khalim's Flail and who needs a Horadric Cube. The per-player callback (`LAB_005bb7b0`, pushed at `0x5bbc5c`) asks each player in the game for the act of their own level (Act 3 is 2), the Will quest bit and the carried items. The flail round drops that many flails and is done only if one dropped; the next death's round drops the Cube count and is done.

d2d counted the players on the killer's level (`each_player`), used the killer's act for all of them, and ended the flail round at the first Council death whether or not a flail dropped (so a second death opened the Cube round even when nobody needed a flail). `act3_kill` now counts with `each_in_game` (acting as each player, with the act of their level), `BlackenedTempleQuest::council_died` takes the counts (`count_needs`) and ends the flail round only when one was wanted.

## Evidence

| Address | What it shows |
|---|---|
| `FUN_00543a30` | the monster-died event calls each record of the dying unit's list (+0x74) |
| `FUN_005bbc00` `0x5bbc52..0x5bbc64` | the recount runs unless both flags (+0xd, +0xe) are set: it zeroes +0x3c and +0x40 and walks the players with `FUN_005537d0` |
| `LAB_005bb7b0` `0x5bb7b0..0x5bb847` | per player: act of the player's own level is 2, record 0x13 exists, word 0x12 bit 0 clear, no `qf1`/`qf2` held (+0x3c); no `box` held (+0x40) |
| `FUN_005bbc00` `0x5bbc72..0x5bbced` | flail flag clear: code `qf1 `, `FUN_00559a30` called +0x3c times, `+0xd = 1` only if one landed (`0x5bbcc3..0x5bbcc9`) |
| `FUN_005bbc00` `0x5bbced..0x5bbd34` | else cube flag clear: `+0xe = 1`, code `box `, +0x40 drops |

Differential (V run, the worker host): 161 rows (killer in Travincal in one of seven states, alone with the record open or closed, or with a second player in one of seven states on level 83, 75 or 40), three leader deaths each. The oracle runs game.exe's own code under the emulator: the record constructor `FUN_005bbeb0`, `FUN_005bb550` (Council member made) and the attach `FUN_005436b0` kind 0x13 on three leaders, then `FUN_00543a30` for each death; the quest words, carried items and the drop are the case inputs and recorded calls. d2d side: `World::act3_kill` for the three leaders (`kill.super` 26, 27, 29), counting the items on the ground and the two round flags after each death.

| 161 rows (483 checks) | checks that differ |
|---|---|
| parent plus the test | **241** |
| claim (tip `1c2249909`, `D2_REQUIRE_DATA=1`) | **0** |
| mutant: recount only while neither round is done | 35 |
| mutant: players on the killer's level only | 57 |
| mutant: flail round ends at the first death | 204 |

## How to re-check

```sh
python3 tools/pr_guard.py upstream/main HEAD
cmake --build build --target test_council_rounds
export D2_MPQ_DIR=<directory with d2data.mpq> D2_PATCH_INSTALLER=<the 1.14d patch installer> D2_REQUIRE_DATA=1
build/tests/test_council_rounds tools/emu/council_rounds.expect   # expect: rows 161, mismatches 0
```

Without the data the test prints SKIP and tested nothing; with `D2_REQUIRE_DATA=1` it fails. `tools/emu/council_rounds.expect` is the oracle's committed output; the oracle script and its emulator rig are not in this tree (they sit on `d62`/`d74` helpers of a separate research repository); the lines are one per case: `K S LEVEL OPEN D1 D2 D3` with `CODE:COPIES:FC` per death.

## Limits (said plainly)

- The drop is a recorded call in the oracle and always lands on both sides; the game's "no drop landed" path is not exercised.
- Record 0x10's counter (`+0x1c += landed`, `+0x27 = 1` after the flail round) is not modelled in d2d and not touched here; what reads it is not traced.
- The last death's per-player credit runs over all players in game.exe (same shape as the Baal credit) and over the killer's level only in d2d; not part of this change.
- Placement of the dropped items is not compared.
- Two real players standing on different levels were not run in the game; the case rows are the game's code with the players' levels as inputs.

## How this could be wrong (the verifier attacks first)

- The oracle's carry test and drop are hooks; if the real carry test has a rule that changes who is counted (cursor, difficulty), the rows do not show it, and d2d's `carries` has a difficulty rule for quest items (the test runs Normal).
- The record's kind id and open byte are set by hand (the factory and quest activation are not run). The open byte only gates the member countdown in the code read, but a different activation could change which rows are reachable.
- The d2d test builds levels by hand (`split_levels`, `on_level`); the oracle's players' levels are hook answers. A mismatch in how each side names "level 75" would show as a wrong row, not a hidden one, but check the act mapping (`level_act`, `0x6427f0`).
- Run the oracle from the real entry yourself (`FUN_00543a30`), not the slot alone, and check that the three leaders really carry the record through the attach (decomp74-recheck says yes; the same call is made here).
