# Why the Sorceress dies: GK, GL and GS runs of the 2026-12-18 recert night

> status: analysis, docs only (card sordeath, TASK-75026). Read-only: no run, no game, no Go, no knob changed. Tags: V = verified (how is said), S = secondary, U = unverified.

## Short answer

1. Three of four deaths (173 of 230) happen in the Monastery and Catacombs, at about 15 deaths per 100 game minutes against about 1 everywhere else. The hero is there because the board walks the Andariel road from clvl 12 on.
2. The hero does not get out. In 98 deaths (43%) a town portal was already open in that zone visit and the bot started another fight instead of stepping through. In 44 more (19%) the portal cast was sent and the click was dropped.
3. The character is weak for that road: 112 to 116 life at clvl 14 to 17, and 10 of its 17 skill points sit in Nova and Static Field while Charged Bolt (level 4) makes 85% of the kills.
4. No death looks load-induced. The game is stepped by the bot, and the death rate does not rise when the host is slow.
5. sldrink, routedanger and `boss.brCasterLevel` 9 do not address items 1 to 3. Expected effect of each is small or none (section 6).

## 1. Data and method

- Source: the night cache `night-2026-12-18/<arm>/level.fresh-andariel-sorc-b-recert-<seed>/out/*.bot.log`. A reference `GK-6150:325006` means line 325006 of that run's bot.log. Times are wall clock, EST.
- The `.jnl` files are d2dctl command journals (frame number, verb); they carry no death marker (V: `grep -c '"death'` on the 6154 journal is 0). They were used for the lockstep check only.
- Every death writes `character died` (life trail, belt, potions) and `death autopsy` (mode, hostiles, merc, guard). Both were parsed for all runs, plus the lines between the last `zone entry` and the death (V: scripted parse, 241 of 241 deaths matched).
- Snapshot 2026-12-18 00:51 EST. GK 6150 to 6152, GK2 6153, GL1 and GL2 were still running, so later counts are higher.
- 230 deaths on the three current pins (PIN-G, PIN-K, PIN-L), 11 on the old pins (A, F). The 230 are the base of every count below.

| Arm (pin) | Seed | Game min | clvl | Deaths | In Monastery/Catacombs | Median pace |
|---|---|---|---|---|---|---|
| GS (PIN-G, control) | 6131 | 2802 | 18 | 47 | 37 | 10.3 |
| GS | 6130 | 2091 (stalled) | 13 | 9 | 6 | 8.1 |
| GK (PIN-K, Charged Bolt fix) | 6150 | 2025 | 17 | 47 | 43 | 8.1 |
| GK | 6151 | 1929 | 17 | 40 | 25 | 10.3 |
| GK | 6152 | 2683 | 17 | 35 | 34 | 12.4 |
| GK2 | 6153 | 1134 | 16 | 16 | 10 | 6.7 |
| GK3 | 6154 | 629 | 15 | 9 | 6 | 5.3 |
| GK4 | 6155 | 932 | 15 | 15 | 9 | 8.4 |
| GL1 (PIN-L, drink 75/60) | 6170 | 378 | 13 | 8 | 3 | 7.7 |
| GL2 | 6171 | 350 | 12 | 4 | 0 | 6.8 |
| A (old pin, other build table) | 6116 | 1405 | 16 | 3 | 0 | 10.8 |

V (last `minute` line of each log). Pace is game seconds per wall second.

Control A is not a fair control: it ran build table `sololeveling_sorceress_leveling`, spent 788 of its game minutes in Stony Field and never entered the Monastery (V: `minute` lines by area). Its 3 deaths show that the open areas are safe, not that the old pin played better.

## 2. Where and when

| Area | Deaths | Top killers |
|---|---|---|
| Cathedral | 52 | Tainted 18, Wraith 13, Dark One 10 |
| Catacombs 4 | 27 | Dark One 14, Afflicted 8, Andariel 2 |
| Barracks | 24 | Bone Archer 9, Black Rogue 8 |
| Jail 1 | 17 | Champion Death Clan 12 |
| Catacombs 3 | 16 | Afflicted 10 |
| Catacombs 1 / 2 | 14 / 13 | Dark One, Tainted |
| Tamoe Highland | 14 | Returned Mage 4 |
| Other Monastery levels | 10 | |
| Tower Cellar 2 and 3 | 9 | |
| Outdoor and caves, all others | 34 | Rakanishu 5, Dark Ranger |

