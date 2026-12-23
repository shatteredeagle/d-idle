# Where each weights.json number comes from

Decision 2026-12-22 (card sldecision): the bot emulates SoloLeveling for every class. Ideas and data facts only (GPL-3, no code copied).
Source: local read-only checkout `~/d2d-lab/priorart/Kolbot-SoloPlay`, file `libs/SoloPlay/Functions/DynamicTiers.js` (DT), `tierscore()` at DT:176-533, and `libs/SoloPlay/BuildFiles/<class>.<Name>Build.js` (BF). Cross-check: `~/d2d-lab/priorart/SoloPlay-bh/Core/DynamicTiers.js` (newer layout; differences below). Tags: V = read at that line, U = approximation or our own value.

## Per-class rule
SoloLeveling's only per-class difference is the build's `caster` flag (BF line 8-10) selecting the caster or melee build weights (DT:367), plus the Assassin override FCR 2 / IAS 4 (DT:204-205). So rows are per class and caster flag; `builds` maps each plan build id to its class and flag. Class default build = the class's Start build (what a fresh hero runs): Sorceress, Necromancer, Druid, Assassin Start = caster; Paladin, Barbarian, Amazon Start = melee. Flags (V, BF line 8, Paladin Leveling and Hammerdin line 9): sorceress all builds true; necromancer start/bone/poison/summon true; druid start/leveling/elemental/wind true; druid wolf/plaguewolf false (BF druid.WolfBuild.js and druid.PlaguewolfBuild.js line 8; our plan ids sololeveling_druid_fury and _rabies map to druid.FuryBuild.js and druid.RabiesBuild.js of the SoloLeveling checkout, line 8 caster false, V read), necromancer bonefinal true (necromancer.BoneBuild.js line 7, V read); paladin start/smiter false, hammerdin true (leveling true, no plan id); barbarian singer true, others false; assassin start/leveling/trapsin true; amazon all false. Hero.Build selects a build id; without it the class default applies (the leveler passes none, so the default row is used).

## Our own build tables (U)
Every non-sololeveling table in internal/plandata (41 build names: the class defaults, fresh and endgame tables, the SME and opt-in variants, the earned and control scenario tables) has its own row in `builds`, mapped to the weights of its class default kind: caster for Sorceress, Necromancer, Druid and Assassin, melee for Paladin, Barbarian and Amazon (the kind of that class's sololeveling start build). They are our own builds, not SoloLeveling's; the kind is an approximation (U). The leveler errors for a table with no row (no silent class default), and `TestScenarioGearScoreBuildsListed` in internal/leveler keeps the scenario rows covered.

## General (DT:187-200, applied DT:281-304)
life 0.5 (HP, DT:196), mana 0.5 (DT:197), defense 0.05 (DT:191), strength 1, dexterity 1 (DT:198-199), magicFind 1 (DT:194), fhr 3 (DT:190), frw 1 (DT:189; SL counts it only when the hero cannot teleport, U: we always count it), block 2 (ICB, DT:192, stats 20+102 DT:301), beltColumn 6.2 = 1.55 per slot x 4 slots per column (DT:193, 295; assumes BeltColumns equals SL's Storage.BeltSize() rows, U), cannotBeFrozen caster 25 / melee 100 only while the hero lacks it (DT:188, 288), socket 10 for non-runeword items (DT:377).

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
