# Why the recert Sorceress casts Fire Bolt and not Charged Bolt (2026-12-17)

> status: finding only, not verified live. Docs only (card firebolt, TASK-75008): no Go changed, no game run, nothing pushed.

Tags: **V** read or counted by me in the named file or log (how is given); **S** secondary / inferred from V facts; **U** unverified. Target is classic 1.14d. Times are game seconds from the journal `vtMs` field divided by 1000 (V: `journal` lines carry `vtMs`; the run ends at vt 240,000 s). Evidence: the two recert logs the recert cache `day-2026-12-17-X/level.fresh-andariel-sorc-b-recert-6132` (seed 6132) and `-6133` (`out/*.bot.log`, `.effcfg.json`, `RUN.txt`, `../ARM.txt`; read only). Bot commit of the run `e60b0d858` (V `RUN.txt`). Source paths are in this worktree (origin/main `6c033f5d1`).

## 0. Short answer

The lowMana ladder is NOT the cause. The attack list itself starts with Fire Bolt, because the hero fights on the **fire** combat profile while its skill points went into **Charged Bolt**.

1. The scenario row names the leveler build `sololeveling_sorceress_leveling` (V `bot.log` line "class-aware start": `combatProfile sorceress/fire, combatBuild fire, levelerBuild sololeveling_sorceress_leveling`, both seeds). That table says `combat: fire` (V `internal/plandata/build-sololeveling_sorceress_leveling.json`), and profile `sorceress/fire` ranks `[Fire Bolt, Charged Bolt]` (V `internal/combat/classdata/profiles.json`, profile sorceress/fire, band without `requires`).
2. The point allocator did not follow that table: every `auto-alloc` line says `build sorceress_normal30` (V: 91 of 91 `auto-alloc: clvl ...` lines in 6133; `ARM.txt` of the run says the same: "row build key sololeveling_* does not reach the allocator"). `sorceress_normal30` is the cold Charged Bolt table (V comment `internal/leveler/build.go:294-296`). Result: Charged Bolt reaches level 10 at clvl 15 and Fire Bolt stays at 0 points (V `invariant build-drift` lines: "Fire Bolt 0 (table 1)").
3. `PickAttack` takes the first affordable, ready skill in profile order (V `internal/combat/skills.go:175-206`), so every normal-difficulty fight picks Fire Bolt (cost 3) before Charged Bolt, however much mana there is. Counts: Fire Bolt 49,585 attack events vs Charged Bolt 23 in 6133; 43,740 vs 4 in 6132 (V, counted from `journal ev=engage code=attack`). The 4 Charged Bolt events in 6132 are all against one unique (Bishibosh, clvl 5, vt 2552 s); why that fight differed is U.
4. The mana trouble is real but comes from a level-1 Fire Bolt spammed at a 3-mana price on a hero whose points and stats were spent elsewhere, with potions and the back-off ladder as the only mana sources (section 2).

## 1. The choice path (file:line)

| Step | Where | What it does |
|---|---|---|
| Profile selected | `cmd/d2bot/class.go:37-54, 104-110` | table's `combat` key -> `cb.Build`; `LookupProfile` `internal/combat/classdata.go:483-505` |
| Attack list | `internal/combat/fighter.go:1115-1156` (`attackSkills`) | `rotationFor(...).Names(RoleAttack)` = profile band order (`classdata.go:539-551`, `slot.go:48-63`); a skill with no key and not the selected right skill is skipped unless the backend casts by id (`fighter.go:1143`, `castsByID` `fighter.go:983`; the d2d `Input.CastSkill` `internal/d2dcombat/input.go:75` implements it, V, so an unkeyed learned skill is NOT dropped) |
| Cost | `internal/combat/skills.go:92-96` (`makeSpec`) | `Cost = ceil(ManaCost(level))`; formula `internal/data/skills.go:156-161` |
| First pick | `fight.go:705-710` -> `PickAttack` `skills.go:175-206`; hard difficulty uses `PickByResist` `rules.go:212-235` | first skill in order that is not immune, `Cost <= mana`, ready. Skips to the next skill only when the earlier one is too dear |
| Low-mana branch | `fight.go:741-749` | entered when `PickNeedMana`, or mana under `resource.economyManaPct` (40, V `effcfg`) for a non-melee profile |
| Ladder | `internal/resource/attack.go:26-111` (`AttackChoice`) | 1. first affordable spell, or the CHEAPEST one when mana < 40% or `Mana < Hostiles x castsPerMonster(3) x cost` (`attack.go:33-45`); 2. free skill; 3. melee fallback (life >= `meleeMinLifePct`, pack <= meleeMaxPack, danger < 2; `attack.go:84-87`); 4. early-level basic attack when `Level < idleBasicClvl` (12) and no mana potion (`attack.go:93-96`); 5. back-off cap melee after 8 steps (`attack.go:101-105`); 6. `Wait` while safe (`attack.go:107-109`), else `Retreat` |
| Execution | `internal/combat/resource.go:305-359` (`lowMana`) | `Wait` logs "out of mana: waiting" (`:330`); `Retreat` moves away and logs "out of mana: backing off" (`:353`), `st.backoffs++` |
| Flag | `internal/agency/derive.go:85` (`mana_starved`) | planner warning word, seen in every `planner shadow` line from clvl 1 (V `bot.log`) |

