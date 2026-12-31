# Class survival: why Sorceress, Necromancer, Barbarian and Amazon die or stall before the Andariel kill (2026-12-24)

> status: research, docs only (card classsurvival, TASK-75762). No Go, no knob, no data file and no log was changed; the arm logs under the andyrecert cache were only read (streamed with `zstd -dc`, nothing written there; my scratch files live outside the repo). Nothing here is verified live beyond what the logs say; every change in section 8 is a proposal for the owner.
>
> Principle (owner): death is inevitable, so the measure is deaths per run and recovery, not zero deaths ([death-is-inevitable-act1-2026-12-11.md](death-is-inevitable-act1-2026-12-11.md)). Here the question is narrower: why four classes did not enter Act 2 earned. Sibling study for one class and one seed: [amazonboss2-cause-2026-12-23.md](../probes/amazonboss2-cause-2026-12-23.md).
>
> Tags: V = counted or read by me in a named log or file this session (command or file:line given), S = derived from V numbers (method stated), U = unverified or inference. Tips (bot commit of the arm, from `ledger.jsonl`): Fire Ball and Nova arms `f72e6fe6d2`; Amazon 6217, Necromancer 6708, Barbarian 6712 `2493e3510a`; Sorceress R1 6704 `a0d95a1d0b`; 6705 and 6707: `ARM.txt` pin `7afea65502` (ledger tip not read). Amazon R1 6716 was stopped (VOID, tip `2493e3510a`, 3322 virtual minutes); its death lines are used only where named.
>
> Author line: agent run classsurvival (Sonnet), branch agent/classsurvival.

## 0. Summary table

Deaths = the run's own `deaths` counter on the last `minute` line (V); it equals the count of `"msg":"character died"` lines in every arm I counted (72, 71, 28, 39, 149, 25, 85, 35, 17, 16). "Boss runs" = `boss run` lines naming Andariel.

| class / arm (tip) | deaths per run (per 1000 virtual min) | Andariel outcome | top killer (V) | top cause (S, section) | top proposed change (NEEDS OWNER) |
|---|---|---|---|---|---|
| Sorceress Fire Ball (table `sololeveling_sorceress_leveling`, profile `fire`) 6113 / 6114 (`f72e6fe6d2`) | 28 (13.1) / 39 (13.4) | killed both: 6113 at min 2006, clvl 21 (RED only by invariant potion-not-drunk, 1 hit); 6114 GREEN | Devilkin 4, Dark One 4 / Tainted 6, Afflicted 5 | burst in melee packs with Minor Healing only (section 1.4) | keep as the Sorceress default for the Act 1 earned arm (item 1) |
| Sorceress Nova (table `sololeveling_sorceress_start`, profile `lightning_nova`) 6113 / 6114 (`f72e6fe6d2`) | 72 (18.0) / 71 (18.7) | no kill; 3 and 39 Andariel boss runs, Andariel at 100 and 87 percent at best | Tainted 22, Wraith 19 (area 33) / Tainted 39 | mana-starved Nova band, stands in melee, clvl 18 split about 400 virtual min later than Fire Ball (section 1.3) | stop using the Nova table for the earned Sorceress; if it stays, arm-test `combat.leaveTime` and `combat.dangerScore` (items 1, 2) |
| Sorceress R1 6704 (Nova table, `a0d95a1d0b`) | 149 (24.8) | 18 Andariel boss runs, Andariel down to 14 percent, no kill, goal Radament not reached | Tainted 37, Afflicted 27 (areas 36, 33) | same as Nova, plus 56 deaths in Catacombs 3 | same; also seeds 6705/6707 on the same row read 25 and 85, so n=1 per seed is noise (section 1.1) |
| Amazon 6217 (`2493e3510a`) | 35 (8.8) | 69 Andariel boss runs, Andariel best 86 percent | Dark One 8, Devilkin 7, Bone Mage 7 | melee-range `Attack` 69 percent of attacks, damage per kill 4.3 vs 1.0 to 1.4 for the Sorceress; 12 of 35 deaths with no belt healing potion (section 3) | gear and skill table, then `town.beltTrigger` (items 4, 5) |
| Necromancer 6708 (`2493e3510a`) | 17 (2.8) | 11 Andariel boss runs, Andariel best 35 percent, Radament not reached | Death Clan 2, Afflicted 2, Banished 2, Arach 2, Dark One 2 | stall, not death: clvl 20 only at minute 3026 (split); 48 percent of fights end with mana at 10 or less, melee `Attack` 61 percent (section 4) | mana supply and Bone Spear points (item 5) |
| Barbarian 6712 (`2493e3510a`) | 16 (2.7) | 50 Andariel boss runs, Andariel best 84 percent | Dark One 9 of 16 | no-potion walks at low life (8 of 16 deaths had a flat low trail, 6 of those with no potion), Dark One lair (section 5) | belt trigger and trip floor (item 4) |

The per-run Fire Ball against Nova ratio is 72/28 = 2.6 and 71/39 = 1.8 (V counters), and 1.4 per 1000 virtual minutes (S). I could not reproduce "up to 24x": the largest ratio I can build is between Sorceress seeds on the SAME Nova row (6704 at 149 against 6705 at 25, 6.0x, V).

## 1. Sorceress

### 1.1 What was read

