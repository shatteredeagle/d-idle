# Town Portal cast under attack: game.exe 1.14d, d2d fork, our bot (decomp-queue row 25)

> status: finished 2026-12-26 (agent decomprow-25, Sonnet). Offline, reading only; the oracle part was already run by earlier cards (decomp28 Q5, row 2). Nothing pushed or posted. Tags: V read (disassembly, this run), V run (game.exe's code under unicorn, an earlier record named), S (an earlier record of ours or the fork source, named), D (MPQ table), I (inferred), U (unverified).

route: read (settled by reading plus two earlier V run records; no new oracle needed)

## Verdict

1. A hit does NOT interrupt a Town Portal cast in game.exe (S: decomp28 Q5, V run 14,400 cases). This run re-reads the single get-hit path and finds the same gate (Q1). The queue premise "does game.exe interrupt a TP cast when the hero is hit" is answered no; the guard's old reason is already marked false in `internal/resource/castguard.go:9`.
2. The bot's own path (right-click the tome or scroll in the pack) has NO cast at all: the portal opens on the tick of the click, in any player mode (S: town-portal-trace.md Q2, V run 108,000 cases). The current lab fork does the same (V read of its source, Q3), so the bot's busy-mode wait is stale (B1).
3. game.exe has no rule about hostiles near or low life for casting or entering a portal. The only refusals are listed in Q2. Whether to cast under attack is the bot's risk policy alone; the exposure is the walk to the portal, not a cast.

## Q1 does a get-hit interrupt the cast (V read, S)

- The hit-recovery decision FUN_0057cb00 (`DAMAGE_ShouldSkipHitRecovery`) returns "skip" (1) for state 1, a record total under 256 in 256ths, i.e. under 1 life (`cmp [ebx+0x4c],0x100` 0x57cb2e), and damage under max life / divisor (1/8, 1/16, 1/32, 1/64 by hit class; the table at 0x57cbf8), with rand(2) / rand(4) dampening between (0x57cb95, 0x57cbbb). Otherwise it answers get-hit. A player is always "get-hit" past those tests (the monster-only test FUN_0046c140 at 0x57cbda is skipped for type 0, `cmp [ebx],1` 0x57cbcd).
- The get-hit mode is set by FUN_0057cee0 -> FUN_005809d0 (0x57d394, type 4). FUN_005809d0 asks FUN_0057edd0 and then the mode gate FUN_0057eec0 (0x580a1c) before it calls the mode setter. That is the gate decomp28 Q5 ran: with the used skill a Town Portal (219 / 220) or Identify row and the cast running, the new modes accepted are {0 death, 7, 8, 10, 11, 13, 18}; get-hit (4), block (9) and knock-back (19) are refused (S, V run). So no hit can cut the cast; only the unit's own next attack or cast, and death, end it.
- Low life changes nothing: the divisor is of MAX life (FUN_00625d10 at 0x57cb39), and a hit that kills ends the cast by death only.
- What the cast costs: the skill-bar cast (skills 219 / 220, srvdofunc 113, anim SC, FUN_005bf3d0) opens the portal at the SC action frame; Sorceress SC lasts 13 ticks at 0 FCR, 12 at 9, 11 at 20, 10 at 37 (S: cast-trace-gameexe.md, V run); the action frame is earlier than the end (about 7 ticks for FCR 0, S: town-portal-trace.md Q3, d2d side). The tome / scroll click path skips the cast (Q3).

## Q2 the real rules for casting and entering (V read, S)

| Step | Rule | Address | Tag |
|---|---|---|---|
| Click on the tome / scroll in the pack (C->S 0x20) | refused only in state 0x36 (`uninterruptable`, States.txt 54), modes 0 DT, 0x11 DD, with an item on the cursor, in town, on level 0x88 (Uber Tristram), for an empty tome (stat 0x46 <= 0), a non-player. Any other mode, hit, block, attack, cast: allowed | FUN_0054d750 / FUN_0057eec0, FUN_0055e170, FUN_005be290 | S (town-portal-trace.md, V run 108,000 cases) |
| Opening | nearest free spot size 3 mask 0x3e01 from the caster, old pair closed first, twin in the act town | FUN_0056d130, FUN_00535430 | S |
| Object | OP 15 frames at FrameDelta 200 (768 ms), then ON; OperateRange 2 | objects.txt 59 | D, S (upstream objects.md) |
| Entering (OperateFn 15) | refused only when the player's hostility time (player data +0x160, set by player-vs-player hostility) is within 5000 ms of now (`0x5848b7..0x5848e5`: `+0x1388` against the tick count, refusal message 0x13), and for another party's portal; nothing about nearby monsters or the hero's life | FUN_00584870 | V read; the field's meaning is I (S: upstream objects.md says "not in single player") |
| Does entering wait for the 768 ms OP animation | not read: no mode test found in the first 90 lines of FUN_00584870; the generic object operate gate was not read | FUN_00584870 | U |

## Q3 d2d (S + V read of the fork source at 8bcc0825a, `components/game/world/travel.cpp:613-640`)

`World::read_portal` now opens "on this tick, no cast, whatever the player is doing", refuses for town, level 0x88, dead, `uninterruptable()` (state 0x36) and a held item, and for an empty tome; charge spent only when the portal opened; old pair closed first. This is game.exe's rule (the deviations D1..D4 of town-portal-trace.md section 2 are fixed in the fork: PR #149 family). Entering: `use_portal` (travel.cpp:739) takes the player when within 2 cells, closes the pair when the owner returns; it has no 768 ms OP wait (U for game.exe, see Q2). The skill-bar cast (skill 220) remains the SC cast.

Whether the lab binary the bot runs is built from this source: U (docs/d2d-fork.md names branches, not this commit; the drill below decides).

## Deviations (d2d against game.exe)

| id | game.exe | d2d | Tag | Differential |
|---|---|---|---|---|
| D1 | none known for the click path | same | V run + V read | exists (tools/emu/tome_use.py, 108,000 cases) |
| D2 (open) | entering during the OP animation: U | enters at 2 cells at once | U | build: run FUN_00584870 and its operate gate for a portal object in mode OP vs ON; oracle = the transfer happens or not; needs an object / mode cell in tools/emu (lane-lab) |

No PR candidate: no proven deviation.

## Bot findings (described, not changed)

- B1 `cmd/d2bot/d2dwire.go:281-295` (`portalIdleWait` 2 s, `busyPMode`, `errPortalBusy`) and the copy in `cmd/d2drill/portal_copy.go:26`: the bot waits up to 2 s for the hero to leave get-hit / attack / cast / block before clicking, because "d2d drops the click" (comment cites the old trace). On game.exe and on the current fork source the click is never dropped in those modes; the wait spends up to 2 s under attack (the very time the guard is trying to save). Only the old upstream (f8aab0e8) dropped it. U which binary the lab runs; if it is the rebased fork, the wait is pure loss.
- B2 `internal/env/tuning_bot.go:222` (`bot.portalCastMs` 2000 ms) and `internal/resource/castguard.go:20` (`ExposureSec` = cast + walk): the exposure counts a 2 s cast, but the pack click has no cast (0 ticks, S). The cast term should be ~0 for the click path (keep it for a skill-bar cast; Sorceress SC 13 ticks = 0.52 s at 25 ticks/s with 0 FCR). The 2 s median from the lab read (docs/research/threatobs-refusals-2026-12-25.md, quoted in the knob row) is cast-to-town wall time (click, walk, area load), not a cast. The guard therefore refuses on an exposure that is mostly the walk + load, not the cast; refusing "because the cast takes time" is wrong on game.exe, refusing because the walk and load take time is right.
- B3 `internal/resource/castguard.go:55-92`: no game.exe rule needs the guard: with a pack click the portal exists at once and the walk is the only exposure; an immediate click (no wait) minimises the damage taken, since nothing interrupts.

## What the bot and drills should expect

- Pack click with a charged tome or a scroll, any mode, a hit during the next ticks: `object 59` within 1 tick of the click, charge spent once, no get-hit cut; under 20 hits in a row still the same (decomp28 R3 recipe).
- Skill-bar cast: SC runs to the end of the animation even if hit; the portal appears at the action frame; a death ends it.
- Refusals that DO exist: empty tome, town, level 0x88, state 0x36, item on the cursor, dead; entering within 5 s of PvP hostility (single player: none).

## Drill recipe (lab; not run)

1. Fork verb `debug hit N` (docs/forkdbg.md) to force get-hits, character in mode 4, one spawned zombie adjacent: right-click the tome in the open pack. Expect object 59 on the click tick and quantity - 1; repeat with mode 10 (a cast) and mode 9 (block).
2. Time portal entry: after the portal appears, send the move into it at +0 ms, +300 ms, +800 ms; expect (U) refusal only before the OP animation ends if game.exe gates it; compare with d2d (it takes the player at once). This settles D2.
3. Which binary: run `dump` of the lab binary's commit (docs/d2d-fork.md) and test the busy-mode click at step 1; if the portal opens in mode 4 the lab fork has the fix and B1 is dead code.

## Matrix updates

`docs/research/sorc-skill-matrix.md` Town Portal row: add "pack click: no cast, opens on the click tick in any mode (V run, tome_use.py); skill-bar cast: SC to the action frame, not cut by a hit (V run decomp28 Q5); no hostile or life gate (V read)". No other matrix row changes.

## Glossary (missing terms for the coordinator)

"pack click" (the right-click of a tome or scroll in the open inventory, C->S 0x20) against "skill-bar cast" (skills 219 / 220).
