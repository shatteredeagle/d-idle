# SoloLeveling against our bot, row by row: Druid, Act 1 to Andariel (2026-12-21)

> status: audit, docs only (card slrow-druid, TASK-75284; owner order 2026-12-21: every class gets one). No code, no game, nothing run, nothing pushed or posted. Written from file reads of the SoloLeveling clone (commit `e938a70`), the stock kolbot core and our tree at origin/main `86e5ee68e1`. Nothing here is verified live. Softcore values throughout (SoloLeveling reads `me.playertype` pairs; the second value is softcore). GPL: ideas and numbers only, no code is copied.

## Legend and sources

- **V** = I read that file and line this session (SoloLeveling files as `SoloLeveling/<path>` and `config/<path>` relative to its libs dir; stock core as `kolbot/core/<path>`; ours as repo paths). **S** = taken from an existing doc of ours or computed by me from V inputs (method named). **U** = unverified or from memory.
- Verdict column: **same**, **different**, **not modelled** (one side has no such thing). "SL" = SoloLeveling, "ours" = d2lod-bot.
- Druid specifics in SL: the pre-respec phase is the **Start** build (`SoloLeveling/BuildFiles/druid.StartBuild.js`, `config/Builds/Druid.Start.js`) up to clvl 23; the forced respec to the **Leveling** build (Tornado/Hurricane, summons) is at clvl 24 (`config/Druid.SoloLeveling.js:61`, `SoloLeveling/Functions/Globals.js:106-112`, V). Everything in Act 1 to Andariel (clvl 1 to about 25) therefore plays the Start phase: Firestorm, Molten Boulder, Fissure (skills 225, 229, 234 in SL; Fissure is `Eruption` in our skill tables).
- Rows taken over from existing docs (their file:line cites kept, spot-checked today where marked V): the generic safety, potion, trip and town rows of `docs/research/priorart-sololeveling-gates-2026-12-08.md` (rows A1-A23, B1-B22, C1-C22, D1-D30), `docs/research/architecture-review-2026-12-20/E10-supply-sheet.md` (Sorceress supply sheet: potion lines, trip rule, merc, repair, stash), `docs/probes/slecon-reconcile-2026-12-18.md` (status of the ten economy rows), `docs/research/sololeveling-act1-vs-ours-2026-12-11.md` (route), `docs/research/class-audit-druid-2026-12-10.md` (Druid skills, data gaps). I re-read the SL lines behind the potion, trip, buy, script-order and Andariel rows (ToolsThread, MiscOverrides, TownOverrides, Globals, andariel.js and the others named in each row) and re-read our knobs today; where our code moved since E10 (the mana trip), I say so.
- Where the units differ: SL percentages are of `hpmax`/`mpmax` (`SoloLeveling/Tools/ToolsThread.js:689-712`, V); our drink knobs are percent of max life or mana too, but the Fighter and the Runner read different holders (see C1). SL stat targets are TOTAL hard stat values including the class base (`kolbot/core/Auto/AutoStat.js:663-666` compares `getHardStats` with the target, V); our tables list points added per level.

## How the SL Druid plays Act 1 (V, one paragraph)

Script order each game: den, bloodraven, tristram, countess, pits, andariel, cows (`SoloLeveling/Functions/Globals.js:214-262`). Den runs first at clvl 1 (`SoloLeveling/Scripts/den.js:7-32`). Blood Raven kills her, talks to Kashya (free Rogue) (`SoloLeveling/Scripts/bloodraven.js:20-43`). Tristram runs while clvl < 15 (Cain rescue plus a clear of the town on a fixed list of spots, `SoloLeveling/Scripts/tristram.js:7-93`); Countess runs while runes are needed or gold is low and clears every floor while clvl < 15 (`SoloLeveling/Scripts/countess.js:19-35`). Andariel runs as soon as the quest bit is unset, at any level (`SoloLeveling/Scripts/andariel.js:7-55`, `Globals.js:255-259`). No Druid precast in this phase (no Cyclone Armor, no summons, `Config.Wereform` false, `config/Druid.SoloLeveling.js:252-257`; `SoloLeveling/Functions/PrecastOverrides.js:103-150` only casts what the Config names). Mana potions are belt column two from clvl 6.

## A. Build: skill and stat points, level by level

### A.1 Skill points, clvl 1 to 25 (cumulative points, Act 1 only: Den counted, Radament and Izual points left out)

SL order (V, `SoloLeveling/BuildFiles/druid.StartBuild.js:15-29`): Firestorm to 4, Molten Boulder to 2, Firestorm to 8, Fissure to 8, Firestorm to 11, Fissure to 20, Firestorm to 18, each entry blocking the next until met (default `satisfy` true, `kolbot/core/Auto/AutoSkill.js:84-88`) and a point only spent while `points <= clvl - reqLevel` (`AutoSkill.js:54-62`), so a blocked point is banked. "SL sim" is my replay of those two rules with the Den point at clvl 1 (S: computed by a scratch script from V rules; req levels Firestorm 1, Molten Boulder 6, Eruption 12, prerequisites Firestorm, Molten Boulder from `data/capabilities/capabilities.json`, V). "Repo SL table" = `internal/plandata/build-sololeveling_druid_start.json` (our earlier simulation of the same file). Ours = `internal/plandata/build-druid_fire_normal30.json` (the Druid default, `internal/gear/gear.go:413`, V; Den point at clvl 5, V row 5).

