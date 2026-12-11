# Linux 8 h soak of the 0.1.6-soak bundle, and the clvl 13 plateau (card soak016, 2026-12-09)

GATE G2: PARTIAL, 8 h stable but on the pre-rc 0.1.6-soak bundle (commit 02ab38568), not the final rc bundle; see linux-soak-0.1.6-rc-bound-2026-12-10.md.

> status: record, docs only (nothing run, nothing started). Tags: V = read from the run's own files (named), S = derived from V lines, U = not shown. Target: classic 1.14d, no D2R facts used.

## Run and evidence

- Bundle `didle 0.1.6-soak`, bot commit `02ab38568`, hero Soaklin Sorceress, default plan (no plan chosen), `lockstep:false` (real time, 1x) (V `d2bot.log.2` line 7). Start 2026-12-08 18:52:48 EST, `stop exit 0` 2026-12-09 02:56:58 EST (8 h 04 min), 48 samples every 10 min.
- Evidence = the run folder copy `linuxsoak-final-0.1.6/`: `samples.log`, `verdict.txt`, `d2bot.log.2` (oldest, start to about 23:30), `d2bot.log.1`, `d2bot.log` (newest). All three logs concatenated oldest first give 483 `minute` lines for 483 min (V). Every number below was recomputed by parsing the logs, not copied from the old verdict script.

## 1. Verdict per check (old script line, then corrected)

