# E2 Decision-layer map (architecture review evidence pack)

Repo: ~/code/d2lod-wt/coordinator at origin/main dd520187b5 (fetched, detached, nothing committed). Read-only. Tags: V = checked in code at the named file:line (or command output), S = read in a code comment or doc, U = not checked. Paths are under `internal/` unless stated. Timers named here are VIRTUAL (the bot clock); log timestamps are wall time (~15x compressed). I did NOT find bot.log files on this box, so the cause table is built from the code that emits each cause, not from log counts (U for frequencies).

Size of the layer stack (V, `wc -l`): internal/bot 130 non-test files / 30,468 lines; internal/combat 86 files / 17,869 lines; internal/boss 11,045 lines; internal/town 21,606 lines; internal/resource 6,066 lines; internal/arbiter 3,053 lines; internal/questboard+task 29,902 lines. Knobs: about 379 registered (281 `Key:` rows + 98 `k(` rows in env/tuning_*.go), 588 fields in the Tuning structs, 15 `retired_*` knob files, 73 files in data/darklaunch/, 36 `[dark-launch]` descriptions in tuning files (V, grep counts).

## 1. Layer diagram (who can cancel / veto / preempt / override whom)

```
                         ┌──────────────────────────────────────────────────────────────────────────┐
 L0 process/wrapper      │ Run loop + step()  bot/loop.go:27,81   (one decision, at most one action) │
                         └──────────────────────────────────────────────────────────────────────────┘
 L1 pre-action gates (step(), in this order, first true wins, returns):
    frozenStep 83 > gameEvent->gameLost 90 > new goal/betweenGoals 94 > stuckCheck->escalate 100 >
    notInGame 105 > invTick 108 > deathWait 118 > townStall/townLoop 121 > fieldStall 123 >
    campaignStall 126 > droughtCheck 129 > recovery finish 136 > corpseTownStep 138 > resetStep 141 >
    noGoal 145 > noProfilePark 147 > errorWait 150 > guardedExit 153 > paused (hazard/pausedFight) 162 >
    runGoalShadowed 173                                                   (all loop.go, V)
 L2 arbiter                runGoalArb bot/shadow.go:62: control knob bot.arbiterControl default 0
                           (env/tuning_bot.go:222), so the arbiter only shadows; with 1 it runs
                           survive/player/chores/claim/goldfarm/recovery hooks BEFORE the chain
                           (arbiter_control.go:20-60) and the chain is the fallback.
 L3 goal chain             runGoal bot/goal.go:27-155, first true wins (see 3.2): ~40 hooks
 L4 actions                r.do -> runAction loop.go:399,451 (action + a guard goroutine per action)
      L4a town trip        advanceTrip goal.go:657 (stages), Town.Chores town/chores.go:396
      L4b travel/sweep     travel goal.go:1401, sweep goal.go:1773, nav (own stuck ladder, own yields)
      L4c quest board/task boardStep/taskStep, questboard.Exec state machine
      L4d boss runner      boss/run.go:179 (own phases, own lines), run inside a runAction (bossRun flag)
 L5 fighter (combat)       Fighter.Clear/Kill, fight loop combat/fight.go:219; survival is step "1." of it
 L6 guard goroutine        guardOnce loop.go:1230, polled every bot.watchMs=50 (env/tuning_bot.go:217);
                           under a lockstep clock it runs on the acting goroutine (loop.go:1203-1220)
 L7 watchdogs              invariants.go (27 rows), stallCheck/fightStallCheck stallguard.go,
                           fieldStall fieldstall.go, campaignStall stall.go, stuckCheck observe.go:447,
                           escalate loop.go:709 (failsafe ladder), death policy death.go:154
```

### 1.1 Who can CANCEL the running action (guard, loop.go:1230-1333; first match wins, one cancel per look, then the guard goroutine ends)

```
 game event / menu left            -> cancel(*g) / errLeftGame        1234-1244
 fightStallCheck                   -> errFightStall                   1249  (stallguard.go:119, row fight-stall 120 s / 60 s)
 isDead                            -> errDied                         1253
 paused && safeToPause             -> errPause                        1257
 Fighter.Safety != none            -> safetyInterrupt{a}              1262-1284 (or reflex drink, no cancel)
 Resupplying && chores.outside     -> errLeftTown                     1286
 Resupplying && backField+hostile  -> errFieldCrowd                   1290
 droughtStage > 0                  -> errReplan                       1294
 replanCause (area/level)          -> errReplan                       1298 (held while engaged for level-up only)
 playerDue                         -> errPlayer                       1311
 checkpointDue                     -> errCheckpoint                   1315
 pointsDue                         -> errPoints                       1319
 tripDueNow                        -> errTripDue                      1323
 stuckCheck                        -> errStuck                        1327
```
Order of that list is the priority when two fire in the same guard look: the earlier line wins and the later ones are not even evaluated (V, sequential `return true`). Death > pause > SAFETY > chore-outside > drought > re-plan > player > checkpoint > points > trip > stuck. (Level re-plan and routine trips are additionally filtered by `engagedHeld`, engaged.go:30; `engagedAllow` lets survive, pause, player, area-replan, emergency trip and stall through; level-replan and routine trip wait up to bot.engageHoldMaxSec=120 s, V engaged.go:25,45-50.)

