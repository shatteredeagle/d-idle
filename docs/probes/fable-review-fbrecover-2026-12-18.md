# Review D: recovery and town flows (Fable, 2026-12-18)

> status: review, docs only (card fbrecover, TASK-75050). Read-only: no run, no game, no Go, no knob changed. Tags: V = verified (how is said), S = secondary, U = unverified. Proposed cards are text only; nobody has filed them.

## Short answer

1. The corpse is not lost. In the three GK Sorceress runs the fresh-game town pickup returned the worn set 192 times out of 192, about 5 wall seconds after the reset, and the bot logged every one of them as `corpse: not found in town, giving up` (V). The "19 worked, 58 failed" figure for seed 6150 is the split of the corpse decision (`retrieve` true 19, false 58), not an outcome.
2. The field corpse run never works: 0 of 142 attempts returned gear, 5 deaths happened on the way (V). It is pure cost in front of a reset that always works.
3. The largest stall is not a loop: the goal manager's death hold parks a level goal in town with nothing to do for 30, 60, then 120 game minutes. 3642 of 9133 game minutes (40%) of the three runs are this idle (V).
4. One real loop: after a town trip the hero goes back through its portal into a guarded zone with no portal scroll, the guard orders it out, the way out is a shut door, and the guard exit is retried about every 4 game seconds until a kill drought or a pack ends it: 347 tries, 314 failed (V).
5. Recovery is a pile, not a flow: one priority chain in `step` with nine watchdogs around it, 13 places that create a town trip, 13 that build a full chore plan and 14 that start a new game. The order after a death (chores naked, field run, gold sweep, reset, pickup, second chore round) is the visible result.

## 1. Data and method

- Logs: the night cache `night-2026-12-18/GK/level.fresh-andariel-sorc-b-recert-<seed>/out/*.bot.log`, seeds 6150, 6151, 6152 (655,482, 908,516 and 628,437 lines). `GK-6150:108787` means line 108787 of that bot.log. Times are wall clock; one `minute` line is one game minute.
- Counts are `grep` on the message text plus short awk passes over the matched lines (scratch only, not in the repo). Each count names its marker so it can be rebuilt.
- Code read on the branch base (`origin/main` six merges behind at the time of writing): `internal/bot` (loop.go, death.go, corpsereset.go, farmreset.go, routeguard.go, tripreturn.go), `cmd/d2bot/corpsewire.go`, `internal/d2dinput/pacer.go`, `internal/goals/manager.go`, `internal/questboard/exec.go`.
- The runs predate the merges of restockloop, lifereenter, liferespawn and portalfix; nothing here measures those fixes.
- Not read: the Paladin arms, GS and GL arms, the `.jnl` journals. The restock stall of GS 6130 is taken from its card (S).

## 2. The state machine as the code has it

`Runner.step` (`internal/bot/loop.go:84-174`) is one priority chain, top wins:

```
game lost -> goal change (recycle) -> stuckCheck escalate -> not in game
-> dead: deathWait (Esc, death policy: spiral ban, repeat-site ban, self pause)
-> townStall, townLoop (counters) -> fieldStall -> campaignStall -> droughtCheck
-> recovery open and not paused: finishRecovery
-> corpseTownStep (pending pickup, else the one-a-minute corpseSweep)
-> resetStep -> no goal: idle -> noProfile park -> errorWait -> guardedExit
-> paused: hazard or pausedFight -> runGoal (trip, chores, board, farm)
```

After a death (`internal/bot/death.go:429-561`), in this order:

```
respawn
 -> corpse decision (retrievalDecision, 12 refusal branches; "no goal" overrides)
 -> chores "after death" in town, hero still naked (poverty plan when retrieve=false and gear is missing)
      fails 5 times -> given up (restockloop)
 -> retrieve=true: up to bot.corpseRetries field runs back to back, inside one call
 -> gold sweep (or skipped)
 -> not retrieved and the body is worth chasing: resetForCorpse = walk home, fresh game
 -> death record closed, recovery closed
next ticks, new game:
 -> corpseTownStep: click, 3 s load grace, 3 counted tries, "giving up"
 -> queued trip "poverty rebuild after failed retrieval" (death.go:521)
 -> goal resumes, or the death hold of the goal manager (section 4)
```

