# Amazon seed 6212, Andariel: why 34 board runs killed nothing

> status: study (card amazonboss2, TASK-75542), doc only; nothing here is verified live and no code, data or knob was changed. Sibling of [amazonboss-cause-2026-12-23.md](amazonboss-cause-2026-12-23.md) (seed 6210, before the Amazon row). Author line is the agent run, branch agent/amazonstudy2.

Tags: V = read in the bot log or the code (log line number or file:line given), S = derived from V lines (my counts), U = unverified or inference.

## 1. Findings first

1. **The hero never hurt Andariel enough; the retreat rule is not the only gap.** In 34 board runs the last Andariel life reading was 88 to 100 percent in 28 runs. The best reading was 29 percent once (run 14), then 50, 51, 66, 72, 72 (V, table in section 3, `boss view: unique` lines). A hero that cannot take her under 50 percent in 4000 virtual minutes is short on damage before the retreat line matters (S).
2. **The weapon never changed.** Short Bow is worn from 04:45 (V first `sell: worn after`, "4:Short Bow", gold 317) to the end (V last `worn after` 07:00:37), and every `zone entry` line from clvl 3 to 19 reads `dmg 1-4` (V; what the field includes is U). Seed 6210 read `dmg 6-11` at clvl 17 (V, amazonboss-cause section 2). Worn at the end: Skull Cap, Studded Leather, Short Bow, Belt, Heavy Boots, Heavy Gloves, no ring or amulet (V). Bow skills are used against her (154 Magic Arrow, 44 Exploding Arrow, 56 plain Attack `engage attack` lines with mon=Andariel, a floor because the journal suppresses lines, V/U), so the launcher fix works; the weapon under it is the lowest bow.
3. **The retreat is a heal-and-return ping-pong.** 55 `boss decision` lines for Andariel, all kind=retreat (V). 14 fire before the first `attack` phase (the Dark One door crowd), 41 after it (S, `phases` strings). 25 of 34 runs retreat, return and fight again before the guard ends them. 27 runs read `behaviour/misfire/retreat` only because the hero's own exit cancelled the run (town trip due 16, safety drink-life 6, safety town-portal 6, died 5 of the 33 cancelled; V).
4. **The Amazon row's raise (retreatPct 60, noPotionRetreatPct 70) made every retreat fire about one hit earlier. It did not create the loop and removing it would not produce a kill.** All 55 decisions read `stage line 60%` or `stage line 70%` (V), so the scoped row was in force (the unscoped row reads 45 and 60). Hero life at the decision: 42 to 69, one reading of 100 (section 4.1). Under the old 45/60 row, 30 of the 31 decisions that held potions (life 51 to 59) and 14 of the 24 that held none (life 61 to 69) would not have fired at that instant (S). Whether the hero then retreats later or dies is not in the log (U).
5. **Supplies fail once the stash is gone; the gold went to consumables and the merc, not gear.** Stash gold fell from about 52000 at 05:58 to 0 by 06:15 (V `minute` and `withdrew gold for the boss kit` lines: 86 withdrawals, 77235 gold over the run). `shop: bought` totals 150717: Town Portal scrolls 57740 (618), Minor Mana 37098, Minor Healing 36957 (1349), Antidotes 11488, Arrows 6570, one Belt 464, one Tome 400 (V sums). No armour or weapon was bought after 04:45 (V). Merc revives 9, 16320 gold (V). Final minute line: gold 11, potions 0, tp 0 (V).
6. **Dark Ones kill the hero at the board arena, not in the leveler.** `minute` says 15 deaths (V; the card said 13 lines). Nine coincide within 100 log lines with a board run end in area 37 (Catacombs 4): Dark One 7, Andariel 2. Two more Dark One deaths are in the Cathedral (area 33, leveler). Four are earlier (Death Clan, Devilkin, Doom Rend, Tainted, before 06:11). The leveler is not farming Dark Ones to death; the board run's door crowd is.
7. **The merc is a cost, not a proven cause.** Zone entries read merc alive 1672, none 1297 of 2969 (V); `merc: died` 10, revives 9 (V). Merc damage on Andariel is not in the log (U).

## 2. What was read