### 1.2 Who can VETO (suppress) a safety verdict before it reaches the key press

Rewrites/vetoes between the pure decision and the click, in order (all V):
1. `decideBase` combat/safety.go:278 (arrival > chicken line > portalEarly > danger(off by default) > crowd > farCrowd > rejuv > life drink/portal > mana).
2. `meleeCastGuard` safety.go:168 (replaces TownPortal by drink / chicken / CrowdAbandon when the cast is "too exposed").
3. `leaveTimeDecide` safety.go:209 (knob combat.leaveTime default 0, dark launch: replaces None/Drink by TownPortal).
4. `packDrinkWanted` fighter.go:379 (None -> DrinkLife).
5. `refillWanted` fighter.go:385 (TownPortal or None -> DrinkLife).
6. `softNoLeave` fighter.go:292 (Chicken -> TownPortal or None for softcore with a portal item).
7. `Fighter.Safety` returns; then in the guard: `noTP` veto loop.go:1263 (Ancients), `walkHomeNoScroll` loop.go:1266, `portalInFlight` veto 1269, `safetyDue` 800 ms same-action rate limit 1272/1391, `earlyExit` potion-burst (DrinkLife -> TownPortal after bot.potionBurstN=5 drinks in 20 s with >=3 hostiles, earlyexit.go:21-60), `reflexDrink` loop.go:1277 (sends the potion without cancelling), `armHard`/`forceIfLate` safetylat.go:140,158 (bot.reflexDeadlineMs 1000).
8. In `carryOut` loop.go:358: `earlyExit` AGAIN (361), then `Fighter.Act`.
9. In `drinkMode` fighter.go:467: refill visit (474), `drinkTooSoon` (477, potion gap 1000 ms / rejuv 300 ms), `healNow` same-tier effect gate (485), belt column choice, pack fallback (496).
10. Outside the guard, the fight loop `fight.go:311` calls `Fighter.Act` directly for the same verdict (second consumer).
=> at least 14 transformation points between the first life-percent read and the key press (V, count of the list above).

### 1.3 Other cancel/preempt relations

```
 Fighter fight loop (combat/fight.go) order inside one tick:
   1 survival Act (Safety)  > 1.4 stagedYieldNow (ErrStagedYield) > 1.5 mercPotion > 1a hardTick (Nightmare/Hell)
   > 1b abortFight (resource.AbortFight: portal/leave/flee) > 1c fightBuff > 1d interlude (gold grab)
   > 2 targets > castFirst > pinFight > preEngage (rest/drink/TownHeal portal/avoid) > rank > engage
   (fight.go:306-424, 420-470, V). "preempted_by" journal codes mark each (f.eng).
 Fighter -> bot: returns ErrTownPortal / ErrChicken / ErrStagedYield / ErrDead; bot `do` turns portalOpened(err)
   into l.trip emergency (loop.go:470-476).
 Nav -> Fighter: nav yields into a fight: stalled by monsters (nav/walk.go:423), pursuit (nav/pursuit.go:41, life>=50),
   stuck ladder fight (nav/stuckfight.go, life<60). input.WithNoYield disables it (crowd retreat step).
 Boss runner (boss/run.go) vs bot: bossRun flag makes guard replanCause return "" (loop.go:1368) and tripState hold routine
   trips (goal.go:2138) and hold emergency trips by bossTripRule (2142: "purse" or "finish-kill"); safety still runs
   (staged => Fighter offers no portal/crowd abandon: fighter.go:365, safety.go:307).
 Boss runner own lines (see 4.3) can end the slice by stageRetreat (portal trip), escape (ToTown), chicken, abort.
 Guard vs Run goroutine: guard only cancels; the Run goroutine decides afterwards in `do` (loop.go:464-516).
 Arbiter (when controlled) runs BEFORE runGoal, and its hook can start chores/claim/survive (arbiter_control.go).
```

## 2. Interrupt / cancel causes (code that emits each)

