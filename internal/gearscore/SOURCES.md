# Where each weights.json number comes from

Decision 2026-12-22 (card sldecision): the bot emulates SoloLeveling for every class. Ideas and data facts only (GPL-3, no code copied).
Source: local read-only checkout `~/d2d-lab/priorart/Kolbot-SoloPlay`, file `libs/SoloPlay/Functions/DynamicTiers.js` (DT), `tierscore()` at DT:176-533, and `libs/SoloPlay/BuildFiles/<class>.<Name>Build.js` (BF). Cross-check: `~/d2d-lab/priorart/SoloPlay-bh/Core/DynamicTiers.js` (newer layout; differences below). Tags: V = read at that line, U = approximation or our own value.

## Per-class rule
SoloLeveling's only per-class difference is the build's `caster` flag (BF line 8-10) selecting the caster or melee build weights (DT:367), plus the Assassin override FCR 2 / IAS 4 (DT:204-205). So rows are per class and caster flag; `builds` maps each plan build id to its class and flag. Class default build = the class's Start build (what a fresh hero runs): Sorceress, Necromancer, Druid, Assassin Start = caster; Paladin, Barbarian, Amazon Start = melee. Flags (V, BF line 8, Paladin Leveling and Hammerdin line 9): sorceress all builds true; necromancer start/bone/poison/summon true; druid start/leveling/elemental/wind true; druid wolf/plaguewolf false (BF druid.WolfBuild.js and druid.PlaguewolfBuild.js line 8; our plan ids sololeveling_druid_fury and _rabies map to druid.FuryBuild.js and druid.RabiesBuild.js of the SoloLeveling checkout, line 8 caster false, V read), necromancer bonefinal true (necromancer.BoneBuild.js line 7, V read); paladin start/smiter false, hammerdin true (leveling true, no plan id); barbarian singer true, others false; assassin start/leveling/trapsin true; amazon all false. Hero.Build selects a build id; without it the class default applies (the leveler passes none, so the default row is used).

