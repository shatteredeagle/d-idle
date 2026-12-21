# E8: trip anatomy and where the town portal scrolls go (round 2, evidence reader E8)

Read-only. Arms: Sorceress RN6180 (41.7 game hours, kill at attempt 19) and RN6181 (39.4 game hours, kill at attempt 59), logs under `~/.cache/andyrecert/night-2026-12-18-L/RN618{0,1}/level.fresh-andariel-sorc-b-recert-618{0,1}/out/` (`*.bot.log.zst`, `*.jnl.zst`). Tree: `origin/main` at `ffffda04ef` (checked out in `~/code/d2lod-wt/coordinator`); the logs were produced by an earlier build, so line numbers below are of the tip and may differ from the emitting build (U for the exact build). Scratch decompressed under `~/.cache/tick/archreview/scratch`, deleted at the end.

Tags: V = checked by me (command or file:line), S = read in a doc, U = not checked / inferred.

## 0. Method and its limits (V)

- A "portal cast" = one `debug itemat` line in the d2d journal whose caller is `main.d2dPortal.func1` (`cmd/d2bot/d2dwire.go:271`): the bot opens the pack (`i`), asks where the scroll sits, right-clicks it. 638 such lines in RN6180, 544 in RN6181. Successful casts are not logged by the bot, so this is the only direct count. It counts attempts, not scrolls spent: casts cancelled before the click log "cancelled, nothing clicked" and carry no scroll (V: 116 and 113 such lines; `sourceSpent:false` on all 3 "click dropped" lines).
- Journal ticks restart in every game (250 and 248 restarts); virtual ms = tick x 40 plus the sum of the earlier games' last ticks. Check: the rebuilt total virtual time is 150,271,160 ms against the bot's last `vtMs` of 150,273,440 (RN6180), and 141,710,120 against 141,718,760 (RN6181). So the join of a cast to the bot's virtual clock is exact to about 1 s. Mapping to bot.log lines is through the wall time of the nearest `vtMs` line, so the cause attribution below is by proximity in time (window: 3 wall seconds before to 0.4 after the cast, about 45 virtual seconds), not by call stack. That makes the cause table a heuristic (U for single casts, V for the totals).
- A "trip" = a journal `decision` with code `town_trip`, `to_town` or `heal_trip` (462 in RN6180, 371 in RN6181), with its shop and sell lines, its `trip budget: trip done` line (reason, gold before and after) and its `back_to_field` decision. The "town trip" log line is NOT the full list: 343 and 314 lines exist, but safety portals (`emergency town portal`, `crowd abandon`, `portal cast retry`), corpse runs and quest-driven trips never write it (`internal/bot/loop.go:1063` and `:1071` build those trips straight into `l.trip`; the log line is only at `internal/bot/goal.go:181`, `goal.go:189`, `repairtrip.go:236`, `questboard.go:1540`). The "6 to 8 logged trips per hour" in the task text is that line (V: 8.2 and 8.0 per hour); the real count is 11.1 and 9.4 per hour.
- Virtual seconds away = journal `vtMs` at the `town_trip` decision to `vtMs` at `back_to_field`. It is the time in town; the hero is back at the same spot through the open portal.

## 1. Trip anatomy

### 1.1 One screen of real trips (RN6180 and RN6181, game minute 1002 onward; V)

`gold before -> after`, items bought in the shop, virtual seconds away, cast cause the proximity rule found, how the hero left town. TPscroll = Scroll of Town Portal (100 gold each).

RN6180

| game min | reason | gold | sold | bought | away | cast | back to field |
|---|---|---|---|---|---|---|---|
| 1002 | N healing potions | 56 -> 23 | 0 | 1 Healing | 32 s | nav-stall-pocket | portal in town |
| 1003 | emergency town portal | 23 -> 516 | 1403 | 7 TPscroll, 3 Healing, 2 Mana | 34 s | safety town-portal | portal in town |
| 1004 | after death, corpse back | 0 -> 0 | 0 | 4 Healing, 2 TPscroll | 20 s | 3 x safety town-portal | portal in town |
| 1014 | N healing potions | 49 -> 27 | 0 | nothing | 29 s | trip | portal in town |
| 1016 | N healing potions | 32 -> 2 | 0 | 1 Healing | 17 s | trip | portal in town |
| 1021 | poverty: items to sell | 56 -> 155 | 474 | 5 Healing, 1 Mana, 3 TPscroll, 1 Antidote | 33 s | trip | portal in town |
| 1034 | emergency town portal | 58 -> 19 | 0 | 1 Healing | 29 s | safety town-portal | portal lands in a burned zone, walking |
| 1036 | crowd abandon | 19 -> 19 | 0 | nothing | none | no cast found | none |
| 1038 | recovery restock | 32 -> 2 | 728 | 5 Healing, 2 Mana, 6 TPscroll | 17 s | trip | portal in town |
| 1043 | low on mana potions | 74 -> 6 | 0 | 1 Mana | 21 s | trip | portal in town |
| 1046 | emergency town portal | 6 -> 6 | 0 | nothing | 22 s | 2 x safety town-portal | portal lands in a burned zone, walking |