Costs from the game table (V: `go run ./cmd/mpqcat <MPQ dir> 'data\global\excel\Skills.txt'`, Patch_D2 first; columns mana / lvlmana / manashift): Fire Bolt 5 / 0 / 7 -> 2.5 flat; Charged Bolt 24 / 4 / 5 -> (24+4(L-1))/8; Static Field 9/0/8; Frost Nova 9/1/8; Telekinesis 7/0/8; Frozen Armor 7/0/8. Bot cost = ceil: Fire Bolt 3 (V: all 1,063 `cast expect failed` lines say `cost:3`); Charged Bolt by level 1..10 = 3,4,4,5,5,6,6,7,7,8 (S, formula applied by me). Fire Bolt does not scale with level in this table, so its price is fixed at 3 while Charged Bolt gets dearer.

Consequence if the order were Charged Bolt first: the ladder would still fall to Fire Bolt when mana < CB cost or under the 40% economy line. That is the intended low-mana step (Kolbot `LowManaSkill`, see section 3), not a bug.

## 2. Per-run timeline (6132, from `bot.log`; 6133 matches)

Method (V): one pass over `bot.log` tracking `clvl` from the last `minute` line and game time from the last `vtMs`; attack events from `journal ev=engage code=attack`; back-off runs = consecutive "out of mana: backing off" lines less than 15 s of game time apart.

Skill points (V `auto-alloc` lines): CB clvl 2,3,4,5 (CB 4); Frost Nova 6; Static Field 7; CB 8,9,10 (CB 7); Telekinesis 11; Frozen Armor 12; CB 13,14,15 (CB 10). Fire Bolt: no points the whole run.

| clvl | game s | Fire Bolt / Charged Bolt / basic Attack casts | no_mana cast fails | back-offs | max mana | mana potions drunk |
|---|---|---|---|---|---|---|
| 1-2 | 0-420 | 82 / 0 / 98 | 0 | 0 | 35-37 | 0 |
| 3 | 420-1076 | 126 / 0 / 118 | 53 | 55 | 39 | 2 |
| 4 | 1076-2039 | 210 / 0 / 136 | 12 | 11 | 41 | 6 |
| 5 | 2039-3060 | 334 / 4 / 19 | 1 | 1 | 43 | 14 |
| 6-7 | 3060-6432 | 1287 / 0 / 4 | 158 | 112 | 49-55 | 41 |
| 8-9 | 6432-12427 | 1797 / 0 / 228 | 258 | 227 | 61-67 | 38 |
| 10 | 12427-17003 | 1426 / 0 / 116 | 718 | 742 | 73 | 13 |
| 11-13 | 17003-73492 | 13223 / 0 / 1395 | 1928 | 1854 | 79-91 | 112 |
| 14 | 73492-149226 | 14246 / 0 / 702 | 1453 | 1455 | 97 | 90 |
| 15 | 149226-240001 | 11009 / 0 / 619 | 1239 | 1254 | 103 | 74 |

(Run total 6132: 5,711 back-off lines, 5,820 "no_mana" `cast_failed` events summed from the table, 275 back-off runs.)

