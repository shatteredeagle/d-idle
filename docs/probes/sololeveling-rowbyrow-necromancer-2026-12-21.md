Author: Claude (card `slrow-necromancer`)

# SoloLeveling vs ours, row by row: Necromancer, Act 1 to Andariel (2026-12-21)

> status: research, docs only, offline (no game, no Go, nothing pushed or posted). Owner order 2026-12-21: every class gets a row-by-row comparison against the prior art we agreed to follow (owner rule 2026-12-08: follow SoloLeveling unless a measured failure of our own proves a gate wrong). Scope: Act 1 to Andariel (clvl 1 to about 25), later behaviour only where one line says so. Softcore values (`me.playertype` pairs read at their softcore value). Classic 1.14d Normal. GPL: ideas and values restated in our words, no code copied. Audit written from file reads, not verified live.

## Legend and sources

Tags: **V** = I read the file and line named, or ran the named command, in this pass. **S** = taken from an earlier doc or a knob description and not re-read (the doc is named). **U** = not found, not checked, or a guess.

SoloLeveling paths are relative to its `libs/` directory: `SoloLeveling/...` (the bot), `config/...` (its class and build configs), `kolbot/core/...` (the stock Kolbot core vendored next to it). Ours are repo paths. "Different" = a different value or rule, "same" = equal, "not modelled" = we have no equivalent.

