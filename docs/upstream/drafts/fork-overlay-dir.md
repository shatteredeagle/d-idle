# Draft (local, NOT posted): "--overlay-dir: append rows to game tables from a folder" (fork feature F6, offer)

> status: 2026-11-29 (card upstreamindex, TASK-1243). Draft only: an offer, not a request. Nothing pushed or posted. Beyond game.exe (a mod loader in small). Commits on the private remote, branch `didle/integrate-20261129` (tip `1475e4828`). Tags: V, S, U. Index: [../MAINTAINER-INDEX.md](../MAINTAINER-INDEX.md).

PR title (if wanted): `mpq: --overlay-dir merges row fragments from <dir>/excel/*.txt into the tables (default off)`

## What it is and why

A folder of tab-separated row fragments (`<dir>/excel/<Table>.txt`) that are appended to the game's own tables when they are read from the MPQ stack. Off by default. The startup log and `info` carry an overlay tag (an FNV hash of the fragments), so a run records which overlay it ran with. The 1.14d row-count check expects the added rows instead of warning about a mod. A malformed fragment stops startup.

d.idle uses it for its own "d.idle mode" content (extra rows that are not in the original game), so vanilla runs and d.idle-mode runs use the same binary and the vanilla one stays untouched. Others: modders (small row mods without repacking an MPQ), test authors (a test table row next to the real data).

## Interface

- Flag `--overlay-dir <dir>` (default empty = vanilla).
- `info` prints the overlay tag when one is loaded.

## Tests

`tests/test_overlay.cpp` (merge, hash pinned), `tests/overlay_d2d.py` (headless start with a fragment) (V for `overlay_d2d`: passed on the integration binary, fork-integration doc in the bot repo).

## Files touched

`components/mpq/overlay.hpp` (new, about 240 lines), `components/mpq/mpq.hpp`, `components/game/gamedata/gamedata_load.cpp`, `apps/d2d/main.cpp`, `tests/test_overlay.cpp`, `tests/overlay_d2d.py`.

## Commits (pushed)

`e38df9960`, `97a60c732`, `1363c35ae`.

## Risk and maintenance

- Off by default; table reads go through one extra lookup when on.
- Upstream may have its own plans for mod support; this is the smallest form (append only, no edit or delete of rows).

## Completeness

Built, tested, used by d.idle mode where its knob is on (S: whether any running hero uses an overlay today is U; the bot passes `--overlay-dir` only when its own setting names one).

## Offer, not request

Only if the maintainer wants a mod hook before 1.0; otherwise it stays in the fork.
