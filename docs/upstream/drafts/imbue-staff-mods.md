# Draft (local, NOT posted): "Charsi's imbue rolls a class item's staff mods with the item level as the percent add"

> status: draft r1, 2026-12-11 (card prnext5). Branch `didle/imbue-diff` on the private fork remote only, two commits on upstream `db6d9cb32` (test and oracle `fd30f89a5`, fix `35c6cbe61`), authored under the owner's GitHub noreply identity with the trailer `Agent: Claude Code`. Independent verification not run. Nothing here is posted. Trace: [../../research/prnext5-imbue-2026-12-11.md](../../research/prnext5-imbue-2026-12-11.md).

PR title: `Charsi's imbue rolls a class item's staff mods with the item level as the percent add`

## What changes

`FUN_00579d60` (the C->S 0x38 handler, kind 0, Charsi) sets bit `0x20` of the item-creation record's `+0x80` (`0x57a047`), next to the ethereal bit it already sets (4 keeps ethereal, 2 forbids it). `FUN_005c1260` (the finish of every rare, magic, low and superior item) reads that bit (`0x5c12af`) and gives `FUN_005c0f90` the record's item level as the percent add instead of 0. There the count roll is `rand(100) + add` (above 90 three, above 70 two, above 30 one, else none only when the add is 0: `0x5c0ffa`) and each skill's level roll `rand(100) + add / 2` (3 from 90, 2 from 60). d2d's `staff_mods` always used an add of 0, so an imbued wand, orb, staff, scepter, katar, class helm or pelt had fewer and lower class skills than game.exe's. The change: a creation flag `kStaffPercent = 0x20`, the count and level rolls take `ilvl` and `ilvl / 2` when it is set, and `imbue_item` passes it. Drops, the cube and gambles do not set it and are unchanged (version 0 items take `FUN_005c0d70`, which ignores the flag).

## Evidence

Differential (V run, the worker host): `tools/emu/imbue_oracle.py` runs game.exe's `FUN_00579d60` from its first instruction under the emulator, with the record copy (`FUN_00558270`), the level and ethereal reads, `FUN_00558d90` and `FUN_00557ab0` (the whole item maker with its quality step) real, and the unit lookups, inventory, quest write and reply packet hooked. `drop-dump imbue` prints d2d's `rules::imbue_item` for the same seed, base, character level and ethereal flag with real tables. 1050 imbues of the 107 class bases:

| tree | jobs | differ |
|---|---|---|
| upstream `db6d9cb32` plus the oracle and the test | 1050 | **816** (653 only in the item_singleskill mods; the rest move on from the extra rolls) |
| plus the fix | 1050 | **0** |
| fix, 960 imbues of mixed non-class bases and two jewellery bases (refused alike) | 960 | 0 |
| `FUN_0062c590` against `imbuable`, every base x quality x classic / expansion | 11,862 | 0 |
| upstream's own oracles after the fix: `drops.py igo` (rare, ilvl 60, class and jewellery bases), `drops.py` drops | 2,800 and 3,000 | 0 and 0 |

`tests/test_drops.cpp` gains the shape of the difference without game data: on a wand of ilvl 60, 181 of 600 plain rares roll no staff mod, 0 of 600 imbues do, and the imbues have 2.5 times the class skills. It fails on the parent. `test_classic_items` and `test_cube` stay green.

## How to re-check

```sh
cmake --build build --target test_drops test_classic_items test_cube drop-dump
build/tests/test_drops                       # the wand assertions fail on the parent of the fix
# the oracle needs game.exe and the emulator image (tools/emu): from tools/emu
D2_BUILD=<build dir> python3 imbue_oracle.py diff 1-1050 class      # expect: 1050 jobs, 0 mismatches
```

## Limits (said plainly)

- The unit maker `FUN_00555230` is hooked (the cube oracle's hook: a fresh item off the game seed); the flag is read after it, in `FUN_005c1260`, which is real. The old item is made by game.exe's own maker (normal quality, no sockets), not by a record.
- Low and superior old items, personalized items, two players and a classic game are not rows. Live game: not verified.
- Other creators of the `0x20` bit: none found among the 19 `FUN_00558d90` call sites (a scan, `tools/emu/pn5_scan.py`); callers that load a flag word from a table are not excluded.

## How this could be wrong (the verifier attacks first)

1. The hooked unit maker: if the real `FUN_00555230` reads the record's `+0x80` (it was not seen to), the item could differ before `FUN_005c1260`.
2. The old item in the oracle carries no sockets and the game's own base state; a record copied from a real inventory item (identified, with an ethereal flag, a magic find stat) is not a row. `FUN_00558270` copies only fields the maker overwrites (the dump in section 3 of the trace).
3. Whether `FUN_00628280` (item data `+0x45 = 0xff`, hooked) is read by the maker.
4. The count of 816 includes lines that differ only because the extra rolls shift later draws; the class-skill difference is the cause in all of them (653 purely, the rest follow).