RN6181 shows the same shapes: game min 1009 "portal cast retry" 815 -> 326 gold for 4 Mana + 3 TPscroll; 1013 "emergency town portal" 101 -> 54 for 1 Healing; 1055 "emergency town portal" 71 -> 17 for 2 Healing; 1064 "N healing potions" 82 -> 28 for 2 Healing. The hero walks into town with 6 to 100 gold, buys one to three potions and one scroll, and walks out.

### 1.2 Aggregate, per trip (V counts; "cast in window" is the proximity join)

| | RN6180 | RN6181 |
|---|---|---|
| Game hours | 41.7 | 39.4 |
| Trips (decisions) | 462 = 11.1 per hour | 371 = 9.4 per hour |
| "town trip" log lines | 343 = 8.2 per hour | 314 = 8.0 per hour |
| Trips with a portal cast in the window ("scroll trips") | 295 = 7.1 per hour | 220 = 5.6 per hour |
| Trips with no cast (waypoint, walk, after-death, in-town) | 167 | 151 |
| Gold before a scroll trip, median | 79 | 93 |
| Scroll trips that start with under 100 gold | 163 of 295 (55 percent) | 112 of 220 (51 percent) |
| Net gold change of a scroll trip, median | -30 | -27 |
| Virtual seconds away on a scroll trip: median / mean / 90th percentile | 27 / 31 / 38 | 30 / 30 / 40 |
| Total virtual time away on scroll trips | 2.26 h = 5.4 percent of the run | 1.70 h = 4.3 percent |
| Sold gold on a scroll trip, median (trips that sell anything) | 0 (110 of 295) | 0 (80 of 220) |

### 1.3 Overhead against payload (V; potions priced at the vendor list price the log shows: Minor Healing 30, Minor Mana 60; repair from `town budget` byChore)

Payload = potions bought plus repair gold on the trip. Overhead = one scroll (100 gold, bought on the trip before) plus the virtual time away.

| | RN6180 scroll trips (295) | RN6181 scroll trips (220) |
|---|---|---|
| Median payload (gold value) | 120 | 124 |
| Mean payload | 157 | 190 |
| Share with payload under the scroll cost (100) | 127 = 43 percent | 91 = 41 percent |
| Share with payload under 200 | 71 percent | 62 percent |
| Trips that buy nothing useful (payload 0) | 27 | 11 |
| Potions per scroll trip: median / mean | 2 / 3.4 | 3 / 4.3 |
| Scroll trips with 2 potions or fewer | 51 percent | 44 percent |
| Payload gold on scroll trips, total | 46,268 | 41,895 |
| Scroll gold on all trips (scrolls bought x 100) | 82,900 (829 scrolls) | 73,700 (737 scrolls) |

So on both arms the cost of the scrolls bought (82.9k, 73.7k) exceeds the payload gold of all scroll trips (46.3k, 41.9k), and about 4 trips in 10 return less in potions than one scroll costs (V). The scroll bought is for the NEXT trip, so this is the steady-state cost of a trip: 100 gold for a payload of about 120 gold.

### 1.4 Trips per game hour by reason (V; group names are my regroup of the `trip budget` reason string)

