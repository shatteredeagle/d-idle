# Draft (local, NOT posted): "The Council's drops count every player in Act 3 by their own level, and the flail round ends only when a flail dropped"

> status: draft r2, 2026-12-11 (cards prnext3, councilverify, councilfix). LOCAL HEADER, NOT PART OF THE PR BODY: the poster copies from `PR title:` down. Branch `didle/council-rounds-pr2` on the private fork remote only (the r1 branch `didle/council-rounds-pr` is superseded), commits on upstream `953ef361b` authored under the owner's GitHub noreply identity with the trailer `Agent: Claude Code`. Independent verifier: PASS WITH CHANGES ([../../probes/council-rounds-verification-2026-12-11.md](../../probes/council-rounds-verification-2026-12-11.md)); C1-C5 applied here, re-verification of the C1 change requested. Nothing here is posted. Trace: [../../research/prnext3-council-rounds-2026-12-11.md](../../research/prnext3-council-rounds-2026-12-11.md).

PR title: `The Council's flail and cube drops count every player in Act 3 by their own level`

## What changes

When a Council leader dies, record 0x13's slot `FUN_005bbc00` recounts (until both rounds are done) who needs a Khalim's Flail and who needs a Horadric Cube. The per-player callback (`LAB_005bb7b0`, pushed at `0x5bbc5c`) asks each player in the game for the act of their own level (Act 3 is 2), the Will quest bit and the carried items. The flail round drops that many flails and is done only if one dropped; the next death's round drops the Cube count and is done.

d2d counted the players on the killer's level (`each_player`), used the killer's act for all of them, and ended the flail round at the first Council death whether or not a flail dropped (so a second death opened the Cube round even when nobody needed a flail). `act3_kill` now counts with `each_in_game` (acting as each player, with the act of their level) and `BlackenedTempleQuest::council_died` takes the counts (`count_needs`). The flail round ends only if a flail landed: `Loot::put` already answers false when there is no room, and `act3_kill` counts the true answers. The Cube drop's result is ignored, as in the game (`0x5bbd23`).

One more single-player effect, as the game does it: a lone hero who already has the Flail, the Will, or Khalim's Will done now gets no Cube from the Council (the flail round stays open at every death and the Cube round is never reached). Before, that hero got a Cube at the second death if they had none.

## Evidence

| Address | What it shows |
|---|---|
| `FUN_00543a30` | the monster-died event calls each record of the dying unit's list (+0x74) |
| `FUN_005bbc00` `0x5bbc52..0x5bbc64` | the recount runs unless both flags (+0xd, +0xe) are set: it zeroes +0x3c and +0x40 and walks the players with `FUN_005537d0` |
| `LAB_005bb7b0` `0x5bb7b0..0x5bb847` | per player: act of the player's own level is 2, record 0x13 exists, word 0x12 bit 0 clear, no `qf1`/`qf2` held (+0x3c); no `box` held (+0x40) |
| `FUN_005bbc00` `0x5bbc72..0x5bbced` | flail flag clear: code `qf1 `, `FUN_00559a30` called +0x3c times, `+0xd = 1` only if one landed (`0x5bbcc3..0x5bbcc9`) |
| `FUN_005bbc00` `0x5bbced..0x5bbd34` | else cube flag clear: `+0xe = 1`, code `box `, +0x40 drops |

Differential (V run, the worker host): 211 rows: 161 where the killer is in Travincal in one of seven states, alone with the record open or closed, or with a second player in one of seven states on level 83, 75 or 40; 47 more with the Flail in hand (the cursor branch of the carry test); 3 `noland` rows where the game's drop call answers "did not land". Three leader deaths each. The oracle runs game.exe's own code under the emulator: the record from the game's own factory (`FUN_00545d80`), the first-join path (`FUN_00546270`) and the closer (`FUN_00544410`) for the closed records, the real carry test (`FUN_00558110`) over a real inventory, the real superunique test (`FUN_005a0180`; a closed record reaches the death slot through its force byte), the record constructor `FUN_005bbeb0`, `FUN_005bb550` (Council member made), the attach `FUN_005436b0` kind 0x13 on three leaders, and `FUN_00543a30` for each death. Hand-set inputs: the players' quest words, room and level (the case inputs), and the drop's answer (landed, or not in the `noland` rows). A second, independent rebuild of the oracle gave the same 161 rows, and 1029 three-player rows match the rule the patch encodes (d2d itself was run with two players). d2d side: `World::act3_kill` for the three leaders (`kill.super` 26, 27, 29), counting the items on the ground and the two round flags after each death; in the `noland` rows the kill is off every room so no drop lands, and only the flags are compared.

