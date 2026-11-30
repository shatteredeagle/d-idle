# Paladin clone seed 12: eight deaths in the Barracks (2026-11-30, card pal12deaths)

Author: Claude (agent pal12deaths). > status: current. Diagnosis only, no code or live run. Source run: [paladin-tomefix-rerun-2026-11-30.md](../probes/paladin-tomefix-rerun-2026-11-30.md) (row `loadout.paladin-example-clone`, seeds 11 to 13, stopped at 607 to 734 virtual minutes, not a verdict). Tags: V = read in the bot logs of that run on the worker host (`out1/loadout.paladin-example-clone_Paladin_{11,12,13}.bot.log`) or in the code of this tree; U = unverified inference. Classic 1.14d; the run is a lab d2d lockstep run, so it is not a game-behaviour result.

## Short answer

1. All 8 deaths of seed 12 are in the Barracks (area 28), at one spot, (292,111) in subtiles, 50 to 60 seconds of wall time after arriving there from the Outer Cloister (V, section 1). None is in a field the hero chose to farm.
2. Cause (V for the log chain, U for why seed 12 is special): on arrival in the Barracks the world reader (`internal/d2dworld/world.go`, `waitLinked`) waits up to the `-d2d-linkwait` of 60 s (wall) for the lab d2d to link the neighbour levels. On this seed the neighbours never link (`0 adjacent entries, 3 levels not linked yet`, `linked [27]`), so every arrival burns the full 60 s wall (about 6 to 7 virtual minutes at the lockstep ratio 11) with the hero standing still among 9 to 17 hostiles. The bot does not fight during that wait (0 kills, 0 casts) and dies, or flees to town at the end of the wait with a stale life reading.
3. It is the same mechanism as the Sorceress seed 12 Barracks deaths (section 5): same seed, same spot, same link-wait lines, same count of deaths. The Paladin is not the cause. The Paladin kit made it a little longer to die, not shorter.
4. Seeds 11 and 13 had 0 deaths because their Barracks layout linked at once (`1 adjacent entries, 0 levels not linked yet`, arrival near (6,175)) and they passed the Barracks once, then used the Catacombs waypoint (section 4).

## 1. The eight deaths (V)

From `death autopsy` and `character died` lines, seed 12. Every row: area Barracks, position (292,111), `route guard: open`, `mode moving, 0 casts in 5 s`, merc alive, 1 portal scroll in the pack, step `Walking to Catacombs Level 2 or 3`.

| # | time EST | killer (monster level) | hostiles near | healing in belt | autopsy note |
|---|---|---|---|---|---|
| 1 | 08:42:45 | Devilkin (7) | 9 | 2 (3 drunk in the last minute) | after a 60 s link wait |
| 2 | 08:45:32 | Black Rogue | 12 | 5 | `crowd-retreat` at the end of the wait |
| 3 | 08:47:23 | Berserker Death Clan | 8 | 5 | same |
| 4 | 08:58:23 | Black Rogue (mlvl 9) | 10 | 4 | `BUG: 4 healing potions in the belt and none drunk in the last minute (54 s in the field, 0 s under the drink line)` |
| 5 | 09:01:16 | Berserker Death Clan | 9 | 2 | same pattern as 2 |
| 6 | 09:12:34 | Black Rogue | 10 | 6 | `BUG` line, 6 potions undrunk |
| 7 | 09:18:51 | Haze Killer the Hungry | 17 | 6 | `BUG` line |
| 8 | 09:20:41 | Black Rogue | 9 | 6 | `BUG` line |

The first brief wording "Zeal/Might/Smite" is only partly in the logs: `last_skill` is Zeal 5,263 times and Attack 117 times in seed 12 (V); no Smite and no Holy Fire cast was logged (V; the planner shadow line says `plan=Zeal/5 aura=Might`). Zero casts in the 5 s before each death (V, autopsy text).

Barracks visits in total: 12 arrivals (`arrival` lines with area 28), against 1 in seed 11 and 1 in seed 13 (V). Outcome of the 12: 8 deaths; 2 `safety chicken` exits to town at the end of the wait (08:44:17, 08:59:53); 1 visit of 12 minutes with 32 kills that ended on a kit trip (08:50:37 to 08:51:48); and 1 visit that crossed (08:52:50 arrival in area 29, then areas 30 and 31, then back to town on `heal below the resume line`, never reaching Catacombs) (V). In 12 of 12 visits the arrival line reads `0 adjacent entries, 3 levels not linked yet (pending 3, linkwait 1m0s)` and the wait ends with `link wait over after 1m0.00xs, N polls: 0 adjacent entries, 3 levels not linked yet (pending 3, linked [27])` (V).

## 2. The mechanism (V log chain, code read)

Per visit, e.g. death 1 (log lines 1629 to 1650):