| reason | RN6180 n (per hour) | RN6180 with cast | RN6180 median gold before | RN6180 median away s | RN6181 n (per hour) | RN6181 with cast |
|---|---|---|---|---|---|---|
| low on mana potions | 85 (2.04) | 67 | 157 | 29 | 54 (1.37) | 36 |
| emergency town portal (safety) | 77 (1.85) | 75 | 56 | 27 | 51 (1.30) | 47 |
| crowd abandon (safety) | 62 (1.49) | 27 | 30 | 25 | 37 (0.94) | 11 |
| heal (heal below resume line, [heal]) | 61 (1.46) | 34 | 40 | 26 | 63 (1.60) | 30 |
| N healing potions (low) | 51 (1.22) | 17 | 44 | 17 | 29 (0.74) | 11 |
| after death, corpse back | 30 (0.72) | 21 | 0 | 28 | 33 (0.84) | 25 |
| portal cast retry (after a cancelled cast) | 30 (0.72) | 22 | 194 | 22 | 21 (0.53) | 19 |
| recovery restock (no healing potions) | 17 (0.41) | 6 | 34 | 17 | 33 (0.84) | 12 |
| pack or inventory full | 16 (0.38) | 9 | 52 | 31 | 14 (0.36) | 8 |
| poverty / sell | 16 (0.38) | 4 | 58 | 32 | 15 (0.38) | 3 |
| kit / belt | 12 (0.29) | 10 | 528 | 24 | 11 (0.28) | 11 |
| durability | 0 | 0 | | | 4 (0.10) | 3 |

Reading: the resupply reasons (mana, healing, recovery restock, kit) are about 4 trips per hour; the trips caused by the hero's own safety (emergency portal, crowd abandon, retry, heal, after death) are about 5.5 per hour on RN6180 and 4.7 on RN6181. Both groups are mostly trips with a median purse under 60 gold.

### 1.5 Is a scroll used both ways? (V)

No. Only the way TO town costs a scroll (the d2d cast at `cmd/d2bot/d2dwire.go:167` `d2dTown.ToTown` then `:270` `d2dPortal`). The way back takes the portal that the cast left open (`internal/town/trip.go:417` "back to field: portal in town"). First back-to-field line on scroll trips: RN6180 203 "portal in town", 55 "portal lands in a burned zone, walking instead", 35 none; RN6181 154, 41, 24. So 19 percent of scroll trips (55 of 295, 41 of 220) throw the open portal away and walk back (the destination is an area the planner banned or burned), which is a scroll spent for a one-way trip (V counts; the reason it lands "burned" is U).

Town entries by route (V, from `Entered Rogue Encampment` and the lines before it, 2 s window): RN6180 883 entries: 525 by portal, 188 by waypoint, 134 walked (no portal), 28 after a death, 8 after a savepoint relaunch; RN6181 779: 433, 159, 137, 40, 10. About 3 entries in 10 cost no scroll.

## 2. Where the scrolls go

### 2.1 Scroll accounting (V counts, U on the gap)

| | RN6180 | RN6181 |
|---|---|---|
| Scrolls bought (`shop: bought` Scroll of Town Portal) | 829 = 19.9 per hour | 737 = 18.7 per hour |
| Scrolls found on the ground (`Found Scroll of Town Portal`) | 79 | 54 |
| Portal casts (itemat calls) | 638 = 15.3 per hour | 544 = 13.8 per hour |
| Casts followed by a town entry within 12 virtual s | 606 | 500 |
| Entries into town through a portal (line before the entry) | 525 | 433 |
| Wasted by a cast whose click was dropped (`sourceSpent`) | 0 logged | 0 of 3 spent |
| Casts abandoned because the player died during them | 16 lines | 23 lines |
| Stock (`tp` in the minute line): mean / minutes at 0 | 2.26 / 855 of 2211 | 2.14 / 800 of 1950 |
| Scrolls bought minus casts | 191 (267 with found scrolls, minus the stock change) | 193 (242) |

Purchases exceed logged casts by about 190 to 270 scrolls per arm (23 to 25 percent of what is bought). I did not find the sink. Candidates, none checked: a cast that goes through another path than `d2dPortal` (not seen in the journal: the only itemat caller is `d2dwire.go:271`); the stock reader reporting 0 while scrolls exist (`inv-tp-dump verdict hastp:false decided_by none: no portal item in ContInventory with a positive count` appears at the start of RN6180; the stock reads 0 in 39 to 41 percent of all minutes) so the shop buys again; scrolls left on the corpse (deaths 32 and 49; only 27 and 35 scrolls of stock drop in the death minutes, so this is at most a part). U.

### 2.2 Casts by cause, per game hour (V totals; the attribution is by proximity, U per cast)

RN6180 (638 casts, 15.3 per hour)