| clvl | SL sim (FS / MB / ER, bank) | repo SL table | ours |
|---|---|---|---|
| 1 | 1 / 0 / 0 | 0 / 0 / 0 | 0 / 0 / 0 |
| 2-4 | 2-4 / 0 / 0 | 1-3 / 0 / 0 | 1-3 / 0 / 0 |
| 5 | 4 / 0 / 0, bank 1 | 5 / 0 / 0 | 5 / 0 / 0 |
| 6 | 4 / 1 / 0, bank 1 | 5 / 1 / 0 | 5 / 1 / 0 |
| 7 | 5 / 2 / 0 | 5 / 2 / 0 | 5 / 2 / 0 |
| 8-10 | 6-8 / 2 / 0 | 6-8 / 2 / 0 | 6-8 / 2 / 0 |
| 11 | 8 / 2 / 0, bank 1 | 9 / 2 / 0 | 9 / 2 / 0 |
| 12-18 | 8 / 2 / 1-7, bank 1 | 9 / 2 / 1-7 | 9 / 2 / 1-7 |
| 19 | 9 / 2 / 8 | 9 / 2 / 8 | 9 / 2 / 8 |
| 20 | 10 / 2 / 8 | 10 / 2 / 8 | 9 / 2 / 9 |
| 22 | 11 / 2 / 9 | 10 / 2 / 10 | 9 / 2 / 11 |
| 25 | 11 / 2 / 12 | 10 / 2 / 13 | 9 / 2 / 14 |