Verdict (S, from the read): each box is reasonable alone; the order is an accident of history. The reset was added behind the field run as a last resort (corpsereset.go:12-16) and is now the only path that works, yet it runs last, after the hero has shopped naked and after a walk that cannot succeed. Entry points (V, `grep` over non-test files of `internal/bot`): `&trip{` 13, `fullChores(` 13, new-game call sites 14, `ToTown(ctx)` 17. Watchdogs that can interrupt or reset: stuckCheck, townStall, townLoop, fieldStall, campaignStall, drought, the farm thrash cap, restockMaxFails, the trip cap.

## 3. How often each recovery path runs and succeeds (V, three GK runs)

| Path | Marker | 6150 | 6151 | 6152 | Success |
|---|---|---|---|---|---|
| Deaths | `character died` | 77 | 70 | 53 | |
| Decision retrieve=true | `corpse decision` | 19 | 20 | 12 | |
| Decision false: crowd spot | same, `why` | 17 | 16 | 10 | |
| Decision false: no goal | | 15 | 12 | 10 | |
| Decision false: spot run limit | | 11 | 12 | 5 | |
| Decision false: boss | | 8 | 6 | 9 | |
| Decision false: spiral ban | | 5 | 3 | 6 | |
| Decision false: second death | | 2 | 0 | 1 | |
| Field run tries | `corpse attempt` | 51 | 57 | 34 | `retrieved:true` 0 of 142 |
| of these, reached the spot | `ok:true` | 24 | 20 | 16 | gear back 0 of 60 |
| Deaths during a field run | `retrieving` with no `attempt` | 3 | 1 | 1 | |
| Reset for the corpse | `corpse: abandoned, resetting` | 73 | 67 | 52 | |
| Town pickup booked | `corpse: recovered in town` | 0 | 0 | 0 | 0 of 192 |
| Town pickup in fact | `worn set changed` growing before `giving up` | 73 | 67 | 52 | 192 of 192 |
| Deaths with no reset (gear stays out) | death after a death, no reset between | 4 | 2 | 1 | |
| Gold sweep run / skipped | `death: gold sweep` | 3 / 40 | 3 / 34 | 2 / 29 | picked 7153, 0, 0 gold |
| After-death restock given up | `restock after death given up` | 0 | 0 | 0 | |
| `npc visit failed` | | 1 | 0 | 2 | restock stall not seen here |
| Poverty rebuy calls / with spend / gold | `poverty rebuy` | 78 / 14 / 2169 | 70 / 11 / 1516 | 57 / 3 / 1524 | |
| Trip "poverty rebuild after failed retrieval" | `state` activity | 16 | 19 | 11 | follows a pickup that worked |
| Guard exit, no portal | `guard: leaving guarded area N first (no town portal)` | 135 | 152 | 60 | failed 127, 135, 52 |
| Kill drought new game | `kill drought` | 4 | 5 | 2 | |
| New games | `new game requested` | 85 | 79 | 67 | 77, 70, 61 from farmreset.go:283 |
| Save-and-exit escapes | `relaunch` chicken / leave | 50 / 14 | 49 / 18 | 30 / 11 | |
| Death hold of the goal | `goal_paused` | 15 | 14 | 10 | |
| Idle game minutes | `minute` with step `Stopped` | 1535 of 3189 | 1172 of 3424 | 935 of 2520 | |
| Belt drag failed | `belt: move failed` | 62 | 75 | 46 | 43, 38, 17 between death and gear back |
| Active minutes with pack + stash gold under 100 | `minute` | 864 of 1654 | 1316 of 2252 | 907 of 1585 | |
| Field minutes with no portal | `minute`, `hastp:false`, not town | 369 | 502 | 262 | |

Wall cost per death: death to gear back 12.8, 10.9, 14.3 s mean; the reset and pickup alone 5.2, 4.8, 4.9 s; a field run episode 5.5 to 7.0 s (V, timestamp differences).

## 4. Ranked findings (top 5)

### F1 (high). The town pickup works every time and is booked as a failure every time

