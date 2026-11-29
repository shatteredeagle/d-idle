# Draft (local, NOT posted): "Input verbs: select, repair, menu choose, buy, sell, waypoint, portal, pickup, skillhold" (fork feature F9, offer)

> status: 2026-11-29 (card upstreamindex, TASK-1243). Draft only: an offer, not a request. Nothing pushed or posted. Beyond game.exe (an input path). The fork's doc marks these "fork only, nothing goes upstream without the owner's go": this draft is how the owner decides. Commits on the private remote, branch `didle/integrate-20261129` (tip `1475e4828`). Tags: V, S, U. Index: [../MAINTAINER-INDEX.md](../MAINTAINER-INDEX.md).

PR title (if wanted): `devctl: input verbs that send one client message each (select, repair, menu choose, buy, sell, waypoint, portal, pickup, skillhold)`

## What it is and why

Each verb is one client-to-server message of the game protocol, sent the way the pointer handler sends it and reaching the same World handler a click reaches; it answers JSON and names the cause of a refusal first (closed panel, no gold, no space, wrong level). New ones: `cmd select` (also sets the skill bar button, which fixed a one-frame flip-back the old path had), `cmd repair <item|-1>`, `menu choose <text>` (an NPC menu line without a pointer), `buy`, `sell`, `waypoint`, `portal`, `pickup`, and `cmd skillhold` (a skill held on one hand for N game frames, one use message per world tick, as a held mouse button sends).

d.idle uses them to play without pixel coordinates. Each was checked by a differential against the click path (same seed, same state after): 0 differences for select, use, cast and the second set (S, the fork's docs). Others: tests, front ends without a mouse (pad, voice), bots.

## Interface

No flag (they are messages a real client can send). `caps` lists `input.select`, `input.repair`, `input.menu-choose`, `input.use-item`, `input.cast-unit`, `input.cast-point`, `input.cast-hold`, and the second set. Replies: one JSON object per verb.

## Tests

`tests/input_verbs_d2d.py`, `tests/input_verbs2_diff_d2d.py`, `tests/input_cast_tp_diff_d2d.py` (differentials). Not all ran on `1475e4828` (U; the integration run lists only part of the fork set). Open: the repair and menu-choose differentials never reached a vendor in the headless test (S: fork-requests 2026-11-28, F1).

## Files touched

`apps/d2d/devctl/verbs.hpp`, `apps/d2d/devctl/world_verbs.hpp` (new), `apps/d2d/session/update.cpp` (`menu_choose`), tests. About 1,300 lines with tests (the differentials are most of it).

## Commits (pushed)

`cef4abfd3`, `a34f86550`, `fe4879114` (select, repair, menu); `f79fad3f1`, `dc005bea3`, `97ea18772`, `040738d20`, `5b2021017`, `528f36234`, `77a11c02a`, `1b47a5ee1`, `1f3ef33fa`, `e382db55d`, `6b491ad6c`, `d85a74d56` (second set); `bd2140853`, `6853d4d28`, `b88f72bd6` (skillhold); `df517276a` (buy names the stock item by unit id after upstream's change).

## Risk and maintenance

- No rule changes; a protocol change upstream (as `cmd::Buy` on 2026-11-28) needs the verb to follow.
- `cmd select` sets the skill bar inside the verb (devctl), so the client's own walk code no longer sends the old button back a frame later. The client's update gains one hook, `menu_choose` (a line index taken instead of the one under the pointer).

## Completeness

Built; select, use, cast and the second set differential-tested (S); repair and menu choose not yet exercised at a vendor (U). Used by d.idle on d2d (S).

## Offer, not request

The maintainer may want none of this upstream; if any, `caps` and `menu choose` are the most general.