What the logs show about mana and the pick:
- Fire Bolt was chosen at every mana level, including full mana (V: 99.9% of the spell attacks; the rest are the basic Attack, 3,435 events, mostly clvl 1-4 and 12-15). Mana percent at the moment of a cast is not logged; the per-minute `mp` samples average 4-7% at clvl 1-2, 20-32% at clvl 3-4, 48-69% at clvl 5-9, 30% at clvl 10 (V `minute` lines, `mp` over `maxMana`). Clvl 10 and 13 show the lowest averages (30% and 43%), clvl 14-15 about 70% with 160 and 119 of 1,247 and 732 sampled minutes under 20%.
- Out-of-mana back-offs: 275 runs, total span 12,745 game s (5.3% of the 240,000 s), median 19 s, longest 394 s, mean 21 steps per run (V). At each back-off step the hero's life was 28-100% (V, `life` field; lowest 28%, 33 runs fell under 50%), danger 2, 2-9 hostiles. The reason string is always "out of mana, not safe to stand" (the `Retreat` branch), so the ladder chose `Wait` only 20 times in 6132 and 24 in 6133 (V: "out of mana: waiting" lines).
- Cost in life: the run had 50 deaths (V `minute.deaths`, 6133: 45) and a paused goal after 5 deaths (V `goal_paused`). How many deaths happened inside an out-of-mana back-off is not measured here (U); the back-off runs that dipped to 28-40% life show the exposure.
- Cost in time: 12.7k game s of back-off movement plus the Wait ticks, and `cast expect failed no_effect` 1,063 times (V) that waste a cast each.
- Mana economy: max mana 35 (clvl 1) to 103 (clvl 15) (V `minute.maxMana`); energy was not the main spend (normal30 puts points elsewhere; U exact split). Mana potions drunk 390 in the run (V `combat potion kind=mana`), belt mana column from the kit rules (S).
- The Fire Bolt level is 1 for the whole run (V drift lines), so Fire Bolt damage never grew while Charged Bolt took 10 points: the hero paid for a skill it did not cast.

## 3. What SoloLeveling does (prior-art clone, commit `e938a70`; V read; Kolbot LowManaSkill semantic from the Kolbot clone `.../common/Attacks/Sorceress.js:109-117`)

SoloLeveling runs the build named by `SetUp.getBuild()` (V `libs/SoloLeveling/Functions/Globals.js:97-114`): "Start" below `respecOne` (Sorceress 28, V `libs/config/Sorceress.SoloLeveling.js:62`), "Leveling" from 28 up to the final-build respec, then the final build. Our table `sololeveling_sorceress_leveling` is their clvl 28+ Leveling build applied from clvl 2 (V note in `internal/plandata/build-sololeveling_sorceress_leveling.json`); the real early game is the Start build, which our repo already has as `build-sololeveling_sorceress_start.json` (V, `combat: lightning`).

Skill points, Start build (V `libs/SoloLeveling/BuildFiles/sorceress.StartBuild.js:28-43`): Charged Bolt to 4, Telekinesis 1, Frost Nova 1, Static Field 4, Nova 7, Teleport 1, Frozen Armor 1, Static to 6, Ice Bolt, Ice Blast, Glacial Spike, Blizzard 6. Stats (`:15-26`): energy to 40, vitality 15, energy 45, vitality 20, energy 50, strength 15, ... Their Leveling build (`sorceress.LevelingBuild.js`) starts Fire Bolt 1, Warmth 1, Frozen Armor 1, Ice Bolt, Ice Blast, Static Field, TK, Inferno, Blaze, Frost Nova, Fire Ball 7 ... (what our "leveling" table copies).