| # | check | old script | corrected | evidence |
|---|---|---|---|---|
| 1 | no crash | PASS | PASS | 48 of 48 samples `"running": true`, `heartbeat_age_sec` at most 5, same bot pid 2099210 all night (V `grep -c heartbeat_age_sec samples.log` = 48; `grep '"running": true' samples.log \| wc -l` = 48). 0 lines with `panic` in the three logs (V `grep -c panic`). The d2d child restarted 111 times by design (see 2). |
| 2 | no stall | PASS | PASS on throughput, but see plateau | kills rose in every 60-min block (400, 338, 426, 494, 590, 546, 570, 628; V minute lines). The `progress` line moved at every sample to the end (kills 3,923 at 02:46, 4,039 at 02:56). xp rose in every block (table 2). clvl did not move for 69 min, section 3. |
| 3 | memory | PASS | PASS | d2d max RSS 915,316 kB (V `verdict.txt`); `d2d pids=1` in all 48 samples (V `grep 'd2d pids' samples.log`); the sampler's `relaunch total=0` is the old phrase mismatch: the real count is 111 `relaunch` lines (V `grep -c '"msg":"relaunch"'`; by reason chicken 61, leave 38, newgame 7, savepoint 5, V last minute line `relaunchBy`). |
| 4 | deaths | PASS | PASS | `deaths` 0 in every minute line and every `progress` line (V). No `death autopsy` line. 61 chickens and 17+ town portals in the Underground Passage are the near-deaths (section 3). |
| 5 | clean stop | FAIL | PASS on the log, one open point | The FAIL is the harness artifact (the old script lacks the line `after stop: no bundle process left`): the log has `didle: stopped` and `stop exit 0` at 02:56:58 (V `samples.log` lines 1541 to 1543). The post-stop `ps` at 02:57:21 still listed ONE process, pid 2099248 `.../didle` (V `samples.log` line 1544), 23 s after the stop; it was the second `didle` pid of every sample, i.e. the daemon wrapper. A `ps -eo pid,cmd \| grep linuxsoak/bundle` run at write time shows nothing (V, read-only, this session). So no process is left now (V), but "gone within 23 s" is U for the stop moment. One measurement settles it: poll `ps` every second for 30 s after `didle stop` in the new harness (the fixed script prints the line). |
| 6 | disk | PASS | PASS | data/home free 98,791 MB at start, 73,925 MB at end; log 23,632 kB (V `samples.log` `disk` lines; the 73 GB end value is the folder's disk, not the soak). Three log files, 13,295 + 43,475 + 43,800 lines, rotation works (V `wc -l`). |
| 7 | points spent | UNKNOWN | PASS by hand | `plan unavailable` in every sample (token read bug, fixed later in soaktoken; V). By hand: 70 `auto-alloc` lines (53 in `.2`, 17 in `.1`; V `grep -c auto-alloc`), the build line says `sorceress_normal30`, the bot spent each point at its level (`auto-alloc: clvl 13 -> +1 vit`). Max life rose 80 to 136 and max mana 47 to 95 with level (V minute lines), so points are being spent; nothing is banked. |

Corrected row: `1 PASS 2 PASS 3 PASS 4 PASS 5 PASS (log) / U (process at +23 s) 6 PASS 7 PASS`. The progression fails separately, below.

## 2. Progression timeline (V `minute` lines; `xp` is cumulative experience)

`xp` in the minute line is `p.Exp`, the character's total experience read from game memory (V `internal/bot/observe.go:1188`). It matches the D2 table: the first minute line at clvl 13 reads 113,016 against the table's 112,725 for level 13, and 44,484 at the first line of clvl 9 against 44,396 (V `internal/telemetry/exp.go:6-9`, a table read from the game's MPQ). It is not a per-hour or per-area counter.

Level-ups (first minute line at the new level, EST; session minute = minutes since 18:52:48):

| clvl | time | session min | xp | kills | area then |
|---|---|---|---|---|---|
| 2 | 18:54 | 1 | 519 | 23 | 2 Blood Moor |
| 3 | 19:02 | 10 | 1,767 | 78 | 2 |
| 4 | 19:14 | 22 | 3,783 | 164 | 1 town |
| 5 | 19:38 | 46 | 7,950 | 337 | 8 Den of Evil |
| 6 | 20:09 | 77 | 14,333 | 493 | 9 Cave 1 |
| 7 | 20:43 | 111 | 22,783 | 695 | 9 |
| 8 | 21:25 | 153 | 32,912 | 922 | 9 |
| 9 | 22:05 | 192 | 44,484 | 1,263 | 3 Cold Plains |
| 10 | 22:48 | 235 | 57,840 | 1,617 | 3 |
| 11 | 23:21 | 268 | 72,534 | 1,934 | 4 Stony Field |
| 12 | 00:16 | 323 | 90,190 | 2,423 | 4 |
| 13 | 01:47 | 414 | 113,016 | 3,303 | 4 |
| 14 | not reached; needs 140,906 | | 129,768 at the stop | 4,039 | |

Per 60-min block (V; first column is the span of the 60 minute lines):

| span | clvl | xp gained | kills | deaths | potions used | d2d relaunches | max life / mana | top areas (minute lines) |
|---|---|---|---|---|---|---|---|---|
| 18:53-19:52 | 1 -> 5 | 10,506 | 400 | 0 | 2 | 4 | 80/47 | 2:42, 8:8, 1:7 |
| 19:53-20:52 | 5 -> 7 | 14,707 | 338 | 0 | 46 | 7 | 94/59 | 9:29, 3:18, 1:8 |
| 20:53-21:52 | 7 -> 8 | 16,285 | 426 | 0 | 58 | 10 | 101/65 | 3:20, 13:15, 9:10 |
| 21:53-22:53 | 8 -> 10 | 18,642 | 494 | 0 | 50 | 18 | 115/77 | 3:33, 1:9, 4:7 |
| 22:54-23:53 | 10 -> 11 | 22,931 | 590 | 0 | 51 | 14 | 122/83 | 4:35, 1:9, 3:7 |
| 23:54-00:53 | 11 -> 12 | 19,674 | 546 | 0 | 56 | 19 | 129/89 | 4:29, 3:17, 1:10 |
| 00:54-01:53 | 12 -> 13 | 11,955 | 570 | 0 | 40 | 19 | 136/95 | 3:19, 4:14, 2:13 |
| 01:54-02:53 | 13 -> 13 | 13,878 | 628 | 0 | 50 | 19 | 136/95 | 4:21, 3:17, 1:12 |

(Areas: 1 Rogue Encampment, 2 Blood Moor, 3 Cold Plains, 4 Stony Field, 8 Den of Evil, 9 Cave 1, 10 Underground Passage 1, 13 Cave 2.) The last 3 minute lines (02:54-02:56) add 1,151 xp.

Shape (S): xp per hour peaked at 22.9k at clvl 10-11 and fell to 12-14k from clvl 12; kills per hour did not fall (570 to 628). So XP per kill dropped, the hero kills the same number of monsters worth less.

## 3. Why clvl 13 for 69 minutes (and 3 h of slow climb)

### 3.1 It is not a stall and not a slice cap

- The 13 to 14 gap is 28,181 xp (140,906 minus 112,725, V table). At the late rate (13.9k xp per hour, V block 8) that is about 2 h; the hero gained 16,752 xp in the 69 min at clvl 13 and needed 11,138 more (V: 140,906 - 129,768). Level 14 would come near 03:45 on this pace (S). The 12 to 13 gap (22,535 xp) took 91 min. Each level needs about 25 percent more xp than the last (V table: 17,500 at 11-12, 22,535 at 12-13, 28,181 at 13-14) while xp per hour fell, so levels slow down. A plateau of an hour is expected, not a fault of the plan.
- The bot's own step was `level.14` the whole time: 45 of the 69 clvl-13 minute lines read `Quest: fighting (Level up to 14)`, 15 `Recovery: farming gold`, the rest chores (V minute lines; `task step ... step level.14 outcome ran` repeating, V). `StepLevel(n)` is a repeat step with a 30-min budget, `Need = level < n` (V `internal/task/steps.go:138-142`). No cap fired.
- Level plan: the Sorceress row of `internal/plandata/levelplan-normal.json` is `active: false`, so the bot keeps the shipped rows of `progression-normal.json` (V levelplan file `classes.sorceress.active`; the tag says "U: entries are today's caster rows"). The bot nonetheless logs `level plan: clvl 13 -> area 6 Black Marsh (in window 9-13)` and, at 02:37, area 34/36/35 Catacombs (window 13-21) and area 7 Tamoe (V `grep 'level plan:'`). So the target areas at clvl 12 to 13 were Dark Wood (5), Black Marsh (6), Tamoe (7), and the Catacombs from 13 (V). The windows are not a cap: exits are inclusive levels from which a later row pays more (V levelplan `doc`).

### 3.2 What actually held the hero in Cold Plains and Stony Field

The named cause is the road, not a gate (V throughout):

1. The only way on foot from Stony Field to Dark Wood is Stony Field (4) -> Underground Passage 1 (10) -> Dark Wood (5) (V `internal/nav/route.go:35-36`, "the only way on foot"). Black Marsh, Tamoe and the Catacombs are behind Dark Wood (U for the Catacombs, shape of the sorc-b-slow doc).
2. The admission floor for that road is `underground_passage` caster: clvl 8, max life 100, kit 2 healing + 1 portal (V `internal/plandata/admission.json`, `roads`). The hero passed it (clvl 13, life 136) so the early-road guard never refused: 0 `early road` lines (V `grep -c 'early road'` = 0). This is the opposite of the sorc-b case ([sorc-b-slow-2026-12-08.md](sorc-b-slow-2026-12-08.md)), where the floor blocked the road.
3. The hero entered Underground Passage 1 52 times and Dark Wood once (V `Entered ...` lines: 52 vs 1). In area 10 the safety layer chickened or town-portalled 35 + 17 times in the run, and since 01:00 21 + 11 (V `safety decision`, by area). The one Dark Wood entry also ended in a chicken (V). `relaunchBy` chicken 61 and leave 38 (V). Underground Passage 1 pays 1,581 xp per minute (18,977 xp in 12 min, V `area summary` sums) against Stony Field 397 (44,904 in 113), Cold Plains 252 (33,752 in 134), Cave 1 327 (17,662 in 54), so the one profitable stretch is exactly where the hero cannot survive.
4. Why it cannot survive: zone entry lines show `def 6, dmg 1-5, ar 90, merc none` at clvl 1, 6, 8, 10, 11, 12 and 13 (V `zone entry`, sampled every 60th). It wore one item (`worn 4:1/63`) all night (V). Max life 136 at clvl 13. Fire Bolt `cast expect failed ... no_effect` 370 times and `out of mana: backing off` 570 times (V message counts). Gold 27 at the end (V last minute line); `step refused ... needs_gold_farm ... healing potions 1/4, mana potions 0/2 missing, gold below the price` repeats in the last minutes (V). The hero is poor and naked: gold does not buy the 4 healing + mana kit, so every trip to the passage burns the few potions and ends in a chicken.
5. After every chicken the bot relaunches d2d (111 relaunches, about 14 per hour), walks town, buys what the gold allows, and the picker offers Dark Wood again. The between phases fall back to Stony Field and Cold Plains (V area-summary visits), which are below their `leave_clvl` (Stony Field leaves at 12, Cold Plains at 8; V `progression-normal.json`) and pay 250 to 400 xp per minute.

### 3.3 Why the hero is naked and merc-less (S, by design)

- `resource.gearDecisions` default 0: "the bot never equips, swaps or buys equipment and never fills an empty slot" (V `docs/knobs.md:535`). `resource.pointsDecisions` default 0 too, yet the `auto-alloc` lines spent points (the Sorceress build fires from the plan table; V logs), so points are not the gap. Measured runs set the legacy values through `D2BOT_RUN`; a soak does not.
- `quests.board` default 1: a quest runs only after the player taps Start, and Hand in (V `docs/knobs.md:602`). Nobody taps, so Blood Raven (the free Rogue merc) never started: `merc: none at clvl N ... act 1 rogue hire free rogue pending` 5 to 9 times per level and 0 `Burial Grounds` entries (V). Den of Evil was entered 3 times and cleared (clvl 5).
- The board also reports the other gate: `act gate unmet ... gate_torso: have no body armour on; gate_level: are 7..10 under the level 18` for the Andariel quest, and `Training toward Sisters to the Slaughter: level is not the gap, the margin still says too hard (gear, potions or resistances)` (V). That is the intended hold, not a plateau cause.
- Route guard lines in the plateau: `route guard: blocked tower (no merc, clvl 13 < 15)` and sometimes `blocked monastery (2 healing potions < 3)` / `(0 mana potions < 2 (caster))` (V). These close the Forgotten tower and the Monastery, the other off-road XP, which also keeps the hero in Act 1 low fields.

Verdict on the plateau: a deliberate-by-defaults player-gated state (no gear decisions, no board taps, no merc) combined with a progression road (Underground Passage 1) that a naked 136-life hero cannot cross; the bot is not stalled and no slice cap or kit-floor refused a level. Named gate: none refused; the chicken/poverty loop at the Underground Passage is the choke (V). `Fire Bolt no_effect` 370 times is a second signal worth its own look (U cause: skill is Fire Bolt on a table that says Charged Bolt 9 in the planner shadow; V `planner shadow ... plan=Charged Bolt/9 ... unsupported_points,mana_starved`).

## 4. Comparison

### Mac 0.1.5 (docs/probes/mac-soak-0.1.5-final-2026-12-08.md)

- Mac: clvl 10 reached at 15:16:41 (6 h 01 min in) and nothing for the last 119 min; 49-life hero, points unspent, "no plan chosen" (V that doc, criteria 2 and "Things to know"). Kills about 352 per hour.
- Linux 0.1.6: clvl 10 at 235 min (3 h 55 min), clvl 13 at 414 min, kills about 500 per hour (4,039 in 8.07 h, S), max life 136 at clvl 13. The default-plan card and points fix did their job: 2 more hours of progress and 3 more levels. The shape of the plateau is the same family (no gear, no merc, board untouched), at a later level, with 136 life instead of 49.

### Earned Sorceress runs

The earned runs are lockstep-accelerated (about 4.5 game minutes per wall minute with 3 in parallel; V `earned-sorceress-andariel-2026-12-04.md`) but their counter is the game minute, one `minute` line per virtual minute; the Linux soak is 1x, 1 `minute` line per real minute. So the two columns compare game minutes with real minutes (S; the Linux real minutes also carry d2d relaunch and load time: 111 relaunches, U how many minutes that is).

| source | clvl 13 at | clvl 14 at | clvl 16 | Andariel |
|---|---|---|---|---|
| soak 0.1.6 (this) | 414 min | about 530 (S, extrapolated) | not reached | not reached |
| earned seed 2710, 2nd attempt | by 340 min (clvl 13 at the stop) | not shown | 780 min on the 1st attempt | not killed in that run |
| earned 2711 | not shown | 385 min (clvl 14) | 780 | not killed |
| earned 2720 (sorc-a) | clvl 13 with 168 max life; minute U | | | clvl 18 at Andariel |
| earned seeds, 12-04 | | | | clvl 18 at Andariel at about 1,100 to 1,410 game min (V) |

(V `sorc-earned-2026-12-07.md` tables, `sorc-b-slow-2026-12-08.md` life table, `earned-sorceress-andariel-2026-12-04.md`.) Those runs set `quests.board` driver taps and `resource.gearDecisions/pointsDecisions` on (V `sorc-earned` setup), so they have merc, gear (def 55 to 63 at clvl 18) and Blood Raven by game minute 119 to 178.

Reading: the soak reaches clvl 13 about 75 to 100 min after the earned hero (414 vs 340 or less), and is about 1.3 times slower per level at that point and diverging: earned 2711 is clvl 14 at 385 min, the soak will be at about 530 (S). Max life at clvl 13 is 136 against 168 for 2720 (V). The soak's pace is consistent with a hero that fights the same fields without gear, merc or Blood Raven, not with a regression: the early levels (clvl 5 at 46 min against Den at game min 54 to 59; V) match the earned pace, and the difference grows after clvl 9 where the earned hero has the merc and the Catacombs route (V). Is it a regression against 0.1.5? No, it is better (above). Is it a regression against the earned pace? Not shown: U, because no earned run used the default knobs. One measurement settles it: run the same seed and bot with `D2BOT_RUN` unset (defaults) and with it set (earned knobs) in the lab and compare minute-to-clvl 13.

## 5. Open items and what would settle each

| claim | tag | one measurement |
|---|---|---|
| the post-stop process at 02:57:21 was only a wrapper on its way out | U | new harness: `ps` polled each second for 30 s after `didle stop` (the fixed script prints the line) |
| Dark Wood is entered rarely because the Underground Passage kills the kit, not a pathing bug | V on counts, S on cause | in a lab run with 100 healing potions, no chicken: does the hero cross? (the bot-level answer is whether `chicken` fires from a wide `chicken` threshold at life 136) |
| plateau speed matches an earned hero with defaults | U | same seed, defaults vs earned knobs, minute to clvl 13 |
| `Fire Bolt ... no_effect` 370 times is real wasted casts | U | count `cast expect failed` by area and skill in `d2bot.log*`: if all are area 10 / out-of-range, ignore; else it is a combat bug |
| a 28k-xp level takes 2 h at 14k per hour | S | continue the same hero for 2 more hours (the hero is saved, the data dir read-only for this card) |

## What to do next (proposal, not decided here)

- For a soak that tests progression, the harness should set the earned knobs (gear and points decisions, board taps) or the report must say "player-gated" instead of "plateau".
- A card for the Underground Passage crossing of a naked hero at clvl 12 to 13: either keep the hero below it until the kit holds (the early-road guard has a min life 100 floor only) or farm Cave 2 / Catacombs paths that do not need it.
