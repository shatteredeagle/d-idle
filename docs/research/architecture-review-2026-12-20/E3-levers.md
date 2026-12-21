# E3 LEVER CENSUS (architecture review evidence pack)

Reader E3, 2026-12-20. Repo: ~/code/d2lod-wt/coordinator detached at origin/main dd520187b5 (V: `git log -1`). READ-ONLY; nothing committed, no arms touched.
Tags: V = checked (command/file named), S = read in a doc, U = not checked. Method scripts live in the session scratchpad (not in the repo); numbers are reproducible with the commands named below.

## 0. Method and its limits (read first)

- Knob list: the 575 rows of the generated tables in `docs/knobs.md` sections `### <group>.*` (V: parsed 575 rows, matches the "~575" of the brief). Code owner: `internal/env/tuning_*.go` (2320 lines, V `wc`), plus `internal/resource/tuning.go` (resource knobs are registered from there, V grep). Groups: bot 123, combat 84, resource 82, town 71, loot 48, nav 34, merc 28, route 22, boss 19, campaign 19, quests 18, identify 8, respec 8, ladder 5, items 2, leveler 2, senses 1, invdesk 1 (V).
- "readers (files)": count of non-test Go files outside `internal/env/` that mention `.<FieldName>` (case-insensitive) under internal/, cmd/, tools/, apps/. LIMITATION: generic field names (`enabled`, `plan`, `tier`, `policy`, `chunk`) match unrelated struct fields, so "read in more than one file" is an UPPER bound (352 of 575 read in >1 file; 78 in >=5 files) and "dead" is a LOWER bound.
- "tests": test-file mentions of `.<Field>` (same limits). "Named in a probe/card": the dotted key appears in docs/probes/*.md (560 files) or backlog/tasks/*.md (3327 files). "Named in a result/evidence line": the key is on a `result:`/`evidence:` line of a card. These show a knob was MENTIONED in a record, NOT that a before/after effect was measured. A real "measured effect" count needs a human read; the heuristic below is an upper bound (U).
- Classification heuristic (per knob, in order): DEAD (retired text or no reader and no key-string use) > SOLOLEVELING-BASED (description says SoloLeveling/SoloPlay/SL, or key named in docs/research/priorart/* or docs/probes/*sololeveling*) > MEASURED (description says VERIFIED LIVE/measured/soak/A-B/earned, or key on a card result line AND a before/after/vs/baseline word on a line naming it) > SME-GUESS (U tag, SME, judgment, interim, ballpark in the description) > UNKNOWN (nothing found by grep). "MEASURED" is generous; "UNKNOWN" means no evidence was found by grep, not that none exists.
- docs/knobs.md itself states (S, header written 2026-10-29): "No knob has a recorded live A/B test of its range. Ranges are offline-simulation windows (Sorceress, Normal Act 1), tagged U for anything else." I did not find a later doc that revokes this.

## 1. Totals (V from the parse)

| item | count |
|---|---|
| tuning knobs (docs/knobs.md rows) | 575 |
| growth: docs/knobs.md rows at 2026-11-10 / 11-20 / 12-01 / 12-10 / 12-20 | 342 / 430 / 458 / 546 / 575 (V `git show <rev>:docs/knobs.md`; about +233 in 40 days) |
| default 0 (switch off or "0 = rule off") | 96 |
| "[dark-launch]" in the knob description | 26 (of which default 0: 25) |
| NoHandicap knobs (cannot be moved by a handicap profile) | 202 of 575 (V grep `NoHandicap: true`); the other ~373 are additionally moved by 5 handicap profiles (optimal, relaxed, casual, sloppy, rookie; V internal/bot/profile.go:50) |
| retired knobs kept as stubs | 14 files `internal/env/retired_*.go` (V ls) + 3 `campaign.journey*` + `bot.corpseMinValue` + `identify.autoSellRest` still in tables |
| dead by grep (no reader, no key-string use) | 5 hard (bot.corpseMinValue, campaign.journeyAskWaitMin/FarmBudgetMin/GoAtFloor, identify.autoSellRest); 7 incl. descriptions saying "RETIRED/No longer read" |
| read in more than one non-test file | 352 (upper bound) |
| read in exactly one non-test file and no test mention | 99 |
| zero test mentions | 190 (33%) |
| never named in any probe or card | 288 (50%) |
| named on a card result/evidence line | 186 (32%) |
| description tagged U/SME/judgment/interim/ballpark (regex, lower bound) | 37 (route 10, combat 6, bot 5, resource 5, campaign 4, town 2, boss 2, merc 2, loot 1) |
| generic registration test | `TestEveryKnobResolvesToAField` (internal/bot/profile_test.go:11) proves key -> field -> clamp only, not effect (V) |

## 2. Family census with classification (V counts from the parse; classes per the heuristic above)

Columns: n; def0 = default 0; multi = read in >1 file; 1file = read in exactly one file; T0 = zero test mentions; named = key in any probe/card; resEv = on a result/evidence line; dark = description carries [dark-launch].

| family | n | def0 | multi | 1file | T0 | named | resEv | dark | MEASURED | SOLOLEVELING | SME-GUESS | DEAD | UNKNOWN |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| bot.* | 123 | 17 | 53 | 69 | 41 | 66 | 44 | 7 | 36 | 5 | 4 | 1 | 77 |
| combat.* | 84 | 10 | 50 | 34 | 31 | 43 | 28 | 5 | 18 | 6 | 5 | 1 | 54 |
| resource.* | 82 | 13 | 79 | 3 | 28 | 19 | 10 | 0 | 4 | 3 | 4 | 0 | 71 |
| town.* | 71 | 10 | 32 | 39 | 25 | 29 | 18 | 1 | 14 | 5 | 1 | 0 | 51 |
| loot.* | 48 | 8 | 26 | 22 | 20 | 23 | 17 | 2 | 13 | 1 | 0 | 0 | 34 |
| nav.* | 34 | 1 | 13 | 21 | 13 | 13 | 1 | 0 | 1 | 1 | 0 | 0 | 32 |
| merc.* | 28 | 5 | 23 | 5 | 4 | 17 | 12 | 1 | 8 | 3 | 1 | 0 | 16 |
| route.* | 22 | 6 | 15 | 7 | 3 | 21 | 8 | 2 | 6 | 1 | 7 | 0 | 8 |
| boss.* | 19 | 10 | 13 | 6 | 10 | 14 | 11 | 1 | 7 | 7 | 0 | 1 | 4 |
| campaign.* | 19 | 4 | 8 | 8 | 4 | 14 | 11 | 0 | 2 | 7 | 0 | 3 | 7 |
| quests.* | 18 | 3 | 16 | 2 | 4 | 15 | 13 | 3 | 8 | 3 | 0 | 0 | 7 |
| identify.* | 8 | 2 | 5 | 2 | 2 | 0 | 0 | 0 | 1 | 0 | 0 | 1 | 6 |
| respec.* | 8 | 3 | 8 | 0 | 4 | 2 | 2 | 2 | 1 | 0 | 0 | 0 | 7 |
| ladder.* | 5 | 2 | 5 | 0 | 1 | 5 | 5 | 0 | 4 | 0 | 0 | 0 | 1 |
| items/leveler/senses/invdesk | 6 | 3 | 6 | 0 | 0 | 5 | 5 | 2 | 5 | 0 | 0 | 0 | 1 |
| TOTAL | 575 | 96 | 352 | 218 | 190 | 287 | 186 | 26 | 128 | 42 | 22 | 7 | 376 |

Reading: by this heuristic 22% of knobs have any measured/evidence cue (MEASURED 128), 7% a SoloLeveling basis (42), 4% are tagged guesses (22), 1% dead (7) and 65% (376) have no evidence found by grep (UNKNOWN). Families that are almost entirely UNKNOWN: resource (71/82), nav (32/34), town (51/71), bot (77/123), combat (54/84). Families with the strongest evidence trail: route (21/22 named in records), boss, campaign (SL), quests, ladder. (ladder/items/leveler/senses rows are mostly feature switches, not tuning.)
Caveat on SOLOLEVELING: counted only where the description or a priorart/sololeveling probe names the key. Owner rule "align with SoloLeveling unless proven bad" (S, in the brief) is therefore only visibly applied to ~42 knobs; the two SL probe docs (docs/probes/act2-code-vs-sololeveling-2026-12-20.md, sololeveling-act1-vs-ours-2026-12-11 per the brief; only the first and `sololeveling-builds-test-2026-12-05.md` exist under docs/probes by `ls`, V; the act1 vs ours doc was not found by name) are mostly about plan/route rows, not knobs.

## 3. Defaults vs overrides in the Nova / RT arm configs (V ~/.cache/tick/night1218-launch.sh lines 120-160)

The arms do NOT run the shipping defaults. Config strings in the launcher:
- Nova group RN6178-6185 (tree nightNova 169d67da8): `RKK="bot.castGuardMode=0,route.brokeWaiveMin=30,bot.deathPauseResumeMin=30,quests.autoRetryNoCap=1"` (line 139, 145-148).
- RT group RT6186-6195 (tree nightTP / fb48b7cfa6 per handoff): same `$RKK`.
- RG3 / RG2 (lever A): castGuardMode=3 / =2 with the same other three (lines 153-156).
- Earlier LA/LB arms: `combat.leaveTime=1,bot.castGuardMode=0|3,$RES` with RES="route.brokeWaiveMin=30,bot.deathPauseResumeMin=30" (lines 120-123).
- So 3 knobs differ from default 0 in EVERY recent arm: route.brokeWaiveMin (default 0, dark row since 12-18), bot.deathPauseResumeMin (default 0, by_design row 12-18), quests.autoRetryNoCap (default 0, row 12-19). castGuardMode default 0 and arms vary it 0/2/3. All four are dark/by_design rows created 12-18/12-19 (V data/darklaunch/*.json), i.e. the new levers are the arm baseline while the shipping default still has them off. Readers: castGuardMode 3 files (cmd/d2bot/adapters.go, internal/combat/castguard.go, internal/resource/castguard.go), brokeWaiveMin 3 (internal/admit/admit.go, bot/earlyroute.go, bot/runner.go), deathPauseResumeMin 1 (bot/death.go), autoRetryNoCap 1 (bot/actgate.go); tests 5/7/2/2 mentions (V).
- Older SL-aligned wave-1 arm `armx-launch.sh` line 7: `D2SCEN_KNOBS="loot.lowGoldBelow=25000,loot.minValuePerCell=10,town.beltTrigger=1,boss.brCasterLevel=6,boss.brManaPotions=1,boss.brTPCharges=1,boss.brGold=0,quests.andarielGateLevel=11,route.towerMinLevel=0,route.towerMinLevelMerc=0,route.towerMinLife=0,route.roadFloorsOff=1"` (V): 12 overrides, 8 of them turning off or lowering floors. Its line 14 (V) lists what could NOT be switched by env: Tools of the Trade tap, Andariel kit part of the gate (actgates.json), start-build, tome-before-potions, merc revive every visit, recovery/poverty/kit-gate knobs.
- Other D2SCEN_KNOBS arms seen in ~/.cache/tick: `route.kitRelaxMin=5,bot.repeatSiteEscalate=0,quests.andarielGateLevel=11`, `combat.chickenPct=10`, `town.tripMaxPerHour=6,boss.andarielGateFromPlan=1,route.catacombsMinHealing=3` (S/V file greps; each lever tested by an arm so far appears to have its own arm shape, not a shared baseline).
- Which env vars count as behaviour-changing for the effective-config hash: only 6 (V internal/effcfg/effcfg.go:118): D2BOT_RUN, D2D_MEASURED_RUN, D2_OVERLAY_DIR, D2BOT_GEAR, D2SCEN_KNOBS, D2BOT_CONFIG. Config record `effcfg` hash differs by arm (S handoff: Nova 77971d982294 vs default aee28a0c6042).

## 4. Dark-launch ledger (V: 73 files data/darklaunch/*.json parsed)

- Status: default-on 28, by_design 22, retired 10, enabled 8, dark 5. Cap file `data/darklaunch-cap.json`: cap 5 on "dark" rows, ratchet_by 2026-12-11 (V); exactly 5 are dark now (respec.planSwitch 12-08 review 12-23; loot.rulesEngineLate 12-08 review 12-25; boss.andarielGateFromPlan 12-14 review 12-30; town.tripMaxPerHour 12-14 review 12-30; route.catacombsMinHealing 12-14 review 12-23).
- by_design (22) is an exit from the cap: rows that are default-0 forever by design (e.g. castGuardMode, leaveTime, brokeWaiveMin, deathPauseResumeMin, autoRetryNoCap, route.roadFloorsOff, campaign.denNoKitMinLevel, bot.monDmgPct, retreat, combat.dangerScore, savePoint*). Of 22, 5 were created 12-18/19 (castGuardMode, leaveTime, brokeWaiveMin, deathPauseResumeMin, autoRetryNoCap; V dark_since dates).
- "enabled" rows with review_by already passed as of 2026-12-20: combat.missileDodge (12-17), bot.checkpointEnable (12-17), bot.arbiterControl (12-17), bot.arbiterFamilies (12-17), quests.stepExec (12-14) = 5 overdue (V). Upcoming: respec.planSwitch and route.catacombsMinHealing 12-23 (the handoff says respec.planSwitch fails hygiene from 12-24, S).
- Ages: oldest status-enabled-not-default row is combat.missileDodge dark since 2026-10-30 (51 days); bot.checkpointEnable/arbiter* since 11-25/26 (about 25 days); 13 "default-on" rows are 12-37 days graduated but their JSON rows remain.
- Per card: `ship: on` 296 cards, `ship: dark` 22 cards (V grep backlog/tasks); 3327 card files total.
- Handoff (S): "19 ledger rows with no mirror card" and darkcards.py sync pending.

## 5. Plan tables, profiles and gate data (V file sizes/counts)

- internal/plandata: 74 `build-*.json` files (one per class/build variant, incl. 3 `fallback-lightning`, 5 `sololeveling_*`, several `v2`, `sme`, `ce1`, `guide`), `build-catalog.json` (57 KB), `act2plan.json` (790 nodes), `levelplan-normal.json` (1062 nodes), `progression-{normal,nightmare,hell}.json`, `farmband.json` (941 nodes), `farm-runs.json`, `runs.json`, `areas.json`, `actgates.json` (79 nodes), `admission.json` (249 nodes), `povertyfarm.json`, `earlyroutes.json` (now only a `_comment`, V), `hireprice.json`, `quest-points.json`, 7 `unlocks-<class>.json`, `dropmodel-normal.json` (255 KB). 5403 lines of Go in plandata.
- internal/combat/classdata: `profiles.json` 84 KB / 31 profiles across 7 classes (sorceress 7, paladin 5, necromancer 5, amazon 4, barbarian 4, druid 4, assassin 2; 21 `slots` rows in total, 14 sourced "V", 7 "S", V); `skills.json` 158 skills (generated), `basic.json`, `earlyrules.json`, `standers.json`, `staticboss.json`. Profile `safety` blocks (leaveCastMs 2600, leaveMarginMs 1000, leaveMinSpanMs 500) cite the 1 s margin and 500 ms span as U ("lab-arm values", V profiles.json sorceress).
- Admission rows (`admission.json`, V): roads 11 rows (underground_passage, 7 Act 2 dungeons, duriel_lair, act1_cathedral_catacombs, ...), knobFloors 1 (Den of Evil), questWalk, poverty, kitFloor (tiers), arrival (crowdN 14, radius 8), lean (entryLifePct 60). Evidence column: all 18 evidence-bearing nodes carry `evidence: 1` with refs "single incident: needs seed set" (5), "SME ballpark ... (U)" (8), recert drain (1), Necro SME delta (1), Claw Viper Temple CHEATED stand-in (1), SoloLeveling andariel.js (1). The file's own header says numbers moved unchanged from earlyroutes.json/povertyfarm.json (S/V).
- Gate owner table `data/gates/owners.json`: 8 gates (resist floor [closed], Act 2 area level/life floors [pinned], Act 2 board copy [display], Andariel start level [closed], Den of Evil level [display], Forgotten Tower level [display], death budget [units], Andariel start vs boss abort [units]) (V). This is the only registry of "who owns which gate"; it lists 8 while the code has many more (route.*, resource.kit*, bot.portal*, combat.crowd*, etc.).
- Andariel start level is expressed in at least five places (V): `internal/plandata/boss_levels.go` (andarielLevels: every class floor 11 / merc 10, recommended 14/13; comment says "the other classes copy the one-level rule, U"), `internal/plandata/actgates.json` (per archetype and per class, sorceress level 1 + kitLevel 18, caster 18, necromancer/barbarian "provisional"), `quests.andarielGateLevel` knob (default 11, V), `boss.andarielMinLevel/MinLevelMerc` overrides (default 0), `admission.json kitFloor`; plus `boss.andarielGateFromPlan` (dark) to make two of them agree. The owners table pins #4 closed and #8 "units" so a known unit/ownership split exists (S).
- Per-class traits: `internal/d2/classtraits.json` via classtraits.go (V): baseStr, starterArmorStr, caster, manaNeed, manaKitBarPct (U judgment), mercEarlyRogue, mercAura by difficulty, packBuffer rows by clvl ("numbers are judgment (U), ideas only from the SoloLeveling read", V classtraits.go comment).
- Mode vars: `data/modevars/hardcore.json` overrides combat.chickenPct 45, chickenHellPct 50, crowdPortalPct 80, crowdFarPct 70, townPotionMin 4, town.tripMinHPPotions 4 ... all tagged S "inferred, UNVERIFIED" (V head of file).
- App presets: `internal/apppreset/apppreset.go` sets ~12 knobs for players/d.idle (resource.recoveryEndOnKit 1, recoveryStallMin 10, recoveryStallGold 50, povertySellMin 8, items.ladderRunewords, loot.vaultRevealGold/vaultEquip/vaultSellPrompt, items.advisor, respec.planSwitch 1, resource.pointsDecisions 1, merc.auto 0; V). So production presets differ from code defaults for these keys and the arms differ again (section 3): three config layers disagree on what "default" means.
- Precedence ladder for one knob has 7 layers (V docs/knobs.md section 1): code default, handicap profile, mode overlay, app preset+config file, saved tuning.json, post hooks (ladder), earned automations.

## 6. Environment toggles (V)

- `rg 'D2BOT_[A-Z0-9_]+'` over non-test Go in internal/ and cmd/: 81 distinct names (the wider 572 incl. tests/tools is not behaviour). Mostly infra: D2BOT_RUN (103 refs), D2BOT_INSTANCE (61), DATA, GEAR (10), UPDATE_*, WATCH_*, GAMEDIR, BIN, SUPERVISE, CONFIG. Behaviour-bearing ones seen: D2BOT_GEAR, D2BOT_GOALS, D2BOT_LADDER(+_PROFILE), D2BOT_QUEST_GIVERS, D2BOT_RESPEC_VERB, D2BOT_PACTS, D2BOT_TIMESCALE, D2BOT_DRY, D2BOT_SIM, D2BOT_NAV_TRACE/DUMP, D2BOT_PROBE_STATES, D2BOT_RECYCLE_*, D2BOT_WATCHDOG_MIN. Only 6 are in the effcfg behaviour list (section 3); the rest can change behaviour without being in the config hash (U which of them do).
- Scenario level: D2SCEN_KNOBS (comma list) is the arm override path; effcfg reads it directly.

## 7. Classification summary (per the brief's labels)

| class | knobs | notes |
|---|---|---|
| MEASURED (loose) | 128 | upper bound; includes switches (ladder, merc.enabled, town.plan) and knobs mentioned with a before/after word. Real before/after effects are rarer; docs/knobs.md says none has a recorded live A/B (S, 10-29) |
| SOLOLEVELING-BASED | 42 | concentrated in boss.br* (7), campaign.* (7), combat (6), town (5), bot (5); examples beltTrigger 1, brCasterLevel 6, brGold 0, chickenPct, worthFloor 4, earlyGap 2, gateOverWall, andarielGateLevel 11, staffNeedsRadament, roadFloorsOff |
| SME-GUESS (tagged U/SME) | 22 classed + more overlapping (37 carry a tag) | route.* 10 of 22 rows tagged, Forgotten Tower, barracks and monastery floors, bot.portalCast/Walk/HitMs, resource.brAttempts |
| DEAD | 7 | 5 unread + RETIRED stubs; plus 14 retired_*.go files |
| UNKNOWN | 376 | no evidence found by grep; 125 of them also have 0 tests and no probe/card |

## 8. The 25 most consequential invented levers (gates/floors/cancels), with location

"Invented" = a number chosen by SME/judgment/interim decision with no measured before/after found. Ordered by how directly they can block or cancel an action.

1. route.monasteryMinLevel 10 / monasteryMinLevelMerc 10: blocks the whole Monastery road incl. Catacombs and Andariel without a living merc below the floor. internal/env/tuning_route.go:106, read by internal/bot/routeguard.go:37,127,324 and bot/loop.go:1115. History 20 -> 16 -> 14 -> 10 by owner recalibration 2026-11-24 (S desc); desc says "If road deaths fail ... raise to 16 or 18 and re-grill" (a judgment loop).
2. route.towerMinLevel 15 / towerMinLevelMerc 14 / towerMinLife 150 / towerMinLevelNoLife 16: skips the Forgotten Tower quest and abandons corpses there. tuning_route.go; "SME 2026-11-04, numbers U" (S).
3. route.barracksMinLevelCaster 11 (was 22) / barracksMinLifeCaster 0 / barracksLifeWaiver 4: Barracks floor (d2-sme ballpark EXP). tuning_route.go.
4. internal/plandata/boss_levels.go `andarielLevels`: Andariel floor 11 (merc 10) identical for all 7 classes ("copy the one-level rule, U"); gates the Andariel quest start.
5. internal/plandata/actgates.json andariel/normal: wall 120 min wall, per-archetype level 15/18/15, per-class kitLevel 18, necromancer and barbarian "provisional", paladin noRetreatLevel 21; read via task.BossGate.
6. quests.andarielGateLevel 11 (default-on dark row, SL-aligned) and boss.andarielMinLevel/MinLevelMerc (override, default 0) and boss.andarielGateFromPlan (dark): the same gate as 4 and 5 expressed three more ways.
7. internal/plandata/admission.json roads (11 rows: minLevel melee/caster, minMaxLife melee/caster, kit healing/portal): admission refusal for dungeons incl. Underground Passage (7/8 level, life 180/100), Catacombs. All `evidence: 1` "single incident: needs seed set" or "SME ballpark". Consumers internal/admit/admit.go, bot/earlyroute.go.
8. admission.json kitFloor (potionsBelow 4 from level 8, tiers), poverty (noPotionGap 3, fromLevel 8, recovery), questWalk (healing 2, portal 1, levels 5-15), lean (potionsBelow 4, entryLifePct 60), arrival (crowdN 14, radius 8): refuse leaving town / cancel on arrival.
9. resource.kitGateLevel 8, kitMinHP 4, kitMinMP 3, kitTripCap 2, recoveryKitGate 1, recoveryPotionFloor 2, minFieldBeltPct, earlyGearMax 15 (internal/resource/tuning.go; kitMinHP read in 9 files): hold a hero in Blood Moor/Cold Plains until the kit is full.
10. resource.gearGateMode 1 / gearGateLevel 5 / tripGoldFloor 300 / potionTripMinGold 30 / reserveGold 30: gear gate and gold floors that close the field or suppress potion trips. tuning_resource / resource package.
11. campaign.den* family (denMinLevelCaster 5, denMinLevelMelee, denNoKitMinLevel 5, denPotionEntry 2, denPotionStay 1, denWaiverPotions 2, denYieldGap 1, kitMinPotions 3): 8 numbers deciding whether the first quest (Den of Evil) may be entered; internal/env/tuning_route.go (CampaignTuning), read in internal/task/campaign.go; gate-owners row #5 "display".
12. bot.portalLifePct 50 + portalCastMs 3000 / portalWalkMs 3000 / portalHitMs 700 ("generous upper bound, U, drill R3 measures it") + bot.castGuardMode (dark, 0/2/3): the cast guard that BLOCKS a town-portal cast when expected damage reaches 50% of life; internal/combat/castguard.go, internal/resource/castguard.go, cmd/d2bot/adapters.go; arms RG3/RG2 test it now.
13. combat.chickenPct 25 (SL-based, owner 2026-12-14 "death is inevitable"; 20 files, 89 test mentions, 7 probes): the exit-game line; internal/bot/safety.go, internal/combat. Most-evidenced lever in the set; included because it is the top cancel.
14. combat.crowdAbandonN 15, crowdAbandonQuestN 40 (now unread), crowdFarPct 55, crowdFailSec 5, crowdStepSec 3, crowdAdjacent 8, crowdPortalPct: abandon a walk / retreat on a crowd; internal/combat.
15. combat.portalEarlyPct 40, packDrinkPct 55, dangerLeaveAt 100, bossFinishPct 10, curseRetreatPct 60: life-percent triggers for portal/drink/leave; internal/combat/safety*.go.
16. combat.leaveTime 0 (dark; profile `safety.leaveCastMs 2600, leaveMarginMs 1000` U) plus boss.retreat 0 (by_design; only encounter rows with onByDefault run): the time-based leave rule and boss retreat staging; internal/combat/safetyrule.go, internal/boss/encounters.json.
17. town.tripMaxPerHour (dark), town.beltTrigger 1 (SL), town.tripEmptyHPBelt 1, town.leftBehindPackPct 80, town.minGoldReserve 100, town.potionSpendPct 70, bot.goldFloor 2000 (8 files): town-trip raising and spending limits; internal/town, internal/bot.
18. bot.droughtMin 8 / droughtStage2Min 2 / clearIdleMin 3 / recoveryDrySkipMin 15 / flailWindowMin 10 / navSkipSec 150 / areaIdleSec 60: leave-area and ban-area timers (each read in 1-3 files, mostly 0 tests); internal/bot/plan.go, loop.go.
19. bot.parkAfter 2 / parkMinutes 15 / questBlockedFarmMin 10 / quests.parkReleaseMin 10 / parkReleaseRetries 3 / quests.autoRetryNoCap (dark): quest-step parking and retry; internal/bot/actgate.go, quests board.
20. bot.failsafeRung3Max 6 / rung3WindowMax 3 / freshAfterRecoverySec 180 / route.freshMaxNoGain 3 / freshMinXP 200 / freshGapSec 600 / freshBlockedSec 1800: failsafe ladder and fresh-game restarts that stop or restart a run; internal/bot.
21. bot.levelMargin 0 / leaveSlack 0 / campaign.worthFloor 4 (SL) / earlyGap 2 (SL) / fullKitPotions 4 (SL): planner level margins that decide which area is eligible; internal/bot/plan.go, internal/task/campaign.go.
22. route.brokeWaiveMin 0 (dark) + route.kitRelaxMin 5 + route.catacombsMinHealing 0 (dark) + route.roadFloorsOff 0 (SL): lever knobs that waive or tighten the road floors in 7/8/9; every current arm sets brokeWaiveMin=30.
23. bot.deathPauseResumeMin 0 (dark/by_design) and the death budget (gate-owners row 7, internal/task/executor.go, units "death budget"): pause/resume after death and the per-window death count that parks the campaign.
24. quests.legacyWall 2 / gateOverWall 1 (SL) / staffNeedsRadament 1 (SL) / bot.zoneDial 1: quest-board readiness margin and startability; internal/questboard, internal/bot/actgate.go.
25. boss.brAttempts-style Blood Raven gates: boss.brCasterLevel 6, brMeleeLevel 6, brPotions 0, brManaPotions 0, brTPCharges 0, brGold 0, brMaxRetreats 2 (SL "sleconkit") and resource.brAttempts 3 / brLevelGap 2 (dead by grep): the old Blood Raven entry kit; 7 of the 19 boss.* rows are `br*` (kit values mostly 0 = no gate). The first-pass grep called these dead; the acronym-aware pass finds readers (see observation 6).

(Where "dead by grep" is flagged the earlier pass without case-insensitive match listed 33 candidates; with case-insensitive match only 5 remain; so acronym field names (TP, MP, BR) are the cause, V.)

## 9. Observations (max 10)

1. 575 knobs, +233 in 40 days (342 on 2026-11-10, V git show), while the owner freeze on new knobs lifted only for measured-failure fixes on 12-20 (S handoff). 65% of knobs have no evidence trail by grep; 50% appear in no probe or card; 33% have zero tests mentioning them (V).
2. "Default" is three different things: code defaults, app presets (apppreset.go), and the arm baseline `RKK` which enables 3 dark knobs at non-default values in every Nova/RT arm (V night1218-launch.sh:139). A pass/fail on an arm therefore is not a statement about the shipped default config.
3. The Andariel start gate lives in at least five places (boss_levels.go, actgates.json, quests.andarielGateLevel, boss.andarielMinLevel*, admission kitFloor) with a gate-owner table of only 8 rows. The values in boss_levels.go are identical for all 7 classes and tagged U.
4. Route/admission floors (route.* floors for the monastery, barracks and Forgotten Tower, admission.json roads) are SME/interim/"single incident" numbers (all 18 evidence nodes in admission.json are evidence 1); the arms already disable several of them via D2SCEN_KNOBS (armx-launch.sh), so the floors are being tested by removal, not by measurement.
5. Dark-launch ledger: cap 5, exactly 5 dark, but 22 `by_design` rows sit outside the cap (5 created 12-18/19) and 5 `enabled` rows are past review_by (missileDodge, checkpointEnable, arbiterControl, arbiterFamilies, stepExec). The cap is being met by moving rows to by_design.
6. DEAD/ghost knobs: 5 unread plus 14 retired_*.go stubs kept so saved overrides load; `town.tp*`/`boss.br*` looked dead until acronym-aware matching, which shows field-name grep is unreliable here (readers column in docs/knobs.md is also a heuristic, its own header says so).
7. Handicap layer: 5 profiles x ~373 handicap-eligible knobs (202 NoHandicap) is a second lever dimension nobody measures; docs/knobs.md says ranges are offline-simulation windows (Sorceress, Normal Act 1).
8. Per-class data is thin where it matters: classtraits.json packBuffer/manaKitBarPct are "judgment U"; profiles.json has 21 slot rows over 7 classes, 7 of them "S"; actgates.json marks necromancer and barbarian "provisional".
9. SoloLeveling alignment is visibly applied to ~42 knobs and a few plan rows; the brief's owner rule has no checklist mapping SL values to our values per knob (U whether one exists outside the two probe docs; the act1 comparison doc named in the brief was not found by that name under docs/probes, V ls).
10. Evidence-reading limits: "MEASURED 128" is generous (name on a card line plus a before/after word, or "soak"/"measured" in the description); a proper before/after table per knob does not exist in the repo (U). Whoever builds on this should treat section 2 as an upper bound on evidence and a lower bound on dead/guess counts.

## Not done / missing
- Did not read each card's result to confirm a real before/after; did not diff default vs `RT6189-91` actual stored arm configs (took the launcher script as truth); did not count hard-coded literal thresholds outside knobs (only sampled: rg shows internal/task/route.go 61, task/gate.go 52, bot/routeguard.go 40, task/campaign.go 34 "MinLevel|floor" mentions, V).
