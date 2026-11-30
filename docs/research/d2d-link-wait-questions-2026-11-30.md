# Questions for the d2d fork owner: Barracks neighbours never link (seed 12)

Author: Claude (agent linkfork). > status: DRAFT, private; nothing is posted anywhere without the user's go. Classic 1.14d, lab d2d lockstep. Tags: V = read in the bot logs or code of this tree (see [pal-seed12-deaths-2026-11-30.md](pal-seed12-deaths-2026-11-30.md)), U = inference or not checked. D2R is not involved.

## What we see (V)

- Paladin row `loadout.paladin-example-clone`, seeds 11 to 13 (run of 2026-11-30, lab d2d `rebase-20261130-d7e6d776-linuxbuild`): on arrival in the Barracks (area 28, from the Outer Cloister, area 27) the bot's reader polls the neighbour list every 500 ms wall and steps the game through the pacer `Sleep` (`internal/d2dworld/world.go`, `waitLinked`, wait 60 s wall = about 660 virtual s, ratio 11).
- Seed 12: 12 of 12 arrivals read `0 adjacent entries, 3 levels not linked yet`, and the wait ends `link wait over after 1m0.00xs ... 3 levels not linked yet (pending 3, linked [27])` (about 5,000 polls). Only level 27 is ever in the list. A Sorceress run on the same seed 12 shows the identical lines (V).
- Seeds 11 and 13: `1 adjacent entries, 0 levels not linked yet` at the first poll, arrival near (6,175); seed 12 arrives at (292 to 297,111).
- Cost on our side: the bot idles during the wait; 8 deaths in 12 visits (Paladin). The bot side is being fixed on branch `agent/linkwait` (wait ends on danger, optional idle cap), which does not answer the fork question.

## Questions

1. What differs between seed 12's Barracks and seeds 11/13? Is the arrival entry (296,111, a different edge/room of the level) what decides which neighbours get built, or the layout seed itself? (U: the layout; V only that the lines differ.)
2. Does linking a neighbour level need player movement, or only game ticks? The code comment says a lockstep game links only while stepped (V live earlier: 80 s wall with no step linked nothing); here it is stepped (5,000 polls, about 660 virtual s of ticks) with the hero standing still. Is there a position, room-activation or "player near the edge" condition?
3. Is 30 to 100 s wall (U: the range the brief names; no source read here) legitimate for the room builder, or a symptom (a queue, a retry, a lazily built act-1 level only built on approach)? Is there a bound after which the fork gives up and never links?
4. Is "not in the neighbour list" the same as "not built"? Could the level exist but the list verb (`Nearby`) omit it (U)?
5. Does the Outer Cloister to Barracks entry have a second arrival tile that links at once (the Jail 1 route reached area 29 once in the same run, V)?

## Evidence we can supply

- Bot logs of seed 12 and 11/13 (`*.bot.log`, `d2dworld:` lines), the d2d lab binary id and args of the run, the character save (played clone, hero set `pal-canary-clvl20`, EARNED), seed numbers.
- Wanted from the fork side (U whether available): the d2d log for the Barracks load on seed 12 (rooms built, neighbour levels queued, timing), and the neighbour-list verb output at the first and the last poll.

## Minimal repro from the bot side (nothing pushed; on the worker host)

1. Build the bot on this tree, then run one scenario, one seed, no parallel runs (docs/process/proving-ground.md):
   `labrun <builder> --lane long --detach --notify --pull provingground-out -- tools/provingground/run.sh -id loadout.paladin-example-clone -class Paladin -seed 12 -parallel 1`
   (`PG_D2D_BIN` = the lab d2d under test; the bot passes `--d2d-linkwait 60s`, `cmd/d2scenario/run.go`.)
2. Grep the bot log: `grep -E "arrived in level 28|link wait over" <out>/*Paladin_12.bot.log`. Expect the first arrival within about a minute of the run start (V in the 2026-11-30 run, the clone starts at the Outer Cloister; U whether a fresh character needs a longer walk).
3. To isolate the fork: run the same row with seed 11 (control, links at once) and compare the d2d log of the two Barracks loads. To check the movement question, run seed 12 with `--d2d-linkwait 0` (no idle wait; the pending retries of `Update` look again while the hero moves) and see whether the neighbours link (U, not yet tried).
4. The Sorceress row on seed 12 gives a second hero with the same lines, so class and kit can be ruled out.

Not verified live by this note: no game or d2d was run to write it.
