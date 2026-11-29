# Draft (local, NOT posted): "A cube output's mods land on the item" (itemgen PR 2 of 6)

> status: 2026-11-29 (card upstreamsync2, TASK-1241). Draft only: no branch on upstream's base, nothing posted. Fork source: `itemgen-cubemods` (`03f0839c4`), seed split corrected in `itemgen-upgrade` (`66e35dbea`), ethereal per mod in `itemgen-fix3` (`bf7f64c4f`); all in `didle/integrate-20261129`. Needs PR 1's oracle commit. Tags: V, S, U as in the sync doc.

PR title (when unblocked): `cube: output mods go on the item, chance on its unit seed, values on its own (FUN_00660240)`

## What changes and why

A cube output can carry up to five mods, each with a chance. In game.exe they are applied to the item itself, so a property that needs the item works: `sock` opens sockets within its range and the base's cap, `ac%` lifts an armor's defence first as on any item. d2d applies them to a loose property list with no item, so `sock` does nothing: **the socket recipes give no sockets**. Two seed details also differ: game.exe draws each mod's chance (rand 100) on the item's unit seed and the values on its own seed; d2d draws both on the own seed, and for `useitem` / `mod` outputs on a seed fixed at 0, so a ranged mod always lands on the same value. Last, after each mod game.exe re-applies the ethereal multiplier on an ethereal item, so an ethereal armor through a socket recipe gains another half of its defence.

The PR: builds the item target (`ModItem`, which upstream already uses for affixes) and passes it to `apply_mod`; draws the chance on the unit stream and the values on the own stream; for a copied input (`useitem`, `mod`) the streams come from the copy (PR 3 makes the copy's seeds game.exe's; until then the copy's own seed is drawn off the game seed); after each mod, an ethereal armor's defence x1.5.

## Evidence (game side)

| Claim | Evidence | Tag |
|---|---|---|
| Mods go through the item's property applier with the item | read of FUN_00660240 | V read |
| Chance on the unit seed, values on the own seed | read of FUN_00565ab0 at 0x566204 and FUN_0065e9e0 | V read |
| Ethereal multiplier re-applied per mod | read: FUN_00660240 calls FUN_0065e4d0; run: 264 of 5,000 ethereal inputs differed until the fork did the same | V read and run |
| `sock` needs the item (Properties func 14) | table read, fork source read | V read |

## Equality (after side)

| Cell | Rows, bases | Items | Equal |
|---|---|---|---|
| socket, `useitem` | 123 aar / qui, 124 axe / lsd, 125 cap / skp, 126 buc / kit; input ilvl 20 and 50 | 8 x 5,000 | 40,000 / 40,000 |
| socket, `usetype,mag` | 15, 16, 147 on axe and lsd | 3 x 5,000 | 15,000 / 15,000 |

Command: `drops.py cube <row> 40 <base> <ilvl> 1-5000` against `drop-dump cube` on the worker host (docs/research/itemgen-oracle.md section 6). Line fields compared: code, quality, ilvl, affixes, ethereal, sockets, defence, durability, mods, own / unit / game seed lows after.

Before (upstream main, owed, U): every socket-row output with 0 sockets (V source read, U by run).

## Tests (proposed)

- a socket output: count inside the mod's range, capped by the base; the same input and game seed give the same count, different ones spread.
- the safety crafted `ac%`: an armor's defence lifted first.
- an ethereal input through a socket recipe: defence x1.5 again.

## Files touched

`components/rules/items/cube.cpp`, `components/rules/items/cube.hpp` (comment; `seeds` on `CubeMade` for the twin), `tests/test_cube.cpp`, `docs/research/re/cube.md` (Gaps line for the seed).

## Risk and limits

- Seed draws of every output with a chanced mod move from the own to the unit stream.
- An ethereal weapon's base damage should get the same x1.5 per mod; d2d keeps a new weapon's base damage only until it is loaded (upstream `f9e2cfbaa`), so this PR does not apply it (limit, say so in the body; or add it if the maintainer wants).
- Socket recipes on items that already have sockets keep game.exe's refusal (unchanged).
