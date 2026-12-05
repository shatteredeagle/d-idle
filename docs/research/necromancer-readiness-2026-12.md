# Necromancer readiness: what exists, what is missing, the first Andariel kill (2026-12-04)

Author: Claude (research agent necroready). Card `necroready2` (TASK-1660). Consumer: the five follow-up cards of section 6 (TASK-1710 to TASK-1714) and the existing castlen, slotwhen, immuneanswer, tables5 cards.

> status: current, docs only. Changes no Go, no data, no knob; nothing ran in the lab or the game. It sits on top of the older audits (docs/classes/necromancer-gap-2026-11-27.md, docs/probes/necro-readiness-2026-11-26.md) and does not replace them: where a fact there is still true it is cited, not copied. The older audits predate the 2026-12-04 changes (deliveryUpkeep 2 by default, the Sorceress and Paladin gates).

Tags: V = read this run (file and line, command or the URL fetched); S = from a named source I did not re-read, or derived from V facts; U = unverified or judgment; I = my arithmetic on V inputs. Target is classic LoD 1.14d; D2R-only facts are flagged. Verified: offline (code, data, the install's `.tsv` tables, public pages). No arena or lab run was made. Every lab number quoted from other docs comes from a CHEATED setup and is direction only (docs/process/variable-control.md).

## 0. Answer in ten lines

1. The Necromancer is further along than the Sorceress was on the day she was picked, but only on the offline side: plan tables, six of them, four combat profiles, class traits, a summon and curse engine with unit tests, a census driver and an Act 1 stage drill that was GREEN in the lab on a CHEATED hero (V sections 2 and 3).
2. What is missing for a first Andariel kill is mostly data and one boss row, not engine: no gear tier file (V `internal/scenario/geartier.go:104`, so the arena cannot even build a Necromancer cell), no class row in `encounters.json`, no class row in `actgates.json` (she inherits the untested `summoner` archetype 15/14), and the boss-only answer every guide uses (Iron Maiden plus a Clay Golem recast) is not expressible: the Iron Maiden row has no `when` and no key, so the driver skips it (V `internal/combat/mark.go:231`).
3. Andariel is NOT poison immune in 1.14d Normal. V from this install's `monstats.tsv`: Normal fire -50, lightning 50, cold 50, poison 80, physical and magic 0; Hell poison 66, physical 66. Teeth and Bone Spear are magic, so they take no resist from her at all. The premise "immune to poison" is a D2R or Hell-folklore claim; it matters only for a Poison Nova or Poison Dagger line (80 percent off), which we do not play first.
4. Recommended first build (section 4): the opt-in Bone line `necromancer_leveling_normal30` (Teeth then Bone Spear, Maxroll, V), NOT the current default summoner table, with one table edit (an Iron Maiden point) and a boss row. Reason: her damage to summons is cut to 50 percent in Normal (S, Arreat page via docs/sme/class-necromancer.md), her poison kills an army (S SME), and our own damage needs no corpse.
5. The default summoner table at clvl 18 owns 1 point of Teeth and 14 points of minion skills (I from the table rows); against a boss it is the weakest of the Necromancer lines (U, the arena decides).
6. First gate-level hypothesis (U, section 5): about clvl 18 with the merc, retreat on, to be swept at 14 to 22 in the arena. Not data.
7. Biggest unknowns: the summon caps (all three `max` are U guesses, V file `profiles.json`), whether a keyless curse can be cast on d2d (U), what the free Act 1 Rogue shoots (Fire vs Cold, U; she is fire -50, cold 50).
8. The engine's minion census needs the `read.minions` need in every Necromancer row; without it the army is invisible and the golem is recast every tick (V docs/probes/necro-summons-2026-12-01.md). The arena generator adds no such need (card necroneeds).
9. Proof state: every Necromancer skill is `experimental`, proof `missing` in the generated matrix (V `docs/skill-proof-matrix.md:187-222`). No earned (uncheated) Necromancer run has passed Blood Raven (V docs/probes/necromancer-act1-drill-2026-11-22.md).
10. First three cards: necrotiers (tier data), necroboss (Iron Maiden and the boss rows as data, after slotwhen), necroandy (encounter row). Then necroneeds and the arena probe.

## 1. How other bots and guides level a Normal Necromancer (sources)

| source | what it does in Normal | tag |
|---|---|---|
| Maxroll Necromancer Leveling (D2R text, same skill tables) https://maxroll.gg/d2/guides/necromancer-leveling | Teeth 2 to 5 (and Den point), Clay Golem 6, Teeth 7 to 10, Amplify Damage 11, Iron Maiden 12, Teeth 13 ("into Teeth if you hold a +skill Wand"); Bone Armor 14, Bone Wall at Radament, Corpse Explosion 17, Bone Spear 18 to 20; stats: Energy at 2 to 3, Vitality 4 to 11, Strength 12 to 13, then 22 Strength by clvl 21; potions "lots of mana"; Teeth hits one target only ("doesn't shotgun"). Act bosses in Normal: "curse them with Iron Maiden, then continuously summon a Clay Golem next to them whenever they get hit" (thorns return the damage). The page says the build reaches Andariel with Act 1 done "up to level 13" | V (fetched this run) |
| SoloPlay (Kolbot) `necromancer.StartBuild.js`, branch restructuring, https://github.com/blizzhackers/kolbot-SoloPlay | Bonemancer before the respec at clvl 26: Teeth 4, Amplify Damage, Clay Golem, Bone Armor, Weaken, Dim Vision, Teeth 7, Golem Mastery, Iron Maiden, Corpse Explosion 1, Bone Wall 3, Bone Spear 6, Decrepify, then Bone Spear to 20; stats Strength 20, Energy 45, Vitality 70, then more; wants a Might merc; belt hp hp mp mp from clvl 2, HPBuffer 6, MPBuffer 8 | V (fetched this run) |
| SoloPlay `Config/Necromancer.js` | skeletons, mages and revives are `max` only while clvl is 10 or below or on the Summon build; golem "Clay" when learned; CorpseExplosion as the explode skill | V |
| SoloPlay `NecromancerAttacks.js` | curse table with priorities and `useIf`: Amplify Damage unless the target resists magic or physical or carries Decrepify; Weaken only without Decrepify or Amplify; Iron Maiden, Terror, Confuse, Attract, Decrepify, Lower Resist (only on the Poison build); a curse is cast only when `unit.curseable` and the state is absent; Bone Prison on bosses when mana is twice the cost | V (grep of the file, not read in full) |
| Kolbot `Attacks/Necromancer.js` (older tree) | `Config.Curse[special, normal]`, skeleton/mage/revive counts, `ReviveUnstackable`, CE range from skill level | S (docs/classes/necromancer.md section 8, V there, not re-read) |
| Koolo, botty | no Necromancer files in the fork snapshot read by the earlier review | S docs/research/skill-usage-review-2026-12-04.md section 2 |
| Our SME (docs/sme/class-necromancer.md) | slow to clvl 15 as a summoner, Andariel's poison cloud kills the whole army, boss damage by summons 50 percent in Normal, 35 in Nightmare, 25 in Hell; Andariel readiness clvl 16 to 18 | S, advice, U |

Reading across: every leveling source (Maxroll, SoloPlay) is a caster line in Normal that summons only the golem against bosses and only skeletons at the very start. Our default is the opposite shape (section 4).

## 2. Layers: exists vs missing

Legend: DONE = data and code present and unit-tested; PART = present, with a named hole; MISSING = absent. "Lab" = a lab run exists but on a CHEATED hero (direction only).

| # | layer | state | evidence | tag |
|---|---|---|---|---|
| 1 | Class traits | DONE: caster, manaNeed 2, mercEarlyRogue, merc aura Normal Defiance, Nightmare Might | `internal/d2/classtraits.json:5-6` | V |
| 2 | Plan tables (6) | DONE: `necromancer_summoner_normal30` (default, `gear.DefaultBuild` at `internal/gear/gear.go:380`), `necromancer_leveling_normal30` (Maxroll, opt-in), `necromancer_summoner_endgame90` (endgame default, `internal/leveler/build.go:262`), plus `_sme`, `_ce1`, `_guide`, `necromancer_poison_nova_sme` | `internal/plandata/build-necromancer_*.json`; catalogue `build-catalog.json:537-700` | V |
| 3 | Skill ids for the build skills | DONE: Poison Dagger 73, Bone Spear 84, Poison Nova 92, Teeth 67, Raise Skeleton 70, Clay Golem 75, Amplify Damage 66 (the gap doc of 2026-11-27 called three of them U; now V) | install `skills.tsv`, read this run | V |
| 4 | Respec | PART: the leveling table carries a disabled respec at clvl 27 (Corpse Explosion 10, Bone Spear 9, Bone Prison 3), `enabled: false`; no game driver (planner only) | `build-necromancer_leveling_normal30.json` `respec`; `internal/leveler/respec.go` header (S review) | V/S |
| 5 | Combat profiles (4): default, `bonespear`, `summoner`, `poisonnova` | PART, see section 3 | `internal/combat/classdata/profiles.json:514, 632, 733, 1222` | V |
| 6 | Summon caps | PART: all three `max` (skeleton 12, mage 4, revive 8) are guesses tagged U; real caps found by evidence at run time (`capSeen`); the skills.txt column `calc1` of Raise Skeleton is `(lvl < 4) ? 0 : par2 * (lvl - 3)` with par2 50 and of Raise Skeletal Mage the same with par2 7: the formulas are in the install but are not the count and are not parsed | profiles.json `necro.summons`; install `skills.tsv` | V/U |
| 7 | Gear tiers T10 and T18 equivalents | MISSING: `data/gearTiers/` holds `paladin.json` and `sorceress.json` only; `LoadGearTierFile("Necromancer")` returns "no gear tier table for class" | `internal/scenario/geartier.go:104`; `ls data/gearTiers` | V |
| 8 | Arena rows | PART: `d2scenario bossarena plan -class Necromancer` builds cells and takes `-build`, but each cell resolves `GearTier: class + "/" + gear` and fails without the tier file; no `needs: read.minions` is added by `arenaScenario` | `cmd/d2scenario/bossarena.go:231, 266` | V |
| 9 | Boss row (encounters.json) | MISSING for the class: rows are unscoped (line 5), Paladin (24, onByDefault), Sorceress (45). A Necromancer takes the unscoped row: retreat off (knob `boss.retreat` 0, docs/knobs.md:362), the script kite on (`internal/boss/act1.go:172`: range 10, away 12), which drags the hero off its own army | `internal/boss/encounters.json`; `internal/boss/encounter.go:117-132` | V |
| 10 | Andariel level floors | PART: `boss_levels.go:26-34` gives every class 14/13 recommended and 11/10 floor (user calibration 2026-11-24); no per-class override. The quest-board gate for a Necromancer is the `summoner` archetype row 15 / 14, potions 6, torso true, never measured (`actgates.json:10`) | V |
| 11 | Quest board class gate | DONE as data: `families.json:10` maps necromancer to summoner, tag EXP | `data/questboard/families.json` | V |
| 12 | Level plan, admission, decide catalogue | DONE (caster rows copied from the Sorceress, review-only): `levelplan-normal.json`, `act2plan.json`, admission caster life floors (sewers 130, Duriel 220); decide catalogue `catalogue.json:151`, mana band 30 to 60 | tests `internal/levelplan/necro_test.go`, `internal/decide/necro_test.go`, `internal/admit` | V |
| 13 | Skill unlock schedule | DONE: automation words only, never locks (user 2026-11-30); `mustFree` list covers the table skills; Bone Spear event `quest:rescue_cain` is U | `internal/plandata/unlocks-necromancer.json` | V |
| 14 | Stat plan | DONE as table rows: leveling table to clvl 18 is Strength 20, Vitality 55, Energy 10 (I, sum of rows); summoner default Strength 20, Vitality 62, Energy 3; the hero-seed rule row gives necro 15/25/15/25 | tables; `data/heroes/rules.json:10` | V/I |
| 15 | Curses | PART, section 3.2 | | V |
| 16 | Summons and golems | DONE offline, PART live: `planSummon`, `KeepSummons`, `castSummon`, minion driver (`minionTick`) | `internal/combat/necro.go:183-330`, `minions.go:327` | V |
| 17 | Corpse Explosion | DONE offline: corpse rule, `pickExplosionCorpse`, `corpseExplode`; runs only when no summon is wanted | `necro.go:465-495` | V |
| 18 | Merc | PART: policy and traits exist (early Act 1 Rogue allowed, Act 2 aura Defiance/Prayer); no rule picks the Rogue's arrow type | `internal/merc/policy.go:45, 101` | V |
| 19 | Belt, potions, kit | DONE: caster belt `hp hp mp mp` below clvl 31, caster supply profiles with mana columns; GREEN stage rows (matrix note 70) on CHEATED heroes | docs/probes/necro-readiness-2026-11-26.md rows "kit and belt" | S |
| 20 | Scenarios | PART: 17 behaviour and step rows (`tools/provingground/scenarios/necro.json`), 8 epic rows (`necro-epic.json`), 19 Act 2 to 5 drills (`necro-acts.json`); `necro.act1-andariel` GREEN on a CHEATED clvl 26 hero with a hired merc (matrix note 70); `necro.act1-tools` RED (fork reward word) | scenario files; docs/probes/quest-drill-matrix-2026-11-23.md:103 | V/S |
| 21 | Earned run | MISSING: the one fresh uncheated Necromancer reached clvl 14 in 400 virtual minutes and never started Blood Raven (nav exit refusal, pace) | docs/probes/necromancer-act1-drill-2026-11-22.md section 2 (older; nav fix state U) | S |
| 22 | Test character record | MISSING (S per the 2026-11-26 audit; not rechecked) | | S |

## 3. Bot support in detail

### 3.1 Profiles (V, `internal/combat/classdata/profiles.json`)
- `bonespear` (line 632): attack bands Bone Spear (from clvl 18, requires the skill), then Teeth, then plain Attack; buff Bone Armor; layout F1 Teeth, F2 Bone Spear, F3 Bone Armor, F4 Amplify Damage, F5 Corpse Explosion, F6 Clay Golem. No stance block, no Raise Skeleton key, no Iron Maiden key.
- `summoner` (733): one band (Teeth, Attack); layout F1 to F8 (Teeth, Raise Skeleton, Raise Skeletal Mage, Clay Golem, Bone Armor, Amplify Damage, Corpse Explosion, Revive); `stance` behindArmy (behind 4, slack 3, bossMin 2, all U judgment); curses Amplify (any), Decrepify and Weaken (eliteOrBoss, no key in the layout).
- `poisonnova` (1222): Poison Nova from 30, insidePack stance (U).
- Missing from every Necromancer profile (I): a boss-only attack slot (that is card slotwhen, TASK-1653), a Bone Wall or Bone Prison row, Iron Golem, Skeleton Mastery is a passive and needs none.

### 3.2 Curses (V code, `necro.go`, `mark.go`)
- With `combat.deliveryUpkeep` at 2 (default since 2026-12-04, docs/knobs.md:127) the mark driver curses: `markChoose` walks the rows in order and skips a row whose `When` is empty, whose skill is not learned, has no key (and is not the right-hand skill) or costs more than half the mana (`mark.go:229-233`).
- Profile curse rows with no `when` today: Dim Vision, Terror, Confuse, Life Tap, Attract, Iron Maiden (and Decrepify and Weaken in `bonespear`/`poisonnova` have no key). They are inert (V). The old path `curseFor` also skips an unknown or empty `when` (`necro.go:375`).
- Result for a boss fight: the only curse that can fire is Amplify Damage (when `any`, key F4). Whether Amplify helps against Andariel is plausible (her physical resist is 0 and the Clay Golem and skeletons hit physical, V monstats) but the guides use Iron Maiden for the golem trick (V Maxroll); that row cannot fire. Open: whether a keyless skill can be cast by id on d2d (the review says d2d casts by id, `idCaster`, S skill-usage-review 1.1; `markChoose` still requires a key or the right-hand skill, V). U.
- Curse state ids: Amplify 9 V (smoke), Weaken 19 S; others unread. Curse durations are a cast-memory guess (`curseLifeSec` 30, U).

### 3.3 Summons, golems, corpses (V code)
- Golem first when none stands (`planSummon`), then skeletons, mages, revive by corpse; walk to a corpse only between fights; cap by evidence (`capSeen`). `armyMin` 3 gates the rest-before-pack. Corpse Explosion runs only when no summon wants the corpse and needs mana twice its cost (`necroTick`).
- The census needs the engine read on d2d (`combat.minionRead`, ledger row says `default-on`, review_by 2026-12-09, `data/darklaunch/combat.minionRead.json`). A scenario without `needs: read.minions` gets a blind census (V docs/probes/necro-summons-2026-12-01.md, 186 golem casts).
- Bosses: corpse of a boss is never raised (U in profile source text); Andariel dead means no Revive, fine.

### 3.4 Offline tests that cover it (V names, `internal/combat/necro_test.go`, `necro_data_test.go`, `necro_corpse_test.go`, `mark_test.go`, `minions_test.go`)
TestSummonUpkeep, TestSummonCapByEvidence, TestCurseTargetAndChoice, TestCurseOncePerPackByState, TestCurseGivesUpWhenNothingRegisters, TestBuffDueByState, TestArmyStands, TestCorpsesHardening, TestReviveTakesStrongestCorpse, TestPickExplosionCorpse, TestCorpseExplosionTick, TestNecroRulesAreData, TestNecroNumbersCarryASource, TestNonNecromancerNeverReadsNecroData, TestPoisonNovaProfileCurses, plus scenario and level-plan Necromancer tests. None of them proves a cast reaches the game.

### 3.5 Proof state (V `docs/skill-proof-matrix.md:60-68, 187-222`)
Every Necromancer skill row (Teeth, Bone Spear, Bone Armor, Corpse Explosion, Raise Skeleton, Raise Skeletal Mage, Revive) reads `experimental`, proof `missing`; `Attack` has a proof from a Paladin loadout row. Clay Golem and Amplify Damage do not appear as rows in the generated matrix at all (the profile's necro block is not listed as a role there, U why). The Sorceress and Paladin are the only classes with proven skills.

## 4. Andariel for a Necromancer: facts, build recommendation

### 4.1 Facts
- V install `monstats.tsv` (this run, columns without a suffix are Normal): Andariel level 12, run speed 8, ResFi -50, ResLi 50, ResCo 50, ResPo 80, ResDm and ResMa empty (0); Nightmare ResPo 50; Hell ResDm 66, ResLi/ResCo 66, ResPo 66, fire -50. So: poison is resisted, not immune, in all three; her fire is NEGATIVE; physical and magic are open in Normal. The Sorceress plan read the same row (docs/research/sorceress-andariel-damage-plan-2026-12-04.md:9, V there).
- Her life in Normal is about 1025 with the monster-level scaling (V in that doc, not re-derived); melee 6 to 19 per hit on a Sorceress (V there), her poison bolt is the real damage (about 100 to 200 per bolt over 32 s at zero poison resist, EXP there); Death's Hand gloves or an Antidote cut it (S Maxroll Andariel guide, V fetched this run: "drink Antidote Potions before and during the fight", https://maxroll.gg/d2/meta/andariel-farming-guide).
- Summons deal 50 percent damage to act bosses in Normal (S Arreat difficulty page, quoted in docs/sme/class-necromancer.md; not re-fetched).
- Maxroll's Normal act boss method for a Necromancer: Iron Maiden curse, then Clay Golem recast beside the boss (V, section 1). Clay Golem returns physical damage and she has 0 physical resist in Normal (V).
- Corpse Explosion is fire and hits her for -50 resist, but it needs a corpse near her, and the door crowd supplies corpses (I; fire-immune casts of the Fallen group are no issue).

### 4.2 Damage arithmetic (I; inputs V from `skills.tsv`: Teeth HitShift 7, EMin 4/8 with steps 2 and 2/3, Bone Spear HitShift 8, EMin 16 EMax 24 with steps 8 and 8/9, synergy par8 15 percent per Bone Wall/Prison/Spear/Spirit level for Teeth and 7 percent per Teeth/Wall/Prison/Spirit level for Bone Spear; level brackets 2 to 8, 9 to 16 from docs/sme/class-necromancer.md "Shared facts", V by construction)
- Teeth lvl 14: about 15 to 20 per tooth, one tooth hits a single target, mana about 9.5 (formula (6 + 13) x 128/256; cross-check: V live 5 mana at lvl 6, docs/classes/smoke-necromancer.md finding 7, matches).
- Bone Spear lvl 1 with Teeth 14: 16 to 24 base x 1.98 synergy = 32 to 48 per cast, mana 7.0 (V live smoke: 7). Bone Spear lvl 3: about 71 per cast, mana 7.5.
- Against 1025 life: Teeth 14 alone is about 58 casts and 550 mana; Bone Spear 3 with Teeth 14 is about 15 casts and 110 mana. Assumes every cast hits and ignores her 12-frame approach and cast time. Direction only.
- So the Bone line has its window from clvl 18 to 20 (the table's Bone Spear points), and below that the golem plus Iron Maiden is the damage. The default summoner table has 1 Teeth point and no Bone Spear, so its damage is the skeletons at 50 percent.

### 4.3 Recommended default build for the first Necromancer (U decision for the owner; sources above)
Name: `necromancer_leveling_normal30` with profile `bonespear` (both exist), plus these data edits (card necroboss):
1. One Iron Maiden point at clvl 12 (Maxroll), taken from a Teeth point; Iron Maiden `when: eliteOrBoss` with a key (or a by-id path).
2. Clay Golem recast beside a boss as a profile row.
3. Keep Teeth to 14 by clvl 18, Bone Spear 1 to 3 at clvl 18 to 20, Corpse Explosion 1, Bone Armor 14, Amplify Damage 11 (all rows already in the table).
4. Keep the stat plan (Vitality first, Energy 10 early, Strength at 12/13 and 17 to 21, V Maxroll order); the SoloPlay Start build buys far more Energy (45, S/V) because it lives on mana; ours buys potions (classtraits manaNeed 2); which is right is U.
Why not the summoner default for the first kill: (a) boss damage cut 50 percent (S), (b) her poison kills the army (S SME), (c) the table's own tags call its order "U, own order for a bot" (V `build-necromancer_summoner_normal30.json` tags), (d) every external leveling source runs a caster line in Normal (section 1). The summoner stays the endgame default (V `build.go:262`) and a Nightmare topic; the respec between them is a separate, unbuilt driver (card path: docs/design/respec-2026-11-30.md, S).
Which table becomes the class default is the owner's call and the existing card tables5 (TASK-1659): this research recommends it, it changes no default.

## 5. First Andariel gate-level hypothesis (U; the arena measures it; no data written)
- Today a Necromancer inherits 15/14 (summoner archetype, V `actgates.json:10`), which nobody measured, and the global recommendation 14/13 (V `boss_levels.go`).
- Evidence of neighbours: the Sorceress with Fire Ball needed 18 for clean kills (V `actgates.json` tags, CHEATED arena), the Paladin 15 with the retreat on and 21 off (V same tag). The Necromancer on the Bone line is a caster with a golem tank and a merc, a wand and no armour tier yet.
- Hypothesis H1: a Teeth/Bone Spear hero with Clay Golem and Iron Maiden, Rogue merc on, retreat portal on, kills her cleanly from about clvl 18 (clvl 16 marginal), and 14 is below the margin. H2 (alternative, the summoner default table): needs at least 4 levels more than H1, U.
- Arena plan (card necroarena): sweep clvl 14, 16, 18, 20, 22, both builds, merc on, retreat arm on and off, n of at least 8 per cell, `read.minions` on. Pass rule from docs/process/variable-control.md: 8 of 10 fresh seeds for a release claim, otherwise direction only.
- Do not write 18 anywhere until the sweep is faithful.

## 6. Ranked follow-up cards

Existing known cards, in this order of use: castlen (TASK-1652), slotwhen (TASK-1653), immuneanswer (TASK-1656, research), tables5 (TASK-1659, research). New cards of this branch (all To Do, lane later, not pulled; file `backlog/tasks/task-1710` to `task-1714`):

| rank | card | owns | what it unblocks | build-flexibility note |
|---|---|---|---|---|
| 1 | necrotiers (TASK-1710) | `data/gearTiers/necromancer.json`, `docs/research/fixed-loadouts-necromancer-2026-12.md` | the arena and every `pre.gear_tier` row for the class; without it no Necromancer cell builds | per-class data file, no Go; entry gates absent or U, never copied from another class |
| 2 | necroboss (TASK-1711, after slotwhen) | `profiles.json` (necro rows only), `build-necromancer_leveling_normal30.json`, `necro_data_test.go` | Iron Maiden `when`, keys, one table point, golem recast beside a boss | rows in profile and table; two-build test (bonespear, summoner); same file as slotwhen so it runs after it |
| 3 | necroandy (TASK-1712) | `internal/boss/encounters.json`, `encclass_test.go` | stage, retreat line, `kite none` for the class (the script kite fights the stance) | row scoped by the profile class key; Sorceress and Paladin rows unchanged by test |
| 4 | necroneeds (TASK-1713) | `cmd/d2scenario/bossarena.go`, test | `needs: read.minions` on generated arena rows of a class with a minion or necro block | decided by profile block, not class name |
| 5 | necroarena (TASK-1714, probe, after 1 to 4) | `docs/probes/necromancer-arena-2026-12.md` | the first measured level; sets nothing in data | n, merc, retreat arm are parameters; controls checklist |
| 6 | castlen (TASK-1652, existing) | castgap | Necromancer cast length from tables instead of the flat 650 ms (S: Teeth and Bone Spear casts are shorter or longer than the flat gap, U numbers) | already scoped |
| 7 | tables5 (TASK-1659, existing research) | doc | decides the class default table (this doc recommends the Bone line) | existing |
| 8 | immuneanswer (TASK-1656, existing research) | doc | a second element: Corpse Explosion (fire) and Bone Spear against the immune packs of Act 2 and 3 | existing |

Not carded (small, say it in the order of use): a merc-type read for the free Rogue (Fire or Cold; hireling.tsv has "Rogue Scout, Fire - Normal" rows V, which one the quest gives is U); a necro caps research card is already done as `necrocaps` (Done) but did not parse `calc1`.

## 7. Risks

1. Minion handling in the combat loop. The census is blind without the engine read (V), curses and Corpse Explosion share one tick with summoning (`necroTick`: curse, summon, explode, so a long summon wish starves the attack), `armyMin` 3 and the `behindArmy` stance are U judgment, and the Andariel script kite and retreat code were written for heroes without an army (V `act1.go:172`). Mitigation: cards necroneeds, necroandy; the Bone line has no stance block, so it avoids the interplay for the first kill.
2. Andariel's resists: not a poison immune; the danger is her poison damage and her speed (run 8, faster than the hero walk, V), not an immunity. A Poison Nova or Dagger line would do 20 percent damage to her (I from ResPo 80) and is not recommended first. Fire is her weakness (-50, V) and the Necromancer's only fire is Corpse Explosion.
3. Mercenary. The free Rogue shoots Fire or Cold (hireling.tsv, V); the class trait `rogue` default is "Cold Arrow" (V `classtraits.json` default row), which is halved by her cold 50. Which type the quest reward gives is U. Act 2 Desert merc comes after Andariel (hire rule, V act2plan). Might is Nightmare only (S SME, hireling page).
4. Mana. Teeth lvl 14 at 9.5 mana per cast against a 10-Energy pool: the fight spends potions (I section 4.2). The caster belt has hp hp mp mp (S); the SoloPlay stat path buys 45 Energy (S/V), ours 10. Smoke measured regen about 0.5 per second (V finding 7, clvl 20 hero).
5. Gear. No tier file and no armour answer for Strength 15 base heroes (Sorceress needed a stat move for Greyform, V `sorceress.json` gaps); the necro needs a wand or a staff with +Teeth, which is a shop item (Akara, S Maxroll) the fixed tier cannot give (named or rolled affixes are not deterministic by code).
6. Proof. Everything in section 3 is offline; one CHEATED Act 1 Andariel row is GREEN; no skill has proof; the `controls:` of the probe card is empty until pulled.
7. Boss damage cut to summons (50 percent Normal, 35 Nightmare, 25 Hell, S): the summoner line gets worse each difficulty.

## 8. Open questions for the owner or later cards
1. Which table is the Necromancer default: the existing summoner or the Bone line (recommendation: Bone line, TASK-1659 decides)?
2. Does a keyless curse or golem cast on d2d by id (`idCaster`)? One lab line answers it (necroarena).
3. Real summon caps: print `calc1` and the monster's `minion` columns; `necrocaps` stopped before this.
4. Does Amplify Damage clear physical immunity (docs/sme question 2)? Not needed for Andariel.
5. The Hell facts of her resists (phys 66, poison 66) are V from this install; the 1.14d patch behaviour on the Normal row differs from D2R folklore of "immune"; flag D2R sources that say otherwise.

## Sources
V: install tables `monstats.tsv`, `skills.tsv`, `hireling.tsv` (this run, from the bot's data cache of the 1.14d MPQ extract); repo files cited with lines above; https://maxroll.gg/d2/guides/necromancer-leveling and https://maxroll.gg/d2/meta/andariel-farming-guide (fetched 2026-12-04, D2R pages, 1.14d skill tables agree for the quoted rows by the install); https://github.com/blizzhackers/kolbot-SoloPlay (branch restructuring: `BuildFiles/necromancer/necromancer.StartBuild.js`, `necromancer.js`, `Config/Necromancer.js`, `Core/ClassAttackOverrides/NecromancerAttacks.js`). S: docs/sme/class-necromancer.md, docs/classes/necromancer.md, docs/research/skill-usage-review-2026-12-04.md, docs/research/sorceress-andariel-damage-plan-2026-12-04.md, docs/probes/necro-*.md. D2R-only: Flame Rift and Bone Break (not used here); Maxroll's respec level numbers are D2R season text.
