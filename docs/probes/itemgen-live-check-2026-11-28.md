# G6: live cube transmutes in a d2d of itemgen-fix3 against game.exe's cube

> status: current (card itemgen-g6, TASK-1197, 2026-11-28). Gap list and proof plan: `docs/research/d2d-item-generator-gaps-2026-11-28.md` sections 3.2 and 4 (G6); emulator oracle and the bit-exact runs: `docs/research/itemgen-oracle.md` section 6.

Tags: **V** checked here (says how), **S** another doc says so, **U** unverified.

## Verdict

For the recipe classes checked (the 8 forced recipes, the four `useitem` socket rows, the caster crafted class, the rare and the magic reroll), a real d2d process built from fork branch `itemgen-fix3` (commit `3f26aaede`, private remote) makes cube outputs whose distribution matches game.exe's cube: 219 live transmutes, 0 recipe misses, 0 output categories that game.exe's cube never made, forced rows 58 of 58, and no test rejected after Holm correction (family-wise alpha 0.01). **V** for the d2d side (live, headless d2d on the worker host); the game.exe side is game.exe's own FUN_00565ab0 in the emulator (V per `itemgen-oracle.md`), not a Wine game.exe instance.

What this adds to the bit-exact emulator runs: the real game loop's path (`cmd transmute` -> `World::transmute` -> `cube_recipe` -> `cube_make` with the hero's level, the difficulty, the expansion flag and the live game seed) feeds the generator the inputs and flags the twin assumes. With 6 to 88 outputs per cell the statistics only catch large shifts (a wrong level formula, a dropped flag, a missing forced row); small shifts are excluded by the bit-exact twin, not by this check.

## Setup (SETUP writes, user ruling 2026-11-28)

- Binary: `bin/d2d.itemgen-fix3-3f26aaede` of the fork checkout on the worker host (provenance and sha256 in the `.txt` beside it; build dir `build-itemgen-fix3`, Release). No fork change (worktree clean, V `git status`).
- Hero: `Cubi`, Sorceress, a header-only save written before launch (expansion, level byte 30), fresh per batch; recorded in `docs/probes/test-characters.md` as a CHEATED-inputs fixture hero used only for this check.
- Per batch (one d2d process, its own map seed 6100+b or 7100+b, a d2d slot via `tools/d2dslot.sh`): `debug stat 12 30` and `debug give <code> <quality>` for every input (ilvl 30, the verb's fixed level), picked up with `cmd pickup`; bases for socket rows re-given until normal without sockets, magic and rare inputs until the asked quality. Then the run-start marker, then only `cmd hand`, `cmd grid .. cube`, `cmd transmute`, `cmd grid` (output back to the pack) and `save`. Ledger: 972 `debug give` and 47 `debug stat` entries, kind `d2d-debug`, instance `d2d-g6`, each with the SETUP reason, written before the verb was sent.
- Writes after start: **0** in every run that reached the marker (44 runs; two runs stopped during setup made no transmute; a 2-transmute smoke run before them is not counted). How it was counted: the driver refuses any `debug` verb after the marker (code guard), and `wcheck.py` counts the main ledger's `d2d-g6` entries between each run's marker and the end of its log: 0. Caveat (honest): the `d2cheat runstart` markers went to the slot's own ledger (`d2dslot.sh` sets `XDG_DATA_HOME`), so the `d2cheat ledger --since-run` line the driver printed read a ledger without the setup entries and proves nothing by itself; the driver now passes `--ledger` (not rerun).
- Reading the outputs: after each transmute the hero is saved and the cube item is read from the .d2s by a scratch reader (`d2s-items`, built against the same build, `d2d::d2s::parse_items` plus `rules::game_affix_ids`), printed in the oracle's line format: code, quality, ilvl, rare names, the six affix ids as game.exe numbers them, ethereal, sockets, defence, durability, mods.
- Oracle: `igo-fix3.sh cube ROW 30 CODE 30 1-2000 print` (game.exe's cube in the emulator, clvl 30, input ilvl 30, 2000 seeds per cell; rows 7..10 in one call).

Scripts and raw data stay on the worker host in `d2d-lab/g6` (driver `g6drive.py`, plans, `g6stats.py`, `wcheck.py`, the oracle files, `live/` and `live60/` with per-run logs, the input lines per run and `results.jsonl`, `stats-*.txt`).

## Cells

| Family | Rows, main input | Live outputs |
|---|---|---|
| forced | 6 amu; 7, 8, 9, 10 rin; 17 buc (magic); 18 ssd (magic); 19 kri (+ gsw, sst, lbl) | 8 each for 6..10, 6 each for 17..19 (58) |
| socket (`useitem`, sock 1..6) | 123 aar, 124 axe, 125 cap, 126 buc (normal, no sockets) | 7, 8, 8, 8 (31) |
| crafted (caster) | 88 amu, 89 rin (magic + jew + rune + gpv) | 13, 13 (26) |
| rare reroll | 61 rin (rare + 6 skz) | 16 |
| magic reroll | 60 amu (magic + 3 gpr) | 16 main run, 72 follow-up (88) |

Every live transmute matched its intended row (0 "transmute: nothing"); each made one item.

## Statistics

Per family, against each live item's own oracle cell: chi-square goodness of fit on the categorical features (code, quality, ilvl, prefix/suffix count, affix ids, rare name ids, ethereal, sockets, the forced row), bins fixed by the oracle alone (categories in the oracle's frequency order, merged until a bin expects 5), and Kolmogorov-Smirnov on randomized PIT values of defence, max durability and the mod values against uniform. Holm over all tests of a run, family-wise alpha 0.01. A feature whose oracle cell has one dominant value gives one bin and no test; for those the support check stands in (every live value is one the oracle made).

- Main run (147 outputs, 29 tests): no rejection. Smallest p: magic reroll affix ids p = 0.0008 against a Holm threshold of 0.00034 (16 items; 8 of 16 had a prefix and a suffix where game.exe makes that 25 percent of the time). Because it was close, a follow-up of 72 more row-60 transmutes was run as a separate test: counts p = 0.36 (1/1 in 23 of 72, 32 percent), affix ids p = 0.92, no rejection. The first value was chance.
- All 219 outputs pooled: no rejection; support check 0 live categories outside the oracle's 2000 per cell; forced rows present 58 of 58 live and 2000 of 2000 per oracle cell.
- Socket rows: socket count p = 0.57 (31 items), defence and durability of the copied base p = 0.71 and 0.88.
- Crafted: affix count p = 0.18, affix ids p = 0.66, rare names p = 0.97, mod values p = 0.36; quality 8 on all 26.

## Not covered, findings

- Not covered: the other crafted classes (hitpower, blood, safety), the upgrade rows 129..136 (G5b: needs unique and rare bases with exact defence; bit-exact in the emulator), the `usetype,mag` socket rows 15, 16, 147, row 62 and 63 (need The Stone of Jordan), other character levels and input levels (all inputs ilvl 30, clvl 30), class items.
- d2d leniency seen on the way (not a generator issue, not fixed here): `cmd grid .. cube` and `cmd transmute` work without a Horadric Cube item in the inventory (V: the hero never had one). game.exe needs the cube item to open the panel.
- d2d items keep uid 0 (known, `docs/d2d-vault-verbs.md`), so the live outputs cannot be paired seed by seed with the oracle; only distributions are compared.