- Monastery and Catacombs: 173 deaths in 1168 game minutes, 14.8 per 100 minutes. Everything else, town included: 57 deaths in 5897 minutes, 1.0 per 100 (V).
- By level: clvl 1 to 9, 0.8 per 100 minutes; 10 to 12, 1.5; 13 to 14, 1.4; 15 to 18, 2.0 (V, at the 219-death snapshot). Deaths rise with level because the board sends the hero to the Monastery, not because the hero gets weaker.
- The killers are below the hero: 221 of 230 killers are 3 or more levels under the character (V: `killerLevel` against clvl).
- The hero arrives healthy: 176 of 230 entered the death zone at 90% life or more, none below 50% (V: `zone entry`).
- The same spot kills again. Same map per seed: GK-6150 died 7 times at the Cathedral door from the Inner Cloister (tile 70,160: lines 268768, 310801, 311796, 325006, 360069, 380955, 435361); GK-6151 died 9 times to one Champion Death Clan pack in Jail 1 (108770 to 340910); GS-6130 died 6 times in 89 wall seconds at one Barracks spot (142609 to 145695), then stalled. 32 deaths (14%) follow a death in the same area within 90 wall seconds (V).

## 3. Ranked causes (each death counted once, first matching row)

| # | Cause | Deaths | Side | Reference |
|---|---|---|---|---|
| 1 | A town portal was opened in this zone visit; the bot did not enter it and fought on | 98 (43%) | bot: escape | GK-6150:324993 to 325006; GS-6131:576858 to 576887 |
| 2 | Town portal cast sent, click dropped, no portal (three tries, then dead) | 44 (19%) | bot or engine: escape | GK-6150:145791 to 145807 |
| 3 | Burst: from 60% life or more to dead within 5 game seconds, potions in the belt, no portal tried | 44 (19%) | character and route | GK-6150:406895; GK-6151:462228 |
| 4 | Slow loss with healing potions left; the bot drank at the leave-game line and never chose an exit | 29 (13%) | bot: escape rule | GK-6150:324118; GS-6131:597575 (Andariel) |
| 5 | No healing potion in the belt, no portal attempt | 15 (7%) | bot: potions, gold | GK-6150:468549; GK4-6155:210313 |

V for the counts (scripted, markers between `zone entry` and `character died`). The split by arm is the same shape: row 1 is 64 of 162 in GK, 28 of 56 in GS, 6 of 12 in GL.

### Row 1 in detail (the largest single cause)

Sequence, GK-6150 lines 324873 to 325006 (V, read line by line): waypoint to the Inner Cloister at 115 of 115 life, 8 healing potions, merc alive, clvl 16. Door into the Cathedral. Four Tainted follow; nav turns to fight (`nav: followed, turning to fight`). Two 4-second fights, 8 casts, 0 kills, 57 life lost in the first. Four potions drunk. At 23 life the fight ends with `end=townPortal`. The travel step then reports `action failed ... exit to Catacombs Level 1: combat: opened a town portal, go to town`, the runner logs `failed step with hostiles near: fighting before the retry wait`, casts Frozen Armor, and the hero dies on the arrival tile.

Why (V by code read, `internal/`): the fighter returns `combat.ErrTownPortal` after a successful cast (`combat/fight.go`). The bot's fighter adapter maps it to `bot.ErrPortalOpened`, which starts an emergency town trip (`cmd/d2bot/adapters.go` `mapCombatErr`, `bot/loop.go`). The fight that nav starts on a travel walk (`nav/pursuit.go`, `n.Yield`) returns the unmapped combat error; `bot/goal.go` wraps it as `exit to <area>: ...`; the loop sees an ordinary failed step and calls `failFight` (`bot/failfight.go`), which fights again next to the open portal. U: which wiring carries the nav fight, and how often the hero would have reached the portal alive.

The hero does survive this path when the pack is thin: GS-6131:529457 to 529515 shows the same failed step, 14 refused second casts, then a town trip that enters the portal.

83 of the 98 deaths carry the `failed step with hostiles near` line (V).

### Row 2 in detail

`d2d portal: click without a portal` and `d2d town portal attempt failed ... the click was dropped (source unchanged)`, three tries inside 0.1 wall second, then `reflex: forced safety action failed` (GK-6150:145795 to 145802). 47 deaths have this marker, 44 as the first matching row. U: whether the engine drops the click or the bot sends it too early (hero mid-swing, door, potion click in the same frame).

### Rows 3 to 5: contributing factors (not exclusive)

