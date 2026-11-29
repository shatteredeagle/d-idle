# Draft (local, NOT posted): "More read-only debug verbs: missiles, level map, monsters and objects, warp triggers, pads" (fork feature F3, offer)

> status: 2026-11-29 (card upstreamindex, TASK-1243). Draft only: an offer, not a request. Nothing pushed or posted. Beyond game.exe (read-only tooling). Commits on the private remote, branch `didle/integrate-20261129` (tip `1475e4828`). Tags: V, S, U. Index: [../MAINTAINER-INDEX.md](../MAINTAINER-INDEX.md).

PR title (if wanted): `devctl: read-only debug missiles, levelmap, levelmonsters, objpresets, warptriggers, pads, position, grid raw`

## What it is and why

Upstream already has a family of read-only `debug` sub-verbs (`warps`, `objects`, `presets`, `grid`, `level`). These add the ones d.idle needed to navigate and fight from state, not pixels:

- `debug missiles`: live missiles with owner, Missiles.txt id, unit vector, speed.
- `debug levelmap`: the current level's rooms (with the preset room's def), objects, warps and portals as JSON.
- `debug levelmonsters` / `objpresets`: the level's monster presets (superunique spawn points) and made monsters; object presets of every room inside the grid.
- `debug warptriggers`: per warp the cells where a click is taken and where the walk triggers, plus one exact click point; `debug warps` gains the tile unit and a click point inside the Select box.
- `debug pads`: teleport-pad pairing by the same function the world's operate uses (factored out, no behaviour change); `debug position`, `debug grid raw`.

Others: map tools, navigation tests (upstream's own warp tests could assert on `warptriggers`), level generation comparisons.

## Interface

New `debug` sub-verbs as above, all read-only, answering without `--lab-verbs`. One refactor: the teleport-pad target search moves from `World::operate` into `teleport_pad_target()` so the verb and the world share it.

## Tests

`levelmap_d2d.py`, `levelmonsters_d2d.py`, `levelobjects_d2d.py`, `warptriggers_d2d.py`, `devp26_d2d.py` (pads, position, grid raw, exact warp click) (S: listed in the fork; the integration run names only part of the set, so U which passed on `1475e4828`).

## Files touched

`apps/d2d/devctl/debug_level.cpp`, `apps/d2d/devctl/debug_missiles.cpp` (new), `apps/d2d/devctl/debug.{hpp,cpp}`, `components/game/gamedata/gamedata.{hpp,cpp}`, `components/game/gamedata/level.hpp`, `components/game/world.hpp`, `components/game/world/objects.cpp`, `components/game/world/travel.cpp` (`warp_click_point`), `gamedata_load.cpp` (the Missiles.txt id). About 700 lines with tests.

## Commits (pushed)

`2e7468bd4`, `6aa784797` (missiles); `f0d3f9fd0`, `f212b77ab` (levelmap); `f8a12229b`, `19aa383eb`, `c10951fa4`, `e61e5afb5`, `2e91bdd0d`, `d483a9c40`, `d904d7354` (monsters, objects); `5c758c20a`, `1533c85d8`, `c2a9e0065`, `374d4f3ee`, `a4286479d`, `78ab997fc`, `98deb79e8` (warps); `6e1556ee2`, `bc15462c9` (pads, position, grid raw).

## Risk and maintenance

- Read-only; the risk is the pad refactor (same rule, moved) and output formats clients depend on.
- `6e1556ee2` also changes `warp_clicked` to whole-pixel compares. That part is a FIDELITY change and is listed separately (MAINTAINER-INDEX Part 1, row W1); it would be split out of this PR.

## Completeness

Built, verb-tested, used by d.idle's navigation (S). Live-verified only against d2d itself (these are d2d reads).

## Offer, not request

These fit upstream's existing `debug` style; the maintainer may want only some of them.
