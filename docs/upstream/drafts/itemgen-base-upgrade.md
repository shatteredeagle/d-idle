# Draft (local, NOT posted): "A cube base upgrade remakes the item on its new base" (itemgen PR 3 of 6)

> status: 2026-11-29 (card upstreamsync2, TASK-1241). Draft only: no branch on upstream's base, nothing posted. Fork source: trace `itemgen-trace` (`6c09f378f`), change `itemgen-upgrade` (`66e35dbea`, `583ce9909`), oracle path in `didle/integrate-20261129` (`1475e4828`: `IN>TIER` jobs through FUN_00565ab0). Stacks on PR 2. Tags: V, S, U as in the sync doc.

PR title (when unblocked): `cube: useitem,mod,exc / eli upgrades the base and redraws its defence and durability (FUN_0055a2a0, FUN_00557ab0)`

## What changes and why

The upgrade recipes (a unique or rare normal item to its exceptional base, exceptional to elite) copy the input and change its class. In d2d the `useitem` + `mod` output copies the input and keeps its code, so the recipe consumes the gems and returns the same item (V source read). game.exe copies the item by a save and reload, sets the tier's base, then runs the item maker without its quality step: the item keeps quality, affixes, unique / set id, item level, sockets and their contents, all mods and the ethereal flag; it gets a new defence drawn in the new base's range, the new base's max durability with the current one drawn as half plus a random half, and a stack's quantity redrawn; the ethereal defence bonus and halved durability are lost (they are written only at creation). The copy's unit seed restarts from the item's fingerprint, and those redraws (then the output mods' chance rolls of PR 2) draw from it in that order; the copy and each socketed item take two game-seed draws.

The PR: sets the code from the matched tier base; makes the copy's seeds as above; redraws armor durability then defence, a weapon's stack then durability, from the new base.

## Evidence (game side)

| Claim | Evidence | Tag |
|---|---|---|
| Copy by save and reload, class changed, maker without the quality step | read of FUN_0055a2a0, FUN_00557ab0 (fork's cube.md "Base upgrade (mod): what is kept") | V read |
| Kept / redrawn / lost lists above | read; defence and durability also by run | V read, V run |
| Unit seed restarts from the fingerprint; order defence / durability / mod chances | read of FUN_00650e40 on the copy | V read |
| End to end through the transmute | the cube oracle with the tier's class in the match array (`IN>TIER`) | V run |

## Equality (after side)

| Cell | Bases | Items | Equal |
|---|---|---|---|
| rows 129..132, input ilvl 30 | cap>xap, buc>xuc, xap>uap, ltp>xtp, hax>9ha, 9wa>7wa, brs>xrs | 7 x 200 | 1,400 / 1,400 |

Command: `drops.py cube <129..132> 40 <IN>TIER> 30 1-200` against `drop-dump cube` (docs/probes/fork-integration-2026-11-29.md). Fields: defence, durability, mods, seeds.

Before (upstream main, owed, U): every line differs in code (the item keeps its base).

## Tests (proposed)

- an upgrade: the code is the tier's; defence in the new base's range, max durability the new base's; the same input redraws the same; an ethereal input keeps the flag without the x1.5.

## Files touched

`components/rules/items/cube.cpp`, `components/rules/items/cube.hpp` (comment), `tests/test_cube.cpp`, `docs/research/re/cube.md` (Gaps: "mod's new base doesn't recompute its stats" removed).

## Risk and limits

- Block chance, attack speed and a weapon's base damage are not stored on d2d's item, so they follow the code as before (limit).
- Nothing re-checks the new base's socket cap (game.exe does not either, V read).
- The transmute's sound is not part of this.
