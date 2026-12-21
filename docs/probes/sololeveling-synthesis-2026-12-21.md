# SoloLeveling row-by-row audits: cross-class synthesis, themes, ranked cards, owner decisions (2026-12-21)

> status: research, docs only (card slsynth, task 75289). Built from the seven audit docs of 2026-12-21 and the review record; nothing ran, no game, no Go, not verified live. Consumer: the coordinator files the ranked cards and asks the owner the listed decisions. Tags: **V** = read in the named audit doc or file in this run (the audit's own tag is kept inside the brackets when it matters); **S** = secondary (a claim of an audit or card result I did not re-check against run data); **U** = unverified or my inference. Where an audit says "lane bot" for a path, the lane here is the one `python3 -I tools/lanes/check.py --lane-of` returns today (V; ADR 0045 moved combat and economy paths to lane hero).

Audit docs (all `docs/probes/sololeveling-rowbyrow-<class>-2026-12-21.md` on their branches, not yet on main): **SORC**, **PAL**, **BARB**, **AMA**, **ASS**, **DRU**, **NEC**. Review evidence: `docs/research/architecture-review-2026-12-20/` (**E10** supply sheet, **R1** honest state, **R3** final; **C2** challenge) and card task 75253 `sorcexp` (closed UNCLEAR, owner 2026-12-21, task 75276). `SL` = SoloLeveling.

## 0. Read this first: what the history allows (V unless marked)

1. Owner rule 2026-12-08, restated 2026-12-17: follow SL unless a measured failure of our own proves a gate wrong. The only earned Andariel kills are Paladin on the SL-aligned setup (6140, 6141; decisions.md, 2026-12-17) and one Sorceress lightning arm (sorcexp B 6199, clvl 19). No earned run exists for Amazon, Assassin, Barbarian, Druid or Necromancer (V AMA, ASS, BARB, DRU, NEC headers). Every Amazon, Barbarian and Necromancer number against us is a CHEATED arena cell: direction only.
2. The caster pack buffer was built, measured and WITHDRAWN: 24 pooled seeds, deaths 8 to 15 with it on, caster rows set to none (V R3 line 236: "returns only with a new reading on the new panel"). SORC card 1 and DRU card 4 and NEC card 4 ask for it again anyway; they are all one question (decision D5).
3. Lever freeze (V R3 section 5.5, owner approved 2026-12-20): rule 3, a value SL also has goes into class or profile data, not a new knob; rule 5, one behaviour change per arm group, two fixes the same day are "bundle, not attributed"; rule 6, no default flips without a reading on the new panel. So "a data row" is the cheap path, but each behaviour row still needs its own arm group, and the speed limit is about two behaviour readings per day (R3 line 328, S).
4. sorcexp closed UNCLEAR: fire arms 4 of 4 at or under 1.0 life lost per kill but 0 Andariel attempts; lightning arms 1.65 to 5.79 with 1 kill in 5. Cell C (fire plus drink knobs) bought heal potions at 1.2 to 5.4 per vh, "so the drink row is not a cost lever" (V task 75253 result). J arms (manafull + navmerc + beltrepair) are still reading. Consequence: nothing here may claim "this fixes the Sorceress"; the supply themes below are about uniformity with SL, not a proven cause.
5. E10 correction 1 (V): a `drink` row in `profiles.json` reaches only the Fighter; ten Runner sites still read the knob (55 life, 25 mana). Commit 9c2b26a676 (`linesgold`) added a golden of every drink threshold each consumer reads (S git log; not opened), the right base for a one-consumer card.
6. Owner decision 2026-12-18 (`slecongate18`): Paladin and Sorceress Andariel level gate is NONE (written level 1, `kitLevel` 18); the Necromancer row is still 18 provisional, Barbarian 16/15 with life 260, 6 potions, 3 antidotes and two weapons (V `internal/plandata/actgates.json:14-17`); Amazon, Assassin, Druid have no class row and read the archetype row (S AMA, ASS, DRU). The board's real gate is the knob `quests.andarielGateLevel` 11 (S AMA E6).

## 1. THEMES

Order is by (classes hit x plausible effect). "Mattering for Andariel" is my reading (U) unless an audit measured it.

### T1. Andariel gate row missing or old for five classes
- Hits: Amazon, Assassin, Barbarian, Druid, Necromancer (not Paladin, Sorceress: aligned).
- SL vs ours: SL tests no level and no door kit (V DRU E5, E6; NEC c; ASS E7; BARB E6, E9). Ours: Necromancer 18 provisional, Barbarian 16/15 + life 260 + 6 potions + torso + 3 antidotes + two weapons, others archetype rows 15/14 or caster 18 (V actgates.json above; AMA 7; ASS 6; DRU 6; BARB 1; NEC 2). Rows carry no `kitLevel` outside Paladin/Sorceress.
- Why it matters: the Barbarian row can never read ready for a hero without two weapons (see T6), and any provisional 18 is a stop sign for a hero that SL would send in.
- Our evidence: the Paladin and Sorceress none-rows were earned on 6140/6141 and 6199 (V decisions.md; task 75253). The old level rows came from CHEATED arena cells (V actgates tags). No class-specific measurement says a clvl above 11 is needed.
- Risk: dying more at low level; the Paladin row kept `requiresRetreat` and retreat levels, the owner decided only the level (V actgates tag). Board knob 11 stays as the floor.
- Change size: data row (plus an `actgates_test` two-class case). One card serves five classes. Owner decision D1.

### T2. Poison at Andariel: 8 antidotes drunk against 1 to 4
- Hits: all seven (PAL 2, BARB 6, AMA 8, ASS 7, NEC 6, SORC 9, DRU via gate). SL always drinks the cure and carries 8 (V PAL B17, BARB `andariel.js:27-32`); ours `preAntidotes` 0 or 1, `carryAntidotes` 4, board gate 2 to 3.
- Evidence of ours: Paladin kill 6140 lost 413 life at the boss (S PAL); no class has a measured poison death (S SORC 9: "none recorded"). U whether poison decides any failure.
- Risk: low (gold only, gate is Andariel-door only). Data row in `internal/boss/encounters.json` per class.
- Size: data row, one card, one arm group (does not interact with supply themes).

### T3. Drink thresholds and the second consumer
- Hits: Amazon, Assassin, Barbarian, Druid, Necromancer, Paladin (no row); Sorceress Arm N has 75/65, Arm D (`fire`) none (V SORC 2).
- SL vs ours: life 75 vs 55, mana 55 (Sorceress 65) vs 25, rejuvenation 50 or 40 (V SORC, PAL 3, DRU 2, NEC 3, BARB 4, AMA 3, ASS 5); chicken 10 vs 25 and portal 35 vs 40 (V DRU 5, NEC 9, AMA 3 notes).
- Evidence: E10 correction 1 above (Fighter vs Runner split); sorcexp cell C says drinking earlier did not change heal cost on a fire arm; no kill difference shown. The chicken and portal lines are NOT proven wrong.
- Risk: more drinks means more gold per hour; in Paladin recert the plan was a zero-code arm first (`combat.drinkLifePct` 75, S PAL). Freeze rule 2: one named knob only.
- Size: first a small logic change (one consumer of the line, Runner side reads the profile row), then data rows for six profiles. Do not bundle with chicken or portal lines.

### T4. Mana supply: columns, pack buffer, trip rule, out-of-mana behaviour
- Hits: Sorceress (buffer 10 mana + 2 healing, SORC 1), Paladin (second mana column from clvl 6, PAL 4), Amazon (`mana_heavy`, AMA 2), Assassin (`mana_heavy`, ASS 2), Barbarian (`manaNeed 1`, BARB 5), Druid (pack buffer, DRU 4), Necromancer (pack buffer, NEC 4).
- SL vs ours: SL carries 6 to 10 spare mana and 2 spare healing in the pack and a `hp,hp,mp,mp` belt from clvl 2 or 6; ours: caster rows have none (V E10: belt columns equal to clvl 30 for Sorceress; difference is the buffer and the trip rule).
- Evidence of ours: the buffer was WITHDRAWN (V R3 line 236, deaths 8 to 15 of 24). The mana TRIP rule is now aligned (V task 75268 `manatripgate`, merged, not verified live): so NEC 5 and part of PAL D1 are stale. The arms that test mana fill without a pack buffer are the J arms (manafull-only G, H) still reading (S task 75253).
- Risk: highest of all themes. Same family as the withdrawn lever. `mana_heavy` also raises the kit-gate mana minimum (V AMA 2 note).
- Size: data row each, but one reading per arm group; wait for J arms. Owner decision D5.

### T5. The shipped default differs from the build that earned the kills
- Paladin: fresh default `paladin-normal30-v2`, `gearScore` 0, gate knob 11; earned kills ran `sololeveling_paladin_start`, `gearScore` 1, gate knob 0 set by the scenario row (V PAL 1, 9). Necromancer: default `necromancer_summoner_normal30`, SL Start is the other arm; the plan says Corpse Explosion from clvl 15 while the `summoner` profile has one Teeth band (S NEC audit a). Sorceress: Arm D (Fire Ball) default vs Arm N (Nova, SL) that kills (V SORC 8). Amazon: `amazon_bow_normal30` vs SL Start (AMA 5), Druid: `druid_fire_normal30` vs `sololeveling_druid_start` (DRU 1, 8).
- Evidence: the Paladin kills are the only two earned kills of a shipping-class table (V). All other cells are CHEATED or unclear.
- Risk: shipping a changed default without a reading breaks freeze rule 6; the Paladin has two earned kills on the SL setup, so one replication is the smallest honest reading (PAL 1).
- Size: Paladin default is a small logic change plus knob default (`cmd/d2bot/class.go`, `tuning_quests.go`). Others are arms. Owner decisions D3 (Necromancer) and D4 (Paladin).

### T6. Combat behaviour: attack bands, openers, kite, curses
- Plan vs profile disagree: Barbarian (6 points in Double Swing at clvl 11, never cast before clvl 18; BARB 3), Necromancer `summoner` (CE in plan, Teeth in profile; NEC a), Druid (Firestorm first vs Molten Boulder first; DRU 8), Sorceress (Static opener only on elites, SORC 3), Paladin (Holy Fire only against 3 or more hostiles, PAL 5).
- Kite: Amazon SL kites always (Dodge range 5/10, AMA 4); ours kites below 60 percent life; Sorceress and Druid: SL none, ours kites (SORC 6, DRU 3). Boss curse order and Dim Vision never cast (NEC 2, 8). Assassin: Fire Blast range 8 vs 15, trap stack (ASS 3, 4). Barbarian second weapon (BARB 2).
- Evidence: Planner-shadow `agree=false` already found on the Sorceress (V NEC a). Static and kite behaviours have no earned reading. The Sorceress kite arm and Static change spend mana the Sorceress is short of (SORC 3 note, B13).
- Size: mixed. The bands are data (profiles.json, hero lane). The ratchet test (plan attack per clvl equals a profile band) is one cross-class test card. Behaviour changes need an arm each.

### T7. Consumable and gear logistics: arrows, repair, heal, stash
- Amazon: restock arrows at 40 percent, not 20 (AMA 1; 6 of 24 CHEATED arena runs ended without a quiver, S); stash, repair, heal thresholds (DRU 10, SORC 10), tier of the potion bought (SORC 10), gear score weights (PAL 9).
- Evidence: AMA 1 is the one mechanical failure with a count; the rest are constants. Class-specific for arrows only.
- Size: data or small logic (`internal/gear/ammo.go`, `internal/town/chores.go`).

### T8. Merc policy in Act 1
- Hits: Sorceress (revive off arm), Amazon, Necromancer (`mercEarlyRogue`), Paladin (free Rogue), Druid (Blessed Aim vs Defiance).
- SL hires nothing before Act 2 (S: no Act 1 hire code found; PAL notes U). Ours claims the free Rogue (owner decision 2026-12-14, V SORC 7). Not a proven failure either way; Paladin earned kills ran with the merc policy as shipped.
- Size: paired arm only; owner decision stands. Not ranked high.

### T9. Stat order differs (energy and vitality)
- Druid: SL no energy, ours +45 vit; AMA and ASS: SL has Str/Dex or vitality stop; BARB: Strength to 61 by clvl 17 vs Vitality-first (V DRU 1, ASS 8, BARB 9, AMA 5).
- Evidence: all CHEATED or computed; no earned run. All three audits say arm first, do not change the table.
- Size: arm, no code (the SL tables are in the repo).

### T10. Missing or never-earned class rows (data, seeds, launcher)
- Assassin: no row (ASS 1); Barbarian: launcher refuses the class (BARB 8); Druid: no recert row or seeds (DRU 3); Amazon: no earned run; Necromancer: rows `-b`/`-c` registered, never run (V NEC h); recert row missing (NEC 5).
- Without these nothing above is measurable. Data only, lanes commons and lab.

## 2. RANKED CARD LIST (25 max, expected effect on "a fresh hero reaches and kills Andariel earned" per effort)

Ordering is my judgement (U). "Cross" = one data-row change serves several classes. D = needs an owner decision (section 3). Sizes: S under 100 lines, M about 200, L about 400. Lane from `lanes/lanes.tsv` check (V).

| # | Card (suggested id) | Lane | Owns | One-line change | Metric | Deps | Size | Owner? | Cross |
|---|---|---|---|---|---|---|---|---|---|
| 1 | `tpbuyfirst` (exists, TASK-75180) | hero | `internal/bot/earlyroute.go`, `internal/town`, `internal/admit` | buy the portal scroll before potions when it can be paid; same waiver for the admit guard | hero at clvl 15 to 20 with 100 gold does not stall; refusal storm count | none | M | no | all classes (V NEC b, DRU) |
| 2 | `slclassrecert`: earned Andariel rows and seeds for Assassin, Amazon, Barbarian, Druid, Necromancer | commons + lab | `tools/provingground/scenarios/levelfresh.json`, `data/seeds/heldout.d/andyrecert.json`, `tools/provingground/andyrecert.py` | clone the Paladin/Sorceress `-b-recert` row per class, register 10 seeds plus spares before any run; launcher accepts the class key | each row runs one seed to a `boss_killed` or a fail with `writes after start: 0` | none (cards 3 and 4 first for a final table) | M, may be 2 cards (commons data, lab launcher) | no | all five |
| 3 | `slgate-none`: Andariel row level 1 (none) + `kitLevel` 18 for the five classes | bot | `internal/plandata/actgates.json`, `internal/plandata/actgates_test.go` | add class rows Amazon, Assassin, Druid, change Barbarian and Necromancer rows to the Paladin/Sorceress shape (potions 1, torso false, no life floor, `provisional` removed) | `actgates` golden test on two classes; a clvl 11 hero with one potion reads ready; first-attempt clvl in card 2 runs | none | S | D1 | yes, five classes |
| 4 | `slantidote8`: 8 antidotes carried and drunk at the door | bot | `internal/boss/encounters.json` (class rows), `internal/task/gate.go` (gate count) | `preAntidotes` and `carryAntidotes` 8 for every class row, board gate antidotes raised | poison damage share at Andariel; deaths with poison state | none | S | no | yes, all seven |
| 5 | `sldrink-one`: Runner and Fighter read the same drink line | hero (+ bot for the Runner sites) | `internal/combat/fighter.go`, `internal/bot/resource.go`, `internal/combat/drinkrule.go` | make the Runner's ten sites read the profile `drink` row when the profile has one, else the knob | `linesgold` golden shows one value per consumer; drinks at 70 to 79 percent stay equal in both | none | M | no | all |
| 6 | `sldrink-rows`: SL drink rows on the class profiles | hero | `internal/combat/classdata/profiles.json` (+ its golden) | add `drink {lifePct 75, manaPct 55}` (Sorceress `fire` 75/65; rejuvenation stays 40) to Paladin, Barbarian, Amazon, Assassin, Druid, Necromancer, Sorceress `fire` profiles | potions per game hour, % fights ending under 40 percent life, deaths per game hour; arm vs same pin | 5; sorcexp cell C says heal cost does not move | S (data) | no | yes, seven profiles |
| 7 | `palsldefault`: Paladin default is `sololeveling_paladin_start`, `gearScore` 1, `AndarielGateLevel` 0 | bot (class.go, tuning_quests) + hero (gearScore) | `cmd/d2bot/class.go`, `cmd/d2bot/sorcready_test.go`, `internal/env/tuning_quests.go` | switch the fresh default after the replication arm | 5 further registered seeds, no scenario knobs, `writes after start: 0`, at least 2 of 2 earned kills | replication arm; D4 | S to M | D4 | no |
| 8 | `sorcdoor`: Sorceress door potion check 6 to the board's 1 | bot | `internal/boss/encounters.json` | set `pullMinPotions` to 1 or remove the key for the Sorceress | Andariel attempts started per arm; deaths per attempt vs Paladin control | none | S | no | other classes with a row |
| 9 | `amaquiver`: restock arrows at 40 percent and skip the trip budget for ammo | hero | `internal/gear/ammo.go`, `internal/gear/gear_test.go`, `internal/town/chores.go` | `LowAmmo` 40 percent of a full stack; the `ammo` reason bypasses the trip budget and gold floor when a stack is affordable | arena Amazon cell: runs ending without a quiver 6 of 24 to 0 (CHEATED, direction only); two-launcher test | none | M | no | Amazon |
| 10 | `slband-ratchet`: plan attack equals a profile band, every class and table | hero (test) | new `internal/combat/bandratchet_test.go` | one test iterating all `build-*.json` `main_attack` against profile bands for Barbarian, Necromancer, Druid, Amazon, Sorceress (the Sorceress `novaband_test.go` pattern) | test fails on today's `summoner`, Barbarian and Druid pairs; passes after cards 11 to 13 | none | M | no | all |
| 11 | `barbband`: Barbarian main attack consistent (Bash until a second weapon exists) | hero | `internal/combat/classdata/profiles.json`, `internal/plandata/build-barbarian_melee_normal30.json` | either profile band minLevel 18 to 6 for `[Double Swing, Bash, Attack]` (V `frenzy` profile has it) or use the SL Bash-first order | points held in a skill never cast before clvl 18: 0; two-build test | 10 helps; D2 | S | D2 | no |
| 12 | `barbduals`: Barbarian wears a second one-hand weapon in the off-hand | hero | `internal/gear/**`, `internal/leveler/**` | equip a second one-hand melee instead of a shield when one drops (SL's equip map allows both hands) | share of fight ticks where `SkillUsable("Double Swing")` is true | first read what SL wields (BARB G1) | M | no | Barbarian |
| 13 | `necroband`: Necromancer `summoner` plan and profile agree | hero | `internal/combat/classdata/profiles.json`, new test | add a Corpse Explosion band or lower `main_attack` to Teeth | planner shadow `agree` true from clvl 15 on both tables | 10 | S | no | Necromancer |
| 14 | `slpal-holyfire`: Holy Fire without the crowd rule | hero | `internal/combat/classdata/profiles.json` | drop `needsCrowd` (or lower the minimum) in the Zeal band | Andariel and Blood Raven `killtime` line; XP per minute clvl 8 to 17 | 7 first | S | no | Paladin |
| 15 | `drustartband`: Druid SL attack bands and the Andariel kite row | hero + bot | `internal/combat/classdata/profiles.json` (`fire_sl`), `internal/plandata/build-sololeveling_druid_start.json`, `internal/boss/encounters.json` | Molten Boulder primary clvl 6 to 12, Eruption from 13; Druid Andariel row `kite` none (starting values from the Sorceress row, U) | kill time per pack and mana per kill; Andariel arena attempts per kill | 10; card 2 | M | no | Druid |
| 16 | `slmanabuf-arm`: caster pack buffer and second mana column as ONE arm | commons (arm) + bot (classtraits) | `tools/provingground/scenarios/levelfresh.json`, `internal/d2/classtraits.json`, `internal/plandata/build-sololeveling_*_start.json` | one arm group: mana buffer 6 (`mpMin`/`mpMax`) plus `mana_heavy` for Sorceress Arm N, Necromancer, Druid, Amazon, Assassin; shipped default unchanged | mana potions at each Andariel attempt, out-of-mana back-offs per game hour (R1: 107 to 185), deaths per 24 seeds vs the 8 of 24 baseline of the withdrawn arm | J arms read; D5; freeze rule 5 | M | D5 | yes, five classes |
| 17 | `sorckite-static`: Sorceress kite off arm and Static opener on packs | commons arm, then hero | `tools/provingground/scenarios/levelfresh.json`, `internal/combat/classdata/profiles.json`, `staticboss.json` | arm 1 with `combat.kiteEnabled` 0; later Static opener on 3 or more with mana above 30 percent | casts per fight, deaths per hour, game minutes to clvl 16 | one change per group; 16 first | M | no | Sorceress (Druid, Amazon kite as follow-ups) |
| 18 | `sloutofmana`: swing the staff or bow when out of mana, past clvl 12 | hero | `internal/env/tuning_resource.go` or `internal/combat/classdata/earlyrules.json` | `idleBasicClvl` 28 for casters (class row), drop the "no mana potion in belt" condition | back-offs per game hour; game minutes to clvl 16 | 16 order | S | no | Sorceress, Necromancer, Druid |
| 19 | `amakite`: Amazon always-on distance | hero | `internal/combat/classdata/profiles.json`, `internal/combat/fight.go` | a `kite` block on the Amazon profile: step away inside 5 from clvl 1, 10 from clvl 7, at any life | damage per kill, Andariel kills of 8, deaths per 100 kills | card 2; arm | M | no | Amazon |
| 20 | `necro-ab`: earned A/B Necromancer SL Start vs summoner (default question) | lab | `docs/probes/` result doc, scenario rows | 8 or more seeds per arm, zero writes, same pin | Andariel kill rate, deaths per run, clvl at first attempt | 2, 13 | L (lab time) | D3 | no |
| 21 | `necro-dim-curse`: Dim Vision on every non-boss, Amplify before Iron Maiden on bosses | hero | `internal/combat/classdata/profiles.json` | add `"when": "any"` to the Dim Vision row; reorder boss curses | deaths and potions per hour clvl 7 to 18; Andariel kill time | read `docs/process/necromancer-support.md` first; 20 | S | no | Necromancer |
| 22 | `slstat-arms`: SL stat order as a paired arm per class | commons | `tools/provingground/scenarios/` | run `sololeveling_<class>_start` stats against our default, same seeds | life at clvl 12, 17, 18; deaths | card 2 | M | no | Barbarian, Druid, Amazon, Assassin |
| 23 | `slmerc-arm`: Act 1 merc with and without the free Rogue | commons | `tools/provingground/scenarios/` | one arm, no default change | gold at clvl 15, revive spend, Andariel kills | 2; owner decision 2026-12-14 stands | S | no | all |
| 24 | `assassin-range-trap`: Fire Blast range probe, trap burst | hero | `internal/combat/classdata/skills.json`, `internal/combat/trap.go` | live-probe the real cast distance before changing 8 to 15; allow a three-trap burst when mana covers it | damage per kill in Blood Moor; Andariel kill time | live check first; 2 | M | no | Assassin |
| 25 | `slsmall-town`: stash gold, repair and heal constants at SL values | hero | `internal/env/tuning_town.go` | one paired arm | gold at the Andariel door, trips per hour | last | S | no | all |

Cross-class single-change cards: 3 (gate), 4 (antidotes), 5 and 6 (drink), 10 (ratchet test), 16 (mana arm), 22 and 23 (arms).

## 3. OWNER DECISIONS

**D1. Andariel gate "none" for Amazon, Assassin, Barbarian, Druid and Necromancer?** Recommendation: yes, as for Paladin and Sorceress (keep board knob 11 and the boss floor). Evidence: SL tests no level (V five audits); the Paladin and Sorceress none-rows were earned on 6140, 6141 and 6199 (V decisions.md 2026-12-17 and task 75253), and the old level rows for the five classes come from CHEATED arena cells (V actgates tags). The Barbarian row (life 260, 6 potions, two weapons) is the only one that can hold a hero with no second weapon indefinitely.

**D2. Barbarian: Bash-first (SL order) or Double Swing-first?** Recommendation: Bash as main until a second weapon exists (SL order; the table `sololeveling_barbarian_start` is already in the repo), Double Swing when `SkillUsable` says so. Evidence: today 6 points sit in Double Swing at clvl 11 and nothing casts it before 18 because no policy equips a second weapon (V BARB 2, 3); arena kits that could not cast the main attack killed 0 of 6 and 2 of 8 (S BARB).

**D3. Necromancer default: summoner or SL Start (Teeth then Bone Spear)?** Recommendation: keep the summoner as shipped until card 20 reads (8 seeds per arm, earned); no change on audit evidence alone. Evidence: the only comparison is CHEATED arena: summoner 7 of 7, Maxroll caster table 0 of 6, SL Start 0 of 8 at clvl 18, and the SL arm ran our combat code, not theirs (V NEC 1). The owner rule says follow SL, but the measured failure of the SL table is ours, not earned; U which wins earned.

**D4. Make the Paladin shipped default the setup that earned the kills?** Recommendation: yes after one replication on at least 5 further registered seeds with no scenario knobs (PAL 1). Evidence: 6140 and 6141 both killed on `sololeveling_paladin_start` with `gearScore` 1 and gate knob 0 (V PAL; decisions.md 2026-12-17); the fresh default plays a different table (22 less vitality at clvl 12, no Holy Fire until clvl 10, V PAL A1, A2).

**D5. Caster pack buffer and second mana column again, despite the withdrawn packbuffer?** Recommendation: not as a default; allow exactly one arm group (card 16) after the J arms read, the shipped default unchanged. Evidence: withdrawn on 8 to 15 deaths of 24 pooled seeds (V R3 line 236); trip rule since aligned (V task 75268); sorcexp reads UNCLEAR and cell C says supply knobs were not the cost lever. SL carries the buffer (V SORC 1, DRU 4, NEC 4) but SL's death policy and clock differ (V SORC NOT COMPARABLE), so equal supply gives unequal verdicts.

Deferred, not asked now: Sorceress reference build (Arm D vs Arm N, A6 is asked after the J arms read, task 75276); Act 1 merc policy (owner decision 2026-12-14 stands).

## 4. CONFLICTS and stale rows (do not file these as written)

1. **Mana trip rule is already aligned.** NEC card 5 (`necro-manatrip`) and the trip clause in SORC and PAL D1 are stale: task 75268 `manatripgate` merged ("merged, not verified live"): 500 gold, clvl 3, tome, zero mana in belt and pack, old 60 gold gate and MPFirst raise deleted (V task result).
2. **E10 corrections.** E10 correction 1: a profile `drink` row reaches the Fighter only; AMA 3, ASS 5, BARB 4, DRU 2, NEC 3 propose "data only" rows. Card 6 alone changes the Fighter; the Runner sites need card 5 or half the change is inert (V E10; ASS and SORC say so themselves). E10 correction 2: the belt column layout already matches SL to clvl 30 for the Sorceress; the difference is the buffer and the trip rule, so "second mana column" for the Sorceress would be wrong (V E10).
3. **Pack buffer: SORC rank 1 vs the withdrawal.** SORC calls the buffer "the one supply row where SoloLeveling's value is large" while R3 forbids it without a new reading (V). Treat as D5, not as a first card. DRU 4, NEC 4, PAL 4 repeat it.
4. **Lanes named in the audits are stale.** Several audits assign `profiles.json`, `chores.go`, `ammo.go` and tuning files to "lane bot"; today those are lane hero (V `--lane-of` above). `classtraits.json`, `actgates.json`, `encounters.json`, `build-*.json` remain bot.
5. **Gate rows.** BARB 1 proposes level 1 without `kitLevel`; ASS 6 proposes `kitLevel` 18; DRU 6 proposes `kitLevel` 18 only if D1 passes; NEC 2 also `kitLevel`. One shape (card 3): level 1, `kitLevel` 18, potions 1 (V actgates.json paladin and sorceress rows).
6. **Assassin gate: two proposals.** ASS 6 gives a choice (own row or move `assassin` to the melee family in `data/questboard/families.json`). Take the own row; the family file is the board's one table and moving it is a design change (S).
7. **Antidote counts differ.** SORC 9: 8 and drink; PAL 2: preAntidotes 8; NEC 6: `carryAntidotes` 8 and `preAntidotes` 4 (split U); AMA 8: raise gate from 2; BARB 6: 8. Card 4 uses 8 and 8 and lets the arm settle the split (U).
8. **Drink values are per class, not one.** Sorceress mana 65 (SL file), Paladin and Druid 55, Barbarian life only, Assassin 40 rejuvenation (V each audit). Card 6 must carry per-profile values.
9. **Recert launcher.** BARB 8 says `andyrecert.sh` refuses the class; DRU 3 and NEC 5 name `andyrecert.py` and `andyrecert.json`; same job (V `andyrecert.py` is lab lane). Card 2 owns it once.
10. **Existing cards.** `tpbuyfirst` (TASK-75180) is Proposed and blocks every class (V NEC b); TASK-75253 and 75276 are closed; the SORC card 1 `slbuf-sorceress` and DRU 4 should not be filed beside card 16.
11. **Not comparable (all audits agree):** engine timing and packet casting, game-time limits, death policy (SL restarts, we count deaths), Kolbot engine behaviours (AutoSkill, `getIntoPosition`), potion vendor stock by level. No SL run exists, so "SL reaches Andariel at clvl N" is not available for any class (V all seven NOT COMPARABLE sections).

Not verified live; nothing in this doc is a gate reading.