- 08:41:45 `arrival` area 28 from 27 at (296,111); `d2dworld: arrived in level 28: 0 adjacent entries, 3 levels not linked yet`.
- 08:41:46 to 08:41:53 three `guard: reflex drank healing at life 55%` (the reflex guard still works), life 269 to 156.
- 08:42:26 `pace` line: wall 60 s, virtual 660 s, ratio 11.
- 08:42:45 `d2dworld: link wait over after 1m0.007s, 5021 polls`, then at once `nav: the gate is cut off by a door, opening it` (door (250,105), from (292,111)), `could not reach the gate door: context canceled`, then `status ... life 0 ... stuckFor 357 s`, then the death line. The hero was dead when the wait returned: the kills counter reads 50 before and after (no kill in the visit).
- `failsafe ladder: no progress in state traveling for 356s` follows, i.e. the bot itself sees a 6 minute no-progress state.

Code: `internal/d2dworld/world.go` lines 244 to 250 and `waitLinked` (lines 266 to 280): on a level change with `l.pending > 0 && LinkWait > 0` the update polls the neighbour list every 500 ms (wall) and steps the game through `Sleep` until everything links or LinkWait (60 s in the PG, `cmd/d2scenario/run.go` line 646) is over. The game advances (lockstep, ratio about 11) while the bot's main loop is inside that call, so no combat or movement decision is taken. V that it is the same call: `LinkPolls` in the log grows by about 5,000 per visit and the wall length is the full 60 s every time.

U: why the 3 neighbours of this Barracks never link in 60 s wall (the world.go comment says a lockstep d2d links neighbours only while stepped; here it is stepped, so the cause is probably the fork's room builder for this seed's Barracks layout, not the bot). Seeds 11 and 13 had a Barracks with an adjacent entry at once, so this is layout (seed) dependent (V that their lines differ, U that the layout is the reason).

Why the survival checks did not fire (V text, U cause): the autopsy `BUG` lines (deaths 4, 6, 7, 8) report that 4 to 6 healing potions sat in the belt and that the hero was never below the drink line for the whole 44 to 58 s; the `safety decision crowd-retreat` lines at the end of the wait carry `life 184 / 195 / 198` while the next line (`combat crowd: stepping away`) already has `life 0` and `combat move failed ... character is dead`. So the life value the safety code worked with was stale by the length of the wait. U: that the snapshot is only refreshed after `update` returns; not traced to a line of code here.

## 3. Kit, belt, merc, gear (V unless marked)

- Kit at the first arrival: 8 healing, 2 mana potions in the belt (`beltBoxes` Minor and Light Healing, Light Mana), 7 scrolls in the tome, life 283, mana 58, defense 87 (`zone entry` line). Not a thin kit: the six reflex drinks and the `heal 8` counters show potions were available.
- Merc: `merc: seen class=271 alive=true life=100 level=19 aura=-`, alive at every arrival; the merc has no aura (U whether that class has one at all).
- Gear after death 1: the corpse was not walked back for (`corpse decision`: once `retrieve:true`, then `a crowd killed it here and this area took a death in the last 12 h: not walking into it again` 3 times, `area avoided after a death spiral` 2 times, `killed by a boss` once). The corpse held about 46,924 gold of gear (`corpseValue`). From visit 2 on, `zone entry` shows `def 5`, then 83, 75, 42, 5, 12: the hero re-entered the Barracks with a rebuilt or empty body (`worn set changed ... now ""`, `gear risk: medium (no body armor equipped)`), gold 0 (`poverty rebuild after failed retrieval`). This made each later visit easier to lose but did not start the pattern: death 1 happened at def 87 with a full kit.
- Zeal only: at clvl 20 the hero has Zeal and the Might aura; Holy Fire is first spent at clvl 21 in seed 13 (`leveler: plan ... +1 Holy Fire`, V). With no fight in the visits, the skill choice is not part of the cause.

## 4. Why 11 and 13 passed and what seed 12 did instead (V)

- Area minutes (summary lines): seed 11 spent 150 and 137 minutes in Catacombs 3 and 2 (areas 36, 35) and 153,801 XP in 36; seed 13 spent 274 and 128 minutes there (153,811 and 110,419 XP); seed 12 never entered 34, 35 or 36 (no `arrival`), it spent 175 min in the Outer Cloister, 96 in the Act 1 cellar areas 21, 85 in 23, 83 in the Barracks, and gained 6,537 XP in the Cloister (V).
- Seeds 11 and 13 crossed the Barracks once (arrival, `1 adjacent entries`, kills on the way, `Catacombs 2` reached and its waypoint taken, then `wp: used` 150 and 86 times). Seed 12 never got that first crossing, so it had no Catacombs waypoint and the picker kept choosing area 35 or 36 as the target; each pick walked through the Outer Cloister into the Barracks again (12 arrivals). Seed 12 also hit `nav no usable gate` 103 times for the 27 to 28 exit and `Failsafe: resetting in town` 14 times (seeds 11 and 13: 0 and 1), i.e. the Outer Cloister walk is also unreliable on this seed (V counts; cause U, probably the same unlinked-neighbour layout).
- After the deaths the picker `excluded` list grows `[8,28,35,36]` (V): it then farms the cellar areas 21 to 23, which paid 15,841 XP in 236 virtual minutes there (about 4,000 per hour, V from the area summaries), so clvl stays 20. That is the plateau, not a stall of the leveler.

## 5. Same pattern as the Sorceress Barracks deaths? (V)

