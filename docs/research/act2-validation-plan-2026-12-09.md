# Act 2 validation plan: does the bot clear Normal Act 2 like the game? (2026-12-09)

> status: research plan (card act2val, TASK-25717). Docs only: no Go, no game, nothing started on any host. Consumer: the coordinator's Act 2 run queue.

Tags: **V** read today in the repo (file or run id named), **S** another doc or a snippet, **U** unverified or inferred. Classic 1.14d Normal; no D2R facts used. Prior art (SoloLeveling, Kolbot-SoloPlay) is GPL-3: ideas and orders only, restated in our words.

## 0. Answer in five lines

1. Nothing has ever played Act 2 end to end. Every Act 2 result so far is a CHEATED-start drill (mechanics only) or an offline unit test; the two earned-continuation rows (`level.fresh-act2`, seed 2800, and the paired `-nostaffx` rows) have no result in the repo (V grep of docs/probes, docs/research: only the reading guide `docs/probes/act2-earned-2026-12-07.md`).
2. The chunk steps exist for every quest of the chain through Tyrael and Jerhyn (V `data/questspec/act2.json`), with six `*.stepexec` drills plus the assemble and Duriel drills. Radament, cube, shaft, amulet, assemble, and the Duriel kill are GREEN or reach the kill in the Paladin drills; the Summoner is the one chunk with no GREEN drill.
3. The snapshot premise needs a correction: the lab hero corpus holds `before_andariel` saves only (`pal-earned-before-andariel-2628`, `sorc-earned-before-andariel-2730`), no after-Andariel save (V listing of the corpus dir; V `internal/splits/splits.json`: the `andariel` split fires at the kill and no promoted set exists). The two `arena.andariel.*.from-earned-save` rows START at clvl 18 in the Act 1 town and end at the Andariel kill (`stop_on: boss_killed`), so they cannot be the Act 2 start as they stand.
4. The cheapest honest Act 2 start is therefore one of: (a) an earned run through the existing `level.fresh-act2` row (no stop, 6000 game min cap), (b) a new `after_andariel` split plus promote, then an Act 2 row `from_save`. Offline checks come first and are cheap (section 6).
5. The biggest unmeasured risks are the Summoner hand-in, the Tyrael/Jerhyn hand-in on a full run, the Act 1 to Act 2 hop on an earned hero, and worker host and M4 capacity (worker-host load is 30 to 40 now, V `uptime` 2026-12-09 on the head box; M4 slots mostly full per the brief, U).

## 1. Current state

### 1.1 Data and plans