| Cause (log text / error) | Emitter (file:line) | Who consumes it |
|---|---|---|
| `bot: town trip due` (errTripDue) | guardOnce loop.go:1323 via tripDueNow 1348 and tripState goal.go:2125 -> choresDue goal.go:519 | do() 492 no-op; next step: choresStep goal.go:159 starts the trip |
| `town trip` log (reason, emergency) | choresStep goal.go:181 (also lowLifeGate 2260, repairTripStep, etc.; 15 `l.trip = &trip` sites, V grep) | advanceTrip goal.go:657 |
| `bot: safety town-portal` / `safety chicken` / `crowd-abandon` / `drink-life` | safetyInterrupt Error() state.go:49; cancel at loop.go:1282 | do() 468 handleSafety -> carryOut -> Fighter.Act |
| `guard: reflex drank ...` | reflexDrink loop.go safetylat.go:125 (no cancel) | none |
| `guard: drank ...` | handleSafety loop.go:1056 | none |
| `safety decision` (action, vitals) | carryOut loop.go:372 | log |
| `guard: potion burst ... town portal instead of another potion` | earlyExit earlyexit.go:56 | rewrites DrinkLife |
| `crowd: walk abandoned, retreated and opened a portal` | handleSafety loop.go:1072 (also skipArea whyRoute x4 navSkip) | l.trip emergency returnTo 0 |
| `combat: crowd: stepping away` | combat/crowd.go retreatStep | log |
| chicken | Fighter.leave (fighter.go:602) via Act(Chicken) at fight.go:328 / hard.go:150 / resource.go:285 / safety verdict; bot noteChicken loop.go:366 | game left, recovery (noteReentry goal.go:2343: 4 re-entries in 15 min => selfPause) |
| `bot: character died` (errDied) | guard loop.go:1253; step deathWait loop.go:118 | recovery (death.go:154 deathPolicy: spiral ban skipArea whyDeath; 8 deaths/h pause bot.pauseDeathsPerHour) |
| `bot: level changed, re-plan` (errReplan) | replanCause loop.go:1367 (target area differs, or ReachLevel stepLevel != level); drought loop.go:1294; log `action cancelled: re-plan` 1299 | do() no-op; target() re-picks |
| `exploring crossed an area border` | staleOrCrossing staletarget.go:25 | border-loop breaker noteCrossing loop.go:1623 |
| `bot: no progress` (errStuck) | stuckCheck observe.go:447 (guard 1327 and step 100) | escalate loop.go:709 failsafe ladder (rung 1 skipTarget+close panels, 2 ToTown, 3 leave/re-enter game, 4 pause) |
| `bot: a fight made no progress for too long` | fightStallCheck stallguard.go:119 (row 120 s/60 s, V invariants.go:30) | blameFightTarget loop.go:478 |
| `kill-drought` / `dry-recovery` | droughtStage drought.go:21 (literal life>=60 gate :32) | errReplan, then droughtCheck |
| `field stall:` rungs | fieldStall fieldstall.go:66 + fieldstallrungs.json | walk to town (town ladder) |
| `campaign stalled` | campaignStall stall.go:22 (warn 30 min => fresh game; +30 min => ErrCampaignStalled exit) | Run exits |
| `bot: unspent points, calm moment` | pointsDue loop.go:1319 | pointsStep goal.go:42 |
| `bot: checkpoint portal due` | checkpointDue loop.go:1315 (bot/checkpoint.go; knob default CheckpointEnable 0) | checkpointStep goal.go:45 |
| `bot: a player command is ready` / pause / reset / goal changed / stop | playerDue 1311, errPause 1257, errReset, errNewGoal runAction 405, errStop | next step re-reads control |
| `bot: town chores outside town` | chores.outside loop.go:1286 | do() 486 |
| `bot: hostiles on the way back to the field` | backField loop.go:1290 | do() 479 |
| `bot: action timed out` | runAction gclock.WithTimeoutCause loop.go:422 | do() 511 -> fail -> escalate |
| `bot: guard panicked` | runAction recover loop.go:431 | cancel |
| `combat: staged retreat line crossed` ErrStagedYield | fight.go:341 -> stagedYieldNow combat/stagedyield.go:24 | boss runner stageRetreat |
| `boss: left the route or arena` ErrLeftArena | boss/run.go:885 (attempt.go:108 classes it LeftRoute) | boss attempt result |
| `boss trip held` (rule purse / finish-kill) | bossTripRule goal.go:2170 / log 2218 | tripState returns not due |
| `trip held: a quest reward is pending` | holdForReward goal.go:382 (bounded 2 min) | tripState/needChores false |
| `town trip held ... cap` | tripCapHeld tripcap.go:15 (town.tripMaxPerHour) | choresStep |
| `engaged: pre-emption held` | noteHeld engaged.go:60 | cancels waited |
| `nav: followed, turning to fight` / `nav stalled by monsters, yielding` | nav/pursuit.go:56, nav/walk.go:425 | Fighter via Yield hook |
| `failsafe ladder` step n | escalate loop.go:709+ | rungs |
| `invariant <name>` (27 rows) | invTick invariants.go:572 | log/incident only (not a cancel) |
| `low life and no way to heal` / `Life x% in town and healing did not help` | lowLifeGate goal.go:2242, lowLifeWait 2324 | wait 2 min then retry |
| `route guard (...)` / `bot: area not allowed now` errAreaGated | routeAllowed geargate.go:~150 -> routeGuardHop, areaRulesWhyFrom | do() 498-506 gatedWait |
| `area skipped` reason (nav-stuck, unreachable, gate, death-streak, route, new-game-cycling, kill-drought, dry-recovery, repeat, border-loop) | skipAreaLocked areaskip.go:34 | target0 excludes area (goal.go:1196) |
| quest board parks (`refused_repeatedly`, `gave_up`, `prereq_regressed`, `hold_timeout`, `handin_failed`, `game_failed`) | questboard/sm.go:180-223, refusal.go (parkAfter 2..20) | board resume policy questboard/resume.go |

Distinct cancel/interrupt error sentinels in bot/state.go: 16 (V, state.go:27-43) plus safetyInterrupt, gameGone, Refused/errAreaGated = 19 categories handled in one switch at loop.go:464-516 (V).

## 3. Competing rules and ordering

