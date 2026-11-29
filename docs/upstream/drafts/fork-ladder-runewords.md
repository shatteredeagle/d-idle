# Draft (local, NOT posted): "--ladder-content and --ladder-runewords: the ladder-only rows offline" (fork feature F13, offer; plus a fidelity lead)

> status: SUPERSEDED 2026-11-29 (user decision, option A): split into two PRs, [../prs/L1.md](../prs/L1.md) (fidelity: ladder cube recipes and uniques on by default, no flag) and [../prs/L2.md](../prs/L2.md) (feature: `--ladder-runewords` only). The `--ladder-content` switch described below is NOT being offered. Kept for the evidence tables.


> status: 2026-11-29 (card ladderdraft, TASK-1318; replaces the runewords-only draft of card upstreamindex). Draft only: nothing posted. The runeword part is beyond game.exe ON PURPOSE (bot repo ADR 0024, user decision 2026-11-19). Fork branch `didle/ladderflag` on the private remote, off `didle/rebase-20261130`. Tags: V, S, U. Index: [../MAINTAINER-INDEX.md](../MAINTAINER-INDEX.md).

PR title (if wanted): `rules: --ladder-content (default off) accepts the ladder-only rows: Runes.txt server runewords, CubeMain ladder recipes, UniqueItems ladder uniques`

## What the ladder flag hides in d2d today

Three tables carry a ladder column in the 1.14d data (V: read from the game's own archives with the fork's `mpq-cat`, 2026-11-29). The other item tables (SetItems, Sets, Armor, Weapons, Misc) have no ladder column, so no set item or base is ladder-only (V, same read).