| cause | casts | per hour | share |
|---|---|---|---|
| "town trip" resupply trip (reasons: low on mana 92, healing 18, poverty 10, pack full 7, heal 7, kit 7 ...) | 183 | 4.38 | 29 percent |
| safety `town-portal` (low life in a fight) | 183 | 4.38 | 29 percent |
| no cause line: goal chain, quest board, boss (minute lines read "Quest: travelling" 69, "Quest: fighting" 36, "Chores in town" 10) | 136 | 3.26 | 21 percent |
| retry after a cancelled cast (`portal cast retry`) | 65 | 1.56 | 10 percent |
| safety `crowd-retreat` | 22 | 0.53 | 3 percent |
| safety `crowd-abandon` | 21 | 0.50 | 3 percent |
| journal `to_town` / `heal_trip` decisions | 12 | 0.29 | 2 percent |
| travel or quest exit by portal ("the way out failed again, leaving by town portal") | 6 | 0.14 | 1 percent |
| combat fight `end=townPortal` | 5 | 0.12 | 1 percent |
| crowd walk abandoned (loop.go), nav stall in a pocket, chicken | 2, 1, 2 | 0.1 | 1 percent |
| checkpoint | 0 | 0 | 0 (no `checkpoint` line in either log) |
| boss stage / pull | not separable; two `boss stage trip: chores` lines, 22 Andariel attempts | | inside "no cause line" (U) |

RN6181 (544 casts, 13.8 per hour): no cause line 170 (4.32 per hour, 31 percent; minute lines "Quest: travelling" 93, "Quest: fighting" 37, "Chores in town" 20); resupply trip 148 (3.76, 27 percent); safety town-portal 127 (3.23, 23 percent); retry after cancel 52 (1.32, 10 percent); to_town / heal_trip 13; crowd-retreat 13; crowd-abandon 12; combat end=townPortal 6; nav stall 2; travel exit 1; checkpoint 0.

Failed casts: 136 and 145 "town portal attempt failed" lines (cancelled before the click 116 and 113, player dead 16 and 23, context canceled 4 and 6, click dropped 0 and 3); 382 and 442 "d2d town: no portal opened, falling back" lines (a ToTown call that fell through to a walk or waypoint; 183 "no town portal: taking the waypoint to town" lines in RN6180). A cancelled cast is followed by one retry (`internal/bot/portalretry.go:28`), which is why "retry" is 10 percent of casts. The scroll is not spent by a cancel (V: nothing clicked); the retry is a second trip of the same hero from the same area (U that it fires in the same fight).

Sum of the three groups that are the hero's own safety (safety portal + crowd-retreat + crowd-abandon + retry + combat end=townPortal + chicken): RN6180 298 casts = 7.1 per hour (47 percent); RN6181 210 = 5.3 per hour (39 percent). Resupply trips 29 and 27 percent. No cause line (quest-board and goal-chain trips) 21 and 31 percent.

### 2.3 Code location of each portal cause (V: file:line read at the tip)