### 3.1 Two rules fire in the same tick: what happens
- Guard look: strict first match wins (1.1). Safety always beats trip, replan, player, checkpoint, points; death and pause beat safety.
- Guard vs fight loop: both call `Fighter.Safety` (guard loop.go:1262; fight loop `safetyFor` combat/nest.go:52 -> fight.go:306). They are two goroutines/ticks over the same pure function with independent timing (guard WatchMs 50, fight PollMs 60, env/tuning_combat.go:136). Dedup is by `sendMu`, `drinkTooSoon` (1000 ms), `safetyDue` (800 ms), `safetyBusy`. S: TASK-75186 comment, potioneffect.go:96, "two callers read the same life before the first heal landed and pressed the key 76-110 ms apart".
- Same verdict inside `Decide`: first-match chain (3.3). Notably `portalEarly` (life<40) is before danger, crowd, rejuv, life-drink; chicken (<=25) is before all of them.
- Guard `Clearing` filter (loop.go:1272): in StateClearing only TownPortal, Chicken, CrowdAbandon, DrinkLife, DrinkRejuv cancel; CrowdRetreat and DrinkMana do not cancel (fight loop handles them).
- Trip creators racing: the guard trip (tripState, uses `choresDue`) and the step trip (`needChores` -> `choresDue`, plus `rebuyDue`, `forceTrip`, `townLatched`, `holdForReward`) evaluate the same function with DIFFERENT filters. tripState adds boss hold, noTP hold, cooldown, trip cap; needChores adds rebuy/force/latch (goal.go:358-377, 2125-2156). choresDue is called from two goroutines (comment goal.go:388 "the guard goroutine and the loop both get here"; it takes obMu for pieces only).
- Safety TownPortal creates `l.trip` in handleSafety (loop.go:1067) and `do` also creates one when a fight returns portalOpened (loop.go:475): two producers of the same emergency trip; `setLastTrip` stamps the cooldown on both.
- Nav yield vs guard: nav fights when `life>=50` (pursuit) or `<60` (stuck ladder) while the guard is checking the same life 50 ms cadence (V tuning_nav.go:54).

### 3.2 runGoal chain order (goal.go:27-155, first true wins, V)
Prepare > pointsStep > checkpointStep > playerPauseStep > playCapStep > recallStep / playerActionStep / errandTripStep / vaultKeepStep > board reward job > Idle rest > `l.trip != nil -> advanceTrip` > repairTripStep > beltFillStep > flailHold > **choresStep** > **lowLifeGate** > gearStep / claimStep (town) > respecStep > savePointStep > claimTripStep > ensureDifficulty > Runs farm > boardPreempts > boardHoldsArea sweep > camp branch (goldFarm > recovery > arbiter hold > boardStep > taskStep) > target/travel/sweep.
Three of these (Prepare tries, ensureDifficulty, respec) return `hold` that keeps the hero in town.