- Log: `night-2026-12-23-R/SXAM6212/level.fresh-andariel-amazon-b/out/*bot.log.zst` in the andyrecert cache, 1242280 lines streamed with `zstdcat` (nothing expanded to disk); `ledger.jsonl` (verdict RED, `boss_killed: wanted boss killed: Andariel, got 0 lines`, writes_after_start 0, label Earned, V); `effcfg.json` (`boss.retreat` 1 with source `scenario-row`, other boss knobs default, V); ARM.txt (V). Line numbers below are positions in the decompressed log.
- Code: `internal/boss/encounters.json` (Amazon row from line 37; retreatPct 60 at line 41, noPotionRetreatPct 70 at line 43; V), `internal/boss/encounter.go` (`retreatLine` 128-137, `yieldLine` 572-589, `stageRetreat` 602-640), `internal/combat/fight.go:339-345` and `stagedyield.go:24-30`, `internal/bot/loop.go:1340`, `docs/knobs.md` lines 85 and 118.
- Method: one pass joined `boss run`, `boss decision`, `boss view: unique` (Andariel only), journal `hp`, `character died` and `minute` lines. A run's window is the log since the previous Andariel `boss run` line (run 1 starts at the log start). Elapsed times are the bot's virtual clock, not wall time (run 14 reads 4m58s over about 15 s of wall stamps, V).

## 3. The 34 board runs (AC1)

Columns: "run ended by" is the `boss run` class plus the cause on the `boss run cancelled from outside` line that follows; "retreats" counts the `retreat n/5 at X% life` notes; Andariel hp is the last (lowest) `boss view: unique` lifePct in the window; our life is the last journal `hp` before the run line; potions are the `potions` field of the last `boss decision` and of the last `minute` line; tp and gold are from that minute line; "death" is a `character died` line within 100 lines of the run line (killer shown).