| cause | emitter | what happens |
|---|---|---|
| The cast itself | `cmd/d2bot/d2dwire.go:270` `d2dPortal`, body `:315` `d2dPortalWith` (three tries, `itemat` at `:271` in the journal, right-click, wait for the portal object); `d2dTown.ToTown` `:167` | every cause below ends here; log lines `d2d town portal attempt failed` `:473`, `d2d town: no portal opened, falling back` `:187` |
| Resupply trip | planned in `internal/bot/goal.go:181` ("town trip", with `tripTriggerKV`), emergency variant `internal/bot/questboard.go:1540`, repair `internal/bot/repairtrip.go:236`; in-town variant `goal.go:189`; executed at `goal.go:684` (`r.do(... "to town", r.d.Town.ToTown)`); abandoned `goal.go:694`, `:739` | reason string = the `town trip` reason |
| Safety town portal (low life) | `internal/bot/loop.go:372` ("safety decision") then `loop.go:1060-1063` builds `fullChores("emergency town portal")`; cast in `internal/combat/fighter.go:442` (`case TownPortal: ... f.Portal(ctx)`); early-exit rule `internal/bot/earlyexit.go:60` returns `SafetyTownPortal` | 153 and 119 decision lines (casts 183 and 127: up to 3 tries each) |
| Crowd retreat / crowd abandon | `internal/combat/crowd.go:202` (portal in a crowd); abandon trip `internal/bot/loop.go:1065-1074` ("crowd: walk abandoned, retreated and opened a portal", `fullChores("crowd abandon")`) | skips the area for `navSkip()*4` |
| Retry after a cancelled cast | `internal/bot/portalretry.go:28-44` (one retry, `fullChores("portal cast retry")`); `cmd/d2bot/d2dwire.go:192` marks the cancel | adds one trip per cancelled cast |
| Refusal (no cast, no scroll) | `internal/combat/fighter.go:1304` "portal cast refused: expected damage ...", `internal/combat/evidence.go:111` "combat early portal skipped" | 517 and 268 lines in RN6180; they cost no scroll |
| Checkpoint | `internal/bot/checkpoint.go:285-290` (cast `Fighter.Act(ctx, SafetyTownPortal)`), crowded exit `:391` | 0 in these logs |
| Boss stage / pull / boss abort | `cmd/d2bot/bossstage.go:105` (`a.k.town.ToTown`), `internal/boss/run.go:579`, `:848`, `:1187` | not separable in the logs |
| Quest step and task | `internal/quest/steps.go:100` (`KToTown`), `internal/task/steps.go:39` (`StepTravel` to town), `:116` (`StepGoHome`) | the "no cause line" class |
| Goal chain | `internal/bot/goal.go:204` claim trip, `:835` rest, `:1361` "Area done, returning to town"; travel exits `:1533`, `:1601`; leveling `internal/bot/task.go:604`, `:1282` | no `town trip` line is written |
| Other ToTown callers | `routeguard.go:489`, `corpsereset.go:99`, `farm.go:128`, `farmreset.go:193`, `broke.go:215`, `fieldstall.go:93`, `vaultkeep.go:38` (all in `internal/bot`) | |
| Navigation | `internal/nav/walk.go:511` ("stalled in a pocket, escaping by town portal"), `internal/nav/stuckfight.go:43` ("stuck ladder -> portal") | 1 to 3 per arm |
| Waypoint instead of scroll | `internal/town/trip.go:224` "no town portal: taking the waypoint to town" | 183 in RN6180: casts that did not happen |

Count of distinct callers of `Town.ToTown` in `internal/bot`: 13 call sites (grep of `r.d.Town.ToTown` / `o.r.d.Town.ToTown`, V) plus 3 in `internal/boss`, 2 in `internal/quest`/`task`, 1 in `cmd/d2bot/bossstage.go`.

## 3. Observations (max 10, facts only)

1. A scroll trip returns a median of 120 to 124 gold of potions and repair for a scroll that costs 100 (V). 41 to 43 percent of the scroll trips return less than one scroll; 44 to 51 percent buy two potions or fewer.
2. 51 to 55 percent of scroll trips start with under 100 gold (V), and the median net gold change of a trip is -27 to -30. The trip fires on a timer edge, not on money: `sinceLastTripSec` is 240 to 260 on 106 of 277 field trips in RN6180 (V, first-pass list of "town trip" lines).
3. The hero's own safety causes about 5 portals per hour (safety portal 4.4, crowd 1.0, retry 1.6 in RN6180), as many as the resupply reasons (4.4). The retry rule alone is 10 percent of casts (V).
4. 19 percent of scroll trips (55 of 295, 41 of 220) leave the town on foot because the returning portal "lands in a burned zone": the scroll was spent and the open portal is discarded (V).
5. Scroll purchases (19.9 and 18.7 per hour) exceed the logged casts (15.3 and 13.8 per hour) by 23 to 25 percent; I could not locate where about 190 to 270 scrolls per arm go (U). The stock reader shows 0 scrolls in about 40 percent of minutes while one scroll is bought per shop visit (V).
6. Time away is small: a scroll trip is 27 to 30 virtual seconds, 4.3 to 5.4 percent of the run. The cost of the trips is in gold, not in the walking (V for time and gold).
7. About 3 of 10 town entries cost no scroll (waypoint 188 and 159, walk 134 and 137, after-death 28 and 40) (V); the bot already has a free way home when a waypoint is active.
8. `town trip` log lines are 8.2 per hour while real trips are 11.1; trips of the safety and quest kinds never write that line, so any rate computed from it undercounts by about 25 percent (V). `d2why` and the journal `decision` codes are the complete list.
9. The no-cause class (quest board and goal-chain `ToTown` calls, 21 to 31 percent of casts) has no log line naming its caller; I classed it only by the minute line's "Quest: travelling / fighting" text (V that the text is there, U for the single cast). The ToTown seam has 20 callers (section 2.3) and one cast routine.
10. Checkpoint portals: 0 casts in both arms (V); the code path exists (`checkpoint.go:285`), so it is not part of this arm's scroll use.
