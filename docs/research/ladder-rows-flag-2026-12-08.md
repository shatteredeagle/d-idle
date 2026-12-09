# Ladder-only rows in the d2d fork: no new switch needed (2026-12-08)

> status: finding for the packaged d.idle app default (user decision 2026-12-08: ladder-only uniques, sets and cube recipes on by default). The earlier note that these rows have no switch is out of date for the current fork line.

## Finding (V: read the fork tree at the `didle/rebase-20261208` tip, e1c33aac0)

- Ladder-only cube recipes: already open. `rules::cube_row_open(..., ladder_allowed)` is called with `true` in `cube_recipe` (components/rules/items/cube.cpp), comment "d2d's games are single player or a TCP/IP host". Commit c739d94ac, with a game.exe oracle test (tests/test_cube_row_gate.cpp) and tests/test_cube.cpp.
- Ladder-only uniques: already open. Commit a1eac678a ("a ladder unique is taken in a single player game") removed both ladder tests from the unique pick; tests/game/test_ladder_content.cpp checks the ladder uniques come out of the pick.
- Sets: there is no ladder column on set rows in 1.14d. The same test pins 0 ladder set items (21 ladder cube recipes, 29 ladder uniques, 0 ladder sets).
- game.exe itself refuses these rows only in a closed realm game (game type +0x6a and ladder field +0x74 both 0), so a single player game taking them is the original behaviour, not a lab deviation (S: commit messages; the oracle test is the V part for the cube).
- Runewords are the only gated kind: `rules.cpp` (`row.ladder && !ladder_runewords()`), switch `--ladder-runewords` (Runes.txt `server=1`, 23 rows). game.exe reads the ladder field alone there, so it stays refused offline.

So no fork patch, no fork pin bump and no lab binary rebuild are needed for uniques, sets or cube recipes. A fork branch `didle/ladder-rows-20261208` was therefore not created. An older branch `didle/ladderflag` (on the private remote, based on 2026-11-30) has a `--ladder-content` switch; it conflicts with the rebase and is now moot, do not rebase it.

## Do they drop in an offline game? (U for live)

- Uniques: they are picked by the unique quality roll on the base item code, so no treasure-class change is needed (S: reading the pick; the unit test checks the pick over many seeds at ilvl 99, V for the pick, U for a full drop in a live run).
- Cube recipes: not drops; usable as soon as the ingredients exist (V: test transmutes 3 Dol + chipped emerald to Hel and Plague Bearer 9ls to 7ls).
- Ladder runes (Um and up) still depend on the TC path; the rune rows are in the vanilla Runes/TreasureClass tables, but U whether they roll offline at the vanilla rate.

## What the d.idle app default needs (bot side, U not built)

1. Runewords only: the bundle passes `--ladder-runewords` (cmd/d2bot/d2dbackend.go line 192, from knob `items.ladderRunewords`); set the knob default to 1 in the packaged app config together with that flag, not a new engine flag. The knob stays 0 for gates and fidelity runs.
2. Check the bot's own data: internal/data/loot.go carries `Ladder` on uniques and recipes; the bot should not filter them out in the d2d backend (U: not checked beyond the runeword helper `RunewordAvailableOffline`).
3. One-line bundle change would be in cmd/didlebundle/plan.go engine args only if that file does not already pass the runewords flag; U, the file was not read by this pass.

## Upstream

A switch is not needed in the fork, so nothing to offer. `a1eac678a` (ladder uniques and cube rows in single player) matches game.exe, so the maintainer plausibly takes it, but it is not posted and needs the user's go (U).