| # | log line | virt. time | run ended by (class; cancel cause) | retreats (n: life % at each) | Andariel hp% end (min) | our life% end | potions: last decision / minute | TP | gold | death |
|---|---|---|---|---|---|---|---|---|---|---|
| 1 | 659747 | 2m51s | misfire/retreat; town trip due | 2: 100,58 | 100 (100) | 28 | 3 / 9 | 7 | 1150 | - |
| 2 | 662703 | 3m9s | misfire/retreat; town trip due | 2: 51,58 | 100 (100) | 63 | 3 / 5 | 7 | 1267 | - |
| 3 | 665378 | 1m18s | void/harness; safety drink-life | 1: 67 | 100 (100) | 53 | 0 / 9 | 7 | 1402 | - |
| 4 | 670844 | 7m45s | misfire/retreat; town trip due | 3: 56,58,56 | 51 (51) | 26 | 0 / 1 | 7 | 575 | Dark One |
| 5 | 675674 | 5m41s | misfire/retreat; town trip due | 4: 67,48,61,59 | 66 (66) | 28 | 4 / 0 | 7 | 152 | - |
| 6 | 679457 | 3m12s | misfire/retreat; town trip due | 2: 59,59 | 100 (100) | 90 | 4 / 0 | 7 | 1367 | - |
| 7 | 682921 | 3m49s | misfire/retreat; character died | 2: 58,57 | 89 (89) | 2 | 8 / 4 | 7 | 863 | Dark One |
| 8 | 686354 | 3m23s | misfire/retreat; character died | 2: 57,55 | 100 (100) | 10 | 8 / 9 | 7 | 971 | Andariel |
| 9 | 706467 | 6m40s | misfire/retreat; character died | 4: 59,58,57,59 | 81 (81) | 31 | 9 / 5 | 7 | 305 | Dark One |
| 10 | 723153 | 1m45s | misfire/retreat; town trip due | 1: 56 | 99 (99) | 22 | 0 / 4 | 7 | 239 | - |
| 11 | 743438 | 2m34s | misfire/retreat; town trip due | 1: 55 | 100 (100) | 13 | 6 / 9 | 7 | 486 | Dark One |
| 12 | 786511 | 1m26s | misfire/retreat; town trip due | 1: 63 | 100 (100) | 26 | 0 / 3 | 2 | 51 | - |
| 13 | 790169 | 46s | misfire/retreat; safety town-portal | 0: - | 99 (99) | 70 | - / 6 | 1 | 79 | - |
| 14 | 801314 | 4m58s | misfire/retreat; town trip due | 1: 59 | 29 (29) | 25 | 7 / 2 | 7 | 594 | - |
| 15 | 805017 | 3m31s | void/harness; safety drink-life | 1: 59 | 100 (100) | 59 | 0 / 0 | 7 | 1602 | Dark One |
| 16 | 829463 | 5m0s | misfire/retreat; town trip due | 2: 62,42 | 99 (99) | 28 | 1 / 4 | 6 | 243 | - |
| 17 | 844969 | 4m8s | misfire/retreat; town trip due | 3: 57,59,51 | 72 (72) | 27 | 2 / 9 | 7 | 756 | - |
| 18 | 850056 | 6m1s | misfire/retreat; town trip due | 3: 69,57,57 | 88 (88) | 28 | 3 / 2 | 6 | 30 | - |
| 19 | 859550 | 3m36s | misfire/retreat; town trip due | 1: 64 | 97 (97) | 27 | 0 / 1 | 7 | 180 | - |
| 20 | 859578 | 1s | misfire/retreat; safety town-portal | 0: - | 96 (96) | - | - / 1 | 7 | 180 | - |
| 21 | 869458 | 3m53s | misfire/retreat; town trip due | 3: 58,58,65 | 72 (72) | 27 | 0 / 3 | 2 | 47 | - |
| 22 | 886042 | 1m14s | void/harness; safety drink-life | 1: 55 | 100 (100) | 53 | 2 / 7 | 7 | 986 | - |
| 23 | 905495 | 3m59s | misfire/retreat; character died | 3: 63,68,22 | 99 (99) | 8 | 0 / 0 | 4 | 16 | Dark One |
| 24 | 944492 | 1m31s | misfire/retreat; town trip due | 1: 59 | 100 (100) | 27 | 0 / 9 | 6 | 69 | - |
| 25 | 949828 | 2m34s | misfire/retreat; safety town-portal | 2: 69,57 | 100 (100) | 54 | 0 / 0 | 2 | 21 | Dark One |
| 26 | 1004994 | 55s | misfire/retreat; safety town-portal | 0: - | 100 (100) | 71 | - / 1 | 0 | 3 | - |
| 27 | 1007169 | 1m42s | void/harness; safety drink-life | 1: 58 | 98 (98) | 58 | 0 / 4 | 7 | 1203 | - |
| 28 | 1008713 | 1m24s | misfire/retreat; character died | 1: 54 | 95 (95) | 2 | 4 / 7 | 6 | 55 | Andariel |
| 29 | 1021628 | 1m14s | misfire/retreat; town trip due | 1: 58 | 100 (100) | 29 | 3 / 6 | 6 | 112 | - |
| 30 | 1026311 | 4m37s | left_route; none | 3: 63,68,56 | 50 (50) | 56 | 0 / 0 | 0 | 5 | - |
| 31 | 1031077 | 36s | misfire/retreat; safety town-portal | 0: - | 100 (100) | 70 | - / 2 | 1 | 60 | - |
| 32 | 1038634 | 2m31s | void/harness; safety drink-life | 1: 58 | 100 (100) | 59 | 6 / 9 | 7 | 1702 | - |
| 33 | 1041698 | 2m36s | void/harness; safety drink-life | 1: 58 | 100 (100) | 58 | 0 / 4 | 7 | 997 | - |
| 34 | 1045587 | 2m29s | misfire/retreat; safety town-portal | 1: 69 | 100 (100) | 9 | 0 / 1 | 2 | 17 | - |

Reading it (S): Andariel is at 88 to 100 percent at the end of 28 runs. Our life is 30 or less at the end of 19 runs. The last decision held 0 potions in 14 runs (3, 4, 10, 12, 15, 19, 21, 23, 24, 25, 27, 30, 33, 34), and 4 runs have no decision (13, 20, 26, 31). Gold is under 100 in 12 runs (12, 13, 18, 21, 23, 24, 25, 26, 28, 30, 31, 34); tp is 2 or less in runs 12, 13, 21, 25, 26, 30, 31, 34.

Single rows: runs 3, 22, 27, 32, 33 are void/harness (`cause: harness` on the line, V). Run 30 is `left_route` (V), the only non-retreat class. Runs 13, 26 and 31 read `staging portal skipped (one cast left)` (V note): no scroll to open the stage portal, so the run goes in without the retreat. Run 20 lasts 1 s and has no Andariel reading.

## 4. Answers to the questions

