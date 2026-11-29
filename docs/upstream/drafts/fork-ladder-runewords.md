# Draft (local, NOT posted): "--ladder-runewords: accept the ladder-only runewords offline" (fork feature F13, offer)

> status: 2026-11-29 (card upstreamindex, TASK-1243). Draft only: an offer, not a request. Nothing pushed or posted. Beyond game.exe ON PURPOSE: a deliberate deviation from the 1.14d offline rules (bot repo ADR 0024, user decision 2026-11-19). Commits on the private remote, branch `didle/integrate-20261129` (tip `1475e4828`). Tags: V, S, U. Index: [../MAINTAINER-INDEX.md](../MAINTAINER-INDEX.md).

PR title (if wanted): `rules: --ladder-runewords (default off) lets runeword_row accept the Runes.txt ladder rows`

## What it is and why

In 1.14d a runeword row with the ladder flag (Spirit, Insight, Infinity and 20 more) is made only in a ladder game, which an offline d2d game never is; upstream's `runeword_row` skips those rows, as game.exe does (its comment cites the game's ladder flag). The switch lets the row match when it is on: socketing Tal Thul Ort Amn into a 4-socket sword then makes Spirit. Off by default, and off it is byte-identical to upstream (the test digests the same item with the switch off, on, and off again).

d.idle needs it because Spirit and Insight are normal parts of the builds its hero plays, and the user chose to allow them in "d.idle mode" as a visible rule while every gate, soak and fidelity run stays vanilla. Others: offline players who want the later patches' runewords without a mod; a server or LAN host that wants ladder rules.

## Interface

- Flag `--ladder-runewords` (default off); a log line `ladder runewords: on (d.idle mode)` at start.
- `ladder_runewords()` beside `runeword_row` in `components/rules/items/item_gen.hpp`; one condition in `rules.cpp`.
- NOT covered: cube recipes with the ladder flag stay refused with the switch on (`cube.cpp` skips every `ladder` recipe; V source read at `1475e4828`). Whether the higher rune upgrades carry that flag in 1.14d's Cubemain and whether game.exe allows them offline is a separate question (bot repo docs/items.md Q1, U).

## Tests

`tests/game/test_runeword.cpp`: off refuses Spirit; on makes Spirit in a sword and a shield and Insight in a polearm; wrong rune order and too few runes still refuse; off again gives the same digest (S: the test is in the fork; whether it ran on `1475e4828` is not in the integration record, U).

## Files touched

`apps/d2d/main.cpp` (flag), `components/rules/items/item_gen.hpp`, `components/rules/rules.cpp` (one condition), `tests/game/test_runeword.cpp`. About 35 lines.

## Commits (pushed)

`eecc5c666` (re-applied by hand into `item_gen.hpp` when upstream split `rules.hpp`; the devp30 round record in the bot repo says where).

## Risk and maintenance

- Tiny; off by default. A runeword made with the switch on stays on the item when the save is loaded with the switch off (U: whether d2d re-checks a stored runeword at load was not read).
- No caps name: a client cannot ask the build whether the switch is on (only the start log says so).

## Completeness

Fork side: built, unit-tested, flag default off. Bot side: built (knob `items.ladderRunewords`, default 0, ledger row `data/darklaunch/items.ladderRunewords.json` "by design"; with the knob on and a managed d2d the bot passes `--ladder-runewords`, the planner and advisor count the ladder rows, the Return screen shows "ladder runewords: on"). Enabled anywhere today: no (V: the knob default 0, no override found in the bot or ops repos, and the sandboxes start d2d with `--item-verbs --vault-verbs --vault-pay` only). Never verified live (U). Gap: the bot's advisor also counts the ladder-flagged rune upgrades under the knob, which the fork switch does not unlock (above).

## Offer, not request

A deliberate deviation; upstream's goal is 1:1, so this is offered only as an opt-in for players and expected to be declined.