| # | parameter | SL (file:line) | ours (file:line) | verdict | effect on Act 1 | proposed action |
|---|---|---|---|---|---|---|
| A1 | skill order clvl 2 to 19 | order above (V `druid.StartBuild.js:15-29`; replay S) | `build-druid_fire_normal30.json` rows 2-19 (V) | same (at most one point of timing, banked point) | none; both come from the same guide order (S `docs/research/class-audit-druid-2026-12-10.md` section 2) | none |
| A2 | skill order clvl 20 to 25 | Firestorm to 11 at 20-21, then Fissure (V same lines) | Fissure only (V rows 20-25) | different by 2 points | after the Andariel window (our gate 11, SL none) | none for Act 1 |
| A3 | Den point | Den at clvl 1 gives a point at once (S: Den first script, `Globals.js:219`; point timing is the game's, U) | Den point tagged on the clvl 5 row (V row 5; floor `campaign.denMinLevelCaster` 5, `internal/env/tuning_route.go:71`) | different | SL has Firestorm 1 at clvl 1 and 4 points at clvl 4 against our 3 | see D1 (Den floor), KEEP per `slecon-reconcile` row 11 |
| A4 | hold rule for blocked points | `AutoSkill.js:84-88` banks the point | our table assigns each point to the first eligible entry (S, schema text of the repo SL table) | different, tiny | none (A.1 shows at most 1 point) | none |
| A5 | Molten Boulder points | 2 points, used as the main attack clvl 6-12 (B1) | 2 points (rows 6 and 7), a prerequisite and a fallback only (B1) | same points, different use | the 2 points do little in ours (skill proof: 0 casts, S class-audit section 3) | see B1 |
| A6 | forced respec | clvl 24, equality test, Den must be done (V `config/Druid.SoloLeveling.js:61`, `Globals.js:106-112`, `MiscOverrides.js:309`) | respec driver dark (`respec.driver` 0, `[dark-launch]`, S `slecon-reconcile` row 10); `respec.enabled` false in the repo SL table (V json) | not modelled | none before clvl 24; matters in Act 2 (SL moves to Tornado, summons) | park until Act 2 work resumes (freeze) |
| A7 | quest points | Radament and Izual points arrive in later acts (S) | tags on rows 15 and 21 (V) | same idea | none in Act 1 | none |
| A8 | prerequisite handling | next unmet prerequisite is bought first, one point (V `AutoSkill.js:95-109`) | planner buys the prerequisite first (S, repo SL table schema) | same | none | none |

### A.2 Stat points (hard stat totals after clvl N; base Druid 15 / 20 / 25 / 20 for Str / Dex / Vit / Ene, V `internal/reach/charstats.json`)

SL targets, in order (V `druid.StartBuild.js:12-15`): vitality 70, strength 35, energy 85, then all into vitality; 5 points a level from clvl 2 (our `statPerLevel` 5, V charstats). Life and mana below: life = 55 + 1.5 per level over 1 + 2 per vitality over 25; mana = 20 + 2 per level over 1 + 2 per energy over 20 (S, computed from the V `charstats.json` row: startLife 55, lifePerLevel 6 quarter points, lifePerVit 8, startMana 20, manaPerLevel 8, manaPerEnergy 8; no item, no aura).

| clvl | SL Str/Dex/Vit/Ene | SL life, mana | ours Str/Dex/Vit/Ene | ours life, mana |
|---|---|---|---|---|
| 5 | 15/20/45/20 | 101, 28 | 15/20/45/20 | 101, 28 |
| 10 | 15/20/70/20 | 158, 38 | 15/20/70/20 | 158, 38 |
| 12 | 25/20/70/20 | 161, 42 | 20/20/75/20 | 171, 42 |
| 14 | 35/20/70/20 | 164, 46 | 25/20/80/20 | 184, 46 |
| 16 | 35/20/70/30 | 167, 70 | 25/20/90/20 | 207, 50 |
| 18 | 35/20/70/40 | 170, 94 | 25/20/100/20 | 230, 54 |
| 20 | 35/20/70/50 | 173, 118 | 25/20/110/20 | 253, 58 |
| 25 | 35/20/70/75 | 181, 178 | 45/20/115/20 | 271, 68 |

| # | parameter | SL | ours | verdict | effect on Act 1 | proposed action |
|---|---|---|---|---|---|---|
| A9 | stat order clvl 2 to 10 | all vitality (V `druid.StartBuild.js:12`) | all vitality (V rows 2-11) | same | none | none |
| A10 | strength | to 35 by clvl 14 (V) | 10 points at clvl 12-13, 20 more at 22-25 (V rows) | different | SL reaches Str 35 for armour and weapon requirements early; ours stays at 25 until clvl 22 (U whether a starter or found armour needs more) | with A11 |
| A11 | energy | none until 14, then every point to energy 85 (V) | zero energy points through clvl 30 (V rows; also `class-audit-druid` section 2) | different, large | at clvl 18 SL has about 94 mana against our 54 (S above); the main attack from clvl 12 is Fissure with a large mana cost (U cost; S `docs/sme/class-druid.md` 15 at skill 1) | TOP 1 |
| A12 | vitality after 10 | stops at 70 (V) | continues to 115 by clvl 25 (V) | different | ours has about 60 more life at clvl 18 (230 against 170, S computation); SL trades that for mana | TOP 1 (same card) |
| A13 | dexterity | none in Start (V; dex 35 and 73 are in the later Leveling build) | none | same | none | none |
| A14 | interaction with our life floors | n/a | farmband caster rows gate on `minLife` 126 / 140 / 170 (V `internal/plandata/farmband.json` caster bands `caster_tamoe_late`, `caster_pit1_late`, `caster_pit2_early_late`) | note | with the SL stat order, life 167 to 170 at clvl 16 to 17 (S) sits at the 170 floor of the early Pit 2 fallback; a stat change must edit those floors in the same card | in TOP 1 |

Verdict: the skills are the same; the stats are the single large build difference.

## B. Combat

| # | parameter | SL (file:line) | ours (file:line) | verdict | effect on Act 1 | proposed action |
|---|---|---|---|---|---|---|
| B1 | attack skill clvl 1 | `AttackSkill` all 0 (basic attack with the starting weapon; V `Druid.Start.js:41`) | no skill point yet on a clvl 1 hero; Firestorm from clvl 2 (V row 2); `main_attack` from_clvl 1 (V json) | different (U what the starting weapon is) | clvl 1 only; ours farms Blood Moor, SL enters the Den at clvl 1 | none |
| B2 | attack skill clvl 2 to 5 | timed and untimed slots both Firestorm (V `Druid.Start.js:60-90`) | band `Firestorm, Molten Boulder, Attack` (V `internal/combat/classdata/profiles.json:1213`, :1465; range 14 V `skills.json:63`) | same | none | none |
| B3 | attack skill clvl 6 to 12 | timed Molten Boulder (229), untimed Firestorm (V `Druid.Start.js:100-170`); the engine casts the timed skill when no skill delay is running, else the untimed (V `ClassAttackOverrides.js:1495-1552`) | band order Firestorm first, Molten Boulder second; Molten Boulder is reached only when Firestorm is unavailable (V profile bands; S class-audit: 0 casts in the skill proof) | different | SL spends its two Molten Boulder points; we do not use them. Which deals more per mana at 2 points is U | probe only, see TOP 8 |
| B4 | attack skill clvl 13 and later | timed Fissure (234), untimed Firestorm (V `Druid.Start.js:171-300`; one level after the first point, clvl 12 uses Molten Boulder) | band `Eruption, Firestorm, Molten Boulder, Attack` from clvl 12 when Eruption is owned (V `profiles.json:1213`); aim rule `cluster` radius 3, a guess (V `profiles.json` aims row, tag U) | same intent, different switch level | one level earlier in ours, no effect | none |
| B5 | low mana | `LowManaSkill [0, 0]`: basic attack when the mana cost exceeds mana (V `Druid.Start.js:42`, `ClassAttackOverrides.js:1368-1376`) | band falls through to `Attack` (V band lists end in `Attack`); economy rules `resource.economyManaPct` 40 and `idleBasicClvl` 12 exist (S E10, U for the Druid) | similar | mana is the Druid's binding resource from clvl 12; see A11 | see TOP 1, TOP 2 |
| B6 | immune fallback | `AttackSkill[5]` and `[6]` are 0, basic attack, when the chosen skill is resisted (V `Druid.Start.js:60`, `ClassAttackOverrides.js:1351-1366`) | `ImmuneWorkaround` table names the Druid fire skills "Fissure, Volcano, Fire Claws" and has no Firestorm, Molten Boulder or Eruption (V `internal/combat/rules.go:266-267`; "Fissure" matches no skill, S class-audit section 3 item 1, still true today) | different (our table is wrong) | Normal Act 1 has few fire-immune targets; the Den's Corpsefire is one (S gates A6) | TOP 9 |
| B7 | skip fire-immune monsters | `SkipImmune ["fire"]` from clvl 1 for the whole Start phase (V `Druid.Start.js:43`; the check is `kolbot/core/Attack.js:2203-2208` inside `skipCheck`) | no such skip (U: not found in `internal/combat`; the workaround table above is the nearest) | different | the bot does not walk into long fights with a fire-immune champion; ours may | in TOP 9 |
| B8 | kiting | none for the Druid (V gates C14: Dodge on for Sorceress, Assassin, Amazon only) | combat `kite` knobs on (`combat.kiteLifePct` 60, `kiteEnabled` 1, V `internal/env/tuning_combat.go:134`) but the Druid profile has no melee block, U what it does; the Andariel script kite is B12 | different | none known in the field | see B12 |
| B9 | auras and buffs, Start phase | none cast (no Cyclone Armor owned; precast only casts configured skills, V `PrecastOverrides.js:103-150`) | profile lists `buffs [["Cyclone Armor"]]`, but no Act 1 table buys it, so it never fires (V `profiles.json:1213` and the fire table rows) | same in effect | none | none |
| B10 | summons | `SummonRaven`, `SummonAnimal`, `SummonSpirit` all off in the Start phase (V `config/Druid.SoloLeveling.js:254-257`); on from the Leveling build at clvl 24 (V `Builds/Druid.Leveling.js:41-44`) | none bought in the fire table; census and caps unproven (S class-audit section 3 item 3) | same in Act 1 | none | none |
| B11 | merc use | Rogue from Blood Raven is free; Act 2 aura merc (Blessed Aim, id 108) only with gold of 10 000 in Normal (V `SoloLeveling/Functions/Mercenary.js:51-95`; `druid.StartBuild.js:12-14`); the Druid's `mercDiff` is 0, so the temporary Prayer step is not used (V `Mercenary.js:87-104`) | `mercEarlyRogue` true: a paid Rogue is allowed before Blood Raven (V `internal/d2/classtraits.json:13`, `internal/merc/policy.go:340`); `merc.replaceAtAct2` 1, `freeRogueOnly` 0 (V `internal/env/tuning_merc.go:38`); drink at 75 percent merc life in both (V `Druid.SoloLeveling.js:107`, `tuning_merc.go:38`) | same idea, different gold rule | both walk Act 1 with the Rogue | none |
| B12 | Andariel, script | walk to the Catacombs 4 waypoint, precast (nothing), move through six fixed points, `Attack.kill`; no kite, no retreat, no staged door (V `andariel.js:18-48`) | the Druid has NO Andariel row of its own, so it gets the unscoped row and the script kite (range 10, every 1.5 s, away 12; the code comment says "UNVERIFIED/WRONG BASIS", V `internal/boss/act1.go:172-173`). The Sorceress and Necromancer rows turn the kite off (`"kite": "none"`, V `internal/boss/encounters.json` rows at lines 96 and 124); the unscoped row also stages at arrival with a portal, hold rings, `pullMinPct` 80 and `pullMinPotions` 6 (V json) | different | the walk-away step costs casts for a caster that cannot outrun her (the Sorceress row's own note, V) | TOP 3 |
| B13 | Andariel, poison | goes to town for 8 antidotes only when poison resist is under `75 + stat 46` (V `andariel.js:27-32`; the doubled penalty makes it fire in practice, S gates B3) | `preAntidotes` 1, `carryAntidotes` 4, `mercAntidotes` 4, restock visit when short (V `encounters.json` unscoped row; `boss.preAntidotes` 0 default in `tuning_boss.go`, U which wins) | different, ours stricter | none | none |
| B14 | buffs and merc auras on the hero | none; Blessed Aim merc only after the Act 2 hire (B11) | `classtraits.json:14-15` merc aura table per difficulty (Defiance Normal) for the Act 2 hire (V) | not comparable in Act 1 | none | none |

## C. Supply

| # | parameter | SL (file:line) | ours (file:line) | verdict | effect on Act 1 | proposed action |
|---|---|---|---|---|---|---|
| C1 | life drink line | 75 percent (V `config/Druid.SoloLeveling.js:104`; consumed in `SoloLeveling/Tools/ToolsThread.js:689-692`, a separate thread) | 55 (`combat.drinkLifePct`, V `tuning_combat.go:134`); no Druid `drink` row (V `profiles.json`: only the two Sorceress profiles carry one); the Runner-side consumers read the knob even where a row exists (S E10 correction 1, not re-counted today) | different | ours drinks 20 points later; same gap as the Paladin (S E10) | TOP 2 |
| C2 | rejuvenation drink | 40 (V `Druid.SoloLeveling.js:105`) | 40 (V `tuning_combat.go:134`) | same | none | none |
| C3 | mana drink | 55 (V `Druid.SoloLeveling.js:106`) | 25 (`combat.drinkManaPct`, V) with `resource.manaPaysCasts` 3 skipping a drink while mana pays three casts (V `internal/env/tuning_resource.go:108`) | different | ours lets mana run lower before drinking; with a Fissure at 15 mana and a pool of 54 (A11) that is about 2 casts | TOP 2 |
| C4 | life chicken (leave game) | 10 (V `Druid.SoloLeveling.js:97`; exits the game, `ToolsThread.js:698-707`) | 25 Normal, 30 Hell (V `tuning_combat.go:134`) | different | ours leaves fights earlier, each exit costs a trip and a scroll (S E10 row "Leave game") | TOP 5 |
| C5 | town at low life | 35 percent when a tome is owned (V `Druid.SoloLeveling.js:100`, executed by `Tools/TownChicken.js`) | `combat.portalEarlyPct` 40: portal before drinking, inside a fight with a scroll (V `tuning_combat.go:134`); `resource.tripHealPct` 50, `healPortalPct` 35 (V `tuning_resource.go:105`) | different | ours portals earlier and prefers it to a drink | in TOP 5 |
| C6 | merc potion line, chicken | `UseMercHP` 75, `MercChicken` 0, `ManaChicken` 0 (V `Druid.SoloLeveling.js:98-99,107`) | `merc.potionLifePct` 75 (V `tuning_merc.go:38`); no mana chicken (S) | same | none | none |
| C7 | potion gap | 1 s life and mana, 0.3 s rejuvenation (S E10, V there `ToolsThread.js:213-240`) | `potionGapMs` 1000, `rejuvGapMs` 300 (V `tuning_combat.go:134`) | same | none | none |
| C8 | belt columns clvl 1 to 5 | `hp hp hp hp` (V `Druid.Start.js:45`) | the class plan is `hp hp mp mp` for the Druid's `manaNeed` 2 at every level under 31 (V `internal/resource/potion.go:166-167`, `classtraits.json:13`); belt bought from clvl 10 (`town.beltBuyLevel` 10, V `tuning_town.go:88`) so U where early potions sit | different | our hero carries mana columns before it has a mana skill that matters (a clvl 2-5 Firestorm costs 4, S) and fewer healing slots | with C11 in TOP 4 |
| C9 | belt columns clvl 6 to 23 | `hp hp mp mp` (V `Druid.Start.js:103`) | `hp hp mp mp` (V `potion.go:166-167`) | same | none | none |
| C10 | belt columns clvl 24+ (class file) | `hp mp mp rv` (V `Druid.SoloLeveling.js:110`; the Leveling build re-sets `hp hp mp mp` at its clvl 1 template, V `Builds/Druid.Leveling.js:45`) | `hp hp mp rv` from clvl 31 (V `potion.go:164-165`) | different after Act 1 | after the Andariel window | none |
| C11 | pack buffer clvl 1 to 5 | 4 healing, 2 mana (V `Druid.Start.js:50-51`) | none: the Druid class row has no `packBuffer` (V `classtraits.json:13-14`) | different | ours has no spare potion beyond the belt | TOP 4 |
| C12 | pack buffer clvl 6 and later | 2 healing, 6 mana (V `Druid.Start.js:108-109`) | none (same row) | different | six spare mana potions are SL's answer to the mana race of A11 | TOP 4 |
| C13 | restock rule in town | a column is refilled when 2 or more short (`MinColumn` = belt size minus 1, V `Druid.SoloLeveling.js:111-114`, `SoloLeveling/Functions/TownOverrides.js:357-420`) | `town.beltFillPct` 100 (V `tuning_town.go:87`) | same at the shop | none | none |
| C14 | potion tiers bought | whatever the vendor offers, best first (S E10; vendor stock U) | vendor price and stock model (S) | same idea | U | none |
| C15 | merc potions | merc drink at 75 only; no merc rejuvenation buy (S E10 U) | same line | same | none | none |

## D. Town and trips

| # | parameter | SL (file:line) | ours (file:line) | verdict | effect on Act 1 | proposed action |
|---|---|---|---|---|---|---|
| D1 | Den floor | Den first, at clvl 1 (V `Globals.js:219`, `den.js:7-32`) | clvl 5 for casters, Druid included (`campaign.denMinLevelCaster` 5, V `tuning_route.go:71`; `denNoKitMinLevel` 5) | different, decided KEEP | none measured (S `slecon-reconcile` row 11) | none |
| D2 | trip trigger, healing | no healing potion in the belt at all, clvl above 2, gold above 500, a tome (V `SoloLeveling/Functions/MiscOverrides.js:297-326`) | same three conditions: `town.beltTrigger` 1, `BeltTriggerMinLevel` 3, gold above 500, a tome (V `tuning_town.go:90,181-189`, `internal/town/chores.go:83-93`) | same | none | none |
| D3 | trip trigger, mana | no mana potion in the belt at all, same gate (V `MiscOverrides.js:328-343`) | no mana potion in belt and pack, same gate: `chores.go:99-108` now follows `beltTrigger` (V). E10 (12-20) says the mana trip had no purse gate; that is out of date on this tree | same | none | none (correction to E10) |
| D4 | trip cooldown and budget | none (S E10) | `resource.tripBudget` 3 per window, `town.futileMinutes` 10, `tripMaxPerHour` 0 (off), `tripMinSpend` 0 (off) (V `tuning_resource.go:104-108`, `tuning_town.go:90`) | different | ours has brakes that exist but are mostly off | none |
| D5 | chore order | heal, identify, clear pack, book, potions, tome fill, shop, keys, repair, merc revive, gamble, equip, merc, stash (S gates D1) | `town.potionsFirst` 1 with `tomeFirst` 1 (V `tuning_town.go:91`) | same order class | none | none |
| D6 | tome and scrolls | tome bought when gold allows, filled from 450 gold (S E10) | `tpTomeMinGold` 450, `tpTomeTarget` 7 (V `tuning_town.go:87`) | same except target | none | none |
| D7 | repair | on every pass in Normal (`TownOverrides.js:45`, S gates C9) | `town.repairBelowPct` 30, `tripRepairPct` 20 (V `tuning_town.go:88,86`) | different | small | none |
| D8 | revive merc | in the chores whenever dead; also from the attack loop (`ClassAttackOverrides.js:1283-1286`, V) | `merc.reviveAfterKit` 1, `reviveReserveHigh` 50 (S `slecon-reconcile` row 8) | same order | none | none |
| D9 | junk sale and low gold | `LowGold` 25 000 in Normal: pickit also takes items worth 10 gold a cell and sells them (V `Druid.SoloLeveling.js:71`, `PickitOverrides.js:103-117`) | `loot.lowGoldBelow` 25 000, `minValuePerCell` 10 (S `slecon-reconcile` row 1); poor mode below 300 gold on top | same | none | none |
| D10 | stash gold | `charlvl * 100` kept in the pack (V `Druid.SoloLeveling.js:93`) | `town.stashGoldBase` 300 plus 50 per level (V `tuning_town.go:88`) | different | at clvl 16 SL keeps 1 600, ours 1 100; a death takes the carried gold | none |
| D11 | gambling | from 2 000 000 gold (V `Druid.SoloLeveling.js:175`) | not in Act 1 (U) | not comparable | none | none |
| D12 | heal in town | `HealHP` 99, `HealMP` 99 at every visit (V `Druid.SoloLeveling.js:88-89`) | `resource.tripHealPct` 50, town heal below 70 life or 30 mana (V `tuning_town.go:85`) | different | small | none |
| D13 | vendor town | newest unlocked act's town for potions (V `TownOverrides.js:421-431`, S gates D5) | U | not compared | after Andariel | none |

## E. Kit and progression gates

| # | parameter | SL (file:line) | ours (file:line) | verdict | effect on Act 1 | proposed action |
|---|---|---|---|---|---|---|
| E1 | Den | no level, no kit (V `Globals.js:219`) | floor 5 (D1) | different, KEEP | none | none |
| E2 | Blood Raven | no level test, no kit (V `Globals.js:225-229`) | floor 6 for Sorceress, Druid, Amazon; kit potions 0, mana potions 0, scrolls 0, gold 0 (V `tuning_boss.go:97-107`); the Sorceress-only override (clvl 10, 3 mana potions) does not apply to the Druid (V the class table at `tuning_boss.go` line 54, Druid absent) | same, near | none | none |
| E3 | Tristram | Normal and clvl under 15, Cain rescue plus a fixed clear (V `Globals.js:237-241`, `tristram.js:7-93`) | a quest stop, not a farm (S `slecon-reconcile` row 6, OPEN) | different | SL levels there; ours levels in fields | TOP 7 (research card) |
| E4 | Countess | needed runes or low gold in Normal; clears every floor under clvl 15 (V `countess.js:19-35`) | optional quest chunk plus field bands (S `sololeveling-act1-vs-ours` section 3) | different | same card | TOP 7 |
| E5 | Andariel level gate | none (V `Globals.js:255-259`) | no Druid row in `actgates.json`; archetype `caster` is 18; `quests.andarielGateLevel` 11 overrides it for the board (V `internal/plandata/actgates.json`, `data/questboard/families.json` druid to caster, `tuning_quests.go:57`); the game boss floor `boss.andarielMinLevel` 11 (V `tuning_boss.go` line 9); recert rows pin the knob to 0 so the data row 18 decides there (S `slecon-reconcile` row 3) | different, OPEN | the clvl 11 to 18 stall zone is ours (S `sololeveling-act1-vs-ours` section 4) | TOP 6 |
| E6 | Andariel kit | none before the door; belt-empty trip only (V B1 of the gates doc) | potions 1, torso false (SL aligned 12-17; V `actgates.json`); door check `pullMinPotions` 6 and 4 antidotes (V `encounters.json` unscoped row) | different at the door | ours holds the fight until 6 potions are in hand | in TOP 6 |
| E7 | life gate | none | `actgates.json` has no Druid class row, so no Druid life floor there (V); the SME ready table asks for life 190 (S `class-audit-druid` section 4); the farmband fallback rows carry life floors 126 to 170 (A14) | different | none known | none |
| E8 | kit gate on roads | none; empty-belt trip only | `resource.kitGateLevel` 8, `kitMinHP` 4, `kitMinMP` 3 apply to a RECOVERING hero (V `tuning_resource.go:112`; `internal/bot/kitgate.go:43-44` gives the Druid a mana minimum because its `manaNeed` is 2); with `town.beltTrigger` on both minimums drop to 1 (V `kitgate.go:49-51,69-71`) | same in effect (one healing, one mana potion, a portal source) | a recovering Druid without one mana potion farms only Blood Moor and Cold Plains; SL has no such gate | none |
| E9 | Tools of the Trade | not run (smith commented out, S gates file list) | Sorceress, Necromancer, Druid and Amazon never do it (V `tuning_route.go:68` knob text) | same | none | none |
| E10 | difficulty and Act 2 gate | none between acts (V `Globals.js:262`) | admission floors per area (S `act2-code-vs-sololeveling`) | different | after Andariel | none here |

## F. Gear (Act 1 rows only)

| # | parameter | SL (file:line) | ours (file:line) | verdict | effect on Act 1 | proposed action |
|---|---|---|---|---|---|---|
| F1 | weapon the bot wears | leveling gear line: wand, or sword or knife of magic quality and up, non-ethereal, one-handed (`[secondarymindamage] == 0`), scored by tier (V `config/Druid.SoloLeveling.js:143`); no staff and no club on that line | caster base: staff, wand or orb preferred by the class prefs (S `class-audit-druid` item 8; `internal/gear` not re-read) | different (U what each wears in practice) | weapon damage is irrelevant to the fire spells, skill and FCR bonuses matter | none |
| F2 | tier weights | caster: FCR 5, hp regen 2, mana regen 2.2, hp 0.5, mana 0.5, FHR 3, MF 1; skills: wanted (Firestorm, Fissure) 45 each, useful (Molten Boulder) 30, tab 125, all skills 200 (V `SoloLeveling/Functions/DynamicTiers.js:83-156,255-285`; `druid.StartBuild.js:8-11`) | `internal/gear/score.go` FCR breakpoints for `dru` {4,10,19,30,46,68,99,163} (V line 48; U that these are 1.14d) | different | U | none |
| F3 | helm slot | pelts equip (V `ItemOverrides.js:85`, item type 72) | pelts "U and refused" for the merc, nothing says the hero wears them (S class-audit item 8) | different (U) | small | none |
| F4 | armour and shield | any magic or better armour, shield, belt, boots, gloves, rings, amulet, scored (V `Druid.SoloLeveling.js:145-162`) | our upgrade advisor has no Druid ladder (S class-audit item 8) | not modelled | gear arrives by drops in both | none |
| F5 | what the pickit keeps | tomes, gold at `charlvl * 3 * difficulty`, potions by difficulty (minor only in Normal), scrolls to 20, keys to 12, one perfect gem each, runes from Pul up (V `Globals.js:149-188`) | `internal/loot` rules, junk threshold aligned (S `slecon-reconcile` row 1) | same class | none | none |
| F6 | charms | small, large (magic), grand (level 50 and up) scored (V `Druid.SoloLeveling.js:165-167`) | not in Act 1 (U) | not comparable | none | none |

## G. Class-specific things one side has and the other lacks

| # | thing | SL | ours | verdict | effect on Act 1 | proposed action |
|---|---|---|---|---|---|---|
| G1 | first respec at clvl 24 | yes (A6) | no (dark) | not modelled | after Act 1 | park |
| G2 | Druid fire immune skip | yes (B7) | no | not modelled | small | TOP 9 |
| G3 | Andariel kite for the Druid | none | script kite on (B12) | ours extra | likely harmful for a caster (S, per the Sorceress row note) | TOP 3 |
| G4 | Den's Corpsefire fire immunity | leaves Den when Corpsefire cannot be hurt (V `PatherOverrides.js:49-58` via gates A6) | U what a fire-only Druid does inside the Den (the Den quest does not need the kill, U) | different | the Den floor stays at clvl 5 | none |
| G5 | staged door, portal before the pull, hold rings, antidote carry | none | yes (unscoped Andariel row) | ours extra | holds the fight until the kit is met | TOP 6 |
| G6 | shapeshift | `Config.Wereform` false; the Wolf and Bear builds are final choices (V `Druid.SoloLeveling.js:28,252`) | no form handling by design (S class-audit section 3 item 2) | same in Act 1 | none | none |
| G7 | Cyclone Armor, summons | only after the clvl 24 respec | profile lists them, no table buys them | same in Act 1 | none | none |
| G8 | merc aura for the Druid hire | Blessed Aim (108), `mercDiff` 0 (V `druid.StartBuild.js:12-14`) | Defiance in Normal (V `classtraits.json:14`); Act 2 hire only | different | after Act 1 | none |
| G9 | game length and loops | min game 400 s, max 7200 s, 1000 attack loops per target (V `Druid.SoloLeveling.js:63-64,217`) | `maxTargetSec` 45, `noProgressSec` 12 (V `tuning_combat.go`) | different | none | none |

Row count: A 8 + 6 = 14 (A.1 8, A.2 6), B 14, C 15, D 13, E 10, F 6, G 9 = 81 rows.

## TOP DEVIATIONS (ranked by likely effect on reaching and beating Andariel; the ranking itself is U)

1. **Stats: no energy, 45 more vitality (A10 to A14).** At clvl 18 the SL stat order gives about 94 mana and 170 life, ours 54 and 230 (S computation, no items). Fissure is the main attack from clvl 12 and mana is the Druid's binding resource. Card `drustats`: owns `internal/plandata/build-druid_fire_normal30.json` (and its `skillpoints_test.go` expectation, the farmband life floors if the arm lowers life); change: stat columns of rows 11 to 25 follow SL (Str to 35 by clvl 14, then every point to energy); do it first as an arm of the existing opt-in table `sololeveling_druid_start` through `levelerBuild`, no code. Metric: mana potions drunk per hour and mana-starved fight minutes at clvl 12 to 18, deaths per attempt, clvl at the cap, on an earned run (writes after start 0).
2. **Drink lines: 55 life and 25 mana against 75 and 55 (C1, C3).** No Druid `drink` row exists. Card `drudrink`: owns `internal/combat/classdata/profiles.json` (the Druid profiles at lines 1213 and 1465) plus the Runner-side read, if the owner wants the line on both sides (the Runner reads the knob, S E10 correction 1); change: `drink {lifePct 75, manaPct 55}` with source `S SoloLeveling Druid.SoloLeveling.js:104,106`. Metric: share of drinks taken at 70 to 79 percent life, potions per hour, Act 1 deaths, mana back-offs per hour.
3. **Andariel: the Druid keeps the script kite (B12).** Sorceress and Necromancer rows set `"kite": "none"`; the Druid has no row and inherits a kite whose code comment says "no rule behind it" (V `act1.go:172-173`); SL never kites a Druid. Card `drumandy`: owns `internal/boss/encounters.json`; change: add a Druid Andariel row (style caster, `kite` none, the Sorceress row's door stand and crowd line as starting values, tag U). Metric: Andariel arena or earned attempts per kill, deaths while walking away, casts per minute at the boss.
4. **Pack buffer and early belt (C8, C11, C12; E8 is the same in effect).** SL carries 4 healing and 2 mana spare at clvl 1 to 5 and 2 healing and 6 mana from clvl 6; our Druid row has none, and the early belt plan carries two mana columns from clvl 1. Card `drupack`: owns `internal/d2/classtraits.json` (the Druid row: `packBuffer` from clvl 6 hp 2 and an `mpMin`/`mpMax` of 6, same format as the Paladin row) and a test for two classes; change: data only. Metric: potions in belt plus pack at each Blood Raven and Andariel start, trips per hour for "no mana potion".
5. **Chicken at 25, portal at 40 (C4, C5).** SL drinks at 75, portals at 35 and leaves at 10. Ours exits earlier; each exit costs a scroll and a trip (S E10). Card `drucluck`: research arm only (knob values `combat.chickenPct` 10 and `portalEarlyPct` 35 in one paired earned run), owns the scenario data under `tools/provingground/scenarios/`; no default change in the card. Metric: deaths per 10 hero-hours against exits per hour.
6. **Andariel gate and door kit (E5, E6, G5).** SL has no level gate and no door kit; ours is 11 by default knob and 18 in the recert data row, with 6 potions and 4 antidotes at the door. This is the open row 3 of `slecon-reconcile` and applies to every class; the Druid has no class row, so it reads the caster archetype. Card `drugate`: owns `internal/plandata/actgates.json` and `actgates_test.go`; change: add a Druid class row mirroring the Sorceress row (`level` 1, `kitLevel` 18, potions 1) only if the owner decides `slecongate18` for casters. Metric: Andariel attempts reached by clvl 16 to 20 and kills per attempt on five earned seeds.
7. **Where levels come from (E3, E4).** SL gains levels on Tristram and Countess floors under clvl 15; ours uses field bands. Open row 6. Card `drutristram`: docs only, owns `docs/research/slecon-levelling-place-2026-12-21.md`; change: compare minutes and XP per minute of the two plans for a caster from the earned logs. Metric: XP per minute, clvl at the first Andariel attempt.
8. **Main attack at clvl 6 to 12 (B3).** SL casts Molten Boulder first, Firestorm second; ours Firestorm first, Molten Boulder never. Card `drumb`: owns `internal/combat/classdata/profiles.json` (the Druid fire band order for clvl 6 to 11, behind a two-class test); change: put Molten Boulder first from 6, as an arm. Metric: kill time per Cave and Cold Plains pack and mana per kill (needs a live read: damage per mana of Molten Boulder at 1 and 2 points is U).
9. **Fire immunity handling (B6, B7, G2).** Our workaround table names "Fissure" (no such skill), lacks Firestorm, Molten Boulder and Eruption, and has no skip. Card `drufiretable`: owns `internal/combat/rules.go` and its test; change: rename the Druid fire entry to Eruption, add Firestorm and Molten Boulder, add a Druid skip-fire option in Normal. Metric: fights abandoned against fire-immune targets per run, time lost on them.
10. **Stash gold, repair, heal (D7, D10, D12).** Small constants that differ (stash 1 100 against 1 600 at clvl 16, repair 30 against every pass, heal threshold). Card `drusmall`: owns the three knob defaults in `internal/env/tuning_town.go`; change: set them to SL's values in one paired arm. Metric: gold at the Andariel door and trips per hour.

## NOT COMPARABLE

- The clvl 24 respec and everything after it (Tornado, Hurricane, summons, Blessed Aim merc, Leveling belts): outside Act 1; our respec driver ships dark.
- Packet shopping, fast mods and engine packets (`Config.PacketShopping`, `FCR 255`, `Config.PacketCasting 1`): D2BS features; we act through the input channel.
- SL chicken exits the game, retries a failed Andariel five times and has no death handling (S gates C17, C18): our policy keeps the hero alive; a retry loop is the owner's decision, not a comparison row.
- Hardcore values (90 life, 65 rejuvenation, 75 mana, chicken 60): we play softcore here.
- Where the starting potions and a hero without a belt sit before `town.beltBuyLevel` 10 (C8): not found in either side's files I read (U).
- How the engine times a "timed" skill (Molten Boulder, Fissure delays) in `Skill.isTimed`: kolbot core not read to that depth (U), so B3's cast mix is the config's intent, not a measured rate.
- Exact life and mana with gear, auras and quest rewards: my A.2 numbers are base values only (S).
- Anything Act 2 and later (`docs/probes/act2-code-vs-sololeveling-2026-12-20.md` covers Act 2).
