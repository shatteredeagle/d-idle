# Draft (local, NOT posted): "cube make: a read-only dry transmute" (fork feature F15, offer)

> status: 2026-11-29 (card upstreamindex, TASK-1243). Draft only: an offer, not a request. Nothing pushed or posted. Beyond game.exe (a planning read; it changes nothing). Depends on the item generator fidelity PRs (MAINTAINER-INDEX Part 1, rows I1..I6) for its outputs to be game.exe's. Commits on the private remote, branch `didle/integrate-20261129` (tip `1475e4828`). Tags: V, S, U. Index: [../MAINTAINER-INDEX.md](../MAINTAINER-INDEX.md).

PR title (if wanted): `devctl: cube make owned=<0|1> [clvl=N] [diff=N] <hex>... answers what the Horadric Cube would make, without making it`

## What it is and why

Given item records as hex, the verb finds the recipe the cube would match and runs the transmute on a copy (`rules::cube_dry`): it answers the recipe row, which inputs would be consumed, and each output's record and view, with `det=1` when the result does not depend on the seed (a gem or rune upgrade) or `det=0 why=random|portal` when it does (a crafted item, the Cow Level portal). Nothing in the game changes. `caps` lists `cube.make`.

d.idle uses it to plan cube use for items in its out-of-game store before moving any of them. Others: a cube recipe browser, recipe tests (upstream's `test_cube` could assert through it), players who want to check a recipe before using their items.

## Interface

`cube make owned=<0|1> [clvl=N] [diff=N] <hex> [<hex> ...]`, no flag (read-only). Errors: `err norecipe`, `nocube`, `nogame`, usage.

## Tests

`tests/test_cube_make.cpp` (V: failed before the integration fix to `cube_same_item`, passes after), `tests/cubemake_d2d.py` (on the game's own cubemain, headless, no save) (V: passed on the integration binary).

## Files touched

`apps/d2d/devctl/cube_verbs.hpp` (new, about 140 lines), `apps/d2d/devctl/verbs.hpp`, `components/rules/items/cube.{hpp,cpp}` (`cube_dry`, `cube_same_item`), `docs/control_channel.md`, `docs/research/re/cube.md` (one paragraph), tests.

## Commits (pushed)

`ac945d804`, `4bf2537eb`, `5619dac3b`, `1475e4828` (caps name).

## Risk and maintenance

- Read-only; shares `cube_make`'s code, so it follows upstream's cube changes for free.
- `det` depends on how the seed streams are drawn (the fidelity PRs change them).

## Completeness

Built, tested (unit and headless verb test), on the integration branch only: not in any running binary (V: the sandboxes run the devp30 build; the integration binary is not rolled out). The bot's client (`CubeMake`) is on bot branch `agent/forkcube`, waiting for the rollout (S).

## Offer, not request

Only after the fidelity PRs I1..I6 (otherwise it would report today's d2d cube outputs); upstream may prefer it as a test helper rather than a control verb.
