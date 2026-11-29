# Draft (local, NOT posted): "Item verbs and caps: the client's own item messages as control verbs" (fork feature F8, offer)

> status: 2026-11-29 (card upstreamindex, TASK-1243). Draft only: an offer, not a request. Nothing pushed or posted. Beyond game.exe (an input path; the game rule it reaches is upstream's). The fork's control-channel doc marks these "fork only, nothing goes upstream without the owner's go": this draft is how the owner decides. Commits on the private remote, branch `didle/integrate-20261129` (tip `1475e4828`). Tags: V, S, U. Index: [../MAINTAINER-INDEX.md](../MAINTAINER-INDEX.md).

PR title (if wanted): `devctl: caps, item equip|unequip|move|identify|drop, gold deposit|withdraw, item merc-equip|merc-unequip, labels`

## What it is and why

Each verb sends, in order, the same client-to-server messages a player's clicks send (to cursor, to body, to grid, drop, identify with a scroll or tome, stash gold, the mercenary's item command), through the same World handlers. It answers what moved (`equip id=.. slot=.. displaced=.. at=col,row`) or names the refusal first (two-hander over a shield, wrong class, full backpack, not at the stash). `caps` lists what this build offers, so a client can check before it sends. `labels on|off|toggle|status` shows ground item names (the Alt view) without holding a key.

d.idle drives the game with them instead of computing click points in item grids. A differential (verb against the click path, same seed, compare state, dumps and journal) gave 0 differences, after which the core item and gold verbs were made ordinary input with no flag. Others: tests of inventory rules, accessibility (keyboard or voice front ends), any bot or AI-play experiment.

## Interface

- No flag: `item equip|unequip|move|identify|drop`, `gold deposit|withdraw <n>` (deposit and withdraw only at the stash: panel open and a stash object within 3 cells), `caps`.
- `--item-verbs` (default off; `--lab-verbs` implies it): `item merc-equip <id>`, `item merc-unequip <slot>` (refuses a dead mercenary), `labels`.
- `caps` reply: `caps=state.caps[,item.equip,...]`, one name per verb family.

## Tests

`tests/game/test_item_verbs.cpp`, `tests/game/test_merc_verbs.cpp`, `tests/item_verbs_d2d.py`, `tests/merc_verbs_d2d.py`, `tests/labels_d2d.py`, `tests/input_items_diff_d2d.py` (the differential) (V: `item_verbs_d2d`, `merc_verbs_d2d`, `labels_d2d` passed on the integration binary; the differential's 0 differences S, recorded 2026-11-20 in the fork's docs).

## Files touched

`components/game/item_verbs.hpp` (new, about 350 lines: the plans, pure), `apps/d2d/devctl/verbs.hpp`, `apps/d2d/main.cpp`, `docs/control_channel.md`, tests above. About 1,400 lines with tests.

## Commits (pushed)

`c27524b02`, `04d820b8e`, `fb68e6870`, `8b357bf77`, `12949cf7c`, `ae15af2d5` (item verbs); `394a1c786`, `68901e454`, `68dbab76f`, `6eeeb7193` (mercenary); `c223d1aec` (labels); `d06472aa5`, `3104ca209`, `54b422a9f`, `939b40113`, `81195ff04` (differential, promotion to input).

## Risk and maintenance

- No game rule changes: every verb ends in an existing handler. The plans mirror the client's own message order, so a change upstream in that order needs the plan to follow (the differential catches it).
- The verb names and reply formats become an interface upstream would own.

## Completeness

Built, unit- and verb-tested, differential 0 differences (S), used by every d.idle run on d2d (S: the sandboxes start d2d with `--item-verbs`).

## Offer, not request

Upstream may prefer only `caps` and the plain item verbs, or nothing; d.idle keeps carrying them either way.