### 4.1 Why does every board run retreat at 51 to 67 percent?

Code path (V): `yieldLine` returns true when `lifePct < RetreatPct` (`encounter.go:584`); the crowd line only raises it and the row's crowd line is 45, so it does nothing here. `stagedYieldNow` then returns `ErrStagedYield` from the fight loop (`fight.go:339-345`), logged as `combat staged: retreat line crossed, back to the boss runner` (33 lines, life 51 to 59, 23 to 48 hostiles, V). `stageRetreat` computes `retreatLine(v)`, which uses `NoPotionRetreatPct` (70) when `v.Potions == 0` (`encounter.go:128-137`), logs `boss decision retreat "stage line N% (forced X)"`, walks to the stage point and portals (`encounter.go:621-639`). The values come from the Amazon row (`encounters.json:41,43`), so a decision reads 56 to 59 percent when the fighter yielded with potions in the belt and 56 to 69 percent when the runner's own check fired with an empty belt (V).

Did the raise make her retreat more? For the moment of the decision, yes (finding 4): under 45/60, 44 of the 55 decisions would not have fired when they did (S). For the outcome, no clear change: the retreat works as designed (portal, heal, return) and in 41 of 55 the hero returns and fights again. The loop is: retreat at about 58, heal to 100 in town, return, take one to three hits from the Dark One crowd (23 to 48 hostiles at the yield lines, V), retreat again. MaxTrips is not what ends a run (the most retreats in one run is 4, runs 5 and 9, V); an empty belt, no scroll or a death does. Kite phases appear in only 5 of 34 runs (4, 14, 17, 18, 19; V phase strings), so a kiting bow class rarely gets to kite before the line fires (S).

Anomaly (U): the first decision (06:05:31) reads heroLife 100 with `forced true`, potions 9, boss unseen. `forced` is `r.yielded`, set in an earlier slice by `yieldLine` and cleared in `stageRetreat` (`encounter.go:611-612`); a potion between the yield and the check would explain a retreat at full life. One of 55; not proven.

### 4.2 What supplies are missing at the pull?

- Potions: 24 of 55 decisions read potions 0 (V). The shop read only `Minor Healing Potion/30` as healing stock (V `shop: potion stock`, 07:27:45, with `maxHPTier` 4); 1349 were bought and `potionsUsed` ends at 2762 (V). The deaths show 8 to 13 potions drunk in the last 60 s (V `potions60s`), so the belt empties inside a fight and each retreat has to refill it.
- Town portals: the largest spend (618 scrolls, 57740 gold) because each retreat uses the stage portal; at tp 0 to 2 the run reads `staging portal skipped (one cast left)` (runs 13, 26, 31) or ends `safety town-portal` (6 runs).
- The door check lets this through: the Amazon row has `pullMinPotions` 1 and `restockVisit` on (V), restock notes read `potions 9 of 1`, `potions 3 of 1`, `potions 2 of 1`. It never reads gold or the scroll count.
- 5854 `potion: not drinking because no healing potion in the belt` lines in the log (V count).

### 4.3 Gold is 11 at the end: where did it go?

| spend (V sums) | gold | share of 167037 (shop 150717 + revives 16320) |
|---|---|---|
| Scroll of Town Portal (618) | 57740 | 35 percent |
| Minor Mana Potion (645) | 37098 | 22 percent |
| Minor Healing Potion (1349) | 36957 | 22 percent |
| Merc revive (9) | 16320 | 10 percent |
| Antidote Potion (317) | 11488 | 7 percent |
| Arrows (85) | 6570 | 4 percent |
| Belt, Tome of Town Portal | 864 | under 1 percent |