Attack skill per clvl, Start build template (V `libs/config/Builds/Sorceress.Start.js`; index 1 = specials/bosses, index 3 = normal monsters per `ClassAttackOverrides.js:~200-250`, both set to the same skill here):
- clvl 1: Fire Bolt (id 36), `LowManaSkill [0,0]`, belt hp x4, `HPBuffer 2`, `MPBuffer 10` (lines 40-48).
- clvl 2-5: Charged Bolt (38) on both indexes (lines 56, 72, 82, 92); belt becomes hp, hp, mp, mp from clvl 2 (line 58).
- clvl 6: pre-attack Frost Nova (44) added (line 102); clvl 7-11: pre-attack list [Frost Nova, Static, Static] then Charged Bolt (lines 112-152).
- clvl 12-23: Nova (48) (line 161 on). Nova is not playable on d2d in our notes (V comment in the start table), so our table keeps Charged Bolt there.
- clvl 24+: Blizzard (59), Nova as second.
So at clvl 6-17 their normal attack is Charged Bolt (clvl 6-11) then Nova (12-17); Fire Bolt only at clvl 1.

Mana and potions (V `libs/config/Sorceress.SoloLeveling.js`): `UseMP` 65 (softcore) i.e. a mana potion at 65% mana, `UseHP` 75, `UseRejuvHP` 50 (`:105-107`); `BeltColumn ["hp","mp","mp","rv"]` (`:111`, replaced by the Start template's hp/hp/mp/mp until rejuvs); `MPBuffer 10` from clvl 1. Frozen Armor is recast in the attack function whenever it is off (V `ClassAttackOverrides.js:200-202`). `Config.CastStatic 25/33/50` (`Sorceress.SoloLeveling.js:259`) is a boss-only Static Field list. `Config.LowManaSkill = [-1,-1]` in the class config (`:218`) but the Start template sets `[0,0]` at clvl 1 and 2 and nothing later clears it (V grep: only lines 41 and 57), so on low mana (cost > current mana) they cast the plain Attack (id 0) instead of retreating (S for the Kolbot semantic of 0). Warmth is only in their Leveling build, not in Start. Town: `TownHP 35`, `TownMP 0` softcore (`:101-102`).

Where our rules differ:
| Rule | SoloLeveling Sorceress | Ours (this run) |
|---|---|---|
| Points vs attack skill | one build file feeds both | allocator build (`sorceress_normal30`) and combat profile (`fire`) came from different sources |
| Attack at clvl 2-11 | Charged Bolt | Fire Bolt at level 1 |
| Low mana | basic Attack | back off, wait only when safe; basic attack only below clvl 12 with no mana potion (`idleBasicClvl 12`) and a weapon |
| Mana potion drink | 65% mana | `combat.drinkManaPct` 25 (V effcfg) |
| Mana in belt | 2 of 4 columns from clvl 2 + 10 in pack | per kit rules; `town.beltTrigger` 1 now makes the trip trigger "no healing potion", not mana count (V knob text `internal/env/tuning_town.go:169`) |
| Static Field / Frost Nova | pre-attack from clvl 6-7 | `combat.staticCasts` 4 for bosses; Frost Nova only as a buy (V allocator) |

## 4. Do tonight's flips change it?

All of them, no (V read of the commit messages and code paths; none was run):
- `town.beltTrigger` default 1 (commit `20de5b56a`): already in the run through `D2SCEN_KNOBS` (V effcfg `town.beltTrigger` source "env"). It changes town trips, not the attack list.
- Sleckit Sorceress class row (`04c8ac067`, Blood Raven clvl 10, mana 3 as env data): a kit gate, not skill choice.
- `skillkey` (`agent/skillkey`, commit `fb86e1e85` and `7d0f1a850`): replaces the key gate on buff, summon, curse, nova and static-field paths with `Fighter.skillUsable`. `attackSkills` already accepts unkeyed skills on d2d via `castsByID` (`fighter.go:1143`), so the attack choice is unchanged (V diff stat: `fight.go`, `fighter.go` +10 lines).
- `auraA` (`04dc87bd3`): d2d aura without a hotkey; Paladin only.
So the Fire Bolt result would repeat on the same row. U: I did not check that `agent/skillkey` leaves the profile or points untouched beyond the diff stat.

## 5. Ranked fixes

1. **Point the row at the table that matches its combat profile (data, class-specific, lowest risk).** Set the Sorceress recert row's build key to `sololeveling_sorceress_start` (lightning profile: Charged Bolt, Fire Bolt, Ice Bolt, V `profiles.json`) instead of `sololeveling_sorceress_leveling` (a clvl 28+ build). Files: the scenario row data (`levelfresh.json` named in `ARM.txt`; U exact path), `data/sololeveling-builds.json` (docs only). Risk: the allocator still spends normal30 points (cold Charged Bolt), which is consistent with the lightning/Charged Bolt order, so the points and the attack skill finally agree. Live check: "class-aware start" line shows `combatProfile sorceress/lightning` and the share of Charged Bolt attack events under `ev=engage code=attack` is above 50% from clvl 3 on, with `invariant build-drift` quiet.
2. **Make the row's build key reach the allocator (code, general, medium risk).** `ARM.txt` lists it as a known gap; the allocator logs `build sorceress_normal30` whatever the row says. One resolver for points and combat profile removes the whole class of mismatch (Paladin too). Files: `internal/points/autoalloc.go` (build lock `:300-352`), `cmd/d2bot/class.go`, `internal/leveler/build.go` (`SelectBuild` `:326-345`, `freshBuild` `:310`). Live check: `auto-alloc` lines carry the same build name as `levelerBuild` in "class-aware start", and the `build-drift` invariant count is 0 over a whole row.
3. **Invariant: the attack skill with the most points must sit in the first affordable band slot (code, general, low).** A warning when the most invested attack skill is never the profile's first (V this run: no warning fired for 4,000 game minutes except `build-drift`, which counted table points, not attack order). Files: `internal/combat` invariant monitor (U exact file). Live check: the warning fires on a replay of the 6132 setup and stays silent on the fixed row.
4. **Low-mana basic attack for casters at all levels, not only under clvl 12 (data, class-specific via knob, medium risk).** SoloLeveling casts the plain Attack when the spell is unaffordable. `resource.idleBasicClvl` is 12 in `effcfg` and applies only with no mana potion; the hero sat at clvl 11-15 for 220k game s with 5.7k back-offs. Raise it, or let the Wait branch fall to melee for a caster when life is high and danger < 2 (`internal/resource/attack.go:93-96`). Risk: melee fallback at 28-50% life is how heroes die; keep the life line. Live check: back-off lines per game hour at clvl 11-15 drop below half, deaths during `Retreat` do not rise.
5. **Mana potion drink line for casters (data, `combat.drinkManaPct`, low risk).** 25% (V effcfg) vs SoloLeveling's 65 softcore. Drinking earlier means fewer `PickNeedMana` entries per potion but spends more potions; with `town.beltTrigger` 1 trips happen on "no healing potion" only, so a mana-only shortage is not a trip reason (V knob text). Live check: mana potions drunk per clvl up, `no_mana` `cast_failed` per clvl down, no extra town trips.
6. **Pack mana buffer (SoloLeveling `MPBuffer 10` from clvl 1) and belt hp,hp,mp,mp from clvl 2 (data + town code, general, medium).** Already ranked card 1901 in `sololeveling-deep-read-2026-12-05.md`; unaffected by tonight's flips. Live check: potions in pack at the first fight of each clvl.
7. **Static Field / Frost Nova precast from clvl 6-7 as SoloLeveling (build data, class-specific, medium).** Not a mana fix; leave until 1-2 hold.

Do not rank a change to the `AttackChoice` ladder itself: once Charged Bolt leads the order, "cheapest below 40% mana" is exactly Kolbot's LowManaSkill, and it is the right behaviour.

## 6. Open questions

- Why the 4 Charged Bolt casts at clvl 5 against Bishibosh (U): a unique target, but difficulty is Normal so `PickByResist` is not active (`fight.go:669`). Needs the fight trace around vt 2552 s.
- Which line selects `sorceress_normal30` in the allocator when the row names another build (U). `leveler.SelectBuild` would give `sorceress_normal30_atk` (fire) for a level-1 hero (V `build.go:326-345`), so a different path chose the cold table.
- How Fire Bolt is castable at 0 points (U; likely a starting skill or an effective level from gear).
- Real mana per cast at the moment of choice is not in the log; adding `mana` to the attack journal event would make this study exact.

## 7. How the numbers were made

`bot.log` is JSON lines (750k). Counts came from a single python3 -I pass in the scratchpad (not in the repo) over `msg`, `ev`, `code`, `skill`, `vtMs`, `clvl`, `life`, `mp`, `maxMana`. Costs: `mpqcat` on the user's MPQs. No game run, nothing under the recert cache written.
