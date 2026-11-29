# Draft (local, NOT posted): "Read-only JSON dump verbs" (fork feature F2, offer)

> status: 2026-11-29 (card upstreamindex, TASK-1243). Draft only: an offer, not a request. Nothing pushed or posted. Beyond game.exe (read-only tooling). Commits on the private remote, branch `didle/integrate-20261129` (tip `1475e4828`). Tags: V, S, U. Index: [../MAINTAINER-INDEX.md](../MAINTAINER-INDEX.md).

PR title (if wanted): `devctl: dump <what>, read-only JSON of player, stats, skills, items, quests, UI, merc and time`

## What it is and why

One verb, `dump <section>`, that answers a JSON object of the game state a client would otherwise scrape from the screen: player (position, mode, life, mana), stats (with gear sums and the derived attack rating, damage per hand and block, computed by the game's own fighter setup), skills, items (every carried, worn, belt, cube and stash item, with place and the item's own fields), quests, UI (open panels and their rectangles), the mercenary (level, stats, worn items), and time.

d.idle reads the game only through it (no screen reading). Others: test authors (assert on state instead of pixels), bot or AI-play experiments, a debugger overlay, a save inspector.

## Interface

- Verb: `dump [player|stats|skills|items|quests|ui|merc|time|...]`, one JSON object per call, read-only. No flag (it changes nothing).
- Display-only item fields (`inv_tint`, `inv_colour`, `inv_pic`) are appended for a client that draws items.

## Tests

`tests/game/test_hero_stats.cpp`, `tests/game/test_gear_stats.cpp` (the derived values), the verb tests that read dumps (`item_verbs_d2d.py`, `vault_verbs_d2d.py`, `smoke_d2d.py` paths) (V: they pass on the integration binary, docs/probes/fork-integration-2026-11-29.md in the bot repo).

## Files touched

`apps/d2d/devctl_dump.hpp` (new, about 270 lines), `components/game/character/hero_stats.hpp`, `components/game/character/gear_stats.hpp` (new, read-only helpers), `apps/d2d/devctl/verbs.hpp` (registration).

## Commits (pushed)

`e0f3401b1` (dump), `5f3e1186c`, `b9ffbc257` (merc), `c6307d981`, `a192628e6`, `2654822f2`, `7d652743e` (stats), `41e8a9eae`, `7b74faacc`, `89ea1d19d` (item colour and picture fields).

## Risk and maintenance

- Read-only. The JSON shape is a contract for clients; upstream would own it if taken. Field names follow d2d's own structs, so a struct rename upstream means a dump edit.
- The derived stats call the game's own setup functions, so they stay in step with upstream's combat code (no second formula).

## Completeness

Built, tested (unit and verb tests), used by every d.idle run on d2d (S). Not compared to game.exe memory field by field (U; the bot's memory reader is a separate path).

## Offer, not request

Useful well beyond d.idle; the maintainer may prefer another shape (one verb per section, or upstream's existing tab-separated style). We would adapt.