- Death lines (`msg == "character died"`, full JSON: `area`, `killer`, `maxLife`, `life10s/5s/1s`, `lifeTrail10s`, `potions60s`, `beltHP`, `packHP`, `beltMP`, `potionTiers`) from `*.bot.log.zst` of: 6704 (149), 6705 (25), 6707 (85), Fire Ball 6113 (28) and 6114 (39), Nova 6113 (72) and 6114 (71). Extracted with a small script reading `zstd -dc` into the scratchpad (V).
- Per-fight telemetry: the `combat fight area=... end=... kites=... novas=... mana=... life=...` lines (V): 6704 18849 fights, Fire Ball 7775 and 6718, Nova 12366 and 7833.
- Attack skill per fight: `journal` lines with `ev engage, code attack, skill` (V). These count engage decisions, not casts.
- Knobs in force: `effcfg.json` of Nova 6114 (V): every combat, town and bot knob reads `source default`. Plan tables: `internal/plandata/build-sololeveling_sorceress_start.json` (`combat lightning_nova`) and `build-sololeveling_sorceress_leveling.json` (`combat fire`) (V read). Profiles: `internal/combat/classdata/profiles.json` rows `sorceress/lightning_nova` and `sorceress/fire` (V read).
- Not read: `jnl.zst` and `board.jsonl` (large; the lean journal was enough), the 6113 Fire Ball potion-not-drunk invariant line itself (the ledger says 1 hit, which stopped the run at 2132 virtual minutes after the kill; I did not open the hit).

### 1.2 Counts (V, my script over the death lines)

| arm | deaths | by area (top) | by killer (top) | potions60s = 0 | no healing potion in belt+pack | burst (life10s 80 or more, life1s 35 or less) | empty trail |
|---|---|---|---|---|---|---|---|
| 6704 Nova | 149 | 36: 56, 33: 48, 34: 12, 35: 12, 28: 10 | Tainted 37, Afflicted 27, Blade Razor 12, Dark One 9 | 1 | 38 | 89 | 7 |
| 6705 Nova | 25 | 34: 9, 37: 5, 10: 4, 33: 4 | Dark One 5, Tainted 4 | 1 | 8 | 9 | 4 |
| 6707 Nova | 85 | 37: 42, 33: 17, 35: 11 | Afflicted 22, Dark One 19, Tainted 16, Andariel 4 | 0 | 23 | 39 | 8 |
| Fire Ball 6113 | 28 | 7: 4, 28: 4, 10: 3, 37: 3 | Devilkin 4, Dark One 4, Returned Mage 3 | 0 | 2 | 10 | 3 |
| Fire Ball 6114 | 39 | 37: 13, 28: 7, 33: 6 | Tainted 6, Afflicted 5, Dark One 3 | 0 | 7 | 13 | 7 |
| Nova 6113 | 72 | 33: 61 | Tainted 22, Wraith 19, Champion Tainted 7, Spine Poison 7 | 0 | 14 | 34 | 6 |
| Nova 6114 | 71 | 33: 40, 35: 12, 37: 10 | Tainted 39, Afflicted 6, Dark One 4 | 0 | 24 | 24 | 7 |

Area ids (S, standard D2 numbering, matches the Andariel lair = 37 in the 6212 study): 33 Cathedral, 34 to 36 Catacombs 1 to 3, 37 Catacombs 4, 28 Barracks, 7 Tamoe Highland. The area id table in this repo was not opened (U for the names, V for the ids).

Reading (S):
- 61 of 72 Nova 6113 deaths are in area 33. Deaths per 100 zone entries at clvl 15 or more in area 33: Fire Ball 6113 0.0 (276 entries, no death line there), Fire Ball 6114 4.0 (6 of 151), Nova 6113 8.2 (61 of 745), Nova 6114 19.0 (40 of 211) (V, zone entry and death counts).
- Almost no death is a "walked on at low life" death in the Sorceress arms: empty trail with life10s 60 or less is 0 to 7 per arm (V). The Sorceress dies in fights, fast: of the deaths with a trail that had a reading of 80 percent or more, the last such reading is 6 seconds or less before death in 65 percent (6704, 85 of 131), 76 percent (Fire Ball 6113, 16 of 21), 81 percent (Fire Ball 6114, 21 of 26), 61 percent (Nova 6113, 39 of 64), 80 percent (Nova 6114, 47 of 59) (V).

### 1.3 Fire Ball against Nova: why Nova dies and stalls more (AC steps 3 and 4)

Both arms are the same tip, row family and seeds (6113, 6114); the difference is the plan table and its profile (V: ARM.txt cells A and B, `table` on the `minute` line, `combat` field of the two plan files).

