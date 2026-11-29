# Draft (local, NOT posted): "Crafted items roll as game.exe's crafted routine" (itemgen PR 4 of 6)

> status: 2026-11-29 (card upstreamsync2, TASK-1241). Draft only: no branch on upstream's base, nothing posted. Fork source: `itemgen-fix3` (`4cf9f11b8`, tests `8bfcc9e7d`), ported onto upstream's rare code in `didle/integrate-20261129` (`411e9c9c5`). Uses PR 1's oracle commit; the `igo` oracle mode goes in this PR's oracle commit if PR 1 is not merged. Tags: V, S, U as in the sync doc.

PR title (when unblocked): `items: a crafted item is FUN_005c21d0's, not a relabelled rare`

## What changes and why

The 36 crafted recipes (hit power, blood, caster, safety) make a quality 8 item. d2d makes a rare and relabels it, so a crafted item gets the rare's 3 to 6 affixes. game.exe has its own routine (quality dispatcher case 8): the two rare name rows as a rare's; a count drawn 0 to 4 and raised to a floor by item level (1 up to 30, 2 up to 50, 3 up to 70, 4 above); per pick one coin (a suffix when the prefixes are full, a prefix when the suffixes are, else odd is a suffix); a pick that repeats a row or a group already on that side is redrawn, up to a fixed number of tries, then the slot is left empty and the count spent; a pick that finds no row still takes its slot; mods slot by slot, then staff mods and the finishing tail; when no name pair fits, the item is made normal from the saved own seed. upstream's own cube.md "Gaps" lists the relabelled rare.

The PR: a quality 8 branch in `roll_item` next to the rare one, using the same affix chooser; `cube_make` asks quality 8 directly (`made_quality` already exists); classic items have no crafted (quality 8 on a classic item goes rare, as the crafted rows are expansion only).

## Evidence (game side)

| Claim | Evidence | Tag |
|---|---|---|
| Routine and its steps | read of FUN_005c21d0, called from FUN_00557450 case 8 (fork's drops.md "Crafted, forced rows, creation flags") | V read |
| Count by item level | emulator, amulets and rings 1,000 per level: ilvl 20 gives 1 / 2 / 3 / 4 affixes 400 / 190 / 206 / 204; ilvl 40 2 / 3 / 4 590 / 206 / 204; ilvl 60 3 / 4 796 / 204; ilvl 80 all 4 | V run |
| No names gives a normal item | read of FUN_00557250, FUN_005572a0 | V read |

## Equality (after side)

| Cell | Items | Equal |
|---|---|---|
| crafted asked directly: rin, amu, aar, sst at ilvl 20 / 40 / 60 / 90 (`drops.py igo <code> 8 <ilvl> 1-3000`) | 16 x 3,000 | 48,000 / 48,000 |
| all 36 crafted rows on their base at item level 20 / 40 / 60 / 90 (`drops.py cube <64..99> L <base> L 1-300`) | 144 x 300 | 43,200 / 43,200 |
| regression: rare, magic, unique / set cells (`drops.py igo`) | 140,000 + 30,000 + 45,000 | all equal |

Before (upstream main, owed, U): the count alone differs on most items (3..6 against 1..4); expected near all lines.

## Tests (proposed)

- crafted on a ring and a body armor: two rare names, counts within the ilvl floor and 4, no repeated group on a side.
- a base with no fitting name pair: comes back normal.

## Files touched

`components/rules/rules.cpp` (`roll_item` quality 8), `components/rules/items/item_gen.hpp` (comment: quality 8), `components/rules/items/cube.cpp` (ask 8 directly, no relabel), `tests/test_rules.cpp` or a new `tests/test_crafted.cpp`, `docs/research/re/drops.md` section, `docs/research/re/cube.md` (Gaps line removed). Oracle: `drops.py igo` and `drop-dump igo` with `game_affix_ids` (affix ids as game.exe keeps them).

## Risk and limits

- A distribution change players notice: low-level crafted items carry fewer affixes.
- A pick of no row next to a filled slot: game.exe's behaviour there was never seen; d2d takes the slot (U, say so).
- The forced rows of a crafted row come with PR 5.