Rows I took over from earlier docs (their file:line cites kept, tagged S unless I re-read the line): the script list, town-trip rule, belt, buffer and chore rows from [priorart-sololeveling-gates-2026-12-08.md](../research/priorart-sololeveling-gates-2026-12-08.md) (rows A, B, C, D) and the shared supply rows of [E10-supply-sheet.md](../research/architecture-review-2026-12-20/E10-supply-sheet.md) (the supply code is shared by all classes; only the necromancer's own numbers were re-read here). [sololeveling-act1-vs-ours-2026-12-11.md](../research/sololeveling-act1-vs-ours-2026-12-11.md) and [slecon-reconcile-2026-12-18.md](slecon-reconcile-2026-12-18.md) I did not redo. Everything necromancer-specific (build files, `config/Necromancer.SoloLeveling.js`, `config/Builds/Necromancer.Start.js`, the Necromancer attack code, our necromancer profile, tables, gates) was read fresh.

What SoloLeveling runs in this scope (V): phase "Start" below clvl 26 (`SoloLeveling/Functions/Globals.js:103-113`, `Config.respecOne = 26` at `config/Necromancer.SoloLeveling.js:60`), so every row below clvl 26 is the Start build: skills `SoloLeveling/BuildFiles/necromancer.StartBuild.js:9-33`, per-level config `config/Builds/Necromancer.Start.js`. Its Leveling build (clvl 26 on) is out of scope except where noted.

Our necromancer in this scope: default table `necromancer_summoner_normal30` (V `internal/plandata/defaulttables_test.go:39`, `internal/plandata/build-catalog.json:799`), combat profile `summoner` (V `internal/combat/classdata/profiles.json:970`). The SoloLeveling order exists in our tree only as the opt-in `sololeveling_necromancer_start` (V `internal/plandata/build-catalog.json:1689`, `data/sololeveling-builds.json:194-201` status implemented), combat profile `bonespear` (V `profiles.json:849-969`). Both arms are compared below.

## (A) Build: skill and stat order per clvl

Level-by-level table. "SL sim" is my replay of the SoloLeveling Start list (V list, `SoloLeveling/BuildFiles/necromancer.StartBuild.js:15-32`) with one skill point per level from clvl 2, the Den point at clvl 5, the spend rule "first list entry that is eligible by required level and prerequisite, a blocked entry is skipped" (S: the Kolbot AutoSkill code is not read; this is the assumption `build-sololeveling_necromancer_start.json` already states) and no Radament or Izual points (SoloLeveling reaches them after Andariel). Stats: SL targets in order vitality 70, strength 35, energy 85, then all vitality (V `necromancer.StartBuild.js:10-14`), base 15 str / 25 dex / 15 vit / 25 energy (V `build-necromancer_leveling_normal30.json` tags), 5 points per level. "(Q)" = a quest-tagged point that our leveler spends only if the hero holds that quest point (V `internal/leveler/plan.go:135-141`), so Radament (15) and Izual (21) rows do not exist before Andariel.

| clvl | SL Start skill (sim, S) | SL Start stats (sim, S) | ours SL-start table skill (V) | ours SL-start stats (V) | ours DEFAULT summoner skill (V) | ours DEFAULT stats (V) |
|---|---|---|---|---|---|---|
| 2 | Teeth | v5 | Teeth | v5 | Raise Skeleton | v2 e3 |
| 3 | Teeth | v5 | Teeth | v5 | Skeleton Mastery | v5 |
| 4 | Teeth | v5 | Teeth | v5 | Raise Skeleton | v5 |
| 5 | Teeth, Teeth | v5 | Teeth, Teeth(Q) | v5 | Teeth, Skeleton Mastery(Q) | v5 |
| 6 | Bone Armor | v5 | Bone Armor | v5 | Clay Golem | v5 |
| 7 | Dim Vision | v5 | Dim Vision | v5 | Raise Skeleton | v5 |
| 8 | Clay Golem | v5 | Clay Golem | v5 | Skeleton Mastery | v5 |
| 9 | Teeth | v5 | Teeth | v5 | Raise Skeleton | v5 |
| 10 | Teeth | v5 | Teeth | v5 | Skeleton Mastery | v5 |
| 11 | Teeth | v5 | Teeth | v5 | Amplify Damage | v5 |
| 12 | Teeth | v5 | Teeth | v5 | Raise Skeletal Mage | s5 |
| 13 | Teeth | s5 | Teeth | s5 | Raise Skeletal Mage | s5 |
| 14 | Teeth | s5 | Teeth | s5 | Bone Armor | v5 |
| 15 | Teeth | s5 | Teeth, Golem Mastery(Q) | s5 | Corpse Explosion, Raise Skeletal Mage(Q) | v5 |
| 16 | Golem Mastery | s5 | Amplify Damage | s5 | Raise Skeletal Mage | v5 |
| 17 | Amplify Damage | e5 | Iron Maiden | e5 | Raise Skeletal Mage | s5 |
| 18 | Iron Maiden | e5 | Corpse Explosion | e5 | Raise Skeleton | s5 |
| 19 | Corpse Explosion | e5 | Bone Spear | e5 | Skeleton Mastery | s5 |
| 20 | Bone Spear | e5 | Bone Spear | e5 | Raise Skeletal Mage | s5 |
| 21 | Bone Spear | e5 | Bone Spear, Bone Spear(Q), Bone Wall(Q) | e5 | Corpse Explosion, Raise Skeleton(Q), Skeleton Mastery(Q) | s2 v3 |
| 22 | Bone Spear | e5 | Bone Spear | e5 | Skeleton Mastery | v5 |
| 23 | Bone Spear | e5 | Bone Spear | e5 | Raise Skeletal Mage | v5 |
| 24 | Bone Spear | e5 | Bone Spear | e5 | Corpse Explosion | v5 |
| 25 | Bone Spear | e5 | Bone Wall | e5 | Raise Skeleton | v5 |


| # | parameter | SoloLeveling (file:line) | ours (file:line) | verdict | likely effect on Act 1 | proposed action |
|---|---|---|---|---|---|---|
| A1 | which table runs | Start build below clvl 26, always (V `Globals.js:103-113`; `config/Necromancer.SoloLeveling.js:60`) | default is the skeleton-army summoner table (V `defaulttables_test.go:39`); the SL order is opt-in only (V `build-catalog.json:1689`: "Tested once: 0 of 8 boss kills at level 18", S, from the 2026-12-05 arena, CHEATED setup, mechanics only) | different | the largest single difference: SL has no Raise Skeleton, no Skeleton Mastery, no Skeletal Mage in Start; ours spends 21 of its 28 points through clvl 25 on them (my count of the table, V) | TOP DEVIATIONS 1 |
| A2 | Teeth points | 5 by clvl 5, 12 by clvl 15 (V list `:15,:19`; sim above) | SL-start table: same sequence (V table above); default table: exactly 1 point (V `build-necromancer_summoner_normal30.json` tags: "Teeth gets one point only") | different (default), same (opt-in) | default hero attacks with a level-1 Teeth to clvl 18; the army does the killing | with A1 |
| A3 | Corpse Explosion learned | clvl 19 in the sim (clvl 18 with the Radament point) | SL-start 18; default 15 | different, small | CE needs a corpse and Teeth; both heroes get it at 15 to 19 | none |
| A4 | Bone Spear first point | clvl 20 in the sim (the attack table switches to it at template clvl 19, V `config/Builds/Necromancer.Start.js:221-226`; whether the bot casts an unlearned skill for one level is U) | SL-start 19 (with Radament point); default: no Bone Spear point through clvl 25 (V table above; band `attack: Teeth, Attack` V `profiles.json:970ff`) | different (default) | default Necromancer has no ranged damage skill at Andariel | with A1 |
| A5 | one-point utility skills | Bone Armor 6, Dim Vision 7, Clay Golem 8, Golem Mastery, Amplify Damage, Iron Maiden (sim) | SL-start identical order (V); default: Clay Golem 6, Amplify 11, Bone Armor 14 | different (default) | Bone Armor is clvl 1 in our data (V `data/capabilities/capabilities.json` reqLevel 1); the default learns it at 14 | none; covered by A1 |
| A6 | stat order | vit to 70 (clvl 2-12), str to 35 (13-16), energy to 85 from clvl 17, then vit (sim, S) | SL-start table identical (V table above); default: 3 energy + 2 vit at 2, then vit, str 5 at 12, 13, 17-21 (V) | different (default) | default has more strength earlier (gear), no big energy block; SL-start has 85 energy only after clvl 28 so mana is the base 25 in Act 1 either way | none |
| A7 | Den skill point timing | Den runs first at clvl 1 (V `SoloLeveling/Scripts/den.js:7-32`, `Globals.js:219-224`), so the point comes by about clvl 3 to 5 | our Den floor is clvl 5 for casters (V `internal/env/tuning_route.go:72`; no-kit floor 5, `:76`) | different | the quest point and the Den XP arrive at clvl 5 or later | TOP DEVIATIONS 7 |
| A8 | respec | at exactly clvl 26 (V `config/Necromancer.SoloLeveling.js:60`, `Quest.js` equality test S) | table respec `enabled: false` (V `build-sololeveling_necromancer_start.json` respec block) | not modelled | outside Act 1 (Andariel is cleared before clvl 26 on both) | none |

## (B) Combat

| # | parameter | SoloLeveling (file:line) | ours (file:line) | verdict | likely effect on Act 1 | proposed action |
|---|---|---|---|---|---|---|
| B1 | attack skill by level | clvl 1-2 plain attack (V `config/Builds/Necromancer.Start.js:41,62`); clvl 3-18 Teeth (`:79-217`); clvl 19+ Bone Spear (`:225`) | SL-start (bonespear profile): bands Teeth, Attack; from clvl 18 Bone Spear first when learned (V `profiles.json:857-882`); default (summoner profile): Teeth, Attack only (V `profiles.json:970ff`) | same (opt-in), different (default) | see A1 | with A1 |
| B2 | low-mana fallback | `LowManaSkill [0,0]`: plain attack when the skill costs more than the mana left (V `Necromancer.Start.js:42`; `ClassAttackOverrides.js:910-917`) | the band list ends in "Attack" (V `profiles.json:857-882`); in-fight mana potion policy `resource.PotionPolicy` (S E10) | same in effect (S) | none | none |
| B3 | Teeth range | 15 (V `kolbot/core/GameData/SkillData.js:384-388`) | 20 (V `internal/combat/classdata/skills.json:145`) | different | we cast Teeth from further away; SL stands closer | TOP DEVIATIONS 10 |
| B4 | Bone Spear range | 25, 35 with `Skill.usePvpRange = true`, which the necromancer config sets (V `SkillData.js:513-517`; `config/Necromancer.SoloLeveling.js:217`) | 25 (V `skills.json:19`) | different | 10 more tiles of standoff in SL | with B3 |
| B5 | curse on bosses | `Curse[0] = [66, 87, 91]`: with only Amplify Damage known it is cast on every boss, champion and unique (V `Necromancer.Start.js:43`; `ClassAttackOverrides.js:820` second branch) | profile rule order: Iron Maiden (elite or boss), Amplify Damage (any), Weaken (elite or boss) (V `profiles.json:924-958`); the first learned affordable rule wins and any curse already on the target blocks the next (V `necro.go:375-398`, `curseUp` `:399`) | different | on Andariel SL casts Amplify Damage (more physical damage for golem and merc, Teeth is magic); ours casts Iron Maiden first once learned (clvl 17 to 18) and then nothing else. Effect of either on the kill: U | TOP DEVIATIONS 8 |
| B6 | curse on normal monsters | `Curse[1] = [71, 66]`: Dim Vision on everything except classids 312, 701, 702 (V `ClassAttackOverrides.js:826`); Amplify Damage on normals only with a merc alive and the target not physical or magic immune (V `:820` first branch) | Dim Vision, Terror, Confuse, Life Tap, Attract, Decrepify have no `when` field in the bonespear profile, and a row with `when ""` is never cast (V `profiles.json:940-957`; `internal/combat/mark.go:17,57` for the mark driver, `necro.go:375-398` `default: continue` for the other upkeep mode; which mode is the default is U, but both readers say never); Amplify Damage is "any" but a target is only chosen when a pack stands within `packRadius` or it is elite or boss (V `necro.go:345-366`) | different | SL slows every Act 1 pack with Dim Vision from clvl 7; ours never casts it. Dim Vision on a lone Fallen or Zombie: SL yes, ours no | TOP DEVIATIONS 2 |
| B7 | curse mana rule | main curses cast with no mana floor; the extra marks (Lower Resist, Terror, Poison Nova-pack set, needs the late skills) only above 30 percent mana (V `ClassAttackOverrides.js:703-713`) | curse needs twice its cost in mana (V `necro.go:393`) | different, small | none in Act 1 (curses are cheap) | none |
| B8 | Bone Armor | recast whenever state 14 is missing, checked every attack call (V `ClassAttackOverrides.js:715-717`) | recast by state; no duration, so only on loss (V `necro.go:528-545`) | same | none | none |
| B9 | Clay Golem | skill from clvl 8; `Config.Golem = "Clay"` at game start if learned (V `config/Necromancer.SoloLeveling.js:262`) and re-asserted at clvl 15 (V `Necromancer.Start.js:192`); recast whenever no golem lives (V `ClassAttackOverrides.js:719-727`) | golem first in the summon plan, recast every return (V `internal/boss/encounters.json:125` necromancer note, S for the plan order); the default table learns Clay Golem at 6 | same | none | none |
| B10 | skeletons and mages | the config says "max" (V `config/Necromancer.SoloLeveling.js:263-265`) but the Start build never learns the skills, so nothing is raised (V `necromancer.StartBuild.js:15-32`) | the default table is built on them (V table above) | different | see A1 | with A1 |
| B11 | Corpse Explosion use | after every successful cast it explodes up to two corpses near the target, Amplify Damage first when the target is not cursed; the "summoner" branch always runs because `Skeletons + SkeletonMages + Revives` is the string "maxmaxmax", never 0 (V `ClassAttackOverrides.js:625-690,929`; `config/Necromancer.SoloLeveling.js:263-265`; the quirk is my reading of JavaScript coercion, U live) | `corpseExplode` casts the learned explosion at corpses near hostiles when it costs at most half the mana, range from the skill (V `internal/combat/aimcorpse.go:244-269`); the `corpseNearPack` aim row (radius 6, minHit 2) sits only in the other profiles (V `profiles.json:1009`), not in `bonespear`; effect of the missing row U | different (S) | small before clvl 18 (no CE) | none |
| B12 | kite and dodge | `Config.Dodge = false` (V `config/Necromancer.SoloLeveling.js:255`) | bonespear profile has no stance (V `profiles.json:849-969`); the default summoner profile stands "behindArmy" 4 subtiles (V `profiles.json:1002-1008`) | same (opt-in), different (default) | none | none |
| B13 | merc in Act 1 | no merc is hired in Act 1; the free Rogue comes from Kashya after Blood Raven (V `SoloLeveling/Scripts/bloodraven.js:32`; hire code only from Act 2 `SoloLeveling/Functions/Mercenary.js:81`); a dead merc sends the hero to town (V `ClassAttackOverrides.js:698-700`) | the class trait `mercEarlyRogue`: a paid Rogue is allowed before Blood Raven (V `internal/d2/classtraits.json:6`, `internal/merc/policy.go:47,330-341`); free Rogue after Blood Raven as SL; revive rules S E10 | different | we spend early gold on a Rogue; SL does not | TOP DEVIATIONS 9 |
| B14 | Andariel script | town chores and "8 antidotes" before the door whenever poison resist is under 75 plus the max-resist bonus; with 0 poison resist in Normal this is always true (V `SoloLeveling/Scripts/andariel.js:24-32`; the always-true reading depends on `Check.Resistance`, S gates doc B2/B3); precast twice; six fixed waypoints to her room; kill; wait 2 s for minions; pick up; no portal, retreat or stage | boss encounter row for the necromancer exists but is off: no `onByDefault` and `boss.retreat` 0 (V `internal/boss/encounters.json:125`, `internal/env/tuning_boss.go:81`); carry 4 antidotes, drink 1 before the pull, 4 more for a merc (V `encounters.json:125`) | different | SL drinks antidotes unconditionally; ours has fewer and a staging design that is not running | TOP DEVIATIONS 6 |
| B15 | leave the game | `LifeChicken` 10 (softcore; the config line is `me.playertype ? 60 : 10`, V `config/Necromancer.SoloLeveling.js:96`) | `combat.chickenPct` 25 in Normal (V `internal/env/tuning_combat.go:134`); boss row chicken 12 (V `encounters.json:125`) | different | ours leaves earlier, so fewer deaths and more exits | TOP DEVIATIONS 9 |
| B16 | potion tick thread | a separate thread drinks and chickens, never the attack code (S gates doc C1, `Tools/ToolsThread.js:683-792`) | the Fighter drinks inside the fight loop, the Runner side has its own consumers (S E10 correction 1) | different design (S) | not comparable by value | NOT COMPARABLE |

## (C) Supply

All SoloLeveling necromancer values re-read in `config/Necromancer.SoloLeveling.js` (softcore) and `config/Builds/Necromancer.Start.js`. Ours from the knob defaults (`internal/env/tuning_*.go`) and `internal/d2/classtraits.json`, plus the E10 rows (S) for the shared mechanisms.

| # | parameter | SoloLeveling (file:line) | ours (file:line) | verdict | likely effect on Act 1 | proposed action |
|---|---|---|---|---|---|---|
| C1 | belt columns clvl 1 | hp, hp, hp, hp (V `Necromancer.Start.js:48`) | `hp,hp,mp,mp` for manaNeed 2 from clvl 1 (V `internal/resource/potion.go:166-167`, `classtraits.json:6`) | different at clvl 1 only | a clvl 1 hero has a one-slot belt anyway (U) | none |
| C2 | belt columns clvl 2 to 30 | hp, hp, mp, mp (V `Necromancer.Start.js:65`) | `hp,hp,mp,mp` (V `potion.go:166-167`) | same | none | none |
| C3 | belt columns clvl 31 and later | Leveling build `hp,hp,mp,mp`, class file `hp,mp,mp,rv` (V `Necromancer.Leveling.js:46`, `config/Necromancer.SoloLeveling.js:112`) | `hp,hp,mp,rv` from 31 (V `potion.go:164-165`) | different, later acts | not Act 1 | none |
| C4 | pack buffer clvl 1 | 6 healing, 6 mana (V `Necromancer.Start.js:53-54`) | the Necromancer row has no `packBuffer` (V `classtraits.json:6-7`) = 0 | different | SL carries 6 spare mana and 2 spare healing potions from clvl 2 (V `:70-71`); ours has only the belt | TOP DEVIATIONS 4 |
| C5 | pack buffer clvl 2 to 25 | 2 healing, 6 mana (V `Necromancer.Start.js:70-71`; no later change in the Start build) | 0 (as C4) | different | same | with C4 |
| C6 | rejuvenation buffer | 4 unless the charm limit is met (V `config/Necromancer.SoloLeveling.js:121`) | none | different | rejuvenations are rare drops in Act 1 (U) | none |
| C7 | drink life | below 75 percent (V `config/Necromancer.SoloLeveling.js:103`) | 55 for every consumer (V `internal/env/tuning_combat.go:134`); the only profile `drink` rows are the Sorceress ones (V `profiles.json:170,235`); the Necromancer has none | different | SL drinks 20 points earlier; with 40 to 90 life in Act 1 that is several hits | TOP DEVIATIONS 3 |
| C8 | drink rejuvenation | 40 (V `:104`) | 40 (V `tuning_combat.go:134`) | same | none | none |
| C9 | drink mana | below 55 percent (V `:105`) | 25 percent (V `tuning_combat.go:134`) plus `resource.manaPaysCasts` 3: no drink while mana still pays three casts (V `internal/env/tuning_resource.go:108`, S E10 point 5) | different | SL keeps mana high enough to cast the main spell; ours lets it run low | TOP DEVIATIONS 3 |
| C10 | merc drink | 75 (V `:106`) | 75 (V `internal/env/tuning_merc.go:38`) | same | none | none |
| C11 | chicken | 10 (V `:96`) | 25 (see B15) | different | see B15 | TOP DEVIATIONS 9 |
| C12 | town at low life | 35 percent when a tome is owned (V `:99`), by the town thread (S) | `combat.portalEarlyPct` 40: open the portal instead of drinking, with a scroll (V `tuning_combat.go:134`); heal trip below 50 (V `tuning_resource.go:105`) | different | ours leaves earlier and prefers the portal to a drink | with C7 |
| C13 | trip: no healing potion | when no healing potion is in the belt, clvl above 2, gold above 500, a tome owned (V `SoloLeveling/Functions/MiscOverrides.js:307-343`) | `beltTrigger` 1: the same rule for healing (V `internal/env/tuning_town.go:90,169`) | same | none | none |
| C14 | trip: no mana potion | same rule with the same 500 gold and the tome (V `MiscOverrides.js:335-353`) | `TripMinMPPotions` 1 and a 60 gold floor, no tome or 500 gold test (V `tuning_town.go:86`, `tuning_resource.go:105`; S E10 section 4 point 1) | different | more, cheaper trips for a mana-hungry caster; each costs a 100 gold scroll | TOP DEVIATIONS 5 |
| C15 | restock in town | a column is refilled when it is two or more short (V `config/Necromancer.SoloLeveling.js:113-116`; S gates doc D4) | belt fill 100 percent of plan (V `tuning_town.go:87`) | same at the shop | none | none |
| C16 | heal in town | `HealHP 99`, `HealMP 99` at every visit (V `config/Necromancer.SoloLeveling.js:87-88`) | free heal trip only below 50 (V `tuning_resource.go:105`) | different | small | none |
| C17 | potion type bought | best grade the vendor stocks (S gates doc D4; U for what Akara sells at clvl 8 to 20, E10 section 3) | tier by shop stock, `maxHPTier` (S E10) | not comparable | U | NOT COMPARABLE |
| C18 | stash gold | keep `clvl * 100` in the pack (V `:92`) | `300 + 50 * clvl` (V `tuning_town.go:88`) | different, small | a death takes carried gold | none |
| C19 | tome and scrolls | tome when gold is enough, fill to 20 scrolls, skip below 450 gold (S E10) | tome first, target 7 scrolls, min 450 gold (V `tuning_town.go:87`) | same in the gold gate, different in the target | none | none |

## (D) Town and trips

| # | parameter | SoloLeveling (file:line) | ours (file:line) | verdict | likely effect on Act 1 | proposed action |
|---|---|---|---|---|---|---|
| D1 | chore order | heal, identify, clear inventory, book, potions, tome, keys, repair, merc revive, gamble, equip, stash, junk, sockets, sort, respec (S gates doc D1, `TownOverrides.js:25-86`) | our visit order (S E10: potions before scrolls in SL; our `tomeFirst` 1, V `tuning_town.go:160` in the grep above) | different (S) | none known | none |
| D2 | repair | always on a Normal chore pass; never a trip reason (S E10, `TownOverrides.js:45`) | repair below 30 percent; trip below 20 (V `tuning_town.go:86,88`) | different | tiny gear risk in Act 1 | none |
| D3 | merc revive | in the chores whenever dead (S `TownOverrides.js:1238-1295`) | revive rules with gold reserves (S E10) | different | merc gold use | none |
| D4 | low-gold rule | `LowGold` 25000 pickup and sell (V `config/Necromancer.SoloLeveling.js:70`); the `me.lowgold` flag adds Countess runs below 10000 in Normal (S gates doc A9, B13) | poverty at 500 to 900 gold (S E10) | different scale | SL treats a purse under 10000 as poor and farms the Countess | NOT COMPARABLE |
| D5 | gamble | from 2,000,000 gold (V `:177`) | n/a before Act 2 (U) | not modelled in scope | none | none |
| D6 | junk sale | unwanted items worth 10 gold per cell when poor (S gates doc D8) | `SellJunk` 1 (V `tuning_town.go:88`) | different rule (S) | none known | none |
| D7 | keys | buys keys while chests are on (V `:69`; `MiscOverrides.js:357`) | `KeyTarget` 0 (V `tuning_town.go:87`) | different | SL opens chests and carries keys | none |
| D8 | game time | 400 to 7200 s per game (V `:62-63`) | none | not modelled | none | none |
| D9 | Tristram | runs below clvl 15 in Normal (S gates doc A8, `Globals.js:237-241` V) | not in the Act 1 ladder (V `internal/plandata/progression-normal.json` list has no Tristram row; Cairn Stones only "optional later") | not modelled | SL gets a mid-level XP road; ours uses Black Marsh, Cave 2 and Catacombs rows | TOP DEVIATIONS 7 |

## (E) Kit and progression gates

| # | parameter | SoloLeveling (file:line) | ours (file:line) | verdict | likely effect on Act 1 | proposed action |
|---|---|---|---|---|---|---|
| E1 | Den of Evil | clvl 1, no floor, first script (V `Globals.js:219-224`; `den.js:7-32`) | caster floor clvl 5, no-kit floor 5, 2 belt potions to enter (V `tuning_route.go:72,76,80`; knob floor row `admission.json` `den_of_evil`) | different | later Den, later point, slower start; the floor exists because a 40 life caster dies there (S knob text) | TOP DEVIATIONS 7 |
| E2 | Blood Raven | no level test; Normal only (V `bloodraven.js:7-35`) | floor 6 for the necromancer (V `tuning_boss.go:99`, "the SoloLeveling setup") | same | none | none |
| E3 | Catacombs and other Act 1 areas | no area floors; only Tristram under 15 (V `Globals.js:237-241`) | admission: Catacombs caster 11 with 1 healing potion (V `admission.json` road `act1_cathedral_catacombs`); Outer Cloister and Jail 18 for casters (V `progression-normal.json`) | different | ours holds the hero back in lower areas; SL reaches Andariel at about clvl 15 | TOP DEVIATIONS 7 |
| E4 | Andariel level gate | none (V `Globals.js:255-259`; `andariel.js:12-16`) | effective gate `quests.andarielGateLevel` 11 (V `tuning_quests.go:90`), boss floors 11 alone and 10 with a merc (V `boss_levels.go:26-35`); the class row 18 (V `actgates.json:16`) only applies with the dark-launch knob `boss.andarielGateFromPlan` (V `tuning_boss.go:93`, default 0) | same in effect (11 is the owner's SoloPlay line, S knob text) | none | none |
| E5 | Andariel kit | none; antidotes always (B14) | 1 healing potion on the class row (V `actgates.json:16`), the flat 4 potions and at least 2 antidotes of the boss kit gate (S `tuning_boss.go:77` text) | different | SL enters with whatever it has | TOP DEVIATIONS 6 |
| E6 | Countess and runes | runs while a rune target is unmet or the hero is poor (S gates doc A9, A10) | optional quest, caster floor 15 (V `data/questboard/act1.json` legacyFloor, `kind optional`) | different | SL farms runes and gold early | NOT COMPARABLE (gold economy, see D4) |
| E7 | Tools of the Trade, Cain | smith script commented out, no Cain (S gates doc 1, `Globals.js:16`) | imbue skipped for the necromancer (V `tuning_route.go:68` text), Cain never auto (V `act1.json` `autoStart never`) | same | none | none |
| E8 | merc before Act 2 | none hired (V `Mercenary.js:81`) | paid early Rogue (B13) | different | see B13 | TOP DEVIATIONS 9 |

## (F) Gear, Act 1 rows

| # | parameter | SoloLeveling (file:line) | ours (file:line) | verdict | likely effect on Act 1 | proposed action |
|---|---|---|---|---|---|---|
| F1 | weapon | wand, or a magic-or-better sword or mace, or a magic knife, with no secondary damage (V `config/Necromancer.SoloLeveling.js:145`), chosen by tier score | fixed Normal arena tiers wand plus Preserved Head at clvl 10 (V `data/gearTiers/necromancer.json`); the live equip rule is the score policy (S `docs/gear-score-equip.md`, not read) | not comparable | U | NOT COMPARABLE |
| F2 | tier weights for casters | FCR 5, HP regen 2, mana regen 2.2, resists 1 to 2.7, FHR 3, skills 45 for Teeth and Bone Spear, 30 for Amplify, Bone Armor, Decrepify (V `DynamicTiers.js:97-140`, `necromancer.StartBuild.js:7-8`) | not read (U) | not comparable | U | NOT COMPARABLE |
| F3 | shield and head slots | magic or better shield or voodoo head, helm or circlet, belt, boots, gloves, rings, amulet by tier (V `config/Necromancer.SoloLeveling.js:143-161`) | arena tiers use white bases (V `gearTiers/necromancer.json`); the live pickit keeps by score (S) | not comparable | U | NOT COMPARABLE |
| F4 | rare items | sells every magic-or-better item with fcr 600 or more (a sell-only rule, V `Globals.js:150-159`) | not read | not comparable | none | none |

## (G) Class-specific differences not covered above

| # | what | SoloLeveling (file:line) | ours | verdict | effect | action |
|---|---|---|---|---|---|---|
| G1 | Terror before a town trip | not done | profile `escapeCC` Terror, once per portal, never on a boss (V `profiles.json:850-855`, all necromancer profiles) | we do, SL does not | none known | none |
| G2 | Duriel custom curse | custom curse 76 (Iron Maiden) only for Duriel in Normal (V `config/Necromancer.SoloLeveling.js:257`) | not read | not comparable | Act 2 | none |
| G3 | Iron Golem chicken | leave the game when the Iron Golem is at 30 percent (V `:269`) | not modelled | not modelled | after Act 1 | none |
| G4 | Poison Nova delay | 2 s between novas (V `:266`) | profile rule exists for poison builds (S `profiles.json`) | n/a in Act 1 | none | none |
| G5 | pvp range on | `Skill.usePvpRange = true` lengthens Bone Spear to 35 (V `:217`) | not modelled | different | see B4 | with B3 |

## TOP DEVIATIONS

Ranked by my reading of likely effect on reaching and beating Andariel. The ranking itself is U: no row here was measured, and two of the three rows we do hold evidence on (arena, 2026-12-05) came from CHEATED setups that count as mechanics only.

1. **Default necromancer is the skeleton army, SoloLeveling plays Teeth then Bone Spear (A1, A2, A4, B1, B10).** Proposed card `necro-sl-ab`: owns `docs/probes/necro-sl-ab-*.md` and the proving-ground row under `tools/provingground`; change: an earned (zero writes after start) A/B of `sololeveling_necromancer_start` against `necromancer_summoner_normal30` on the shipping engine, Normal Act 1 to Andariel, at least 8 seeds per arm; metric: Andariel kill rate and deaths per run, clvl at first attempt, potions per run. Context to keep: our one comparison (CHEATED) read 7 of 7 for the summoner against 0 of 6 for the Maxroll caster table (S, tags of `internal/plandata/build-necromancer_summoner_normal30.json`; probe `docs/probes/necromancer-compare-2026-12-05.md`), and the SL-start table 0 of 8 at clvl 18 (S `build-catalog.json:1689-1700`); the SL arm there ran our combat code, not theirs. A measured failure of ours exists, but it is not an earned one.
2. **Dim Vision, Terror, Confuse, Life Tap, Attract, Decrepify are never cast (B6).** SoloLeveling casts Dim Vision on every non-boss monster from clvl 7. Proposed card `necro-dimvision`: owns `internal/combat/classdata/profiles.json` (and the golden files that render it); change: add `"when": "any"` to the Dim Vision row of the `bonespear` and `summoner` profiles (check `docs/process/necromancer-support.md` first for why the rows carry no `when`); metric: deaths per game hour and potions per hour in clvl 7 to 18 Act 1 farm rows, same seeds, on and off.
3. **Potion drink lines: life 55 against 75, mana 25 against 55, and the mana-cost skip (C7, C9, C12).** Proposed card `necro-drinkrow`: owns `internal/combat/classdata/profiles.json`; change: a `drink` row `{lifePct 75, manaPct 55}` on the Necromancer profiles, the way the Sorceress rows carry 75 and 65 (V `profiles.json:170,235`); note the Runner consumers still read 55 and 25 (S E10 correction 1); metric: deaths per hour and mana-starved back-offs per hour at clvl 8 to 18.
4. **No spare potions in the pack (C4, C5).** SoloLeveling carries 6 spare mana and 2 spare healing potions from clvl 2. Proposed card `necro-packbuffer`: owns `internal/d2/classtraits.json`; change: a `packBuffer` row for the Necromancer, `{fromClvl 2, hp 2, mpBarPct <value that equals 6 potions at clvl 10, U>, mpMin 2, mpMax 6}` (the row type already has the mana fields, V `classtraits.go:38-44`); metric: trips per hour and deaths per hour, clvl 5 to 18.
5. **Mana trip has no purse or tome gate (C14).** Proposed card `necro-manatrip`: owns `internal/town` trip reasons (`chores.go:99-108`, per E10 section 4); change: apply the 500 gold, tome and clvl 3 test of the healing trip to the mana trip as well; metric: scrolls spent per clvl, trips per hour.
6. **Andariel antidotes: SoloLeveling drinks 8 always, ours carries 4 and drinks 1 before the pull (B14, E5).** Proposed card `necro-andy-antidotes`: owns `internal/boss/encounters.json`; change: raise `carryAntidotes` and `preAntidotes` of the necromancer row (8 and 4, U for the split); metric: poison damage taken per attempt in the earned Andariel arm.
7. **Early game floors: Den at clvl 5 against clvl 1, no Tristram XP road, area floors of 18 at the Monastery against none (A7, D9, E1, E3).** Already measured once by the treatment rows `level.fresh-andariel-b-den1` (S `tuning_route.go:76` text). Proposed card `necro-den1`: owns `internal/env/tuning_route.go` knob value only; change: an earned arm with `campaign.denNoKitMinLevel` 1 and the caster floor 1 for the necromancer; metric: time to clvl 12 and deaths before clvl 12.
8. **Boss curse: Iron Maiden first (ours) against Amplify Damage (SoloLeveling) (B5).** Proposed card `necro-bosscurse`: owns the `bonespear` profile curse order; change: put Amplify Damage before Iron Maiden for the boss row; metric: Andariel kill time and merc and golem deaths. Effect direction U: Amplify raises physical damage (golem, merc), Iron Maiden reflects damage and is the Maxroll answer (S `build-necromancer_leveling_normal30.json` note).
9. **Early paid Rogue and the 25 percent chicken line (B13, B15, C11).** Two separate, small gold and exit rules: SoloLeveling hires no merc before Act 2, ours buys one early; SoloLeveling leaves a game at 10 percent, ours at 25. Proposed card `necro-earlyexit`: owns `internal/d2/classtraits.json` (trait `mercEarlyRogue`) and the chicken knob row; change: an earned arm with the trait off and `combat.chickenPct` 15; metric: Act 1 gold at clvl 15 and deaths per hour.
10. **Cast ranges: Teeth 20 against 15, Bone Spear 25 against 35 (B3, B4, G5).** Proposed card `necro-ranges`: owns `internal/combat/classdata/skills.json` (generated from `data/capabilities/capabilities.json`, so the card owns that file); change: only after a live range probe; metric: hit rate per cast and distance at death. The two ranges mean different things (Kolbot's range is the distance it walks to before casting; ours is the cast reach), so this is a measurement first, not an edit.

## NOT COMPARABLE

- **Engine behaviour of the Kolbot AutoSkill and AutoStat** (what it does with a blocked list entry, whether it casts an unlearned attack skill at clvl 19): the engine code is not read here (S). The sim and the 5-point-per-level replay rest on the assumption already written in `build-sololeveling_necromancer_start.json`.
- **Potion tier bought** (C17): depends on what the vendor stocks at clvl 8 to 20 (U in E10 section 3), and on how SoloLeveling's `Town.buyPotions` picks (S).
- **Gold economy** (D4, E6): SoloLeveling treats under 10,000 gold as poor in Normal and adds Countess runs and sell-everything pickup; our poverty rules are at 500 to 900 gold. A value comparison would be misleading.
- **Equip and pickit** (F1 to F4): SoloLeveling decides by a tier score with its own weights; ours by a score policy, plus fixed arena tiers. I did not read our live pickit, so I make no claim.
- **Safety layer design** (B16): a watchdog thread against an in-loop policy. The values are compared in C, the structure is not.
- **Death handling**: SoloLeveling has no corpse run or death counter (S gates doc C18); ours retrieves the corpse for the necromancer's boss row (V `encounters.json:125` `corpseRetrieve`). A death is a retry there and a loss here (owner rule: death is inevitable, docs/research/death-is-inevitable-act1-2026-12-11.md, S).
- **Units**: our `drinkLifePct` and SoloLeveling's `UseHP` are both life percent (S, knob text); whether an exact 75 drinks at 75 is `<` or `<=` is U on both sides.
- **Respec, Leveling build, final builds**: outside Act 1 (SoloLeveling respec at clvl 26).