| measure (V) | Fire Ball 6113 / 6114 | Nova 6113 / 6114 |
|---|---|---|
| deaths per run | 28 / 39 | 72 / 71 |
| `before_andariel` split (clvl 18): virtual min, deaths so far | 1001, 23 / 1084, 29 | 1403, 50 / 1439, 33 |
| Andariel | killed at min 2006 (6113); GREEN (6114) | none in 4000 / 3806 min |
| fights ending with mana 10 or less | 1364 of 7775 (17.5 percent) / 1188 of 6718 (17.7) | 3795 of 12366 (30.7) / 2177 of 7833 (27.8); 6704: 5355 of 18849 (28.4) |
| mean `castsPerSec` of the fight lines | 1.09 / 0.99 | 0.64 / 0.61 (6704 0.60) |
| `combat out of mana: backing off` lines | 2509 / 4202 | 6251 / 3836 (6704 7746) |
| engage attack skill share | Fire Bolt 73/75 percent, Fire Ball 21/20, melee `Attack` 3/2, Static Field 2/2 | Nova 27/28, Charged Bolt 22/28, Fire Bolt 21/19, Static Field 14/11, melee `Attack` 11/8 |
| healing drinks in the last 10 s of each death, tier 2 or better share | 7 percent / 7 | 12 / 13 |
| hostiles adjacent when the escape was blocked (median) | 5 | 4 / 5 |
| `combat escape blocked` lines (wanted chicken or town portal, none possible) | 55 (6114) | 137 (6113) / 83 (6114) |
| merc alive at zone entry | 37 percent / 27 | 64 / 61 |

Findings:
1. **Nova's penalty is mostly pace and mana, not a higher death rate per minute (S).** Per 1000 virtual minutes the runs read 13.1 / 13.4 against 18.0 / 18.7 (1.4x). The per-run ratio of 2.6 and 1.8 comes from the Nova hero staying longer at clvl 14 to 19 in the Cathedral: the `before_andariel` split (clvl 18) is at minute 1001 and 1084 for Fire Ball and 1403 and 1439 for Nova (V, `split` lines), with 23 and 29 against 50 and 33 deaths; the Nova arms then spent the remaining 2400 to 2600 minutes without a kill (22 and 38 more deaths) while Fire Ball 6114 killed after 10 more. (The `age` field of the `minute` line runs ahead of the split `min` for Nova 6114, 2603 against 1439 at the same death count; I use the split minutes and do not know the cause, U.) Fire Ball 6113 was clvl 21 at the kill with 28 deaths in total, 5 in its last 1005 minutes (V, `split andariel`).
2. **The Nova profile starves.** The Nova band starts at clvl 12 (`profiles.json`, bands `minLevel 12 requires Nova`: Nova, Charged Bolt, Fire Bolt, Ice Bolt, V). The plan puts 6 points into Static Field and 7 into Nova by clvl 20, 25 energy, 25 strength, 45 vitality (S, sum of the rows to clvl 20); the Fire Ball table puts 7 into Fire Ball, 15 energy, 38 strength, 42 vitality (S). The planner's own shadow line carries `warnings=unsupported_points,mana_starved` at clvl 10 and, from clvl 14, `profile=Charged Bolt agree=false best=Nova` in Nova 6114 (V, the five lines I printed; 950 shadow lines at clvl 18 alone). Static Field is 11 to 15 percent of engages in Nova arms and 2 percent in Fire Ball arms (V): a mana cost with no kill.
3. **Nova is a point-blank skill.** `skills.json` has `Nova` as `kind self, range 7` (V, line 105), and the single-melee step back requires `spec.Kind != KindSelf` (V, `internal/combat/fight.go:822`), so a hero whose active skill is Nova never steps back. For the bolt skills the rule needs exactly one melee threat within the step distance and life under `combat.kiteLifePct` (60) and falling (V, fight.go:817-830); in packs it never holds: `kites=0` in every `combat fight` line of all eight arms I aggregated (about 106 thousand fights, V) and 0 `kiting` and 0 `keeping range` log lines in Nova 6114, Amazon 6217 and Barbarian 6712 (V grep). So Fire Ball does not kite either; its edge is range and kills before contact, not movement (S).
4. **Nova does not explain itself through the merc or the gear.** The merc is alive more often in the Nova arms (V row above). `zone entry dmg` reads 3-6 and 3-15 for the Nova arms at clvl 15 or more and 1-6 and 2-7 for Fire Ball (V), so the weapon is poor in all four.
5. **What the hero was doing at death, both arms (V, 10 sampled lines each plus the counters):** drinking Minor Healing in consecutive seconds (`potionTiers healing:t1@1s,@2s,@3s,@4s,@5s`) and dying anyway: median 3 drinks in the last 6 s (Nova 6113, 6114; Fire Ball 6114 median 2), tier 1 is 88 to 93 percent of the healing drinks in the last 10 s of death lines (Fire Ball 83 of 89, Nova 6113 207 of 236, Nova 6114 194 of 223) (V counts of `potionTiers`). The shop shows only `Minor Healing Potion/30` as healing stock on every `shop: potion stock` line I sampled in Nova 6114 while `maxHPTier` reads 2 then 4 (V), and 1673 Minor Healing were bought for 45867 gold against 1123 Minor Mana for 61542 and 831 town portal scrolls for 76100 (V, `shop: bought` sums). Resist state is not in the death line and no resist field was read (U); the Cathedral killers (Tainted, Afflicted, Wraith) are melee or ranged-poison packs and the last 10 s of the death lines hold 21 Antidote drinks (6707) and 44 (Fire Ball 6114) (V), so poison matters for a part of the deaths (S).

### 1.4 The same deaths in the knob tables (AC2, which hero-lane knob or table)

All values `source default` in `effcfg.json` (V, Nova 6114); doc lines are `docs/knobs.md`.