Yes, for the deaths of seed 12; the Sorceress doc ([sorc-clvl16-plateau.md](sorc-clvl16-plateau.md) finding 3) names the right place but the wrong mechanism.

- Sorceress run `sorcproof3/fresh`, seed 12 (same lab dir read-only): the first 8 Barracks arrivals (01:46 to 02:45 EST) at (293 to 297,111), each with `0 adjacent entries, 3 levels not linked yet`, `link wait over after 1m0.0xs ... linked [27]`, followed by death at (292,111) six times (Black Razor, Black Rogue x3, Devilkin, Champion Death Clan) or a `safety chicken` (the sorc doc counts 6 of its 8 deaths in the Barracks). Lines identical in shape to the Paladin ones. The Sorceress seed 11 had 268 link waits and passed, seed 13 had 12.
- Sorceress doc finding 3 says the hero "loses 100 to 190 life within seconds of arriving" and sends fix candidate 3 (bound the Barracks leg, do not demand 4 healing potions after entry) and the kit explanation (A). The logs read here show the hero is idle for the whole link wait and the life loss accumulates over 6 to 7 virtual minutes, not seconds, with a kit that was not empty in the Paladin case (4 to 9 healing potions). So candidate 3 would not have helped; the `route guard closed` text in its death `why` fields is the mid-route verdict of an already doomed visit (U).
- Not Paladin specific: no class, build, skill or kit fact enters the chain before the link wait. What differs is only that the Paladin (life 283, defense 87 at the first visit) lasts about 60 s wall where the Sorceress lasted the same 60 s with less life.

## 6. Side finding: `points not spent` x3 at clvl 21 on seed 11 (V)

Lines 93639, 93812, 93988 of seed 11 (09:05:51, 09:05:53, 09:05:55 wall, `attempt` 1, 2, 3, `stat 5, skill 1`), directly after `Reached level 21`.

- What happened: `pointsStep` (`internal/bot/leveling.go` lines 49 to 80) called `Leveler.Spend`, got no spending, and counted a failure each time (`after` equal to `before`). There is no `leveler: plan` line in seed 11 at all (V: 0 lines with `leveler: `), so `Do` returned before planning. In seed 13 the same two failures happened at clvl 21 (08:55:51, 08:55:55) and the third try at 08:55:58 worked (`leveler: plan ... +1 Holy Fire`, `statLeft 0, skillLeft 0`), likewise at clvl 22 (09:28:29, 09:28:32, success 09:28:36) (V).
- Likely reason (U, not traced to one line): `Leveler.Do` returns `ErrBusy` ("fight in progress", `busy()` in `internal/leveler/leveler.go` line 419: any live monster within 25 subtiles) and `Spend` turns `ErrBusy` into `nil`; the bot guard `pointsStep` only checks `hostileNear` within `ClearRadius` 30 and then treats the empty result as a failure. The three attempts came inside a fight in Catacombs 3 (log: `nav: followed, turning to fight`, kills during the same seconds).
- What stops the retries (V, code): `pointsDue` and `pointsStep` return false when `pointsFails >= 3 && pointsFailLvl == level`; the counter is only cleared when no points are pending (`!pointsPending`), when the spend succeeds (`after == 0` or `after < before`), or at a new level or game (the comment in the code). The retry gap is `bot.PointsRetrySec` (30 s, `internal/env/tuning_bot.go` line 160), but the three tries ran 2 s wall apart (about 20 virtual seconds at ratio 11, consistent with 30 virtual seconds, U), so all three fell into one fight window. After the third failure seed 11 stayed with 5 stat points and 1 skill point unspent for the rest of the run (about 30 wall minutes, no `leveler:` line afterwards, V) until the run was stopped at clvl 21. Cost: life and Holy Fire not applied; seed 13, whose third try worked, got them.
- Fix candidate (not done): count `ErrBusy` as a deferral, not a failure (do not increment `pointsFails`), or reset `pointsFails` when the hero reaches town or leaves combat for 30 s. Both are in `internal/bot/leveling.go` and `internal/leveler`; owner decides.

## 7. What would settle the open points

- Log in `waitLinked` the hostile count and the life at the start and the end of the wait, and have the main loop keep fighting (or at least the safety loop run) during the wait when hostiles are near. Today the hero is a sitting target for up to 60 s wall.
- Run seed 12 alone with `-d2d-linkwait 0` or with the wait only in town (the `pending retries of Update` path in world.go) to see whether the bot then fights and the neighbours link while it moves (U).
- A d2d-side check why this seed's Barracks (entry near (296,111)) has no linkable neighbour in 60 s: a fork question, not a bot one.
- Whether the Catacombs 2 waypoint can be reached another way for a seed whose first Barracks crossing keeps failing (the Jail 1 route that worked once at 08:52:50 shows the way exists; U whether it can be forced).

## Not the cause (V)

- Tome id: `hastp` true and 5 to 8 scrolls in every Barracks visit.
- Route guard: `route guard: open` in all 8 autopsies.
- Skill set or aura: no fight took place in the fatal visits.
- The kit size: 4 to 9 healing potions and 2 mana potions at death; the belt was not the limit.
