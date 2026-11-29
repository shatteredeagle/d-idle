# Draft (local, NOT posted): "An item's class affix uses FUN_005c1940's filters" (itemgen PR 6 of 6)

> status: DROPPED 2026-11-29 (card upstreamprs): the before-count is 0 and 1.14d's tables make the filters no-ops; see [../prs/I6.md](../prs/I6.md). Kept for the record.

> status: 2026-11-29 (card upstreamsync2, TASK-1241). Draft only: no branch on upstream's base, nothing posted. Fork source: `itemgen-rare` (the G1 commits `06d932afd`, `a3cdd908f`, `e574f1b1a`; which one holds this filter not re-checked, U), ported onto upstream's rare code in `didle/integrate-20261129` (`411e9c9c5`). Independent of PRs 1..5 apart from the `igo` oracle mode. Tags: V, S, U as in the sync doc.

PR title (when unblocked): `items: an item's class affix skips the spawnable test and respects its class and groups (FUN_005c1940)`

## What changes and why

Bases with an automatic affix (class items and a few others) get one from AutoMagic in the finishing tail, for normal, superior, magic, rare, crafted and tempered items alike. upstream's rare port (#730) brought the rare column test, but the pick still asks the `spawnable` column, has no class test and ignores the groups of the affixes the item already has. game.exe's class affix calls the shared chooser with its first flag off: the spawnable column is not asked; the rare column is required on a rare, crafted or tempered item; a class-specific row only on that class's item type or none; no row of a group the item's prefixes and suffixes already carry.

The PR: three conditions in the automagic loop of `roll_item`'s tail.

## Evidence (game side)

| Claim | Evidence | Tag |
|---|---|---|
| The chooser is called with its first flag off, which skips the spawnable test | read of FUN_005c1940 and FUN_005c1560 (fork's drops.md "Rare") | V read |
| Class and group filters as in the ordinary pick | read of FUN_005c1560, FUN_005c1500 | V read |
| End to end | `drops.py igo` runs FUN_00557ab0 with its quality step on class bases | V run |

## Equality (after side)

| Cell | Items | Equal |
|---|---|---|
| rares on am1, ob1, dr1, sst at ilvl 30 and 85 (`drops.py igo <code> 6 <ilvl> 1-10000`) | 8 x 10,000 | 80,000 / 80,000 |
| rares on rin, jew, aar (no class affix; regression) | 6 x 10,000 | 60,000 / 60,000 |
| magic on amu, ob1, dr1 at ilvl 30 and 85 (`drops.py igo <code> 4 <ilvl> 1-5000`) | 6 x 5,000 | 30,000 / 30,000 |

Before (upstream main, owed, U): unknown size. Must be measured on the parent before this goes to the verifier; if it is 0 on these cells, find a base whose AutoMagic rows differ in spawnable or class, or drop the PR.

## Tests (proposed)

- a rare class item never gets an AutoMagic row of another class, nor one of a group its affixes have.

## Files touched

`components/rules/rules.cpp` (automagic loop), `tests/test_rules.cpp`, `docs/research/re/drops.md` (one line).

## Risk and limits

- Small reach; the least certain gain of the six. Last in the order for that reason.
- The loop serves every quality, so magic and normal class items change too (the rare column test still applies only to rare, crafted and tempered); the magic cells above cover them.