| item | state | tag |
|---|---|---|
| `data/questboard/act2.json` | 7 quests: `radament` (requires `act1_done`), `tainted_sun` (`act1_done`), `horadric_staff` (requires `radament`), `arcane_sanctuary` (`act1_done`), `summoner` (`arcane_sanctuary`), `seven_tombs` (`autoStart: never`, requires `summoner`), `act2_done` (requires `seven_tombs`) | V file |
| the cross term `horadric_staff` requires `radament` | not a game rule; SoloLeveling and SoloPlay run cube, Radament, amulet, Summoner, tombs, staff with no lock of the staff on Radament (gates synthesis A38/P9, `docs/research/gates-synthesis-2026-12-08.md` line 77, S); `seven_tombs` requires `summoner` was restored by `sevenfix` because the Canyon needs the Summoner's portal (V lab 2026-11-23 per card 5700) | V file, S doc |
| knob `quests.staffNeedsRadament` | default 1 (zero diff), 0 drops the cross term via `DropRequires` (`internal/questboard/exec.go:72`, `internal/bot/questauto.go:69`, `internal/env/tuning_quests.go:70`, test `internal/env/staffx_test.go`) | V code |
| `docs/plan/data/act2plan.json` | farm slices per class (paladin, barbarian, sorceress, druid, amazon, assassin, necromancer): dry_hills 15-20, far_oasis 17-21, lost_city 19-23, halls_of_the_dead 20-24 (Pal; Sor 22-24), claw_viper_temple 21-25, ancient_tunnels 22-27, arcane_sanctuary 24-29, tal_rasha_tombs 24-30 (Sor: 26-30); life gates Pal 160/180/200/220/220, Sor 90/100/120/150/150; kit `healing 2, portal 1`; merc Greiz hire from clvl 12, Defiance; Duriel row melee 24 / caster 26, life 220 / 150. Every number is S/U ("SME ballpark", the file's own tag) | V file |
| `internal/plandata` Act 2 rows | `act2plan.go` loader, `act2plan_test.go` shape test; Paladin Act 2 farm slices also in `levelplan-normal.json` (card palact2data), areaxp rows for Act 2 from the emulator population (12 seeds) | V card results 1523, 1000 |
| `data/questspec/act2.json` chains | `radament` (talk_atma, travel_sewers, kill_radament, use_book, take_scroll, return_atma), `horadric_staff` (travel_halls_of_the_dead, take_cube, travel_far_oasis, travel_maggot_lair, take_shaft, transmute, talk_cain), `tainted_sun` (travel_lost_city, travel_claw_viper, kill_fangskin, take_amulet), `summoner` (travel_arcane, find_summoner, kill_summoner, touch_journal), `seven_tombs` (travel_canyon, find_tomb, place_staff, kill_duriel, talk_tyrael, talk_jerhyn), `act2_done` (travel_harbor, talk_meshif) | V file |
| quest handlers and dialogs | `internal/quest/act2.go` (`Act2Order`: act2_intro, radament, horadric_cube, tainted_sun, staff_of_kings, horadric_staff, arcane_sanctuary, summoner, seven_tombs; `Act2Merc` hire of Greiz, Defiance advisory), `act2_menus.go` (Atma, Drognan, Fara, Elzix, Lysander, Geglash, Greiz, Warriv A2, Cain A2, Tyrael, Meshif A3), task nodes `internal/task/act2.go` incl. `act2HopNodes`, `mercNodes` | V `docs/act2.md`, grep |
| nav tables for Acts 2 to 5 | transition tables generated from the game data (`navact25`, merged `9a21f55f7`); `internal/nav/act2hints.go` | V git log, ls |
| floors, two homes | `admission.json` road rows (Claw Viper 18/20 life 180/100; Duriel 24/26 life 220/220) vs `act2plan.json` (Claw Viper entry 21, Duriel caster life 150); questboard `legacyFloor` is a third | V `gates-conflicts-2026-12-08.md` rows 2-3 |

### 1.2 Cards (all merged unless noted)

| card | what | result tag |
|---|---|---|
| act2plan (1000) | Act 2 plan data, merc rows, admission floors | Done, offline, "XP rows and Act 2 spine chapters still missing" (V card) |
| act2temple (1023) | quest dungeon life floors, arrival-crowd rule | Done, unit only; the live rerun "not done" (V card) |
| act2handin (1045) | Tyrael, Jerhyn, Meshif nodes follow the quest bits | Done, unit only (V card) |
| act2chunks (1056) | Radament, Cube/Staff, Viper altar, Summoner chunks; 6 `*.stepexec` rows | Done, "Book pick-up, Cain scroll talk and Arcane movement are not ported" (V card) |
| summonerstall (1104) | nav retried an unreachable Summoner at 26,450 (0.5 s wall per attempt, no game time), watchdog fired; fix `internal/nav/nopath.go` | Done offline, "not verified live" (V card) |
| act2night (1107) | Duriel stall, shaft road without a portal, potion not drunk in the cube drill | Done, offline; AC #1 (duriel plays in 2 of 3) unticked (V card) |
| act2fix (1539) | open-act gate (an act past the hero's own opens only when its town waypoint is active), class-plan Act 2 floors, tombs slice held back | Verify, offline (V card) |
| palact2 / palact2data (1521, 1523) | Paladin gear row, Andariel row, Act 2 farm slices, `loadout.paladin-act2-slices` | Done; gear row seed 13 GREEN (clvl 21 at min 1200, 14 gear shop lines); Act 2 slices row "not run live (U)" |
| act2earned (7100) | row `level.fresh-act2` seed 2800 | Verify; "the run itself is read by the coordinator" (V card), no result found |
| sevenfix (5700) | `seven_tombs` requires `summoner` restored | Verify, offline |
| monfid2, monfid2a-d, act2matrix (1731, 1830-1870) | static monster fidelity audit of every Act 2 class against game.exe | Done (docs/research/act2-monster-fidelity-*) |
| open bot findings | act2threat (1872: `runnerAIs` lists Act 1 AIs only), act2xp (1873: no areaxp for Valley of Snakes, Harem 2, Palace Cellar 1-3, Duriel's Lair), act2targets (1875: raisers and Sand Maggots not modelled), summoncaster (1879: Summoner is a caster, check no melee targeting) | To Do (V cards) |
| epic-act2 (937) | "Act II complete in Normal" | Proposed, nothing under it ticked |
| phase2arms9 (commit `4bddc46c2`) | the P9 knob and paired earned rows | merged; rows have no run yet (V) |

### 1.3 Scenario rows (all in `tools/provingground/scenarios/`)

| rows | file | hero | tier | note |
|---|---|---|---|---|
| `drill.act2.{radament,cube,shaft,amulet,assemble,summoner,duriel}` and `.radament.handin`, `.radament.l30[.strong]`, `.amulet.strong` (legacy executor) | questdrill.json | setup-written (CHEATED), Paladin | T3 | `tiers.json` maps all to T3 (V) |
| `drill.act2.{radament,cube,shaft,amulet,summoner,radament.handin}.stepexec`, `assemble.stepexec`, `duriel.stepexec` | stepexec-act2chunks.json, stepexec-act2.json | Paladin and Sorceress, seeds 3/7/11 (chunk rows: `played` or `banked` profile; Summoner row 90 virtual min, banked) | T3 | stepexec rows are the supported path |
| `necro.drill.act2.{radament,cube,shaft,amulet,assemble,summoner,duriel,radament.handin}` | necro-acts.json | Necromancer | T3 | no result found (U) |
| `step.act2.*` (radament travel/kill, shaft travel_far_oasis/maggot_lair, amulet kill_fangskin, arcane portal palace_cellar, summoner kill, duriel kill) | stepgrounds_gen.json | generated | T3 | single-step grounds |
| `level.fresh-act2` (Paladin, seed 2800), `level.fresh-act2-nostaffx` (Paladin 3800-3803), `level.fresh-act2-sorc` (3804-3807), `level.fresh-act2-sorc-nostaffx` (3808-3811) | levelfresh.json | EARNED: zero setup, `pre.hero_profile banked` is the loader name for a fresh hero (the row's provenance says "fresh level 1 ... kit earned by play") | T4 | 6000 virtual min, 600 wall min cap, no `stop_on`; assertions `no_writes` and `boss_killed Andariel`; the nostaffx rows also tap `tainted_sun,horadric_staff` (V file; seeds V `data/seeds/heldout.d/act2earned.json`, `act2arm9.json`) |
| `necro.earned-act2`, `{druid,barbarian,amazon,assassin}.earned-act2` | necro-epic.json, cls-druid-barbarian.json, amazon-assassin.json | earned | T4 | not started (V lab-night-results-2026-11-28c line 130, 148) |
| `loadout.paladin-act2-slices` | loadout.json | setup | T4 | farm slices only |
| `arena.andariel.{sorceress,paladin}.from-earned-save` | earnedsave.json | corpus sets `sorc-earned-before-andariel-2730`, `pal-earned-before-andariel-2628` (clvl 18, Act 1 town) | T4 | seeds 3600-3607 and 3610-3617 registered; "Portability to the lab d2d" load check U |

### 1.4 Last known results and which findings are fixed

| finding | status | tag |
|---|---|---|
| Duriel stall chain (drill.act2.duriel.stepexec, Paladin 11, 3 reps) | peeled in six runs: board lock on 0x0c78 (placefix2), place no-op (placefix3, then WORKS: record 10 goes 0x0c08 to 0x2c09), `object class 100 not found` for the lair door (lairentry), Duriel kill not counted (bossdone), Tyrael not in town (field-NPC path, card tyrael: `town.fieldNPCAreas` row class 251 in area 73). The last run on file stops at the Tyrael talk; the run AFTER the tyrael fix is NOT in the docs: U whether Duriel now passes, the drill assertion was moved to record 14 bit 0x0020 | V `docs/probes/act2-stepexec-drill-2026-11-27.md` |
| shaft road without a portal | FIXED offline (early road kit is an entry rule); `drill.act2.shaft.stepexec` GREEN on nf3 (run `20261128-021402`) and on main `88afb1633` (`20261128-052012`, 60 virtual min) | V lab-night-results 28b line 134, 28c line 27 |
| potion not drunk in the cube drill | EXPLAINED and fixed offline (a refused step skipped the safety check, about 100 s of game time); `drill.act2.cube.stepexec` GREEN on `88afb1633` (45 virtual min). The root question "why both cube steps were refused at once (area ban after repeated deaths)" is open | V card 1107, 28c line 28 |
| Summoner | `drill.act2.summoner.stepexec` BLOCKED/RED in 5+ batches: after the nav fix (no watchdog, no busy loop) the kill works but `touch_journal` says `interact done, but post [quest_state(summoner,done)] not observed after 4 looks`; record 13 reads 0x2006 while the scenario expects bit 0x0001; hero then sweeps the Canyon (12336 `roam: done`). U which side is wrong. TASK-1104 / 1103 / 1126 own it; whether a later main fixed it is not in the docs I read (U) | V 28b lines 113, 138, 157; 28c line 29 |
| assemble (cube + shaft + amulet transmute, Cain talk) | GREEN 3/3 repeatedly, record 10 0x0800 then 0x0c78 after Cain | V act2-stepexec-drill, 28c line 178 |
| Radament, handin, amulet (stepexec and legacy) | GREEN x3 Paladin 11 | V 28b line 40, 135 |
| Sorceress and Necromancer Act 2 drills | no result in docs (Sorceress seeds in the rows; Necromancer rows never run) | U |
| Andariel earned runs (the start point) | Paladin 2620-2628 and Sorceress 2720-2730 GREEN with `writes after start: 0` (earned-snapshots, earned-save-row docs); Sorceress needed 1,953 game min to clvl 17 | S docs |

## 2. Quest chain checklist (Normal, original-game order)

"Step" = a questspec chain or Act2Order handler. "Drill" = a Proving Ground row. "Measured" = a result on a hero that is NOT setup-written (EARNED). None has an EARNED result, so the last column is the best CHEATED/mechanics result.

| # | quest (NPC) | step | data row | drill or scenario | measured |
|---|---|---|---|---|---|
| 0 | Act 1 to 2 hop (Warriv, Jerhyn intro, Lut Gholein arrival, waypoint) | `act2HopNodes`, `act2_intro` | node rows in `internal/task/act2.go` (no questboard row) | none dedicated; only `level.fresh-act2` crosses it | none. GAP |
| 1 | Greiz hire (Desert Mercenary) | `mercNodes`, `Act2Merc` | act2plan `merc` | none in act2 rows (merc rows are Act 1 style, `merc.json`) | none. GAP |
| 2 | Radament's Lair (Atma): Sewers 2 and 3, Radament, Book of Skill, Horadric Scroll, Cain | `radament` chain | questboard `radament` | `drill.act2.radament[.stepexec]`, `.handin[.stepexec]`, `.l30` | GREEN x3 Paladin 11 (CHEATED start); "Cain scroll talk not ported" (card 1056) |
| 3 | Horadric Malus (Charsi, Act 1) | not Act 2; Smith quest `tools_of_the_trade` is Act 1 | act1 board | `act1` rows; split `smith` never fired in earned runs (S earned-snapshots) | PARTIAL. Note: the Act 2 board never asks for the Malus; the cube comes from Halls of the Dead 3 |
| 4 | Horadric Cube (Halls of the Dead 3 chest, Act 2 chest) | `horadric_staff/travel_halls_of_the_dead, take_cube`; `horadric_cube` handler | questboard (within `horadric_staff`) | `drill.act2.cube[.stepexec]` | GREEN on `88afb1633` Paladin 11 (CHEATED); Sorceress rows exist, no result |
| 5 | The Tainted Sun: Amulet of the Viper (Claw Viper Temple 2, altar, Fangskin; Drognan) | `tainted_sun` chain | questboard | `drill.act2.amulet[.stepexec, .strong]` | GREEN x3 Paladin 11 |
| 6 | Staff of Kings (Maggot Lair 3 chest) | `horadric_staff/travel_far_oasis, travel_maggot_lair, take_shaft` | questboard | `drill.act2.shaft[.stepexec]` | GREEN on `88afb1633`; msf mapped in `questItemCodes` (V card 1107) |
| 7 | The Horadric Staff (cube transmute, Cain talk) | `transmute, talk_cain` | questboard `horadric_staff` (requires `radament`: not a game rule) | `drill.act2.assemble[.stepexec]` | GREEN 3/3 |
| 8 | The Arcane Sanctuary (Drognan, Palace Cellar portal with cube) | `arcane_sanctuary` handler, `summoner/travel_arcane` | questboard | `step.act2.arcane_sanctuary.portal.travel_palace_cellar` only | step ground only, no result. GAP: "Arcane movement not ported" (card 1056) |
| 9 | The Summoner (kill, journal, portal to Canyon) | `summoner` chain: find_summoner, kill_summoner, touch_journal | questboard `summoner` | `drill.act2.summoner[.stepexec]`, `step...kill_summoner` | RED/BLOCKED: kill OK, journal post not observed (record 13 0x2006) |
| 10 | Tal Rasha's Tomb (Canyon waypoint, true tomb among seven, orifice, place staff) | `seven_tombs/travel_canyon, find_tomb, place_staff` | questboard `seven_tombs` (`autoStart: never`) | `drill.act2.duriel[.stepexec]` (start in the Canyon via setup) | place_staff done (record 10 0x2c09); the Canyon is reached on foot only after the Summoner (V card 5700), so the real approach is untested |
| 11 | The Seven Tombs: Duriel (lair door, kill) | `quest.duriel/door`, `kill_duriel` | questboard | same + `step.act2.seven_tombs.duriel.kill_duriel` | Duriel killed in all 3 runs (V act2-stepexec-drill fifth run), life never under 54 percent (CHEATED hero) |
| 12 | Tyrael, Jerhyn (palace), Meshif (harbor) hand-ins and Act 3 boat | `talk_tyrael, talk_jerhyn`, `act2_done: travel_harbor, talk_meshif` | questboard `act2_done` | assertion record 14 0x0020 in the Duriel drill; hand-in nodes follow bits (card 1045) | UNMEASURED after the tyrael fix; Act 3 arrival has no scenario. GAP |
| 13 | Town side quests and NPCs: Kashya (Act 1 reward merc), Fara (repair/heal), Lysander (potions), Elzix, Geglash, Drognan, Atma | `act2_menus.go` dialog rows | n/a | no row asserts on any; Act 2 potion purchases only seen via the economy rows | none. GAP: no vendor-visit drill for Act 2 |
| 14 | Radament skill point, Act 2 stat/skill (`quests.pointsDecisions`) | `use_book` | quest-points data | `points.*` rows are class-level, not Act 2 | none |

Notes: Kashya's reward is Act 1 (Blood Raven); the brief lists her among hand-ins and I have no Act 2 step for her: she belongs with Act 1 (S, game knowledge, U 1.14d detail). Rows 1, 8 and 12 are the gaps with no live evidence of any kind.

## 3. Per class: level, gear, merc plan for Act 2 Normal vs prior art

### 3.1 What our data says

| class | plan data | Duriel row | where Act 2 starts |
|---|---|---|---|
| Paladin | `paladin_normal30_v2`; Act 2 slices clvl 15 to 30 with life gates up to 220 (V act2plan) | 24 melee, life 220 | the earned Paladin was clvl 18 at the Catacombs (V earned-snapshots); the Act 2 plan assumes about 20 by Radament |
| Sorceress | `sorceress_normal30_atk`; slices from 22 (halls) with life gates 90 to 150 | 26 caster, life 150 | earned Sorceress needs 1,700 to 2,500 vmin to clvl 17 to 18 (brief; V manifest 1,953 game min) |
| Necromancer | `necromancer_summoner_normal30`, Sorceress caster rows copied "no necromancer seed set" (V act2plan tag) | 26 caster | no earned Andariel row yet (V earned-snapshots E5); only CHEATED necro drills exist |

Kit floors: `healing 2, portal 1` on Act 2 roads (V act2plan kit); merc Greiz hire from clvl 12, Defiance, revive always (V merc block). Gear is not a gate in the data: the gear shop runs when `resource.gearDecisions` is 1 (V `docs/gear-policy.md` per palact2 doc).

### 3.2 Prior art (ideas only)

SoloLeveling and SoloPlay run Act 2 as an ordered script list, each script with one predicate; neither has a level or life floor for the Act 2 scripts except: Sorceress waits until clvl 18 for cube (Teleport), the tomb run is only for clvl under 24 (SL) or at most 22 and after the Summoner (SP), Fire Eye only 16 to 23, merc temporary Defiance, no hire under `((clvl-1)^2/2) x 7.5` gold, broke formula off before Act 2 in Normal (S `docs/research/priorart/sololeveling-act2-5-paths-2026-12-07.md` section 2.1, `docs/research/priorart-soloplay-gates-2026-12-08.md` A20, A21, B14, D4). Both buy 8 thawing potions at the Duriel door, which our data does not model for Act 2 (S).

### 3.3 Conflicts with our gate registers

| conflict | ours | prior art | register |
|---|---|---|---|
| quest order | Radament gates the staff; amulet not an order term; Summoner needs arcane | cube, Radament, amulet, Summoner, tombs, staff, Duriel, no cross terms | A38 ADOPT-PRIOR-ART; knob `quests.staffNeedsRadament 0` exists, no result |
| Act 2 life and level floors | three homes (admission, act2plan, legacyFloor), none measured | none gated | A04-A12 REMOVE, A35 life part REMOVE; "ride P9's Act 2 row" (S synthesis) |
| merc hire floor | clvl 12 and gold 10,000 order of magnitude (SL) vs SP formula | SP formula scales with clvl | R4/A36: adopt SP floor, ours U |
| Sorceress timing | slices from clvl 22 | SL/SP wait for Teleport at clvl 18 for the cube | not in registers: U whether our Sorceress gets Teleport before Act 2 (check `sololeveling_sorceress_leveling` build) |
| Duriel prep | no thawing-potion step | 8 thawing bought at the door | gap, not in the registers (S) |

Resist and potion gates for Act 2 Normal: neither source checks resist in Normal Act 2 (Normal has no resist penalty; Duriel's cold needs thawing at 0 cold resist, U); our `act2plan` has no resist field (V). Treat any resist gate as unmeasured.

## 4. Run plan (ranked)

Cost basis from the brief: Paladin earned to the Andariel kill about 456 vmin on the M4 (about 35 wall min, V job 2627, 1,965 s), Sorceress 1,700 to 2,500 vmin (2 to 3 hours, S earned-snapshots E3). The `level.fresh-act2` cap is 6,000 vmin (up to 600 wall min).

### 4.1 Can the chain continue from a before_andariel save?

- `pre.from_save` exists and works by corpus key (V `earnedsave.json`, `cmd/d2scenario/run.go` per earned-snapshots). The two Andariel rows load the clvl 18 saves and stop at the kill. There is no corpus set at the kill or in Act 2.
- The splits catalogue has Act 2 splits (`radament, staff, arcane, summoner, duriel`, V `internal/splits/splits.json`) but the Act 1 `andariel` split fires at the quest-state flip after the kill. Whether it fires `saved=true` is U; I found no promoted set from it.
- To continue after Andariel: copy `arena.andariel.<class>.from-earned-save` into a row without `stop_on` and `boss_killed`, with the Act 2 assertions (this is how `level.fresh-act2` differs from `level.fresh-andariel-b`, V `act2-earned-2026-12-07.md`). It is the same bot from clvl 18 and the Catacombs; 8 seeds each are registered (3600-3607, 3610-3617) for the Andariel measurement, so new Act 2 seeds need their own registration.

### 4.2 Offline first (no host load, answer before any run)

| # | check | command (U unless run) | answers |
|---|---|---|---|
| O1 | scenario validity of every Act 2 row and golden | `go run ./cmd/d2scenario validate` (per package, `-p 1`) | row shapes, labels (Earned or not) |
| O2 | questboard lint plus the DropRequires test | `go test -p 1 ./internal/questboard ./internal/env` | the nostaffx knob path is wired |
| O3 | reachability of every Act 2 area from Lut Gholein, floors vs plan | `go run ./cmd/reachcheck` (exits 1 when a floor is not reached, UNKNOWN lines do not fail) | which Act 2 floors the clvl curve meets, whether the Duriel floor 24/26 is reached before the Seven Tombs slice |
| O4 | nav tables for Acts 2 to 5, Canyon route, Summoner reachability (`internal/nav` tests on `act2hints.go`, `transition_acts_test.go`) | `go test -p 1 ./internal/nav` | the Canyon is reached through the Summoner portal and not on foot (V card 5700 lab 2026-11-23) |
| O5 | the Summoner journal word: compare record 13 bits 0x2006 vs `quest_state(summoner,done)` against questspec and the 1.14d bit table | read-only grep of `data/questspec/act2.json`, `internal/quest` | whether the drill's bit 0 or the bot's read is wrong (U per 28c line 29) |
| O6 | duplicate floors: diff `admission.json`, `act2plan.json`, `legacyFloor` | script or read | one home (register conflicts row 2) |
| O7 | the Act 2 order with the knob off, simulated | a questboard test using `DropRequires` over the real act1/act2 JSON | the board can reach `horadric_staff` before Radament; chain order printed |

Whole-repo `go test`/vet only on the worker host (AGENTS.md).

### 4.3 Live rows, ranked

Capacity first: `tools/capacity.sh --add <cores>` must not say NO; the worker host is at load 30 to 40 (V uptime 2026-12-09). Only hidden instances; nice 19; heavy worker-host runs in the 23:00 to 07:00 EST window (V private lab rules); the M4 for the long earned runs. Seeds below must be registered in a new `data/seeds/heldout.d/` file BEFORE any run (the existing 2800, 3800-3811 are already registered).

| rank | row (host) | vmin | seeds | why first |
|---|---|---|---|---|
| 1 | `drill.act2.duriel.stepexec` Paladin (worker, hidden, nice 19) | about 15 per run (115 s wall each, V sixth run) | 11 (existing) | closes the Tyrael/Jerhyn question cheaply after the tyrael fix; asserts record 14 0x0020 then the hand-in |
| 2 | `drill.act2.summoner.stepexec` Paladin then Sorceress | 90 | 11, 3 | the one chunk with no GREEN; also blocks the Canyon route to the tombs |
| 3 | `level.fresh-act2` Paladin seed 2800 (M4, 6000 vmin cap, 456 vmin to Andariel plus Act 2) | up to 6,000 | 2800 | control for P9; first EARNED Act 2 evidence; no new card, row exists |
| 4 | `level.fresh-act2-nostaffx` 3800 to 3803 (M4, 2 at a time) | up to 6,000 each | 3800-3803 | treatment, paired with row 3; the stall point decides whether Radament blocks |
| 5 | Sorceress `level.fresh-act2-sorc` / `-sorc-nostaffx` 3804-3811 | up to 6,000 each, plus 1,700 to 2,500 to Andariel | 3804-3811 | only after the Paladin reading, slow and capacity heavy |
| 6 | new row `act2.<class>.from-earned-save` (no stop, Act 2 assertions) from the two before_andariel sets | 600 + Act 2 | 3 to 4 new per class, to register | the cheaper steady-state loop once rows 3 and 4 show where it stops; a Sorceress run avoids the 1,700-2,500 vmin walk to Andariel |
| 7 | Necromancer: the CHEATED `necro.drill.act2.*` rows once (mechanics only) | 30 to 90 | existing | no earned Necromancer path exists at all |

An earned-run chain from the saves: promote an `after_andariel` snapshot (needs a split with `saved=true` at the kill, a small card like splitbandy, E1/E2 style, U) then a row `from_save: pal-earned-after-andariel-<run>`. Snapshots on the M4 are pruned after 6 hours when under 25 GB free (V earned-snapshots): copy first.

### 4.4 What a run must record

`writes after start: 0`, runner label, game minute to each milestone (Lut Gholein arrival, Radament done, cube, amulet, shaft, staff assembled, Summoner, Canyon, tomb, Duriel, Tyrael, Jerhyn, Act 3), clvl per milestone, deaths, potion counts, merc alive. Read with the grep in `docs/probes/act2-earned-2026-12-07.md`.

## 5. The five likely failure modes and the evidence that proves each

| # | failure mode | basis | evidence that proves it |
|---|---|---|---|
| 1 | Summoner stall: kill works, `touch_journal` post never observed (record 13 0x2006), no Canyon portal, tombs never reachable | V 28c line 29; fix status of TASK-1104 beyond nav is U | bot log: `step touch_journal: 2 tries used`, `parked summoner/kill_summoner`, then `roam: done` x N in the Canyon or Palace; record 13 read in `memory quest words`; fix side proven when record 13 reads the same bit the bot expects |
| 2 | Duriel: Tyrael hand-in or the Seven Tombs completion bit (record 14 0x0001) never set; hero idles in town | V sixth run (bossdone and Tyrael field path); no run after the tyrael fix | `talk_tyrael` step outcome, `npc: talk Tyrael`, record 14 reaching 0x0021, `Quest done: seven_tombs`; failure = `not in a town` or `parked quest.duriel/tyrael` |
| 3 | Radament cellar: Sewers crowd, area ban after repeated deaths, the cellar chest not found; also the Radament lock on the staff keeps the board waiting | V card 1107 ("area banned after repeated deaths" in the Sewers cube drill, cause not looked at); A38 cross term | `quest board: starting chunk radament` followed by `area banned`, death count, `parked radament`; for the cross term: `locked until` on `horadric_staff` in the nostaffx pair vs control |
| 4 | Tombs: not Duriel's tomb but the true tomb search (seven tomb exits 66 to 72; orifice only in one), tomb crowds and boss floors; and the tomb entry after the Summoner on a hero below floor 24/26 | V drill (tomb 66 found by `findTrueTomb`); floors U | `findTrueTomb` log, `object class 152 not found` count per try, deaths in areas 66 to 72, life below the 220/150 gate |
| 5 | Staff and amulet hand-in or assembly: transmute with the right items, Cain talk, placement into the orifice | V assemble GREEN 3/3, place WORKS after placefix3 (CHEATED start); EARNED path untested; `place` replies empty in the lab d2d so success reads only from record 10 | `transmute outcome=done`, record 10 0x0800 then 0x0c78 after Cain, then 0x2c09 after placement; failure = `post [lacks_item(hst)] not observed` |

Others to watch (U): the Act 1 to Act 2 hop on an earned hero (act-gate `allowedActs` reads the town waypoint, V card 1539), merc hire from Greiz with `merc` rows never run in Act 2, potions only Minor before Lut Gholein (S palact2 doc).

## 6. Questions answerable offline first (summary)

O3 (reachcheck), O2, O5, O6, O7, and a reading of `act2plan` vs `admission.json` floors. None needs a host beyond the small box with per-package `go test -p 1`.

## 7. Open questions for the coordinator

1. The brief says after-Andariel snapshots exist; I found only `before_andariel` sets in the corpus. Is there an `after_andariel` set elsewhere (U)?
2. Was the Duriel drill rerun after the tyrael fix (V: not in docs)? Was the Summoner journal bit resolved?
3. Is any run of `level.fresh-act2` (seed 2800) read? No result file is in the repo.
4. Card for an `after_andariel` split plus promote and an Act 2 `from_save` row: proposed in section 4.3 row 6.

## NEXT: the first 3 cards to launch

1. `act2offline`: run O1 to O7 (reachcheck, questboard drop-requires simulation, floor home diff, Summoner record-13 read). Owns: `docs/probes/act2-offline-2026-12-09.md`. Host: head box, per-package. Offline: yes.
2. `act2rerun`: rerun `drill.act2.duriel.stepexec` Paladin 11 x3 then `drill.act2.summoner.stepexec` Paladin 11 on current main. Owns: `docs/probes/act2-rerun-2026-12-09.md`. Host: worker host hidden, nice 19, in the window if capacity allows (worker host otherwise). Offline: no.
3. `act2earnedread`: read or launch `level.fresh-act2` seed 2800 and the nostaffx pair 3800 and 3801 on the M4. Owns: `docs/probes/act2-earned-read-2026-12-09.md`. Host: M4. Offline: no.
