# Draft (local, NOT posted): "The cube's pre= / suf= rows are the maker's preferred affixes" (itemgen PR 5 of 6)

> status: 2026-11-29 (card upstreamsync2, TASK-1241). Draft only: no branch on upstream's base, nothing posted. Fork source: `itemgen-fix3` (`4cf9f11b8`), in `didle/integrate-20261129`. After PR 4 (same chooser). Tags: V, S, U as in the sync doc.

PR title (when unblocked): `items: a forced prefix or suffix from the cube is taken past its level window (FUN_005c1560)`

## What changes and why

Eight enabled recipes name an affix (the prismatic amulet, the four resist rings, the spiked shield, the sword, the polearm). d2d parses `pre=` / `suf=` into the output and never passes them on, so the output is an ordinary random magic item of the base and the named affix almost never appears. game.exe hands the rows to the maker (creation record +0x68 / +0x74, one per slot). The affix chooser takes a forced row at once, with no weight draw, when it passes every filter except the level window (type, rare column, class, groups, frequency); a forced row that fails one of those is passed over and an ordinary row is drawn. Magic: a forced prefix makes the prefix pick a must; a suffix is forced when no prefix came, as before. Rare and crafted take a forced row per slot. upstream's own cube.md "Gaps" lists this.

The PR: a forced-rows parameter on `roll_item` / `generate_item` (next to upstream's `record_flags`; or one small request struct holding both, the maintainer's choice), filled by `cube_make` from the output, read by the chooser.

## Evidence (game side)

| Claim | Evidence | Tag |
|---|---|---|
| The transmute passes `pre=` / `suf=` at +0x68 / +0x74 | read of FUN_00565ab0 0x565fee..0x5660c0 | V read |
| Forced row skips the level window only; a refused one falls back | read of FUN_005c1560; fallback seen on row 17's shield suffix asked on a non-shield base | V read and run |

## Equality (after side)

| Cell | Items | Equal |
|---|---|---|
| row 6 amu; rows 7..10 rin; row 17 buc / kit; row 18 ssd; row 19 kri (`drops.py cube <row> ...`) | 2,000 each, 16,000 | 16,000 / 16,000 |

Before (upstream main, owed, U): the named affix rate near the ordinary weight share instead of 100 percent where the filters allow it.

## Tests (proposed)

- a forced row is taken past its level window.
- a forced row the base cannot take (an armor-only row on a ring) leaves an ordinary pick.

## Files touched

`components/rules/items/item_gen.hpp`, `components/rules/rules.cpp` (chooser, magic, rare and crafted picks), `components/rules/items/cube.cpp` (fill from the output), `tests/test_cube.cpp`, `docs/research/re/cube.md` (Gaps line removed).

## Risk and limits

- API: a new parameter on a function with many defaults; ask the maintainer whether he prefers a struct.
- A classic item takes no forced row (U whether any classic-version recipe names one; not re-read).
- A forced row skips the weight draw, so the seed sequence of forced outputs changes.