| Factor | Deaths | Tag |
|---|---|---|
| On the Andariel road while travelling (`Go to Catacombs level N`) | 95 (41%) | V autopsy `doing` |
| Mode moving at death (not in a planned fight) | 112 (49%) | V autopsy |
| Escape decision replaced by a guard since zone entry (`combat escape blocked`) | 206 (90%) | V |
| of these, last block is softcore reflex: wanted leave game, drank a potion | 151 at the 219 snapshot | V |
| No merc at death | 110 (48%) | V autopsy |
| No healing potion in the belt at death | 58 (25%) | V |
| Only Minor Healing potions drunk in the last minute | 192 (83%) | V `potionTiers` |
| Gold (pack and stash) under 100 at death | 78 (34%), 68 of them in the Monastery or Catacombs | V last `minute` |
| Mana under 15% at death | 33 (14%) | V |
| Champion killer | 25 (11%) | V |
| Unique or boss killer | 34 (15%), Andariel 2 | V |
| On a corpse run | 8 (3%) | V |

## 4. Bot decisions against character and game

### Bot decisions

- Escape (rows 1, 2 and 4: 171 deaths). The exit either is not taken, fails at the click, or is replaced by a Minor Healing potion at the leave-game line. The last one is the owner's softcore rule of 2026-12-14 (`combat/safety.go` `softcoreReflex`: potion, then portal, then fight on). It works as written; with potions of 30 life against a pack it is a slower death (S: code comment "a pack takes 15 to 30 life per s").
- Route (173 deaths). The board walks the Andariel road at clvl 12 to 18. The route guard says `open` at 171 of the 173 deaths (V). The road has no memory that helps: the hero re-enters the same door into the same pack (section 2).
- Fight choice. On a travel walk nav starts yield fights of 4 seconds on the arrival tile; in the example they made 0 kills in 8 casts. After a failed step the runner starts a sweep at 16% life (`bot.failFightN` (3)).
- Potions and gold. Median 4 potions drunk in the last minute; 83% of deaths used only Minor Healing. A third of the deaths happen with under 100 gold, so the next kit is thin: the last belts read empty with 11 gold (GK-6150) and 35 gold (GK3-6154). The merc was revived 11 to 18 times per long run at about 600 gold each, and `merc: revive skipped` appears 71 times in GK-6150 (V).
- Merc. None at 110 deaths. GK-6150 claimed the free Rogue only at clvl 15 because the Blood Raven walk was held by the kit gate (`not ready: quest walk (no town portal for a quest walk)`, line 34823), not by a level floor (V).

### Character and game

- Life: 101 at clvl 12, 112 to 116 at clvl 13 to 17, 127 at 18 (V: `minute` lines). The build table spends on energy and strength first (S: note in `internal/plandata/build-sololeveling_sorceress_start.json`).
- Kill speed: by clvl 17 the points are Charged Bolt 4, Static Field 4, Nova 6, three one-point skills (V: `auto-alloc` lines, GK-6150). Kills after line 250000 of GK-6150: Charged Bolt 4163, Fire Bolt 319, Frost Nova 205, Attack 145, Static Field 34, Nova 0 (V: `last_skill`). The build file says so itself: "our profile has no Nova band, so this table runs with the lightning profile". The planner's own shadow line flags it every level: `plan=Nova/6 profile=Charged Bolt agree=false ... warnings=unsupported_points,mana_starved`.
- Monsters: Tainted and Dark One packs at the Cathedral and Catacombs doors, Bone Archers in the Barracks, one Champion Death Clan pack in Jail 1. 104 of 230 killers are ranged. 44 deaths are bursts no potion rule can answer (row 3).
- Game side only: Andariel herself killed twice. Blood Raven killed nobody; no death in the Burial Grounds (V, all 241 deaths).

### Load

- The game runs in lockstep: the journals carry `step` verbs (22,943 in the first 400,000 lines of the 6154 journal) and the `pace` line reports steps and game ticks (V). Game time moves only when the bot steps, so a slow host slows both sides.
- Death rate by pace of the wall minute, Monastery and Catacombs only: pace under 6, 19.0 per 100 game minutes; 6 to 8, 15.3; 8 to 10, 21.4; 10 or more, 13.0. Elsewhere: 0.8, 1.3, 1.0, 0.7 (V). No trend.
- GK3-6154 ran at the lowest pace (median 5.3, stopped by the load rule) and had 9 deaths at 600 game minutes, against 9 to 16 for the other seeds that had reached the Monastery (V).
- U: one timer, `reflex: the cancelled action did not return in time ... waitedMs 1200`, was not checked for wall-clock use.
- Verdict: no death looks load-induced (V for the rate, U for that one timer).

## 5. The Charged Bolt fix (PIN-K) and the drink arm (PIN-L)

