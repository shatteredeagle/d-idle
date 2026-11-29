# Draft (local, NOT posted): "Test setup verbs behind --lab-verbs" (fork feature F5, offer)

> status: 2026-11-29 (card upstreamindex, TASK-1243). Draft only: an offer, not a request. Nothing pushed or posted. Beyond game.exe: these change game state on purpose (test setup), so they are gated and off by default. The fork's README says cheats "never go into an upstream pull request without the owner's approval": this draft exists so the owner can decide. Commits on the private remote, branch `didle/integrate-20261129` (tip `1475e4828`). Tags: V, S, U. Index: [../MAINTAINER-INDEX.md](../MAINTAINER-INDEX.md).

PR title (if wanted): `devctl: --lab-verbs gates test setup verbs (spawn, give, merc, quest, mana, states, cast, hit, objects)`

## What it is and why

Upstream already ships setup verbs (`debug stat`, `debug equip`, `debug kill`, `debug quest`, `debug points`, `debug goto`). The fork adds more of the same kind and puts the writing ones behind one flag:

- `debug act`, `debug spawn` (a monster row, or a named superunique with its group), `debug mon set`, `debug hit <n>` (one landed monster blow through the normal hurt path), `debug object add|state`, `debug rooms up`.
- `debug merc hire <type> [level] | kill | revive | hurt | level | heal`.
- `debug give <code> pack|belt [quality] [unid]`, durability, belt clear, unequip, pin.
- `debug quest list|set|bit|join|words`, `debug wp list`, `debug objectlist`.
- `debug mana full`, `debug states set|clear`, `debug cast` (offline `--no-save` only).

d.idle uses them to put a throwaway hero into a test's starting state (setup before a measured run starts; the bot's rules forbid them after the start). Others: anyone writing a scenario test that needs a boss, a mercenary or a quest state without playing up to it.

## Interface

`--lab-verbs` (default off). Without it every writing sub-verb answers an error and only the read-only ones work (`docs/control_channel.md` in the fork lists which). `--lab-verbs` implies `--item-verbs`.

## Tests

`tests/lab_verbs_d2d.py`, `tests/labverbs_d2d.py`, `tests/stepverbs_d2d.py` (V for `lab_verbs_d2d`: passed on the integration binary, docs/probes/fork-integration-2026-11-29.md; the others S).

## Files touched

`apps/d2d/devctl/debug_lab.cpp` (new, about 480 lines), `apps/d2d/devctl/debug_skills.cpp` (new), `apps/d2d/devctl/debug_hero.cpp`, `apps/d2d/devctl/debug.{hpp,cpp}`, `apps/d2d/devctl/world_verbs.hpp`, `components/game/fight.hpp` and `fight/tick.cpp` (`debug_blow`: the blow goes through `hurt_side`), `apps/d2d/main.cpp`.

## Commits (pushed)

`b1d664a79`, `c62303f05`, `7391c3103`, `7ede79061`, `523ebef43`, `d9c63766f`, `8b5f4a429`, `b3c6b775b`, `cc47181ba`, `bd448c4d0`, `45130b953`.

## Risk and maintenance

- Off by default; with the flag on they are cheats by design. Upstream would own a larger verb surface.
- Most touch only devctl; `debug hit` adds one function to the fight.

## Completeness

Built, verb-tested, used for every d.idle drill setup (S). Not game.exe behaviour (setup tools).

## Offer, not request

Upstream may want only the ones that complete its own setup family (merc hire, spawn super, object add) or none.