| Class | Column | Rows | d2d today (V fork source at `didle/rebase-20261130`) |
|---|---|---|---|
| Runewords | Runes.txt `server` | 23 (Spirit, Insight, Infinity, Fortitude, ...; the list is in the bot repo's `docs/items.md`) | `runeword_row` skips them unless `--ladder-runewords` |
| Cube recipes | CubeMain `ladder` | 21: every rune upgrade from Dol to Hel up to Cham to Zod (19), and the two exceptional-to-elite unique upgrades (weapon: Lum, Pul, perfect emerald; armor: Ko, Lem, perfect diamond) | `cube_recipe` skips them always |
| Uniques | UniqueItems `ladder` | 29 (Tyrael's Might, Griffon's Eye, Death's Fathom, Andariel's Visage, Seraph's Hymn, Metalgrid, Nature's Peace, ...) | the unique pick skips them in every drop, a TreasureClass's named unique included |

## Fidelity finding: game.exe single player does not refuse all three

The fork's research notes (S) describe each check as "only in a ladder game", and d2d implements all three that way. A read of the three checks in the 1.14d game.exe with the fork's own disassembler (V, fork `tools/emu/disasm.py`, 2026-11-29) shows two different conditions:

- The runeword check refuses a `server` row unless the game's ladder field is set.
- The cube row check and the unique pick refuse a ladder row only when BOTH the game type field and the ladder field are 0. The fork's net-join notes (S) give the game type as 3 for single player and TCP/IP games; 0 is a closed realm game.

So in an original 1.14d single player game the ladder cube recipes and the ladder uniques are allowed and only the ladder runewords are refused (V for the conditions; S that single player sets the type to 3; the classic Arreat Summit cube page says the same of the rune upgrades, S). The unique half is proven in the emulator: game.exe's own unique pick with the game type set to 3 picks the ladder uniques, and d2d with `--ladder-content` makes the same items on the same seeds (oracle below). d2d's refusal of the cube rows and the uniques is therefore a deviation from single player, not a ladder feature: a fidelity PR candidate of its own (default on, no flag), for the maintainer and the user to decide. If upstream takes it, `--ladder-content` collapses into `--ladder-runewords`.

## Interface (fork, as built)

- `--ladder-content` (default off): all three classes, as in a ladder game. Start log `ladder content: on (d.idle mode): runewords, cube recipes, uniques`.
- `--ladder-runewords` (default off, unchanged): the runeword subset only; its log line unchanged.
- `caps` names what is on: `rules.ladder-runewords`, `rules.ladder-cube`, `rules.ladder-uniques` (absent when off), so a client can check the switch.
- Code: `rules::LadderContent { runewords, cube, uniques }` and `ladder_content()` in `item_gen.hpp`; `ladder_runewords()` stays, now a reference to the `runewords` member, so existing callers and tests are untouched. One condition each in `runeword_row`, `cube_recipe` and the two unique picks.
- Tooling: `drop-dump` reads `D2_LADDER=1` (all on); the emulator's `drops.py` reads `D2_LADDER=1` (the ladder field) and `D2_GAME_TYPE=n` (the game type field), so the same cells run as a ladder or a single player game on both sides.

## Evidence per class

| Class | Off | On | How |
|---|---|---|---|
| Runewords | Tal Thul Ort Amn socketed one by one into a 4-socket long sword through the World's own socket handler: socketed, no runeword | the same four runes make Spirit (its save id, fhr 55, fcr 25..35) | `test_ladder_content` (fork unit test, V run); `test_runeword` unchanged (V run) |
| Cube | 3 Dol + chipped emerald, and Plague Bearer (Rune Sword) + Lum + Pul + perfect emerald, transmuted through the World: nothing made, the inputs stay | Hel; Plague Bearer on a Crystal Sword, the same unique row | `test_ladder_content` (V run); `cube make` on a headless d2d: `err norecipe` off and with `--ladder-runewords` only, Hel with `--ladder-content` (`tests/ladder_content_d2d.py`, V run) |
| Uniques | 3000 seeds each of amulets and rings at ilvl 99: no ladder row picked | Seraph's Hymn, Metalgrid; Nature's Peace | `test_ladder_content` (V run); emulator oracle below |

Oracle (equality against game.exe's own functions in the emulator, `drops.py igo <code> 7 99`, V run 2026-11-29 on the fork build of `didle/ladderflag`):

| Cell | Closed realm game (vanilla, both off) | Ladder game (`D2_LADDER=1`: game.exe's ladder field, d2d `--ladder-content`) | Single player game (`D2_GAME_TYPE=3`: game.exe's type field, d2d cube and uniques on) | game.exe items that differ, closed realm vs single player |
|---|---|---|---|---|
| amulets, 2000 seeds | 2000 / 2000 equal | 2000 / 2000 | 2000 / 2000 | 13 |
| rings, 2000 | 2000 / 2000 | 2000 / 2000 | 2000 / 2000 | 14 |
| Sacred Armor, 1000 | 1000 / 1000 | 1000 / 1000 | 1000 / 1000 | 1 (seed 4: a rare in a realm game, Tyrael's Might in single player) |
| Dimensional Shard, 1000 | 1000 / 1000 | 1000 / 1000 | 1000 / 1000 | 1 |

The last column is the size of the deviation d2d has today in a single player game (one find per game per unique, so the count is small per run of seeds).

Baseline with every switch off (the fork's 224-cell equality oracle, `tools/fork/oracle-cells.txt` of the ops repo, V run 2026-11-29): 398587 / 398595 items equal, the same as the `didle/rebase-20261130` baseline; the 8 misses are the known elixir lines (`items` 9994 / 9995, `rareask` 4993 / 5000). The fork's 24 unit tests of `verify.conf` plus `test_ladder_content`, `test_runeword`, `test_rune_letters` pass. Python verb tests: all pass but `input_verbs2_diff_d2d` and `input_cast_tp_diff_d2d`, which fail the same way on the `didle/rebase-20261130` build (V A/B run), so not this branch's.

## Tests

`tests/game/test_ladder_content.cpp` (new): the data counts (23 / 21 / 29 / 0, so a data change shows), each class off, on, and off again (off again gives the same picks), and `--ladder-runewords` alone leaving the Cube and the unique pick vanilla. `tests/ladder_content_d2d.py` (new, ctest `ladder_content_d2d`): `caps` and `cube make` on a real headless d2d in the three flag states.

## Files touched

`apps/d2d/main.cpp` (flags, log), `apps/d2d/devctl/verbs.hpp` (caps), `components/rules/items/item_gen.hpp`, `components/rules/items/cube.cpp` and `cube.hpp`, `components/rules/rules.cpp` (one condition each), `tools/drop-dump/drop-dump.cpp`, `tools/emu/drops.py`, the two tests and `tests/CMakeLists.txt`. About 40 lines of code.

## Commits (pushed)

Private remote, branch `didle/ladderflag` (off `didle/rebase-20261130` tip `d7e6d7769`):

- `aea3dfcb1` rules: `--ladder-content`, `LadderContent`, the three conditions, `caps`, both tests.
- `d3faa3bb2` tools: the oracle's ladder and game type fields (`drops.py`, `drop-dump`).

The older runewords-only commit is `eecc5c666`.

## Risk and maintenance

- Small; every switch off by default, and off the checks are the old ones (the baseline oracle cells stay equal, below).
- An item made with a switch on stays as made when the save is loaded with it off: a runeword's flag and mods, a unique's row and an upgraded base are stored in the save and not re-checked at load (V source read: `runeword_row` runs only in the socket handler, the unique pick only when an item is made).
- The switch is process-wide, as `--ladder-runewords` was; a host's rules are the game's.

## Not provable offline

- That an original 1.14d single player game sets the game type field to 3 (S, fork net-join notes) and so allows the rune upgrades from Dol up and the ladder uniques. One live check settles it: in single player, 3 Dol + a chipped emerald in the Cube make Hel or not.
- That no single player game sets the ladder field (S), so the ladder runewords are refused offline.

## Completeness

Fork side: built, unit and verb tested, oracle-checked, flags default off. Bot side: knob `items.ladderRunewords` passes `--ladder-runewords` only; nothing passes `--ladder-content` yet, while the bot's advisor already counts the ladder rune upgrades under that knob, which only `--ladder-content` (or the fidelity fix) makes true. Enabled anywhere: no. Never run live (U).

## Offer, not request

The runeword part is a deliberate deviation, offered as an opt-in and expected to be declined. The cube and unique part is better offered as the fidelity fix above (on by default in single player and TCP/IP games), which leaves `--ladder-runewords` as the only switch.
