# Draft (local, NOT posted): "A lockstep clock and a time scale for headless runs" (fork feature F1, offer)

> status: 2026-11-29 (card upstreamindex, TASK-1243). Draft only: an offer for the maintainer to take or leave, not a request. Nothing pushed to the GitHub fork, nothing posted. Beyond game.exe (tooling, no game rule changes). Commits on the private remote, branch `didle/integrate-20261129` (tip `1475e4828`). Tags: V verified (how said), S secondary, U unverified. Index: [../MAINTAINER-INDEX.md](../MAINTAINER-INDEX.md).

PR title (if wanted): `d2d: --lockstep and --time-scale, with step / clock / lockstep / timescale control verbs`

## What it is and why

A virtual game clock between the main loop and the world. With `--lockstep` game time moves only when a control client sends `step <n>`; the reply comes after the n-th frame. With `--time-scale <x>` time runs x times faster than wall time and the frame pacer stops sleeping. Drawing can be skipped on stepped frames (only the last one is drawn), so a headless run is CPU-bound, not frame-bound. While stepping, the level builder's background jobs are waited for, so the same steps give the same world every time.

d.idle needs it to make a scripted run repeatable (the same seed and steps give the same state hash) and to run measured scenarios faster than real time. Others who could use it: anyone writing scenario tests against the control channel (upstream's own `tests/*_d2d.py` wait on wall-clock sleeps today), replay or bisect tooling, a future replay recorder.

## Interface

- Flags: `--lockstep` (default off), `--time-scale <x>` (default 1).
- Verbs: `clock` (frames, stepped, virtual ms, scale), `step <n>` (deferred reply), `lockstep on|off`, `timescale <x>`.
- One new file pair (`apps/d2d/lockstep.{hpp,cpp}`); `main.cpp` calls it at four seams (read the time, pace, draw or skip, after the frame). `GameData::poll_levels` waits for pending level builds when a flag says so.

## Tests

- Fork: the scenario determinism runs of d.idle (same seed and steps, identical dumps) and the Gate 1 / Gate 2 measured runs were built on it (S: README-DIDLE, docs/d2d-determinism.md in the bot repo). No upstream-style unit test exists for the clock itself (a small one would be part of the PR: step 5 advances 5 frames, timescale 4 runs 4 virtual ms a real ms).

## Files touched (fork diff vs upstream main)

`apps/d2d/lockstep.{hpp,cpp}` (new), `apps/d2d/main.cpp`, `apps/d2d/CMakeLists.txt`, `components/devctl/devctl.{hpp,cpp}` (a deferred reply), `components/game/gamedata/gamedata.{hpp,cpp}` (wait for level builds). About 300 lines.

## Commits (private remote, pushed)

`e0f3401b1` (the lab patch set port: clock, step verbs, dump, click modifiers; one commit), `384c0ffd9` (stat writes applied at a step boundary, test side).

## Risk and maintenance

- Off by default; with both flags off the loop is unchanged apart from one branch per frame (U: not measured on upstream).
- Touches the main loop's timing seams, which upstream changes often; every rebase has re-applied it so far (S: rebase rounds 2026-11-13 to 2026-11-28).
- The level-build wait changes when a level appears in lockstep only.

## Completeness

Built and used: every d.idle lab run and gate since 2026-11 (S). Tested: by the fork's determinism scripts, not by a ctest of its own (U for a unit test). Live: d2d only (no game.exe side).

## Offer, not request

This is d.idle tooling. If the maintainer prefers upstream to stay free of it, the fork keeps carrying it; nothing in d.idle depends on it being upstream.