### 3.3 decideBase priority (combat/safety.go:278-352, default knobs)
1 arrival crowd (CrowdAbandon/Retreat) > 2 life<=chicken (25; Hell 30): softcore => softcoreReflex (rejuv, heal, portal in fight, else None/Chicken), hardcore => rejuv, heal out of fight, staged heal, else Chicken > 3 portalEarly (<40, in fight, scroll, not staged, cast not blocked) > 4 dangerDecide (knob combat.dangerScore default 0 = off) > 5 crowdDecide (>=8 within 8 subtiles; abandon at >=15 when walking or life<=70; portal <=70; drink <65; retreat) > 6 farCrowdDecide (>=5 within 14, life<=55) > 7 rejuv (<40) > 8 life (<55): quiet+short on potions => portal; heal; rejuv; none => portal > 9 mana (disabled: `in.Tune.DrinkManaPct = 0`, fighter.go:335; mana is `resource.PotionPolicy`'s call).
Post-passes: see 1.2.

## 4. Per-layer state machines and flags (counts, V from struct/const reads)

- Runner struct: 147 field lines, 33 of them `atomic.*` flags/counters (bot/runner.go, V script count). loopState: 125 field lines. observer (`r.ob`): 126 field lines. trip: 12 fields (goal.go). These are three mutable stores under two mutexes (`r.mu`, `r.obMu`) plus `hmu`.
- Bot states (State type): 8 (idle, in_town, traveling, clearing, resupplying, recovering, paused, error; V state.go:14-21).
- Safety actions: 8 (contracts.go:93-102).
- Cancel causes: 16 sentinels + 3 categories (2).
- Invariant rows: 27 (invariants.go:34-59, 8 marked Hard).
- Failsafe ladder rungs: 4 (loop.go:709+). Field-stall rungs: data file (fieldstallrungs.json). Campaign stall: 2 stages. Death policy: spiral breaker + deaths/hour pause + repeat-site ban + corpse rules (death.go, deathrule.go, corpsereset.go).
- Pause kinds (any of which stops goal work): player pause (playerpause.go), selfPause + autoResume (loop.go:890-950), death-rate pause (death.go:198, auto-resume dark knob), board park (parkedBoard), noProfile park, errorWait, levelerPause, playCap, lowLifeWait, gatedWait, respec hold, flail hold, kit gate hold: about 13 (V from the names; each its own flag/timestamp).
- Area exclusion sources in `target0` (goal.go:1125-1275): cleared set, `avoid` map (10 skip reasons, areaskip.go:11-19 + whyRepeat + border-loop), farmExclude, guardedAreasNoFarm (route guard, tower guard, Barracks, early roads areas 5 and 10 `earlyRouteWhy`, den floor, stale pack, parked boss areas, boss gate exclude), Den kit rule, `EntryAllowed` + `levelGapRefusal` re-pick loop (1246-1259), `routeBan` per hop (1040), gear gate (1156), poverty/starve/recovery overrides before the plan (1138-1184), `holdTarget` hysteresis 3/10 min (1076). That is about 14 independent filters before and after `Plan.Pick`.
- Area-entry judges (geargate.go:areaRulesWhyFrom 130-145; routeguard.go:226-315): banned+tryLiftsBan, catacombsEntryWhy, routeGuardWhy (Monastery road), towerGuardWhy, barracksGuardWhy, admitEnter (admit rows, data admission.json: KitFloor, QuestWalk, Arrival), earlyRouteCheck (earlyroutes.json; used by fillEarly routeguard.go:705 and by the picker routeguard.go:379), gearVerdict gated, gearVerdictFor risk, plus `areaLeaveWhy`/`hopGuardWhy` mid-route variants. 8-9 judges, two of them (admit rows and earlyRoute) overlapping by design ("admission.go:14 ... providers that are not rows are untouched: areaGuardWhy asks them first").
- Trip-trigger sources in `choresDue` (goal.go:519-655): resource.tripVerdict, RecoveryKitTrip, kitTrip, objectiveKitTrip, potion floor (`ResupplyPotions` 2, doubled in town), pack full (InvFullPct 85), loot-left-behind/makeRoom, poverty sell, low-gold sell, town heal, Town.NeedsTrip (town/chores.go:40, tripReasons 68), mercWanted; then the floor `tripWorthIt`; around it `rebuyDue`, `holdForReward`, tripCapHeld, townLatched, bossTripRule. 12+ producers feeding one `ChorePlan.Reason` string list.

### 4.1 Town (shop order, tpbuyfirst, restock visit)
- `Town.Chores` town/chores.go:396; `shopVisit` 718; scroll first rules in shop.go: `buyTomeFirst`, `buyFirstTP(beforeKit, road)` (shop.go:~494-585: three modes: road (tpbuyfirst: scroll before potions, no potion margin), beforeKit (tome in pack, keep gold for TPScrollPotions potions), default via `tpAllowedAt`), `roadTPFirst` shop.go:~477 (plan.KitHealing>0 and PotionsFirst knob), `buyScrolls` (TPScrollTarget/IDScrollTarget), belt planner (town/belt, resource beltplan). The potions-first vs scroll-first order is decided by 3 flags (PotionsFirst, plan.KitHealing, beforeKit) and the gold reads (tpTooPoor, aboveReserve).
- Gold-affecting waivers touching the same decision: `brokeRouteWaived` earlyroute.go:204 (route.brokeWaiveMin; only for the portal part of the kit) and `routeHasTP` (routeguard.go:29) which lets guards believe a scroll exists while `w.HasTP` stays real (routeguard.go:33 comment): two different `HasTP` facts for the same hero at the same tick (admit View.HasTP = in.HasTP || waived admission.go:42; task World.HasTP real).
- Boss runner town hooks: `restockVisit` boss/encounter.go:443 (one visit at the arrival portal; antidotes, pull min potions/pct) and `topUp`/`stageUp`; these call `Stager.PortalTrip` (a town visit) from inside a bot action.

### 4.2 Broke path / brokefarm
- `recoveryActive` + brokeState (broke.go:19-32), `RecoveryKitTrip`, `kitGateActive`, poverty mode (`updateStarvation`, `starveArea`, `brokeFarmArea`, povertyfarm.go with 3 rows: NoPotionGap, Lean, KitFloor), gold farm (goldfarm.go), gear gate (geargate.go + resource.GearGate with GearGateMode), `rebuyDue`. In target0 these run BEFORE the plan table (goal.go:1130-1184): goldFarm > recovery > fieldVerdict BloodMoor > gear gate > starvation > plan. Each can return its own area.
- The broke waiver is a clock (brokeStall.since, canPay grace) stored in the Runner (V earlyroute.go:204-245) read by admission, earlyRoute and the guards: stateful and logging inside a predicate that the picker and guard both call (comment: "it is stateful and logs", earlyroute.go:~139).

### 4.3 Boss runner (boss/run.go, encounter.go, hazard.go)
Phases: pickEncounter > (stageFirst: stageUp > restockVisit > topUp > clearOuter | clearOuter > stageUp > restockVisit) > pullHold > locate > fight > finish (run.go:179-250). Fight-loop line order (run.go:~915-1010): stageRetreat (row line, crowd line, no-potion line) > softcore reflex drink/portal (script chickenPct) > chicken (hardcore) > escapePct (no potions: portal) > script retreatPct (walk to arrival) > drinkLine > hazards (poison, clouds, adds, crowded, no-potion) > lure > kite > attack. The fighter inside `Attack` runs the whole L5 survival chain (staged mode) in parallel with these lines.
Boss-owned life lines (V): encounters.json Andariel rows retreatPct 45/45/40/40/50, crowdRetreatPct 45/45/45/45/50, noPotionRetreatPct 60, drinkPct 60, chickenPct 10/10/10/10/12, noRetreatBossPct 25, maxTrips 5/5/5/3/4 (5 rows for the same boss, differentiated by scope, V python read of the file); scriptlines.json: chickenPct 12 (0 for Blood Raven), drinkPct 50 (45 Blood Raven), escapePct 30 (25), retreatPct 40 only Blood Raven, minPotions 3-5, routeMinLifePct 50 (Baal, Diablo). Encounter rows for The Smith, Duriel, Mephisto, Diablo carry no values (V).
Interaction with fighter in a staged fight: Fighter.Safety still fires (chicken <=25 returns Chicken in decideBase when no potion ready, softcore: potion else None because HasPortal is forced false when staged: fighter.go:365, safety.go:298-312); the boss row's chicken is 10-12, i.e. the fighter's line is ABOVE the row's, so the row's chicken is reached only when the fighter's verdict is None (softcore with potions on cooldown) (V by reading; effect live U).

### 4.4 Quests / task board
questboard run statuses 9 (queued, running, held, awaiting, choosing, handing_in, parked, finished, stopped; questboard/state.go:30). Reason table with 27 `{"` rows (sm_reason.go, V grep). Refusal park after N identical coded refusals (refusal.json parkAfter 2..20; knob retired/graduated). Resume policy (resume.go) lifts parks by pause policy. Act gates (actgate.go, actgates.json) with gate-flapping/boss-gate-unevaluated invariants. Three owners of "should we do this quest now": questboard readiness (readiness.json, readiness_power.go), task executor + campaign (internal/task, 29,902 lines with questboard), bot act gate (actgate.go 285 lines, diffready.go 210, kitgate.go 254, plan_gate.go 233). Level floors for a quest or area come from at least: Plan step enter/leave (plandata levels), EarlyGap/WorthFloor, actgates.json, admission.json, routeguard floors (task.Route*), Tower, Barracks, Catacombs potions, den floor (campaign.denMinLevel*), `levelGapRefusal`, `combat.EntryGate`, boss_levels.go, gear gate level, kit gate level: about 13 sources (V names; the numbers differ per source, U which is binding at a given level).

### 4.5 Leveler / plan / planner shadows
- `bot.Profile` (profile.go) is the HANDICAP strength profile (scales knobs by `Strength`, `Apply` skips NoHandicap knobs); `combat.Profile` (classdata) is the class/build combat profile; `plandata` build-*.json files (about 30 builds) and `leveler.Build` tables are the skill/stat plan; `bot.Plan` (plan.go) is the area/level plan. Four things named profile/plan/build with different owners (V file listings).
- Shadow/dark pipes still running or present: arbiter shadow (`runGoalArb` shadowTick every tick when `ok`, shadow.go:70-74), `zoneShadow` (zoneshadow.go:71 "Shadow only: nothing reads the result"), town planner shadow (`town.plan` stage 1, planshadow.go:11 "nothing acts on it"), loot rules shadow (loot/lootshadow.go), `explain.go` per-tick explain, `ticklog.go`. They add log volume and per-tick compute but no decisions (S, from their own comments).
- Dead code (V): `combat.BandedTuning/ParseBandTable/Lookup` (bandhealth.go:35,72,104,119) has no non-test caller; its only data row is the no-op default. `Fighter.tune()` applies only DrinkRule (fighter.go:216), so band rows could never take effect even if added.

### 4.6 Watchdogs and invariants
- `invTick` per step (invariants.go:572), `stallCheck` (diagnostic only, loop.go:1248), `fightStallCheck` (cancels), `stuckCheck` (cancels) + `escalate` (4 rungs), `fieldStall`, `townStall`/`townLoop`, `campaignStall`, `droughtCheck`, `idleBreak`, `noProfilePark`, deathPolicy, `mode-no-exit` (1200 s, hard, invariants.go:48; invModes progress signals), `xp-frozen` (1800 s), `no-earn` (300 s), `town-thrash` (17 entries/h), `refusal-storm` (10), `gate-flapping`. Most are observers (log + incident file, `r.d.OnInvariant`, `noteMonitorIncident`); only fight-stall, stuck, field-stall, campaign-stall, drought and the death-rate pause act on the hero. Stuck timeouts are per state (cfg.StateStuckSec) with overrides (`ClearIdleSec`).
- `deathPause` is `bot.pauseDeathsPerHour` 8 (V tuning_bot.go:219) with dark-launch auto resume (`DeathPauseResumeMin`, death.go:198).

## 5. Life-percent thresholds: owner, default, consumer (V defaults from env/tuning_*.go; consumer files by grep)

| % | Name (owner file) | Meaning |
|---|---|---|
| 10 | combat.bossFinishPct (bot/goal.go:2176 bossTripRule); ChampionEarlyPct 10 (resource/potion.go); boss row chickenPct 10 (boss/encounters.json) | emergency trip not cancelling a nearly dead boss / champion early drink / boss row chicken |
| 12 | boss scriptlines chickenPct 12 (boss/run.go fight) | script chicken |
| 25 | combat.chickenPct (combat/safety.go:292); invariants use `chickenPct` for potion-not-drunk (invariants.go:575) | leave game (Normal/Nightmare) |
| 25 | combat.drinkManaPct (disabled in Decide, resource PotionPolicy decides) | mana % (not life) |
| 30 | combat.chickenHellPct; combat.potionEmergencyPct (potioneffect.go:72); boss script escapePct 30 | Hell chicken; override same-tier potion wait; boss escape |
| 35 | resource.HealPortalPct (resource/town.go); old DrinkRejuvPct | free-heal portal line |
| 40 | combat.drinkRejuvPct (safety.go:333); combat.portalEarlyPct (safety.go:319); resource.MinEngageLifePct (many files incl. combat/resource.go, bot/riskfacts.go); bot.checkpointRetreatPct (checkpoint.go); boss retreat rows 40; Blood Raven retreat 40 | rejuv; open portal early; minimum life to engage; checkpoint retreat; boss retreat |
| 45 | boss row retreat/crowd 45, Blood Raven drink 45 | boss retreat |
| 50 | resource.TripHealPct, FleeLifePct (abort.go), MeleeMinLifePct (attack.go); bot.portalLifePct (combat/castguard.go; a % of CURRENT life that expected damage may reach, not a life threshold); nav.pursuitMinLifePct; boss drinkPct 50; boss row 5 retreat 50; DrinkRejuvBossPct 50; flail hold literal `LifePct() < 50` (bot/flail.go:102) | trip heal / flee / melee min / cast guard / pursuit / boss drink |
| 55 | combat.drinkLifePct (safety.go:336); combat.packDrinkPct; combat.crowdFarPct | life drink; pack drink; far crowd portal |
| 60 | combat.kiteLifePct; combat.curseRetreatPct; nav.stuckFightLifePct; bot/goldprio GoldMinLifePct 60; boss enc drinkPct 60, noPotionRetreatPct 60; drought literal `life*100 < 60*max` (bot/drought.go:32); danger early drink line 60 (dangerDrinkAt, a score %, not life) | kite; curse; stuck fight; gold grab; drought |
| 65 | resource.EngageLifePct (resumeLifePct goal.go:2233 "resume line", also abort.go); combat.crowdDrinkPct 65; literal `LifePct() >= 65` combat/resource.go:419 | resume/engage line; crowd drink; ladder ask |
| 70 | combat.crowdPortalPct; town.HealBelowLifePct (town/chores.go); combat.SacrificeMinLifePct; literal `> 70` combat/resource.go:457 | crowd portal; town heal; sacrifice; ladder ask |
| 75 | merc.potionLifePct (merc life, not hero) | merc potion |
| 80 | bot.checkpointMinLifePct | checkpoint cast only above |
| 90 | combat.dangerDrinkMaxPct | danger early drink ceiling |
Not on the owner's list but in the same family: 100 (town heal literal goal.go:630), CrowdN 8 / CrowdAbandonN 15 / CrowdFarN 5 (counts).
Layers that own a line in the 25-60 band for the same moment of a fight: fighter Decide (25, 40, 55), fighter fallbacks (curse 60, packDrink 55, crowd 55/65/70), resource.AbortFight (flee 50, DrinkLifePct, EngageLifePct 65 for dead merc), resource.PreEngage (TripHealPct 50, MinEngage 40), boss runner (10-12, 30, 40-60), nav (50, 60), bot (65 resume, 40/80 checkpoint, 60 drought, 50 flail), town (70), invariants (read 25 and 55 from the combat knobs).
Overrides on the same knob: Tune knob < `bot.Profile.Apply` handicap < profile `DrinkRule` (life/mana only, combat/drinkrule.go) < profile `SafetyRule` (crowdN, crowdPortalPct only, safetyrule.go:104) < hardcore mode block `ForMode`. `chickenPct` has no per-profile override; the boss row/scriptlines carry their own.

## 6. Same quantity, different estimator

| Quantity | Estimators (file:line) | Note |
|---|---|---|
| Damage the hero is about to take | (a) `DangerScore` combat/danger.go (monstats % of monlvl DM, hit chance 80, elite x1.5, 2 s horizon, melee reach 3, ranged 12) default OFF (`DangerScore: 0` env/tuning_combat.go:135); (b) `MonsterDps` flat points, elite x3, hit 700 ms, exposure (castMs+walkMs)=6 s, reach = `CrowdAdjacent` 8 (castguard.go:19-95), the LIVE default (`CastGuardMode` unset = 0); (c) `MonsterDpsPct` when `bot.monDmgPct`=1; (d) `castGuardOne` = DangerScore over 3.5 s, reach 3/12, only `bot.castGuardMode` 3 (dark); (e) observed: `lifeLossRate` 3 s trail (leaveTime, dark); (f) `packDanger` affix levels (combat/affix.go:142) for resource.PreEngage/AbortFight and journal; (g) count rule: Crowd (>=8 within 8 subtiles), CrowdFar (5 within 14), `Adjacent`>=3 (crowdAdjacentMax) and resource `CastAdjacentMax`; (h) boss `crowdAround` (radius 12) in encounter.go:147; (i) `danger` package profile (shadow). | S castguard.go:97-103: the old guard predicted a median 5,426 points over 6 s against 2.3 observed (ratio ~600), "so it refuses by construction" |
| Is a portal available | `portalItem(snap)` in Fighter (fighter.go:366), `hasPortalSource` (bot earlyExit), `resInput(s).HasTP` (bot/resource), `kitOf/kitRead`, `routeHasTP` waiver (routeguard.go:29), admit View.HasTP (waived), task `World.HasTP` (real), Town `scrollCount` + `portalEmpty` (shop.go) | 6 sources; waiver makes two answers deliberately differ |
| Healing potions held | `BeltOf` (combat, belt only), `healingOf(in)` (belt+pack+rejuv, used by admit/earlyroute), `beltAndInv` (known flag), `kitRead/kitOf`, `guardWorld().Potions` (route guard), Town `potionsWanted/needPotions`, `resource.HealingCapacity` | belt-only in combat vs belt+pack in guards |
| Life % | `Player.LifePct()`, `pct(life,max)` in combat, `Life*100/max(MaxLife,1)` in log lines, `View.LifePct()` in boss, `resource.Input.LifePct()`, drought `Life*100 < 60*MaxLife` | same integer-division family; per-site rounding U |
| Boss nearly dead | `combat.bossFinishPct` 10 (goal.go:2176) vs `Encounter.NoRetreatBossPct` 25 (run.go:168) | same fact, two thresholds, two owners |
| Chicken/leave line | combat 25/30, boss script 12, boss row 10/12, checkpoint retreat 40, resource Flee 50 | see 5 |
| When to go to town | `choresDue` (12+ sources), `Town.NeedsTrip`, `resource.tripVerdict/FieldGate`, `lowLifeGate` (resume 65), `checkpointDue`, `claimTripStep`, `repairTripStep`, `errandTripStep`, boss `restockVisit`/`stageRetreat`, fighter TownHeal/abort/curse/mercDown portals | 15 `l.trip = &trip` sites (V grep) + fighter-side portal producers (combat grep: 23 sites return TownPortal/Chicken) |
| Reach/radius | `CrowdAdjacent` 8, crowdRadius const 8, `DangerMeleeReach` 3, `CrowdFarRadius` 14, boss crowd 12, `FightRadius`, `ClearRadius`, nav pursuit radius 10 | one "near" per layer |
| Monster level of an area | `areaMLvl` (levels.txt), `data.MonsterHit` per monster row, plan `Step.Leave`, `levelGapRefusal`, danger package `areaunits.json` | different tables |
| Time | guard WatchMs 50 + ReactionMs, fight PollMs 60, potion gap 1000/300, safetyDue 800 ms, reflexDeadline 1000, cast exposure 6 s (old) vs 3.5 s (guardone) vs LeaveCastMs profile | virtual vs lockstep clock |

## 7. Observations (max 10)

1. A single safety verdict passes about 14 rewrite/veto points across 5 files (1.2); the two consumers (guard goroutine and fight loop) compute the same pure function independently and de-duplicate by timers (`drinkTooSoon`, `safetyDue`), with a comment recording that two callers once pressed the key 76-110 ms apart (potioneffect.go:96).
2. `choresDue` is the single trip predicate but is wrapped by two different filter stacks (tripState in the guard, needChores in the step) and 15 other places create `l.trip`; whether a trip starts can differ between the guard (cancel) and the step (start) for the same state (hold for reward, boss hold, cooldown, trip cap, latch are not shared).
3. Life-percent lines: 25+ distinct life-% lines across fighter, resource, boss, nav, bot and town; the same moment of a fight has candidate lines at 25, 30, 40, 45, 50, 55, 60, 65, 70 owned by 6 layers; the boss row's chicken (10-12) sits below the fighter's (25), so inside a staged boss fight the fighter's line is the one that reaches first.
4. Damage is estimated four live ways (flat-point MonsterDps with 6 s exposure, count rule, packDanger, observed loss rate) and two dark ways (DangerScore, castGuardOne). The live default is the estimator the file itself says over-predicts about 600x; the replacement is a default-off knob (`castGuardMode` 3), as are `dangerScore`, `leaveTime`, `arbiterControl`.
5. Several mechanisms exist only as shadow or dead code but run or load every tick: arbiter shadow, zoneShadow, town planner shadow, loot shadow, explain/ticklog; `combat.BandedTuning` has no non-test caller; `bot.Plan`, `leveler.Build`, `combat.Profile` and the handicap `bot.Profile` are four different "profile/plan" concepts.
6. Area admission is 8-9 judges plus about 14 picker filters, spread over geargate.go, routeguard.go, earlyroute.go, admission.go, task/, staletarget.go, areaskip.go; admit rows were introduced as "the one admission function" but the older judges still run in front of it (admission.go:14), and a stateful, logging waiver (`brokeRouteWaived`) is called from predicates that the picker and guards call repeatedly.
7. The guard is the real scheduler: 14 cancel causes in a fixed sequence, many with their own hysteresis/hold flags (`engagedHeld`, `heldReplan`, `holdForReward`, `tripCapHeld`, `safetyDue`, `holdTarget`); there is no single place that lists all holds, and the cancel causes outnumber the typed outcomes (16 sentinels vs the `needTable` of 27-34 coded refusals).
8. State carried outside the typed machines: Runner 147 fields (33 atomics), loopState 125, observer 126 with two mutexes; watchdogs (27 invariant rows, field stall, campaign stall, fight stall, drought, stuck ladder, failsafe ladder, death pause) overlap in what they detect (no kills, no xp, no progress) with different windows (60 s to 30 min).
9. Boss runner has a second complete survival ladder (retreat, escape, chicken, drink, hazards) running over the fighter's, with per-boss rows for the same boss (5 Andariel rows) and a boss-nearly-dead rule that exists twice (10 vs 25).
10. Not measured here: how often each cause fires in the logs (no bot.log on this box) and which rule is binding per area/level; that needs the E-series log readers.
