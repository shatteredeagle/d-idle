# Room restore: the 7,500-frame life rule against d2d

> status: card inactiverestore (TASK-2092), docs only. Tags: V = read in a source text or code (not run by us), UNVERIFIED = not checked, J = judgment. Nothing here was run: no emulator, no game. The game.exe side is read from external text that carries run evidence of its own (tagged below as the authors' [C]); our own evidence is a source read of d2d.

## Answer

Deviation: **yes** (V on the d2d side, V from three external texts on the game.exe side; U against game.exe bytes, no differential run by us).

- game.exe: a monster stored when its room is freed comes back with its stored life only if `(u32)(frame_now - frame_stored) < 7500`; at 7500 or more it comes back with life = max life. No regeneration runs while stored.
- d2d: monsters are never stored per room. Each level's monster list is kept whole (`Fight::kept`) and handed back as it was; there is no frame stamp and no 7,500 test, so a damaged monster keeps its damage however long the hero is away.

## Rule on the game.exe side (V, external)

- Restore function: FUN_00542b40 (RoomInactiveUnitsRestore) per room; the life test sits at 0x00542819 in the per-monster restore. Stat 7 (max life) and stat 13 come from the record; stat 6 (life) is `rec.hp` if `(u32)(frame - rec.frame) < 7500`, else `rec.maxHp`. The test is unsigned (d2-recon `docs/specs/drlg/lifecycle.md`, constants table and section H, lines 76, 100, H2 block; the authors tag it [C], run 2026-10-17-lifecycle: 1,931 restores kept life, 104 got max life, 255 of the restored monsters had been damaged).
- D2MOO `source/D2Game/src/UNIT/SUnitInactive.cpp` (the `7500` test, `dwGameFrame - nGameFrame`) and Redivivus `SUnitInactive.cpp:797` give the same body (read in D2MOO here; Redivivus via engine-knowledge-2026-12-05.md, not reopened).
- When a room is stored: FUN_0052d240 every 12th server frame; a room with no player in it ages one per sweep and goes after more than 10 sweeps (about 132 frames); monsters go to a record by FUN_005431f0 via FUN_005433f0, only if MonStats2 `restore` is 2, or 1 and the save rule passes (lifecycle.md section F; repo doc docs/research/re/drlg.md of the fork, "Freeing", lines 1575 on). The frame stamp is the game frame at that save.
- Consequence: the clock starts when the room is freed (about 5 s after the hero left), not when the hero left the level; a monster in a room that stays up (hero within 2 rooms) is never on this path.

## Rule on the d2d side (V read of the fork checkout, head cde81fd94)

- `components/game/fight.hpp:460` `kept` maps a Level to its monster vector, "the other levels', while the player is away".
- `components/game/fight/tick.cpp:1611-1624` `Fight::enter(destination)`: moves the current monsters into `kept[mon_level]` and takes `kept[destination]` back unchanged. `take_turn` (1627) does the same for a split-level turn. No frame is read.
- The room free and return is only partly there: docs/research/re/drlg.md (fork) says d2d `sweep_idle_rooms` ages and removes rooms on the 0x52d240 schedule but "keeps live units in the level instead of storing/remaking them", and "does not yet" draw a new seed or apply the room test; unit storage (SUnitInactive.cpp) is named as the missing piece.
- Items are different: components/game/world/tick.cpp:290-295 models the item record with a fresh deadline and the 15,000-frame floor on return. So the room restore is modelled for ground items, not for monster life.
- grep of components and apps for 7500: only manaregen (rules.cpp:1443, hud_globe.hpp:37) and weather; no room-restore use (V).

## Test input (for a later differential)

Same on both sides: a monster with `max_life` M and life L < M in a room that is freed (hero 2+ rooms away for more than 132 frames), hero returns after A frames since the free.

| Case | A (frames since the store) | game.exe life on return | d2d life on return |
|---|---|---|---|
| 1 | 7,499 | L | L (matches) |
| 2 | 7,500 | M | L (deviates) |
| 3 | 40,000 (about 27 minutes) | M | L (deviates) |

Cases 2 and 3 need no emulator to state the d2d side (read above). A differential would run FUN_00542b40 under the emulator on a made-up record (frame stamp, hp, max hp) at three frames, the oracle being stat 6 afterwards, and run the d2d level change through a console `debug` verb for the d2d side (U: whether d2d can age a level that long in a lab run; its clock is `game_clock.hpp`).

## Limits and open points

- U: the d2d `restore` flag filter (MonStats2 restore 0 never saved, so such monsters are re-made fresh in game.exe) was not compared; d2d keeps them all, which is a second possible deviation.
- U: whether `Fight::enter` is the right model for a hero walking a few rooms away in the same level; there nothing is stored in d2d either (rooms removed from the lay order, units live).
- J: for a bot, the practical effect is that a damaged boss or champion seen after a long absence is at stored life in d2d and at full life in game.exe; farming and rest decisions that rely on "he heals when I leave" are right for game.exe and wrong for d2d past 7,500 frames.

## Files read

- ~/d2d-lab/priorart/diablo-2-recompilation/docs/specs/drlg/lifecycle.md (lines 54-110, section F, section H)
- ~/d2d-lab/priorart/D2MOO/source/D2Game/src/UNIT/SUnitInactive.cpp (lines 150-240)
- ~/d2d-lab/fork/src/components/game/fight.hpp (line 460), fight/tick.cpp (1608-1636), world/tick.cpp (280-300), rules/rules.cpp (1425-1450)
- ~/d2d-lab/fork/src/docs/research/re/drlg.md (1570-1625)
- docs/research/priorart/engine-knowledge-2026-12-05.md (lines 87, 129)