| what happened | knob or table (file, group.key (value)) | observation |
|---|---|---|
| drink fires at 55 percent in the knob, the profile row overrides it with 75 | `combat.drinkLifePct` (55, knobs.md:80); `profiles.json` `drink.lifePct 75` applies through `DrinkRule.apply` (`internal/combat/drinkrule.go:52`, V) | already at the SoloLeveling line; deaths still burst through it |
| drinks are spaced | `combat.potionGapMs` (1000, knobs.md:117, min 900) | median 3 drinks in 6 s is the cap this gap allows (S) |
| the emergency and chicken lines cannot be used when surrounded | `combat.chickenPct` (25, knobs.md:89), `combat.crowdN` (8, knobs.md:93), `combat.crowdDrinkPct` (65, knobs.md:95); `combat escape blocked` lines: 55 to 137 per arm, wanted chicken or town portal, final `drink-life` or `none`, adjacent median 4 to 5 (V) | the crowd rule starts at 8 hostiles within 8 subtiles; the blocked escapes happen at 4 to 5 adjacent (S) |
| leave by time-to-death | `combat.leaveTime` (0, dark-launch, knobs.md:88), `combat.dangerScore` (0, dark-launch, knobs.md:99) | both are off in every arm (V effcfg); the 6704 profile `safety` source says bursts from about 50 percent life kill inside a second |
| mana | `combat.drinkManaPct` (25, knobs.md:91) overridden by the profile `drink.manaPct 65`; `town.tripMinMPPotions` (1, knobs.md:168); Frost Nova floor `combat.novaManaFloor` (25, knobs.md:137, Frost Nova only) | Nova 6114 bought 1123 Minor Mana (V) and still ended 28 percent of fights at mana 10 or less |
| kite | `combat.kiteEnabled` (1), `combat.kiteLifePct` (60), `combat.kiteDistance` (10) (knobs.md:138-140) | 0 kites in 106 thousand fights (V); Nova excluded by `KindSelf` (fight.go:822) |
| attack bands | `profiles.json` `sorceress/lightning_nova` band `minLevel 12 requires Nova`; `sorceress/fire` band `Fire Ball, Fire Bolt, Charged Bolt` | profile data; build-specific data lives here |

### 1.5 Sample of 19 death lines, 6704 (every 8th of 149; V, printed from the extracted file), and the 10 + 10 + 10 others

Columns: line index, area, killer, maxLife, potions60s, belt HP / pack HP / belt MP, life percent 10 s / 5 s / 1 s before death, last five trail points (sec ago:life percent).

| # | area | killer | maxLife | p60 | bHP/pHP/bMP | life 10/5/1 | trail |
|---|---|---|---|---|---|---|---|
| 0 | 9 | Hungry Dead | 65 | 8 | 1/3/2 | 95/95/26 | 5:95 4:95 3:78 2:46 1:26 |
| 8 | 29 | Bone Mage | 113 | 2 | 0/0/0 | 87/68/55 | 7:87 6:87 5:68 4:55 1:27 |
| 16 | 36 | The Banished | 115 | 3 | 3/0/2 | 91/91/33 | 6:91 4:86 3:77 2:46 1:33 |
| 24 | 34 | Rat Man | 115 | 3 | 0/1/2 | 42/42/42 | (flat, no change) |
| 32 | 36 | Moon Touch the Unholy | 116 | 5 | 1/0/2 | 91/70/34 | 7:91 6:70 5:43 4:40 3:34 |
| 40 | 33 | Tainted | 127 | 8 | 3/0/2 | 100/96/36 | 7:100 6:96 5:63 4:53 3:36 |
| 48 | 34 | Champion Rat Man | 127 | 5 | 0/0/1 | 93/56/36 | 5:56 4:48 3:41 2:36 0:7 |
| 56 | 33 | Tainted | 127 | 10 | 0/0/6 | 100/92/37 | 5:79 4:59 3:40 2:37 1:11 |
| 64 | 33 | Tainted | 138 | 5 | 1/0/6 | 100/100/56 | 6:100 5:84 4:65 3:60 2:56 |
| 72 | 33 | Tainted | 149 | 8 | 0/0/6 | 100/65/51 | 8:94 7:87 6:65 5:63 4:51 |
| 80 | 36 | Afflicted | 149 | 8 | 0/1/2 | 100/69/30 | 6:69 5:55 3:37 2:30 1:10 |
| 88 | 36 | Afflicted | 149 | 7 | 0/6/3 | 94/95/56 | 7:92 6:78 5:95 4:77 3:56 |
| 96 | 37 | Andariel | 149 | 13 | 0/0/5 | 67/67/14 | 4:63 3:63 2:47 1:14 0:12 |
| 104 | 36 | Flesh Hawk the Mad | 149 | 6 | 1/0/6 | 87/51/30 | 7:69 6:53 5:51 4:49 3:30 |
| 112 | 36 | Ghoul | 160 | 4 | 2/2/6 | 75/83/37 | 6:85 5:83 4:70 3:50 2:37 |
| 120 | 33 | Gore Maw | 160 | 8 | 0/0/0 | 100/76/25 | 6:76 5:67 4:46 3:39 1:25 |
| 128 | 35 | Blade Razor the Witch | 160 | 7 | 1/0/6 | 97/61/13 | 7:93 5:61 4:51 3:33 2:13 |
| 136 | 33 | Blade Razor the Witch | 160 | 6 | 3/0/2 | 89/67/32 | 6:80 5:67 4:52 3:49 2:32 |
| 144 | 36 | Moon Shifter the Impaler | 171 | 6 | 1/0/6 | 80/61/47 | 7:76 6:62 5:61 4:59 3:47 |