- Evidence V: GK-6150:108787 to 108801. New game at 22:37:00.083; `worn set changed` from empty to seven items at 22:37:05.011 in state recovering; `corpse: not found in town, giving up tries 3` at 22:37:05.154. Same shape in all 192 resets (awk pass: a growing worn set between `abandoned, resetting` and `giving up`: 73, 67, 52; none without).
- Cause, V by code read: `corpseTownStep` succeeds only on `found && after > before` (`internal/bot/corpsereset.go:131`). `TakeCorpse` returns found only when its settle loop sees the body gone (`cmd/d2bot/corpsewire.go:54-62`), and that loop waits on a wall-clock timer (`corpsewire.go:29-36`). Under lockstep the game moves only when the pacer steps it (`internal/d2dinput/pacer.go:86-131`), so nothing changes during the wait and the click reports false. The gear arrives on the next stepped pause (the load grace, `corpsereset.go:140-142`); from then on no body is listed, `found` stays false, and each look counts as a try (`corpsereset.go:144`). S: that no other goroutine steps during the wait (41 log lines in the 2.3 s of a waiting try against hundreds per second otherwise). U: a free-running game, where the wall wait may work.
- What the wrong booking costs (V unless tagged): the death record says abandoned for a body that came back (`death.go:545-547`), so the retrieval statistics, `gearCorpse` and the "older body" branch read false history; `afterTownPickup` never runs (no item baseline, no buff: `corpsereset.go:173-183`); the trip queued at `death.go:521` runs a second chore round named poverty rebuild with the hero fully dressed (16 times in 6150); the owner-facing number reads 0% for a path at 100%.
- Recommendation: in `corpseTownStep` treat `equipCount(snap) > before` as recovered before any click and after any click whatever `found` says; an empty corpse list after the grace with no gain is the only "not found". Move the settle wait of `TakeCorpse` onto the env clock (the pacer) so it steps the game. Expected effect: the log and the death record match the game; the 46 chore trips named poverty rebuild after a pickup that worked go away. Risk: low; `before` is the worn count at the reset, so a chore that equips stash gear before the click could read as a pickup (the click runs before the chores in `step`, so U but unlikely).

### F2 (high). The goal manager's death hold idles a level goal for up to two game hours

- Evidence V: `Reach level 30: paused after 5 deaths; resumes at ... or on the next level up` then `Resumed after a rest` (15, 14 and 10 pauses). Idle blocks by `minute` lines with step `Stopped`: 30, 59, then twelve of about 120 game minutes in 6150; 1535 of 3189 game minutes there, 1172 of 3424 and 935 of 2520 in the other two.
- Cause, V by code read: `internal/goals/manager.go:363-386`. After `MaxDeaths` (5, `internal/goals/settings.go:16`) the goal rests 15 minutes doubling to 2 hours. A goal of another type gets a reach-level goal to farm first (`manager.go:384`); a level goal gets nothing, so "or on the next level up" cannot happen and the hero stands in town. Nothing changes during the rest: same level, same kit, same road. Every 5th death also makes the corpse decision read `no goal` (37 of 199 decisions).
- Consequences: this is the "47% of game minutes in town" left open in `docs/probes/sorceress-deaths-2026-12-18.md` section 7 (V). Every rate per game minute from these runs is diluted by it (S): 173 road deaths happened in the active part only. In a lockstep lab the wall cost is small (a 120-minute block steps through in about 3.5 wall minutes); for a player on a real clock it is two hours of nothing.
- Recommendation: a held level goal keeps working below the place that killed it: ban the death areas for the length of the rest and farm the highest allowed zone, as the non-level branch already does. Cheaper arm test with no code: `maxDeaths` 0 in the lab settings for one arm. Expected effect: up to 40% more played game minutes per run, more levels before the next try at the road. Risk: medium, and it is a rule the owner set ("nobody may be there"), so it needs the owner's word; more play also means more deaths per run in absolute numbers.

### F3 (high). The field corpse run cannot succeed and runs in front of the reset that does