- GK against GS at 800 game minutes: GK 15, 20, 4, 12, 10 (seed 6152 was still at clvl 13 outside the Monastery); GS-6131 12 (V). No reduction. The fix changes how Charged Bolt is cast; the deaths come from the road, the exit and the build.
- GL (drink 75, mana 60): 12 deaths in 728 game minutes, clvl 12 to 13. GK at clvl 10 to 14 runs at 1.4 to 1.5 per 100 minutes (V). No visible gain; two seeds, so weak evidence.

## 6. The proposed changes

| Change | Expected effect on these deaths | Data location |
|---|---|---|
| sldrink (TASK-75017, branch agent/sldrink): drink at life 75, mana 65 | None measurable (U). The hero already drinks a median 4 potions in the last minute and 83% are Minor. Earlier drinking empties a 4 to 8 potion kit sooner; 25% of deaths already have an empty belt and 34% have no gold for the next kit. GL arm: no gain (V, weak). | Build-specific, in data: `drink` block on profile sorceress/lightning, `internal/combat/classdata/profiles.json`. Side effect named in its card: the three fallback-lightning builds share the profile. |
| routedanger (TASK-75019, branch agent/routedanger): Sorceress floor 15, 14 with a merc, for the Catacombs 4 road | Blocks at most 41 of 230 (18%) directly (V: deaths on the road below the floor). 129 of the 173 road deaths happen at clvl 15 or more, at 14.1 per 100 minutes against 17.3 below 15 (V). So it moves the deaths later. Its premise "about 150 life" at clvl 15 is wrong: life is 114 (V). | Build-specific, in data: `internal/plandata/route_danger.go`, row per leg and class. A life floor (as the Tower guard has: `no merc, life N < 150`) would fit the evidence better than a level floor (U). |
| `boss.brCasterLevel` (6) to 9 | None on deaths (V: no death to Blood Raven or in the Burial Grounds in 241). She is first tried at clvl 10 to 11 already; the delay to the merc is the kit gate, not the floor. | Go literal default in `internal/task/gate.go`, knob in `internal/env/tuning_boss.go`, keyed by a caster flag, not by build. It is a build-flexibility leftover; a row in `internal/plandata` would be the right home. |

### Changes this analysis finds (ranked by deaths touched)

| # | Change | Touches | Kind and location |
|---|---|---|---|
| N1 | Take the open portal on a travel walk: map the nav fight's portal result to the emergency town trip, as the fighter adapter does | 98 (43%); saved share U | Bot bug, code, no build data: `internal/nav/pursuit.go`, `internal/bot/goal.go`, `internal/bot/loop.go`. Not build-specific. |
| N2 | Do not start the failed-step sweep while a safety action is pending or life is under the leave-game line | 83 (inside N1) | Code: `internal/bot/failfight.go`. Arm test without code: `bot.failFightN` (3) to 0 (U: brings back the Paladin wait deaths the knob was made for). |
| N3 | Find why the portal click is dropped | 47 (20%) | Card for the bot lane (and the engine lane if the engine drops it): `d2d portal: click without a portal`. Not build-specific. |
| N4 | Make the build cast what it buys: a Nova band for this build, or keep the points in Charged Bolt until one exists | All deaths from clvl 12 (210); size U; Nova costs mana and the planner already warns `mana_starved` | Build-specific data: key `combat` in `internal/plandata/build-sololeveling_sorceress_start.json`; profile sorceress/nova exists in `internal/combat/classdata/profiles.json` (`requires: Nova`). No Go. |
| N5 | Do not walk the Andariel road while the hero cannot hold its first door: an arrival row for the Cathedral and Jail 1 doors, or a life floor on the road | 173 (75%); size U | Data: the route danger table (per class) and the arrival rows read by `combat/safety.go` (`Arrival`; table location not read, U). |
| N6 | Potion tier and gold: buy Light Healing when the life pool passes about 100; stop reviving the merc at 600 gold when the belt is empty | 58 empty belts, 78 under 100 gold; U | Town potion plan and merc gold rules; location not read (U). Tier by life is class-neutral. |

Order I would run them: N1 and N2 (one small bot fix), N3, N4, then routedanger as a life floor. sldrink after N6, not before: it spends potions the hero does not have.

## 7. Not checked

- No new run; every expected effect above is a judgment from these logs (U) unless tagged V.
- Whether Akara sells Light Healing in Normal Act 1 in this engine (U).
- Why the hero spends 47% of its game minutes in town (6169 of 13234 at the 219 snapshot, V); it looks like gold waits, not read.
- The Paladin arms were not read; row 1 is class-neutral code, so they may show it too (U).
- Analysis scripts are not in the repo (scratch only); the counts can be rebuilt with `grep '"msg":"character died"'`, `grep 'death autopsy'` and the markers named in section 3.