Reading the 19 (V counts from the table and the `potionTiers` strings): a healing potion in belt or pack at death in 13 of 19 (6 had none); life at 10 s was 100 in 6; only Minor Healing in the last-60 s drinks in 11 of 19; 14 of 19 trails fall from 60 percent or more to 40 or less within 5 s (script check), 4 have a slower fall, and one is a flat low-life death (#24, Rat Man at 42 percent, no trail). Five of the 19 killers are named uniques or champions (Moon Touch the Unholy, Champion Rat Man, Flesh Hawk the Mad, Blade Razor the Witch x2). Belt MP 0 in 3 of 19.

Fire Ball 6114 (10, every 5th, V): killers Dark Ranger, Champion Black Rogue, Devilkin, Bane Widow, Tainted, Afflicted, Pulse Venom x2, Afflicted, Dark One; maxLife 45 to 132; potions60s 2 to 14; the Pulse Venom lines show `antidote:t1` drinks and one line (Dark One at maxLife 132) shows no trail and life 49 flat. Nova 6113 (10, every 7th): Dragon Shifter, Champion Tainted, Tainted x4, Wraith x3, Dark Lancer, a named unique; most trails show two to five Minor Healing in the last 6 s and a fall from 94 to 100 percent to 35 or less inside 5 s. Nova 6114 (5 real lines of the 10 printed; the other five were `boss run cancelled` lines, section 9): Dark Ranger, Thorn Beast, Tainted x2, Seethe (a named unique). Total read line by line: 19 + 10 + 10 + 5 = 44 Sorceress death lines (the brief asked for 20 + 10 + 10; the shortfall is the extraction slip described in section 9, the counters in 1.2 cover all lines).

### 1.6 What stalls the Sorceress besides death (S)

Nova 6113 made 3 Andariel boss runs, 6114 39 (V, `boss run` lines); the last Nova 6114 decision reads `stage line 40%` with hero life 43 and 2 potions (V). The retreat loop is the bot lane's boss runner (`internal/boss/encounters.json`, the amazonboss2 study section 4); the hero-lane part is the life at the pull and the damage dealt.

## 2. Sorceress R1 6704: the long tail

6704 (Nova table, tip `a0d95a1d0b`) is the worst run: 149 deaths in 5999 minutes, clvl 22, 52480 kills, 8576 potions used, gold 828, tp 7 (V, last `minute`). `before_andariel` at minute 1754, clvl 18, 40 deaths (V, `split`); 109 more deaths in the next 4245 minutes. 56 deaths are in Catacombs 3 (area 36) and 48 in the Cathedral (V). Same row, other seeds: 6705 25 deaths and 6707 85 (tip `7afea65502`, V). The spread inside one arm is 6x, so the 1.8x to 2.6x Fire Ball against Nova gap is two seeds each and no more than a lead (S). The Nova table's own note says "OPT-IN VARIANT, never a default" and `unproven true` (V, plan file).

## 3. Amazon

Data: 6217 (35 deaths, `sololeveling_amazon_start`, combat `amazon`; plan rows to clvl 20: 20 str, 20 dex, 55 vit, 0 energy; Exploding Arrow 9, Fire Arrow 7; S sum of rows) and R1 6716 (16 deaths, stopped at 3322 min, VOID; V).

- Deaths by area: 28 Barracks 15, 37: 9, 33: 3 (V). Killers: Dark One 8, Devilkin 7, Bone Mage 7 (V). `before_andariel` at minute 1022, clvl 18, 26 deaths (V `split`); 9 more deaths in the remaining 2977 minutes.
- Pace: clvl 12 at min 297 had 13 deaths, clvl 20 at min 2247 (V). The deaths cluster early at clvl 10 to 12 in Stony Field (4), Dark Wood (5), Barracks (28) (V, first 20 sampled lines are all in areas 4, 5, 7, 28, 29, 26).
- Hero state at death (V; first 20 death lines read in order, counters over all 35): median maxLife 134; belt HP 0 in 12 of 35, belt and pack both 0 in 6; trails with potion events 31, of which Minor Healing only in 22; 16 of 35 have the burst shape (life10s 80 or more, life1s 35 or less); 5 are flat low-life deaths (Devilkin at 40 percent, Dark One at 16, 36, 52, 42), 3 of them with no potion at all. The first 20 lines read show 4 to 8 consecutive Minor Healing drinks in the last 7 s (`healing:t1@1s..@7s`) and life falling to 31 percent or less at 1 s in 14 of 20. The Amazon has 43 mana at clvl 20 (`zone entry mana 43/43`, V) and 0 energy points (S, plan rows), so spell mana is not her issue; Magic Arrow and Exploding Arrow are 29 percent of engages.
- Attack skills: melee-range `Attack` 69 percent of engages, Magic Arrow 23, Exploding Arrow 6, Fire Arrow 2 (V); `damage` per kill 4.30 against 1.0 to 1.7 for Sorceress and Necromancer arms (V, sum of `combat fight` damage over kills; the field's unit is U). Equipment: `zone entry dmg 3-11` at clvl 15 or more in 3354 of 4096 entries (V); the earlier 6212 study (amazonboss2 finding 2) read `dmg 1-4` for a whole run on another seed, so the weapon is one gap, not proven here (U).
- Ends: 9 of 35 deaths sit at area 37 (Andariel lair), mostly the Dark One door crowd (Dark One 8 total, V); Andariel's best reading is 86 percent in 972 `boss view` lines (V). Andariel boss runs: 69, of which 59 behaviour (32 misfire, 27 left_route) and 10 void (V). The earlier study traced the misfire to the retreat loop (bot lane).
- Stale-portal returns: 651 `back to field: the standing portal leads elsewhere` and 473 `stale pack noted` lines in 6217 (V), against 241 and 418 in Fire Ball 6113 (V, grep): the hero repeatedly walks instead of portaling back, longer exposure (S).
- Hero-lane knobs: gear (town and loot data), `town.beltTrigger` (1, knobs.md:224), `town.tripMinHPPotions` (2, knobs.md:167), `bot.stalePackHostiles` (4, knobs.md:347; bot lane) and the `amazon` profile bands `minLevel 18 Exploding Arrow, Multiple Shot, Fire Arrow` / `minLevel 12 ...` (profiles.json, V).
- 6716, partial (VOID, live log read as plain file): 16 death lines; the VOID reason shows the `blood_raven` split at minute 628, clvl 12, 7 deaths (V ledger); deaths by area 28: 6, 33: 5, 38: 3 (V). Not scored.

## 4. Necromancer

Data: 6708, 17 deaths in 5999 minutes, clvl 22, 40308 kills, 5323 potions, gold 1809, tp 4 (V). Plan rows to clvl 20: Teeth 12, Bone Spear 2, Bone Armor 1, Golem 1 (build file `bonespear`, S sum); profile `necromancer/bonespear` bands `minLevel 18 Bone Spear, Teeth, Attack` (V).

- This is a stall more than a death problem: 2.8 deaths per 1000 minutes (the lowest of the four classes) but `before_andariel` only at minute 3026, clvl 20, 10 deaths (V `split`), and no Radament (the R1 goal) in 6000 min (ledger). Andariel: 11 boss runs (7 behaviour, 4 void), best reading 35 percent (V), 4 `retreat` decisions with hero life 45 and potions 0 on the last one (V).
- Deaths: areas 36: 7, 35: 5, 28: 2 (V); killers all single counts: Death Clan 2, Afflicted 2, The Banished 2, Arach 2, Dark One 2 (V). Merc alive at zone entry only 1216 of 5785 (21 percent) (V).
- Hero state (V, all 17 lines read): maxLife 173 to 186; potions60s 0 to 6 (one 18, the Dark One at 04:08); belt HP 0 in 12 of 17, belt and pack both 0 in 5; one flat low-life death (Ice Maw the Hunter at 39 percent, no potion) (V). Of the 14 trails with potion events, 13 hold Minor Healing only.
- Mana and skill: 48 percent of 17879 fights end with mana 10 or less (V; `combat out of mana` lines are 0 because this log message is Sorceress-specific, U), melee `Attack` 61 percent of engages, Bone Spear 27, Teeth 12 (V). `zone entry dmg 2-4` in 5113 of 5785 entries (V): the weapon never improved. 32 fights ended by chicken (V). The Necromancer has the lowest deaths per 1000 minutes and the most chickens among the non-Barbarian classes (Sorceress 2 to 10, Amazon 75, Barbarian 48): leaving works for her, but so many exits are lost time (S).
- Hero-lane levers: the `necromancer/bonespear` band threshold (`minLevel 18`, only 2 points in Bone Spear at clvl 20), mana potion stock (`town.tripMinMPPotions` 1), gear tiers (`town.rebuyGearTier` 1, knobs.md:191), summons are not in the skill list that attacks (S). The plan table is bot lane (`internal/plandata`).

## 5. Barbarian

Data: 6712, 16 deaths in 5999 minutes, clvl 20, 30188 kills, 4180 potions, gold 482, tp 7 (V). Plan rows to clvl 20: 31 str, 15 dex, 49 vit, Bash 6, Double Swing 6, Mace Mastery 5 (S). Bands `barbarian`: `minLevel 18 Double Swing, Bash, Attack` (V).

- Deaths: Dark One 9 of 16 (V), areas 35: 6, 37: 5, 33: 4. `before_andariel` at minute 2365, clvl 18, 4 deaths (V `split`); the last 5 deaths come late (14 deaths when clvl 20 was reached, V `minute`). Andariel: 50 boss runs (25 misfire, 22 left_route, 3 void), best reading 84 percent (V). `dmg 3-8` and `3-6` at clvl 15 or more (V), and 24 `retreat` decisions at `stage line 60%` with hero life 54 and 0 potions on the last (V).
- **8 of 16 deaths have no `lifeTrail10s` and life10s 60 or less, 6 of them with no healing potion at all** (V). Life at death for 7 of the 9 Dark One lines: 19, 38, 45, 45, 49, 4, 39 percent, flat for the whole 10 s window: the hero was already low and was not recovering, walking back to the field or standing, with beltHP 0 and packHP 0 (V). This matches the card's "no-potion retreats". Barbarian mana is irrelevant (max mana 34, 2 percent of fights end low, V).
- The other 8 deaths have a trail (Ghostly Ghoul, Berserker Tainted x2, Tainted x2, Ghoul, Stone Vex, Dark One), 5 to 18 potions in 60 s; maxLife 193 to 289, the highest of the four classes (V). Only 4 of the 10 trails with potion events are Minor Healing only (Light Healing is in use here, V).
- Damage per kill 3.78 (V, same unit as above); 12536 of 21792 fights end by timeout (V), and `Attack` is 70 percent of engages, Bash 30 (V): no real skill band is used before clvl 18, the best Barbarian skills (Frenzy at 24) are not reached by clvl 20 (S).
- 4182 log lines contain `emergency town portal` (a step name, not a count of trips) and `potion: not drinking because no healing potion` 5931 times (V grep, whole log), the highest of the arms: the hero runs out of potions and portals constantly (S). 1244 `stale pack noted` and 808 stale-portal returns (V).
- Hero-lane knobs: `town.beltTrigger` (1: a restock trip only when the belt is empty, knobs.md:224), `town.tripMinHPPotions` (2), `combat.townPotionMin` (2, knobs.md:92), `combat.chickenPct` (25), the potion plan and belt upgrade `town.beltUpgradeMax` (8, knobs.md:201).

## 6. What the four classes have in common (S)

1. **Potions are Minor Healing everywhere.** 87 to 100 percent of the healing drinks in the last 10 s before every death are tier 1 (Sorceress 87 to 93 in four arms, Amazon 105 of 116, Necromancer 45 of 45, Barbarian 48 of 53; V counts of `potionTiers`). The vendor stock line shows only Minor Healing at every read; whether a higher tier is on sale in Act 1 at these levels is U. Nova 6114 spent 76100 gold on town portal scrolls, 61542 on Minor Mana, 45867 on Minor Healing and 15344 on antidotes (V, `shop: bought` sums).
2. **Dying is a 3 to 6 second event.** 61 to 81 percent of deaths with a trail pass from 80 percent or more to dead inside 6 s (V, section 1.2); a Minor Healing tier every 1000 ms (`combat.potionGapMs`) cannot out-heal a pack of 4 to 5 adjacent monsters (S).
3. **Escapes are blocked by the crowd.** `combat escape blocked` is 48 to 137 lines per arm with adjacent 4 to 6 (V); the escape rule needs room the hero does not have in the Cathedral and Catacombs (S).
4. **Kiting never happens.** 0 kites in all arms (V). The kite rule is a single-melee rule, the Cathedral and Catacombs fights are packs (S).
5. **Gold and gear.** gold at the end runs from 0 to 1809 across the arms (0 in Nova 6113), tp 0 to 7 (V, last `minute`); weapon damage stays at `dmg 1-6` to `3-11` at clvl 15 or more in every arm (V). `town.beltTrigger` 1 and the stale-portal rules mean the hero returns with few supplies (S).
6. **The Andariel door crowd.** Dark One is among the named killers in every arm (2 to 19 deaths each, V) and area 37 holds 0 to 42 deaths per arm (V). That crowd is handled by the boss runner (bot lane, proposed in amazonboss2 card 6 darkonecrowd).

## 7. What I could not establish

- Resist state at death: no resist field is in the death line; not claimed (U).
- Merc damage and aggro on Andariel and in the Cathedral (U); only merc alive share was counted (V).
- The unit of `damage` in the `combat fight` line, and whether `Attack` for the Amazon is a bow shot (U).
- Why `kites` is 0 for the bolt skills (the rule's conditions fit packs; the real gate was not traced in a live fight, U).
- Whether Light Healing is on sale in Act 1 Normal at these levels (U; the logged stock shows Minor only).
- Why the Fire Ball 6113 arm logged one potion-not-drunk invariant hit (not opened).
- Amazon R1 6716 and the 6705/6707 tips (not scored or tip not read, section header).

## 8. Ranked changes (all NEEDS OWNER; nothing was changed)

Rank is by expected effect on "every class enters Act 2 earned", cheapest proof first. An earned arm = a run with `writes after start: 0`, labelled Earned, on the shipping engine (AGENTS.md EARNED EVIDENCE).

1. **NEEDS OWNER: make the Fire Ball table (`sololeveling_sorceress_leveling`, profile `fire`) the Sorceress Act 1 arm and drop the Nova start table from the earned set.** Expected: Andariel killed in the arm (2 of 2 against 0 of 2), deaths 28 and 39 in 2100 to 2900 min against 72 and 71 in 3800 to 4000, clvl 18 split at minute 1000 to 1100 instead of 1400 to 1450. Risk: two seeds per arm (the same Nova row reads 25, 85 and 149 deaths on three seeds); Fire Ball 6113 is RED only because of an invariant hit that I did not open; the table is `unproven` and opt-in (plan file note). Build-specific parts: the plan table (bot lane `internal/plandata`) and the profile row (hero lane `classdata/profiles.json`); a card for each lane. Proof: three or more seeds of `level.fresh-andariel-sorc-b` with the Fire Ball table, one invariant clean, Andariel killed, deaths per run under 50.
2. **NEEDS OWNER: arm-test the two existing dark-launch survival knobs on the Nova table (and on the other classes) before touching code: `combat.leaveTime` 0 to 1 and `combat.dangerScore` 0 to 1** (knobs.md:88, 99; both `source default` off in every arm, V). Expected: fewer fights lost inside 6 s (61 to 81 percent of deaths are that shape); the profile `safety` row already carries the cast timing (V). Risk: [dark-launch] knobs, more portal trips (town gold and scrolls are already the largest spend), unknown effect on pace (U). Proof: paired arms, same seeds, deaths per 1000 min and clvl-18 time.
3. **NEEDS OWNER: crowd and escape thresholds: `combat.crowdN` 8 to 5 and `combat.crowdAdjacent` check (knobs.md:93, 96), with `bot.potionBurstN` (5, knobs.md:351) kept.** Evidence: 48 to 137 `escape blocked` lines per arm, adjacent median 4 to 6, so the crowd rule (8 hostiles) is not the one acting at the moment the hero wanted out. Expected: the leave happens a hit or two earlier. Risk: more crowd abandons, fewer kills; the quest-chunk variant `combat.crowdAbandonQuestN` (40) keeps quests fighting. Effect is U. Proof: an earned arm per class with deaths and kills per 1000 min.
4. **NEEDS OWNER: supply policy for Barbarian and Amazon (and Necromancer): `town.beltTrigger` 1 to 0 (count-based trip, knobs.md:224) and `town.tripMinHPPotions` 2 to 4 (knobs.md:167), plus the stale-portal returns.** Evidence: Barbarian 8 of 16 deaths are low-life flat trails and 6 have no potion; `no healing potion` lines 5931 (Barbarian), 6958 (Amazon), 5516 (Necromancer) against 521 to 1263 in the Fire Ball arms (V). Expected: fewer deaths with an empty belt (7 of 16, 6 of 35, 5 of 17 today). Risk: more trips and more TP scrolls (already 35 percent of gold in the 6212 study), slower leveling. Proof: Barbarian 6712 seed replayed with the two knobs, deaths with `beltHP 0 and packHP 0` per run.
5. **NEEDS OWNER: mana and skill points for the mana classes in the plan tables (bot lane) and the profile bands (hero lane).** Nova: Static Field 6 points to clvl 20 with 11 to 15 percent of engages and Nova at 7 points; Necromancer: Bone Spear 2 points and `minLevel 18` band while 61 percent of engages are `Attack`; Amazon: 0 energy, 43 mana. Expected: a smaller share of fights ending at mana 10 or less (28 to 48 percent today). Risk: spreads thin over vitality and strength; each is a table row and its two-build test per AGENTS.md. Proof: arm per class with `castsPerSec` and the mana-end fight share from the `combat fight` lines.
6. **NEEDS OWNER: potion quality (a bot or town card, not a hero knob): find a vendor or drop path that gives Light Healing or better by clvl 15 (belt upgrade `town.beltUpgradeMax` 8 exists for pack stock; the vendor shows Minor only).** Expected: the same three drinks heal more; tier 2 or better is only 7 to 13 percent of drinks today. Risk: U, the vendor stock rule is not read. Proof: a vendor read in a hidden lab instance (checklist below).
7. **NEEDS OWNER (low rank): kite and range for bolt skills** (`combat.kiteLifePct` 60, `combat.kiteDistance` 10, a profile `keepRange` row; 0 kites in 106 thousand fights, V). Expected: unknown (U); the Fire Ball arm wins without kiting. Not worth a card until items 1 to 4 are measured.
8. **Hand-off to the bot lane (not a hero change):** the Andariel boss runner retreats (11 to 69 Andariel runs for the arms that did not kill, 3 for Nova 6113; misfire and left_route, amazonboss2 sections 4 and 6), Dark One door deaths, and the Cathedral zone choice for a hero at clvl 18 to 20 (Nova arms spent 2600 minutes there, 61 deaths in area 33 in 6113).

### Live checklist for item 6 (not run; no game was used)

1. Start a hidden lab instance with a fresh Sorceress at clvl 15 in Act 1 Normal (zero writes), stand at Akara and read the `shop: potion stock` line with the potion plan at `maxHPTier` 4.
2. Repeat at clvl 10 and 20 (character level may change the stock; U).
3. Record whether any healing tier above Minor is offered; if yes, the shop plan is the gap, if no, the lever is drops and the pack.

## 9. Method notes (V)

- Extraction: `zstd -dc <file>.bot.log.zst | grep -a ...` or a Python reader on the pipe; JSON lines parsed one by one; nothing written to the andyrecert tree. Death rows were filtered on `msg == "character died"` (an unfiltered `grep` also matches `boss run cancelled from outside ... character died`, which inflated my first pass by 5 to 23 lines per arm).
- `lifeTrail10s` is `seconds_ago:life_percent` pairs for the last 10 s; empty means no change in life over the window (V from the lines, S for the meaning). `potionTiers` is `kind:tier@seconds_ago` for the last 60 s; I counted the entries at 10 s or less.
- Fight lines: `combat fight area=N diff danger kills damage minlife potions dodges sec casts kites approaches novas forced castsPerSec end= remaining life mana`; `end` values: cleared, timeout, error, noTargets, townPortal, chicken, dead.
- Numbers I did not derive from a log: the area names in section 1.2 (standard D2, S) and the 1.4x per-minute ratio (S, from V deaths and V virtual minutes).