## General (DT:187-200, applied DT:281-304)
life 0.5 (HP, DT:196), mana 0.5 (DT:197), defense 0.05 (DT:191), strength 1, dexterity 1 (DT:198-199), magicFind 1 (DT:194), fhr 3 (DT:190), frw 1 (DT:189, applied DT:292; counted only when the hero CAN teleport, see Departures, V), block 2 (ICB, DT:192, stats 20+102 DT:301), beltColumn 6.2 = 1.55 per slot x 4 slots per column (DT:193, 295; assumes BeltColumns equals SL's Storage.BeltSize() rows, U), cannotBeFrozen caster 25 / melee 100 only while the hero lacks it, and (like frw) only for a hero who can teleport (DT:188, 283-288), socket 10 for non-runeword items (DT:377).

## Resist (DT:177-185, applied DT:306-364)
fire 3, lightning 3, cold 1.5, poison 1 (DT:178-181); absorb 2.7 (DT:182), dmgReduction 2 (DT:183, flat), dmgResistPct 4 = 2 x 2 (DT:360), magicReduction 3 (DT:184), magicResistPct 6 = 3 x 2 (DT:362). Headroom (cap minus the total without the replaced piece) is SL's rule (DT:332-348); our cap stays difficulty aware (`d2.ResistTable`, ours) where SL uses 175 for every difficulty (DT:336, a SL bug), U by design. Note the deep-read doc quotes 2/2 for fire/lightning; the file says 3/3.

## Build (DT:202-233, applied DT:366-404)
Caster: fcr 5 (Assassin 2), ias 0 (Assassin 4), hpRegen 2, manaRegen 2.2 (DT:204-208); damage terms are absent (casters weigh no damage, DT:379).
Melee: fcr 0.5, ias 4, minDmg 3, maxDmg 3, eleDmg 1 (halved on rings and amulets, DT:384), attackRating 0.2, crushingBlow 4, openWounds 1, deadlyStrike 1.5, dmgToUndead 0.5, dmgToDemons 0.5, lifeLeech 4, manaLeech 2, hpRegen 2, manaRegen 2 (DT:211-233, 386-401). Lines 25 (secondary damage) and sanctuary +25 are not mapped.

## Skills (DT:271-277, applied DT:406-430)
all 200, class 175, tab 125 (divided by 4 on a weapon for melee builds, DT:409-413). key 75: wanted 45 and useful 30 are both applied to every listed skill by the nested loops (DT:414-424), so one level of a wanted or useful skill is worth 75 (U: read from the loop structure). Callers pass TabSkills and KeySkills already filtered to the hero's build (not done by the leveler yet).

## Damage on weapons (U)
SoloLeveling reads item stats 21/22 (DT:389-390), which for a weapon D2BS returns including base damage (U, not checked). We score the base weapon as `Damage x AvgDamage` with `Damage = minDmg + maxDmg` (6 melee, 0 caster). A caster weapon therefore scores only its stats, so base-damage ties are not broken (SL behaviour). Our old guessed 1.5 / 1.0 are gone.

## Not mapped (kept out, U)
CTC weights (DT:235-269, 460-520), charged-item score (DT:117-174), build `usefulStats` and the Amazon replenish +50 / teleport charge +50 (DT:369-371), ignore-target-defense +50, replenish durability +15 (DT:381-382), `-1` runeword-base rule, final-gear +100000 rules (BF autoEquipTiers), secondary and charm scores. Merc row stays our own guess (U); SL's merc weights are a separate function (DT:28-115).

## SoloPlay-bh differences (U, not applied)
bh `_tierWeights` (DT:215-260) makes IAS 4 for melee and non-assassin casters 0, FCR 5/2/0.5, mana recovery 2.5 caster / 1 melee, CBF 25/100: same shape as the Kolbot file with a few changed numbers. We follow Kolbot-SoloPlay as the card names it.

## Departures from SoloLeveling (card gssrcfix; study docs/research/gearscore-derivation-2026-12-23.md section 2)
Each line: SoloLeveling side, our side, tag. V = both lines read, U = not checked. Ours: GS = `internal/gearscore/score.go`, LV = `internal/leveler/gearscore.go`, LS = `internal/leveler/score.go`.
- **FRW and cannot-be-frozen (teleport condition).** DT:283 sets `canTele = !Pather.canTeleport()`, so the name is inverted and the variable is true for a hero who CANNOT teleport. DT:285 (`!canTele && ... CannotbeFrozen`) and DT:292 (`!canTele && ... FRW * generalWeights.FRW`) therefore score both only when the hero CAN teleport (V, read literally). The earlier note here had it the other way round. Ours counts both always: FRW at GS:251 (`role.FRW*f(it.FRW)`), filled at LV:115; cannotBeFrozen filled at LV:116 (V). Whether the SoloLeveling author meant "cannot teleport" is U; we follow the literal file as the match target and our always-count rule is a departure (V).
- **Vitality, energy, per-level life and mana unmapped.** SL life = stats 3 + 7 + stat 216/2048 x charlvl, mana = 1 + 9 + 217/2048 x charlvl (DT:302-303, V). Ours reads only max life and max mana, stats 7 and 9 (LV:174, LS:50; stVit and stEne are defined at LS:49 but not in the item), so vitality, energy and per-level terms are zero (V). Bot-lane card gssrcfixbot fixes the adapter.
- **Key skills.** SL scores the two hand-written lists `wantedSkills` and `usefulSkills` of the build file at 45 + 30 per level (DT:414-424, V). Ours counts every skill the active table buys points in (LV:91-98, `gb.keys`; weight GS:275, V). A skill bought but in neither list (Hammerdin Vigor) is scored by us and not by SL; a listed skill with no points is scored by SL and not by us (V).
- **Unlisted build table.** SL always has a build file (`buildInfo`, DT:279). Ours scores a table the weights do not list as the class default row without an error (LV:75-86, V). gssrcfixbot makes it error.
- **Resist cap.** SL headroom uses `maxRes = !me.classic ? 175 : 125` for every difficulty (DT:336, V). Ours is difficulty aware: `d2.ResistTable.BaseCap + MaxResBonus - ResistPenalty` (GS:284, V). Deliberate (U that it is better; not yet shown by an earned run).
- **Merc row.** SL has a separate merc function with its own weights (DT:28-115, V). Our `merc` role is our own numbers (weights.json "merc" row, loaded GS:129, V).
- **Belt column.** SL: `Storage.BeltSize() * 4 * 1.55` per belt (DT:295, V). Ours: `role.BeltColumn * it.BeltColumns` with 6.2 per column (GS:280-281, V); equal only if our BeltColumns counts the same rows (U, not checked).
- **Weapon base damage.** SL adds stats 21 and 22 times weights 3 and 3 for melee builds only (DT:389-390, V), and whether D2BS includes base damage in those stats is U. Ours scores base damage separately as `Damage x AvgDamage` (GS:271-278, LV:170-173, V) and the bonus damage at GS:166 (U that the two agree).
- **Linear FCR.** Both use a linear weight (SL DT:204-208, ours GS:255); the per-class breakpoint table in `internal/gear/score.go` is not used by this scorer (V).