| 211 rows (test_council_rounds) | mismatching deaths |
|---|---|
| parent plus the test | **353** |
| earlier revision (flail round closes whether or not a flail landed) | **9** (the `noland` rows) |
| this change (`D2_REQUIRE_DATA=1`) | **0** |
| mutant: recount only while the flail round is open | 35 (earlier run, the 161 rows) |
| mutant: players on the killer's level only | 57 (earlier run) |
| mutant: flail round ends at the first death | 204 (earlier run) |
| mutant: the killer's act for every player | 57 (earlier run) |

## How to re-check

```sh
python3 tools/pr_guard.py upstream/main HEAD
cmake --build build --target test_council_rounds
export D2_MPQ_DIR=<directory with d2data.mpq> D2_PATCH_INSTALLER=<the 1.14d patch installer> D2_REQUIRE_DATA=1
build/tests/test_council_rounds tools/emu/council_rounds.expect   # expect: rows 211, mismatches 0
```

Without the data the test prints SKIP and tested nothing; with `D2_REQUIRE_DATA=1` it fails. `tools/emu/council_rounds.expect` is the oracle's committed output; the oracle script and its emulator rig are not in this tree (they sit on `d62`/`d74` helpers of a separate research repository); the lines are one per case: `K S LEVEL OPEN D1 D2 D3` with `CODE:COPIES:FC` per death (`noland K S D1 D2 D3` for the no-landing rows).

## Limits (said plainly)

- The application targets (`apps/d2d`) were not built for this change: `apps/d2d/ui.cpp` fails to compile with GCC `-Werror=array-bounds` on the host used, a file this diff does not touch. So the app-level tests (`smoke_d2d`, `quests_act1` to `quests_act5`) did not run against the patch. The touched code is library code that `test_council_rounds` exercises through `World::act3_kill`; `test_temple_log`, `test_council_a1` and `test_council_s1` pass.
- The game's drop is a recorded call in the oracle (landed, or not in the `noland` rows); the landing itself is d2d's `Loot::put`, whose "no room" answer is what the patch counts. The `noland` rows compare the flags, not the copies (the copies are the game's asked drops).
- The record's kind and open bytes are no longer hand-set (the oracle takes them from the game's own factory, first join and closer); the players' quest words, rooms and levels are case inputs.
- Record 0x10's counter (`+0x1c += landed`, `+0x27 = 1` after the flail round) is not modelled in d2d and not touched here; what reads it is not traced.
- The last death's per-player credit runs over all players in game.exe (same shape as the Baal credit) and over the killer's level only in d2d; not part of this change.
- Placement of the dropped items is not compared.
- d2d's `World::carries` has no skip for list items whose item data `+0x45` is 1 (game.exe's `0x558194`); that byte's meaning is not traced, and this change does not touch it.
- Two real players standing on different levels were not run in the game; the case rows are the game's code with the players' levels as inputs.

## How this could be wrong (the verifier attacks first)

- The d2d test builds levels by hand (`split_levels`, `on_level`); a mismatch in how each side names "level 75" would show as a wrong row, not a hidden one, but check the act mapping (`level_act`, `0x6427f0`).
- Run the oracle from the real entry yourself (`FUN_00543a30`) and check that the three leaders really carry the record through the attach.
- Three players: d2d was run with two. `each_in_game` visits `players` and `elsewhere`, the same set as the game's player walk by reading; not run with three.

## For the poster (local, not part of the PR body)

Fork branch `didle/council-rounds-pr2` (two commits on upstream `953ef361b`: the test, then the change). Open it from the public fork's branch of the same name once the owner pushes it there; the head is `shatteredeagle:didle/council-rounds-pr2`, the base `psi29a/d2decomped` `main`.

```sh
gh pr create --repo psi29a/d2decomped --base main --head shatteredeagle:didle/council-rounds-pr2 \
  --title "The Council's flail and cube drops count every player in Act 3 by their own level" \
  --body-file <this file from "## What changes" to "## How this could be wrong", status header and this section left out>
```

Re-verification request (the first verifier is gone): re-run `cv_council.py --mode noland` and the d2d test on the new branch, and check C1 (`landed` counted in `act3_kill`, the Cube drop unchecked), C2 (no dead `Death` fields), C3 and C5 in the text above.