- Evidence V: 142 `corpse attempt` lines, `retrieved:false` in all; 60 of them `ok:true` (the walk reached the spot). Tries two and three of an episode take 2.3 wall seconds each, which is the settle wait of F1, with the hero already in the area and hostiles near (GK-6150:108703 to 108785, `hostileNear 14`). Five deaths happened on the way. The earlier Paladin read gave 0 of 34 (S, comment at `corpsewire.go:41`).
- Cause: U. The click is accepted and the body is not taken; the wall-clock settle makes every try read false, but the gear does not arrive later either (the worn count stays flat across the three tries). Candidates: the next move command cancels the pending interact (`loop.go:1456-1472`), or the body is out of reach behind the pack.
- Around it, V: the chores run before the reset with the hero naked (`death.go:456-470`), so potions are bought and dragged for a belt that is on the body (98 of 183 failed belt drags fall between a death and the gear coming back), and a poverty plan is used whenever the decision is false and gear is missing (`death.go:462-464`): 205 rebuy calls in the three runs, 28 with a purchase, 5209 gold, about one call per death (U: how many of the 28 fall before the pickup and how many in the second chore round after it). Active minutes with under 100 gold are above half in all three runs, so this gold matters.
- Recommendation (the cheapest change that removes a failure class): on a backend with a cycler and a corpse click, go respawn, reset, pickup, then one chore round, and skip the field run while its success stays at zero. One knob keeps the old order for the original game. Expected effect: no deaths on corpse runs (5 here, 8 in the deaths doc), no naked chores, no poverty purchase after a death, about 6 wall seconds less per retrieve=true death. Cost: the gold pile at the death spot is forfeited; it was nonzero at 12 of 200 deaths (`lostGold`), and the sweep collected 7153 gold in three runs, all in 6150. Risk: low to medium; every death then costs a fresh game, which is already true for 192 of 200.

### F4 (medium). Back through the portal into a guarded zone with no scroll: the guard exit loop

- Evidence V: GK-6150:445271 to 446304. Town trip by the last scroll, 40 to 55 gold, no scroll bought; five seconds later the hero is in Catacombs 1 with `tp:0`; `guard: leaving guarded area 34`, then 33; portal `no portal source (empty)`; walk home refused, `cause=door_far_side: level 32 from 33`; `action failed what=guard exit`; repeat. 347 guard exits for "no town portal" in the three runs, 314 failed, every failure with `door_far_side`. An episode ends after about 8 game minutes with `kill drought` and a new game (GK-6150:596402 area) or earlier when a pack arrives (two of the three episodes read ended in a fight at no potions).
- Cause: V that `guardedExit` has no ending of its own (`internal/bot/routeguard.go:403-433`: portal, then walk, then error, and `step` calls it again). U for the way in: `portalLandsBurned` skips the "area not allowed" test when the trip returns to the zone it left (`internal/bot/tripreturn.go:17`); whether `gateField` (`internal/bot/goal.go:804`) should have caught it was not read.
- Recommendation: (a) the trip's return asks the route guard for the landing zone also when it equals the zone left, and stays out when the kit is the reason; (b) `guardedExit` after two failures with nothing hostile near uses the existing leave-and-re-enter (`noPortalLeave`, `goal.go:2230-2239`) instead of waiting for the drought. Expected effect: 314 failed actions and most of the 11 drought resets gone; fewer fights at an empty belt in the Cathedral. Risk: low; (a) may send a broke hero to a field it can farm, which is what the gate intends.

### F5 (medium). A second death on the way leaves the gear in the field with no reset

- Evidence V: GK-6150:215369 to 216278. Corpse run, second death eight seconds later, new body worth 0, decision `no goal`, no `abandoned, resetting`. `gear gate: farming the first field` with 0 gold; the first single item returns at 23:11:51 and the set at 23:15:03, 4.4 wall minutes later (about 35 game minutes at the pace of that hour). Seven such deaths in the three runs.
- Cause, V by code read: the reset needs `corpseWorthChasing(rec)` (`death.go:527`, `609-612`), which prices the newest body; after a second death that body is empty and the dressed one is older. The standing sweep (`corpsereset.go:206`) only helps once some other new game happens.
- Recommendation: when the hero is naked and the death log holds an unretrieved body with gear younger than `gearCorpseAge`, reset for it whatever the newest body is worth. Expected effect: seven naked stretches per three runs removed. Risk: low.

## 5. Lower findings

- L1 (low, U). `startFreshGameDiff` returns nil without a new game when one is in flight or ended under 5 s ago (`internal/bot/farmreset.go:272-281`); `resetForCorpse` then leaves the pickup pending in the old game and it burns its tries (`corpsereset.go:94-98`). Not seen in these logs (0 `fresh game ignored`).
- L2 (low, S). restockloop: the fix reads right. `restockMaxFails` counts failed actions, and a failed chore inside the plan is not a failed action (`chore failed step belt` goes on), so the cap is reached only by a hard failure; fine. A self pause that the owner must lift keeps the recovery open for as long as the pause lasts, by design.
- L3 (low, S). lifereenter uses a tick gap of 5 s as the re-entry signal; the card says a fresh process has no grace. These runs make 67 to 85 new games each, so a frame field or "stats read this entry" is the sturdier signal. Not measurable here (logs predate the fix; 6150 shows 3 zone entries at life 0 and 2 `life-zero-alive` hits).
- L4 (low, V). The belt item is lifted to the cursor and put back several times in a row during chores (`worn set changed` with slot 8 leaving and returning, GK-6150 23:15:03 to 23:18:34, repeatedly). Not traced.
- L5 (context, V). Gold: shop spend 100,815, 128,141 and 94,864 against sales of 139,939, 178,782 and 124,511 (`town budget` by chore). The hero is under 100 gold for more than half of its active minutes. Potion use is review C's ground; here it only explains why a 90-gold scroll is missing 369 to 502 field minutes per run.

