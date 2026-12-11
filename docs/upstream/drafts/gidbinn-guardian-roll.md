# Draft (local, NOT posted): "The Gidbinn's guardian is rolled like any boss: a champion alone, else a unique with its mods and 3 to 6 fetishes"

> status: draft r1, 2026-12-10 (card prnext2). Branch `didle/gidbinn-pack-pr` on the private fork remote only, four commits on upstream `953ef361b` (test `44dcab1b7`, oracle `6d6b26c93`, claim `ec78fcc63`, include order `c099fb929`), authored under the owner's GitHub noreply identity with the trailer `Agent: Claude Code`. Independent verification NOT done yet; nothing here is posted. Trace and the attack list: [../../research/pn2-gidbinn-guardian-2026-12-10.md](../../research/pn2-gidbinn-guardian-2026-12-10.md). This is not the Gidbinn drop-trigger draft (dropped, see the decomp78 correction); it is a different mechanism.

PR title: `The Gidbinn's guardian is rolled like any boss: a champion alone, else a unique with its mods and 3 to 6 fetishes`

## What changes

The altar's timer (`FUN_005b9a30`) calls `FUN_005b9930`, which calls `FUN_005a43e0` with class 0x197 (407) and the champion flag set. That maker makes the unit, calls `FUN_005a0760` (a champion roll of MonUMod constants row 0, else 1 + difficulty unique mods) and `FUN_005a2120` with min 3 and max 6, which asks `FUN_005a0c00` for `rand(max - min + 1) + min` fetishes (none when the leader is a champion: data flag 4). d2d's `World::act3_update` made a unique with no mods (`make_boss(..., Boss::unique, {}, ...)`) and `2 + rng % 6` fetishes. The block now goes through `rules::roll_boss` and the pack rule `objgroups.cpp` already uses for room fills, and each fetish takes the leader's mods like a room fill's. One source file, 14 added and 5 removed lines, plus the test and its oracle output.

## Evidence

| Address | What it shows |
|---|---|
| `FUN_005b9930` `0x5b9930..0x5b9943` | `push 0x197` and the flags `1, 0, 0, 1`, `call FUN_005a43e0` |
| `FUN_005a43e0` `0x5a4400..0x5a442c` | `FUN_005a09e0` (unit), `FUN_005a0760(unit, game, 1)`, `FUN_005a2120` with `ecx = eax - 3 = 3`, `eax = 6` |
| `FUN_005a0760` `0x5a07e7..0x5a0849` | the nonzero argument rolls `rand(100)` against the table value and on a hit sets flag 4 and takes one champion mod; else the unique roll |
| `FUN_005a0c00` `0x5a0c14`, `0x5a0c44..0x5a0c55` | flag 4 returns before any member is made; else `rand(max - min + 1) + min` on the unit's seed |

Counted differential (V run, the worker host; tree = upstream `953ef361b` plus the branch): `tools/emu/gidbinn_pack.py` runs game.exe's own code from `FUN_005b9930` on a real level 78 (game's DRLG, every room up and populated by the game's own room pass, the altar found as the real object unit of class 252) for 150 seeds on each difficulty and prints what the call made. `tests/game/test_gidbinn_pack.cpp` runs d2d's real altar click and quest clock on a `World` built from the real data, 100 runs per difficulty, and counts (kind, mods, pack) outcomes against the game's set:

| 300 d2d runs, 15 game outcomes | mismatches |
|---|---|
| parent plus the test | **315** (all 300 d2d runs: no mods and a pack of 2 to 7, an outcome game.exe never makes; plus the 15 game outcomes (champion, four pack sizes, per difficulty) d2d never made) |
| claim (tip `c099fb929`) | **0** |

## How to re-check

The test needs the game data. Without `D2_MPQ_DIR` and `D2_PATCH_INSTALLER` it prints `SKIP` and exits 0, which tested nothing; with `D2_REQUIRE_DATA=1` the same case fails.

```sh
python3 tools/pr_guard.py upstream/main HEAD
cmake --build build --target test_gidbinn_pack
export D2_MPQ_DIR=<directory with d2data.mpq> D2_PATCH_INSTALLER=<the 1.14d patch installer> D2_REQUIRE_DATA=1
build/tests/test_gidbinn_pack tools/emu/gidbinn_pack.expect 100   # expect: mismatches 0
```

`tools/emu/gidbinn_pack.expect` is the oracle's committed output (450 lines). To regenerate it (needs game.exe and the emulator image, see `tools/emu`):

```sh
for d in 0 1 2; do python3 tools/emu/gidbinn_pack.py 1 150 $d; done > /tmp/game.txt
python3 tools/emu/gidbinn_pack_expect.py /tmp/game.txt > /tmp/expect.txt
```

## Limits (said plainly)

- The comparison is of outcome SETS, not seed by seed: the two sides draw from different streams, and d2d's quest path never rolled mods, so the draws cannot line up. A reviewer who wants a per-seed proof must mirror the game seed and the unit maker's draws first.
- The altar click and the timer's player-in-room test are not part of this PR's differential (the hero is put on the altar's cell; `operate` is called directly).
- The oracle brings every room of level 78 up before the call; a real click has only the rooms near the player up.
- The game's champion rate over the 450 consecutive seeds is 26 percent against a table value of 20; consecutive seeds are correlated and the rate is not claimed.
- Fetish stats under the leader's mods are not compared; the mod inits run through `make_boss` as for a room fill's minions.
- Live game: not verified. Two players: not run.

## How this could be wrong (the verifier attacks first)

1. Hand-set state in the d2d test: the hero's position is assigned, the altar index is found by `operate_fn`, both rngs are seeded by the test. The reviewer should drive a real click (`cmd::Interact`) with the hero walking in.
2. The oracle's entry: it calls `FUN_005b9930` itself with the room of the altar's spot; run the call from `FUN_005b9a30`'s call site with a real used altar and a player in the room and check the same outcome set. The record data it passes is a zeroed block (`5b9930` only writes it).
3. The level for the oracle: all rooms up and populated. With fewer rooms up, placement can fail and the pack can be smaller than rolled (not seen in 330 unique runs).
4. d2d's `own` seed: it takes the leader's seed after the look and the life roll (`own.next()`), as `objgroups.cpp made()` does; whether game.exe's unit seed has also been through a MonProp roll or a MonEquip walk before `FUN_005a0760` for fetish11 is unverified (the set test cannot show it).
5. Champion mod ids: kinds 36 and 37 appear in the oracle; the d2d champion mod is not compared id by id.