The stash held about 52000 at 05:58 and 63 of the 86 withdrawals fall in the 06:00 to 06:10 bucket (V). Purchases in the 06:00 and 06:10 buckets total about 58000 (S, sum of `shop: bought` plus revives), during the first death loop (deaths 1 to 3 at 05:59 to 06:03, run lines 659747 and on). After 06:15 the hero lives on pick-ups, about 86 gold a minute by the zone-choice line (V), while one restock costs about 1000 (S); `invariant economy-stall` fires 616 times (V). There is no gear rebuy: no armour or weapon purchase after 04:45 (V). Whether a bow upgrade was on sale and affordable before 05:58 is U (the vendor's weapon stock was not read).

### 4.4 Does the leveler farm Dark Ones to death before the boss?

No (V/S). Of 15 deaths, 9 sit at a board run end in area 37 (Dark One 7: log lines 670854, 682915, 706450, 743444, 805078, 905489, 949839; Andariel 2: 686341, 1008707). Two Dark One deaths are in the Cathedral (area 33, lines 921045 and 932199, leveler) and four are earlier (areas 31, 28, 28, 33; lines 616228, 624735, 641497, 706748). The clvl at the deaths is 16 to 19 (V). So the Dark Ones that kill are the lair's door crowd during board runs; 14 of the 55 retreats happen there before Andariel is engaged (S).

### 4.5 Merc dead in 30 of 98 lines: relevant?

Partly (S). I do not see the card's 98 lines as a unit; the zone-entry census is alive 1672, none 1297 (V). `merc: died` 10 times, revives 9 for 16320 gold, first at 1680 (V `merc: revived price=1680 level=15`). That is 10 percent of the spend. The board gate accepts a dead merc by decision (actgate.go `gateOverWall`, V in the 6210 study). The merc's damage or aggro against Andariel is not in the log (U), so its effect on the kill is unknown.

### 4.6 Cause of 0 kills, ranked (S)

1. Damage gap: Short Bow with `dmg 1-4` all run, boss at 88 to 100 percent in 28 of 34 runs. Not a level gap (clvl 16 to 19, recommended 11).
2. The retreat loop: each fight lasts a few seconds between heals and she regenerates between trips (decisions read 98 to 100 percent after runs that left her at 29, 50, 51: runs 14 to 15, 30 to 31, 4 to 5; V).
3. Supply: only Minor potions, scroll and mana spend, stash gone by about 06:15, so later runs start with 0 to 2 potions and 0 to 2 scrolls.
4. Resist: not tested; no Andariel resist table was read, so no claim (U).

## 5. Dead ends and open items

1. At 06:21:55 (run 14) the Andariel reading falls 97, 68, 59, 50, 40, 29 within one wall second while our life reads 98 to 100 and the distance is about 19 tiles (V `boss view` lines). I could not tell which skill or ally did it (U). It is the one strong hit on her; a journal replay would answer it (I did not read `jnl.zst`, 139 MB, or `board.jsonl`).
2. Damage per skill during board runs vs the leveler is not in the table (U).
3. The 6210 study blamed a late crossing and 6212 shows an early one; both end in own-exit misfire, so the line value alone is not a stable fix (S).

## 6. Proposed cards (not created)

1. **amazonbow** (hero lane, gear data): keep or buy a better bow for the sololeveling Amazon before the first board run, from the gear tables, no skill id in code. Owns: the Amazon gear data and its test. Expected: `zone entry dmg` leaves 1-4; effect on the kill is U. Config_hash/CFG: likely changes it if gear data is in effcfg (U). Do first: damage is the first-order gap.
2. **amazonretreatloop** (bot lane, boss runner and row data): cap retreats before the first attack phase (14 of 55) and require Andariel hp below the last retreat, or a lower line only while the crowd stands, before another return. Owns: `internal/boss/encounters.json`, `internal/boss/encounter.go`, test. Expected: fewer retreats per run than the 1.6 of this run; row data may sit outside config_hash (U).
3. **amazonrowline** (bot lane, data): test 50/65 or the old 45/60 on seed 6212. Owns: the Amazon row only. Expected: later retreats, deaths per run may rise (U); only an earned rerun decides. Cheap, but not a fix alone.
4. **bosskitbudget** (bot lane, economy): board door reads gold and scroll count as well as potions 1, and the boss-kit withdrawal keeps a reserve. Owns: board gate data and the door check. Expected: fewer `economy-stall` lines, fewer empty-belt retreats.
5. **potiontier** (hero lane, shop): the shop bought only Minor Healing; check Light Healing at the vendor and the belt use. Owns: shop potion plan data. Expected: fewer than 8 to 13 potions per minute in a fight (U).
6. **darkonecrowd** (bot lane): the lair door crowd (Dark One 7 deaths): outer clear with the kite on, tested against two classes. Owns: Amazon row crowd fields.
7. **bossrunrecord** (lab lane): per-run weapon, our life, potions and Andariel hp at each decision in the run record, so this table is not rebuilt from a 1.2 million line log.
