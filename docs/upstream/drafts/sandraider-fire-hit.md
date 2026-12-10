# Draft (local, NOT posted): "Fire Hit rolls with A1's rating until a roll of the swing has hit"

> status: r2 2026-12-10 (card decomp61c). Replaces the one-line r1 of decomp61 (A1 on every roll), which decomp61b showed wrong for Sand Raiders 6 to 10. r3 2026-12-10 (card decomp61e): after the second verification (decomp61d, VERIFIED WITH CHANGES) the clang-tidy names, comments, world-tick test and open items are fixed. Fork branch `didle/sandraider-firehit-pr` `0bedda797` (private remote), one commit on upstream main `c4a656da1`. Nothing is posted or pushed upstream; waits for the owner.

Posted 2026-12-10: https://github.com/psi29a/d2decomped/pull/1034 (head shatteredeagle/d2decomped sandraider-firehit-pr, re-authored with the owner noreply identity).

PR title (when cleared): `Fire Hit's to-hit: A1's rating first, S1's after a hit in the swing`

## What changes

`FUN_005cae40` (Fire Hit's start function, `srvstfunc` 42) rolls `FUN_0057ec10` at `0x5caed3` and only on a hit puts the S1 overlay on (`FUN_005a4f50(unit, 8)`, `0x5caf08`). The roll reads the unit's attack rating (stat 0x13) as it is at that moment: A1's on the first roll of a swing. d2d's `s1_strike` used the S1TH column's rating for every roll (Sand Raider 1 Normal: 305 against 213). The flurry rows (Sand Raiders 6 to 10, `seq_sandraiderflurry`, three event rows) run the start function again at each event with the overlay of an earlier hit still on, so roll 2 and 3 use S1's rating once any earlier roll of the swing has hit (Nightmare Sand Raider 7: 1107 then 1845). Rows 1 to 5 (`seq_firehit`) have one event row: A1's rating only.

The change: `Monster::fire_hit_landed` (cleared where `seq_done` / `seq_once` are, set when a Fire Hit strike hits), and `s1_strike` takes it: A1's `to_hit` for a `kFireHit` skill while it is clear, `to_hit_s1` otherwise; Jab (overlay first, `FUN_005db2d0` `0x5db358` then the roll `0x5db36c`) keeps S1's. `tests/game/test_s1_strike.cpp` now sets `srvstfunc` and asserts A1 on the first roll, S1 after a landed hit, A1 only for one-event rows, S1 for Jab; the new `tests/game/test_fire_hit_swing.cpp` covers the flag's plumbing (below).

## Claims

| Claim | Evidence |
|---|---|
| the first roll uses A1, later rolls S1 after a hit | game.exe's own code under the emulator: `FUN_005dead0` from the think's entry, the rating read at `0x57dba2` inside `FUN_0057d9b0`, the hit bit of the roll scripted at `0x5caed8` so every history is reached: 150 swings (rows 1 to 10, three difficulties, all patterns), every roll follows the rule; life losses at the event rows match the pattern |
| a blocked roll does not set the hit bit | the same run with the target's block chance forced: 150 rolls passed the to-hit roll, all took the block branch of `FUN_0057dfb0`, all returned bit 0 clear, the next rating stayed A1's; `FUN_0057ec10` clears bit 0 at `0x57ed16` and `0x57ed21` |
| a second reader agrees | a separate reader (rating read at `FUN_0057ec10`'s entry, hit forced at `0x57ecd2`, natural blocks): 390 applied rolls over rows 1 to 10 and three difficulties, 0 violations |
| d2d now matches | differential over the 390 applied rolls: unfixed line 240 differ, one-line "A1 always" 150 differ, this change 0; `test_s1_strike` aborts on both, passes on the change; `test_monster_ai`, `test_think_looks`, `test_game_missiles` pass |

## Checked, not open

- Every dodge, avoid and block result of `FUN_0057dfb0` / `FUN_0057dd60` clears bit 0 of `FUN_0057ec10` (`0x57ed16`), and every one of them reaches `monster_blow` as `hit = false` in d2d, so a blocked or dodged roll never sets the flag (read in both; the block case also run with a natural block chance, no hook).
- The flag's plumbing in `ai.cpp` (cleared in `ThinkCtx::use` / `charge_swing`, set after `monster_blow`): `tests/game/test_fire_hit_swing.cpp` runs real Sand Raider 7 data through the think, `use()` and `monster_update` and asserts the flag rises only with a landed Fire Hit blow and falls only at the next cast (skips without `D2_MPQ_DIR` / `D2_PATCH_INSTALLER`, like `test_think_looks`).
- The game rolls at the swing's start and d2d at the event: not part of this change.