## 6. Proposed changes, in the order I would run them

| # | Change | Expected effect | Risk |
|---|---|---|---|
| 1 | F1: book the pickup by the worn count; settle wait on the env clock | Truthful log and death record, buffs after pickup, no second poverty chore round | Low |
| 2 | F3: reset first, chores after, no field run on the d2d backend (knob) | No corpse-run deaths, no naked chores or poverty buys, one chore round per death | Low to medium; forfeits the death-spot gold |
| 3 | F4: guard the portal return; bounded guard exit | 314 failed actions and about 11 drought resets per three runs gone | Low |
| 4 | F5: reset for an older dressed body | Seven naked stretches gone | Low |
| 5 | F2: a held level goal farms below the death areas | Up to 40% more played game minutes | Medium; owner rule |

## 7. Proposed cards (text only)

**corpsebook: the town corpse pickup is booked by the worn count** (lane-bot)
- owns: `internal/bot/corpsereset.go`, `internal/bot/corpsereset_test.go`, `cmd/d2bot/corpsewire.go`, `cmd/d2bot/corpsewire_test.go`
- acceptance: (1) a pickup whose gear arrives one step after the click logs `corpse: recovered in town`, clears the pending state without counting a try and runs `afterTownPickup`; test for Sorceress and Paladin; (2) the settle wait uses the env clock, test with a stepping fake that the body is seen gone inside one call; (3) the death record of that death reads retrieved; (4) the trip queued for a failed retrieval is dropped when the pickup worked; result says merged, not verified live, and names the log line for the lab check.

**corpseorder: reset first after a death on a backend that can** (lane-bot)
- owns: `internal/bot/death.go`, `internal/bot/death_test.go`, `internal/env` knob file of the bot group, `docs/knobs.md` (generated)
- depends on: corpsebook
- acceptance: (1) with a cycler and a corpse click present and the knob on, the order is respawn, reset, pickup, chores; no field run, no poverty plan before the pickup; two-class test; (2) knob off keeps today's order; (3) a pickup that truly finds nothing falls back to the poverty rebuild once; (4) lab check named: share of deaths with `recovered in town`, deaths during `Retrieving the corpse` equal to zero.

**guardexitloop: no return into a guarded zone without the kit, and a bounded guard exit** (lane-bot)
- owns: `internal/bot/tripreturn.go`, `internal/bot/routeguard.go`, their tests
- acceptance: (1) a trip whose return zone equals the zone left and is refused by the route guard for the kit does not take the portal back; two-class test; (2) after two failed guard exits with nothing hostile near the hero leaves and re-enters the game, logged once; (3) lab check named: `action failed what=guard exit` per run.

**corpseolder: reset for the dressed body after a second death** (lane-bot)
- owns: `internal/bot/death.go`, `internal/bot/death_test.go`
- acceptance: a naked hero whose newest body is empty and whose death log holds a younger-than-limit unretrieved body with gear resets for it; two-class test; no reset when no such body exists.

**deathholdfarm: a held level goal keeps farming below the death areas** (decision card first, then lane-bot)
- owns: `internal/goals/manager.go`, `internal/goals/manager_test.go`
- acceptance: (1) owner decision recorded (idle rest, farm below, or no hold in the lab); (2) if farm below: during the hold the death areas of the hold are banned and the level goal runs; the hold still ends on a level up or the timer; (3) arm test named: idle `minute` share per run.

## 8. Not checked

- Why the field click does not take the body (F3 cause).
- Whether the original game needs the same pickup fix (the wall wait may behave there).
- The Paladin runs, where the body holds a weapon the class cannot fight without.
- Every expected effect is a judgment from these three logs (U) unless tagged V; none was run.
