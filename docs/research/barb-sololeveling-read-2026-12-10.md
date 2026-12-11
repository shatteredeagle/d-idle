# Barbarian prior-art read: SoloPlay and SoloLeveling Barbarian files, gates and routes versus our Barbarian plan

> status: current (card barbsl, 2026-12-10). Docs only: no Go change, no game, no data edit. Owner question 2026-12-10: "Why aren't we looking at the SoloLeveling routes and doing something similar?"

Author: d2-researcher agent. Tags: **V** = read end to end in a shallow clone made this run (file named); **S** = secondary (a doc of ours that quotes the source, named; or an issue body read through `gh`); **U** = unverified, from memory or an inference. Target: classic 1.14d. Both bots are GPL-3.0: only ideas and numbers are recorded here, no code copied. Clones: `blizzhackers/kolbot-SoloPlay` and `isid0re/SoloLeveling`, depth 1, read from a scratch directory outside the repo, deleted afterwards (commit ids not recorded; the repo state of 2026-12-10).

## Summary

1. **Neither bot has a Barbarian leveling route by clvl.** Both run one class-agnostic script list (den, bloodraven, tristram, countess, ..., andariel) with `shouldRun` rules; the Barbarian differs in about eight lines (V `Tools/SoloIndex.js`). The leveling differences that exist are in the skill order, the stat order and the attack-slot switch per clvl (V `BuildFiles/barbarian/barbarian.StartBuild.js`). SoloLeveling has no clvl gates at all for Act 1 beyond Tristram under 15 and Tombs under 24 (V `Functions/Globals.js` `Check.Task`). The honest answer to the owner: the two bots are a good source for the skill, stat and attack order, and a poor source for "which area at which clvl"; the area windows must come from our own XP table and the veteran table (`barb-level-plan-proposal-2026-12-10.md`).
2. **Where SoloPlay differs from us at low level, it is more cautious in the first six levels and bolder at Andariel.** It never runs the Den before clvl 8 and 1000 gold (V `Scripts/den.js:75-88`), clears Cave 2 and Cold Plains to clvl 5 before Blood Raven (V `Scripts/bloodraven.js:33-36`, `Scripts/cave.js`), and uses Bash only against special monsters until clvl 12 (V `StartBuild` templates). Its Andariel floor is clvl 12 (V `Scripts/andariel.js:28`, `SoloIndex` skipIf under 11); ours is the board 15/14 with the road at 10. It plays with a hired merc and `AutoEquip`; we do neither, so the number does not transfer (section 4).
3. **Concrete deltas worth adopting as data** (section 5): the Barbarian attack choice (Bash for specials only and plain Attack for trash until Double Swing; Double Swing from clvl 12; Frenzy from 24), Double Swing 6 points by clvl 9 (we reach 6 at clvl 11), the stamina potion rule for clvl under 18, and a Den deferred past the first training levels. **Not to adopt**: the sword, merc, rune and gear rules, the Andariel floor of 12, the respec builds (we have no respec) and the stat targets that serve sword requirements.
4. **Our own repo already has the SoloLeveling Barbarian tables as opt-in data** (`internal/plandata/build-sololeveling_barbarian_*.json`, V), and the 2026-12-08 gate docs already read the SoloPlay and SoloLeveling gates for all classes (S `priorart-soloplay-gates-*.md`, `priorart-sololeveling-gates-*.md`). The register rows P001, P004, P005 were stale. This note adds the Barbarian line-by-line read and the compare table those did not have.

## 1. What was read (V)

| Source | Files read end to end |
|---|---|
| SoloPlay Barbarian | `BuildFiles/barbarian/barbarian.js` (CharInfo: respec levels, level caps), `barbarian.StartBuild.js`, `barbarian.SteppingBuild.js`, `barbarian.LevelingBuild.js`, `barbarian.WhirlwindBuild.js` (first 150 lines; the other four final builds Frenzy, Immortalwhirl, Singer, Uberconc and Throw only listed), `Config/Barbarian.js` (whole), `Core/ClassAttackOverrides/BarbarianAttacks.js` (lines 1 to 200 of 583), `Tools/SoloIndex.js` (lines 1 to 600), `Core/Globals.js` (`brokeAf`, `nextDifficulty`, chicken block 575 to 595, belt 419 to 440), `Core/Mercenary.js` (`hireMerc`, `MercData`), `Scripts/den.js`, `bloodraven.js`, `cave.js`, `countess.js` (partial), `andariel.js` (partial) |
| SoloLeveling Barbarian | `libs/SoloLeveling/BuildFiles/barbarian.{Start,Leveling,Frenzy,Singer,Whirlwind}Build.js` (all five), `libs/SoloLeveling/Functions/Globals.js` `Check.Task` and script list, `libs/config/Barbarian.SoloLeveling.js` (chicken, belt, merc) |
| Issues | `gh issue list --search barbarian` on both repos; bodies read for SoloPlay 64, 77, 20, 30 and SoloLeveling 240 (all about install, ping, precast stutter or a wrong profile name; none about leveling stalls, deaths or routes: nothing to learn for our Barbarian) |

Not read: the Barbarian parts of `DynamicTiers.js` item scoring (gear, not our decision), the Frenzy, Singer, Uberconc, Throw and Immortalwhirl final builds (they start after a clvl 30 respec we do not have), `BarbarianAttacks.js` lines 200 to 583 (the S read in `priorart-soloplay-gates-addendum-2026-12-08.md` C-12, C-14 covers the cries and repair).

## 2. What the Barbarian does in SoloPlay, by clvl (V)

### Skill order (Start build, active until clvl 30 and the first respec; `StartBuild.js`)

| clvl | Skill points (their comments) | Attack slots set at this level (`AutoBuildTemplate`) |
|---|---|---|
| 1 | none | `AttackSkill [-1,0,0,0,0]`: plain Attack for everything; belt 4 healing columns, town below 35 percent life, `HPBuffer 6`, `MPBuffer 4`, scan Combat shrines |
| 2 | Bash 1 | `[-1, Bash, -1, Attack, -1]`: Bash against specials (champions, bosses, uniques), plain Attack against normal monsters |
| 3 | Howl 1 | |
| 6 | Double Swing 1 (6 points by clvl 9) | `[-1, Bash, 0, 0, 0]` |
| 12 | Sword Mastery 5 by clvl 13 | `[-1, Double Swing, -1, Double Swing, -1]`; belt `hp hp mp mp` (clvl 12: `hp hp hp mp`); `LowManaSkill` Double Swing once it has 9 points; mana buffer 6 |
| 14 to 18 | Taunt 1, Sword Mastery 6 (clvl 15), Iron Skin 1 and Battle Cry 1 (clvl 18) | |
| 18 on | Sword Mastery 9, Double Throw 1, Shout 1, Taunt 3, Frenzy 1, Battle Orders 4, then Taunt 20 | |
| 24 | | `[-1, Frenzy, -1, Frenzy, -1]` once Frenzy is known |
| 30 | first respec (`respecOne` 30, `respecTwo` 74), into the Stepping build (Frenzy, War Cry, Battle Orders) | |

SoloLeveling's Barbarian Start build (V `barbarian.StartBuild.js`) is the older shape: Mace Mastery 3, Bash 2 then Double Swing 6 then Bash 6, Howl, Taunt, Mace Mastery 5, Battle Cry, Increased Stamina, Shout, Double Throw, Frenzy 1 (about clvl 25 by my point count), Increased Speed, Battle Orders. The first respec is at clvl 32 (S `priorart-sololeveling-gates-2026-12-08.md` D17).

### Stat order

| Source | Milestones as "attribute reaches value" (base Str 30, Dex 20, Vit 25) | Approximate clvl (5 points per level, no quest points) |
|---|---|---|
| SoloPlay Start | (Str 35, Dex 27, Vit 45), (48, 30, 55), (55, 39, 65), (60, 40, 75), (71, 49, then all Vit) | clvl 8, 13, 18, 21, 25 (my arithmetic, U on quest points) |
| SoloLeveling Start | Vit 55, Dex 35, Str 61, then all Vit | |
| Ours (`barbarian_melee_normal30`, V) | Vit +30 (clvl 2 to 7), Dex +15 (8 to 10), Str +15 (11 to 13), Vit +40 (14 to 21), Str +15 (22 to 24), Vit | clvl 13: Str 45, Dex 35, Vit 55; clvl 25: Str 60, Dex 35, Vit 105 |

At clvl 13 our table and SoloPlay agree within 3 points of every attribute (45/48, 35/30, 55/55). They diverge after: by clvl 25 SoloPlay has bought about 11 more Strength and 14 more Dexterity for about 30 less Vitality, to meet sword and armor requirements for its equipment (S `Config/Barbarian.js` tier lines for swords and `wsm` filters); the cost to survival is not known (U).

### Merc, potions, retreat (V)

- **Merc**: wanted merc is Might (Act 2 Desert Mercenary, hired in Nightmare; `MercData[Might]`, `Core/Mercenary.js:35`). Before that a temporary hire: an Act 1 Rogue with Cold Arrow once the Sisters' Burial Grounds quest is complete, and in Normal after Act 2 access the Act 2 Defiance guard. A hire is skipped when `gold < ((clvl-1)^2 / 2) * 7.5` (clvl 10: 304 gold needed; clvl 20: 1,354) (`hireMerc`). The Barbarian runs Blood Raven again in Normal while Tristram is undone, to be sure of the Rogue (`SoloIndex` bloodraven).
- **Potions**: Start build keeps four healing columns until clvl 12, then adds mana (our Barbarian uses little mana); Barbarian from SoloLeveling goes to two healing and two mana at clvl 24 (S gates doc D2). Buy 12 stamina potions with the first 1,000 gold and top up for every clvl under 18 (`Scripts/den.js:22-23, 90`).
- **Retreat**: town when life under 35 percent (softcore, `Config.TownHP 35`), chicken (leave game) at 10 percent, drink healing at 80 percent, rejuvenation at 50 percent, merc potion at 75 (`Core/Globals.js:582-592`); from clvl 5 the Barbarian checks durability on every attack call and visits town to repair (`BarbarianAttacks.js`, S gates doc C-12). SoloLeveling softcore numbers: chicken 10, town 35, healing 75, rejuvenation 40 (V `Barbarian.SoloLeveling.js:95-105`).
- **Difficulty**: Normal ends at clvl 33 (softcore; 36 hardcore) with a resistance test passed (the threshold itself not read, U), or +2 levels over the cap (`CharInfo.levelCap`, `Check.nextDifficulty`).

## 3. Their area and quest gates for the Barbarian (V `Tools/SoloIndex.js`, `Scripts/*.js`)

Script order: corpsefire (Hell only), mausoleum (off), den, bishibosh, bloodraven, tristram, treehead, countess, smith, pits, jail, boneash, andariel, a1chests, cows. Normal rules, only the Barbarian's:

| Script | Rule in SoloPlay | Barbarian specific? | Notes |
|---|---|---|---|
| Den of Evil | skipped when clvl 9 to 11 (non-Sorceress); the script itself defers (returns, retry list) until clvl 8 and 1,000 gold, clearing Cave 2 below clvl 6 meanwhile (`den.js:75-88`) | no | so Den effectively runs at clvl 8 or 12+. "xp is bad in den so only run it once we can blast through" (SoloIndex comment) |
| Cave 2 ("cave") | clvl at most 3: scenic route via Blood Moor chests to Cold Plains then Cave Level 2 with static clear coordinates; clvl 4 to 5: Stony Field waypoint first | no | this is their clvl 1 to 5 route; the coordinates come from the bot "sonic" |
| Blood Raven | `!me.bloodraven`; Normal repeat while `!tristram && barbarian` | partly | takes the Stony Field waypoint, kills Rakanishu under clvl 6, and clears Cold Plains or Cave until clvl 5 first (`bloodraven.js:20-36`): the effective floor is clvl 5 |
| Tristram | Barbarian: run when `!tristram` or clvl under 8 (others 12); skip once Act 3 is reached or Lawbringer owned | yes (8 instead of 12) | Barbarian trusted in the Underground Passage and Tristram earlier |
| Countess | Normal when runes are needed or broke; **Barbarian also at clvl 8 to 11 "better for barb than trist runs"** | yes | `countess.js` clears floors one at a time below clvl 15 |
| Smith | `clvl > 6`, once | no | |
| Bone Ash | clvl at least 10; runs when clvl under 12 or broke | no | |
| Andariel | `clvl >= 11` to enter the script, and `clvl < 12` returns "still too early" inside it; poison resist under 75 means antidotes and a town trip first; no Frenzy find-item (`Config.FindItem` off) | no | effective floor 12 for every class |
| Cows | needs the difficulty complete; Barbarian only with a Whirlwind, Immortalwhirl or Singer final build | yes | |
| Radament and Act 2 | Creeping Feature and Beetleburst only at clvl 12 to 20; Summoner after the tainted sun; Tombs Normal at clvl 22 or less | no | |

SoloLeveling gates (V `Functions/Globals.js` `Check.Task`): den whenever not done (no level rule), bloodraven in Normal when undone, tristram at clvl under 15 in Normal, countess for runes or gold, andariel when undone, tombs at clvl under 24, travincal at clvl under 24 or undone. No class has its own level numbers.

## 4. The table: SoloPlay and SoloLeveling versus our Barbarian today

Ours (V, this checkout): level plan `internal/plandata/levelplan-normal.json` class `barbarian` (`active: false`, so review only), the farm bands that actually run are the martial rows of `internal/plandata/farmband.json` (families martial = paladin, barbarian, amazon, assassin, "copied from the shipped Paladin level plan v3 row"), quest floors `data/questboard/act1.json` `legacyFloor.melee`, road floors `internal/env/tuning_route.go` (`route.monasteryMinLevel` 10, `...Merc` 10, `route.towerMinLevel` 15 / `...Merc` 14, `route.barracksMinLevel` 11), act gate `internal/plandata/actgates.json` andariel melee 15 / merc 14. The veteran proposal is `docs/research/barb-level-plan-proposal-2026-12-10.md` (EXP, on branch `agent/barbplan` when written; not on main at the time of this read: U).

| Step | SoloPlay (Barbarian) | SoloLeveling | Ours: shipped martial band / floor | Veteran proposal (EXP) | Delta, and what it says |
|---|---|---|---|---|---|
| First training | Blood Moor chests and shrines to clvl 3, Cave 2 (static coordinates) to clvl 5 | Den at once | Blood Moor 1 to 3 (martial) / 1 to 4 (barbarian row) | Blood Moor 1 to 4 | The shipped row is one level shorter than the barbarian row; neither uses Cave 2 before 6 |
| Cold Plains | Cave 2 below clvl 6 | | 3 to 6 (kit 4); barbarian row 4 to 8 | 4 to 8 (kit 5) | Same direction as the proposal |
| Stony Field | Waypoint touched at clvl 4 to 5 (Rakanishu under 6), no farming | | **5 to 8 (kit 6): the stall** | 7 to 10 | SoloPlay does not farm Stony Field at clvl 5; it passes through to Blood Raven at clvl 5 with a Rogue as the follow-up. Supports the proposal (7), not the shipped 5 |
| Den of Evil | clvl 8 and 1,000 gold, or 12+ | Whenever | floor melee 1; plan after Blood Moor (clvl 4) | once, after clvl 4 | SoloPlay puts it much later; the skill point is the same whenever it is taken, the risk is lower at 8. Our floor 1 is not wrong, but a clvl 4 Den with Bash is slow (U) |
| Blood Raven | clvl 5 in practice, Rogue after | when undone | floor melee 7 | clvl 7 to 8 with 4+ healing | SoloPlay is lower (5) but uses Rogue Cold Arrow next, free hire. The board floor 7 is safer for a bot without gear control |
| Black Marsh / Dark Wood | Countess at 8 to 11 for Barbarians | | 7 to 11 / 8 to 11 | 8 to 11 / 9 to 12 | Close |
| Tristram, Cain | Barbarian when undone or clvl under 8 | clvl under 15 | Cain floor 11, `never` autoStart | not covered | SoloPlay Barbarian does Cain early; we mark it `never` (hazard). Not adopted: our hazard class comes from the death data |
| Forgotten Tower | Countess clvl 8 to 11 for Barbarians | | `route.towerMinLevel` 15 / 14 merc, life 150 | 15 | SoloPlay's 8 is with merc and autoequip; ours stays |
| Monastery road, Barracks | none (the Barbarian reaches Andariel through the same script) | | road 10, Barracks 11 | 11 to 13 | no data in either bot |
| Andariel | clvl 12 (script floor), antidotes under 75 poison resist | when undone | board 15 / 14, probe-based CHEATED cells | 15 to 17 with life 260 | Their 12 is the lowest published floor; no kill-rate data in either bot (U); keep ours |
| Difficulty step | clvl 33 (softcore) plus resists | | | | Our Nightmare gate is not read here |

Gap summary: for the area windows the two bots add one useful data point (do not farm Stony Field before Blood Raven's floor; clear Cave 2 and Cold Plains instead) and nothing else. They do not have an XP-per-clvl table we could copy.

## 5. Delta and recommendation

**Adopt (data only; each changes the hashed plan tables, so 0.1.9 Group 2 with fresh G1 to G5 evidence per the brief):**

1. `internal/plandata/farmband.json`: split the Barbarian into its own family and move the Stony Field entry to 7 (the proposal's row). Supported by SoloPlay: no Stony Field farming before the Blood Raven floor. Rows: `stony_field` (entry 5 to 7, exit 8 to 10, kit 6 to 8), `cold_plains` (3 to 4 entry, exit 6 to 8). Tag: S (SoloPlay evidence) plus EXP.
2. Barbarian default table `build-barbarian_melee_normal30.json`: Double Swing points earlier (SoloPlay has 6 by clvl 9, ours at clvl 11) and Sword/Axe Mastery to 5 (ours 4); the skill-order delta is small and can wait for the audit's ranked cards (BA1 to BA10 in `class-audit-barbarian-2026-12-10.md`).
3. Barbarian attack choice (profile data, `internal/combat/classdata/profiles.json`): Bash for specials only and plain Attack for normal monsters to clvl 11, Double Swing for all from clvl 12, Frenzy from 24. The audit already found the profile casts Bash first from clvl 2 to 24 while the table says Double Swing; SoloPlay's template is a third, tested answer. Check that Double Swing and Frenzy need the off-hand weapon that our kit does not have (V the audit, `gearcheck.go:71`).
4. Stamina potions for clvl under 18 as a supply line (SoloPlay buys 12 with the first 1,000 gold). U whether the bot already does it; the audit says no stamina logic exists. Supply data, not a gear decision.
5. Strip text only (not data): "Blood Raven at clvl 7; the Andariel road opens at clvl 10" (already in `neo-barb-stall-2026-12-10.md` section 4d).

**Do not adopt:**
- Their Andariel floor 12, Tristram at clvl 8, Countess at clvl 8 to 11: all assume a hired merc, runeword and tier-scored gear, and respec. Our owner rule is that the bot never makes equipment decisions; the merc and gear parts of their bot are the reason their floors are low. No kill-rate data exists in either bot to back the number.
- Sword-first weapon scoring, Might merc, runewords (Honor, Steel, Lawbringer), respec builds (Frenzy, Whirlwind, Singer, Uberconc, Immortalwhirl), and their strength/dexterity targets after clvl 13 (gear requirements).
- Any D2R-only content: none was seen in the Barbarian files (both repos target 1.14d expansion; V by reading).

## 6. Quick gap check: Amazon, Druid, Assassin (V reads of `BuildFiles/<class>/*StartBuild.js`, S our class audits)

- **Amazon.** SoloPlay's Start build is a melee Jab, Power Strike, Charged Strike line (Lightning Strike respec at 30), with a 4-healing belt at clvl 1, two healing two mana from clvl 6, and attack slots Jab at 2, Power Strike at 6 and 7, Charged Strike at 18 (V). Our default Amazon is a bow table and the class audit's ranked gap is quiver supply, not skills (S). The delta: SoloPlay does not rely on ammunition below clvl 30; a melee-first start would not need quiver supply. A data experiment, not an adoption: the table choice is the owner's class decision.
- **Druid.** SoloPlay's Start build is the same fire line as our default (Firestorm, Fissure, Molten Boulder, a Poison Creeper point for a tank) but with 85 Energy and 70 Vitality targets and a Fissure/Firestorm attack switch at clvl 12 to 13 (V). Our audit's finding is "no Energy, no defence, no summon" (S); the SoloPlay Start stat targets are the concrete counter-proposal (Vitality 70, Strength 35, Energy 85 before all Vitality). Adopt-as-experiment candidate for the Druid stat rows.
- **Assassin.** SoloPlay's Start build is Fire Blast 4 by clvl 4, Claw Mastery at the Den, Psychic Hammer at clvl 6, Burst of Speed 5, Wake of Fire from 12 as a trap plus Fire Blast as the main attack (V). It never starts on Lightning Sentry, which the class audit says our trap planner has not cast live (S). Delta: a Wake-of-Fire first plan would be a simpler start than the sentry line; again an owner class decision.

## 7. Register update (done in this branch)

Rows P001 (Barbarian per-class attack file partly read: `BarbarianAttacks.js` 1 to 200 V, rest S), P004 (SoloLeveling: V for the Barbarian files and `Check.Task`; the full read is in the 2026-12-05 and 2026-12-08 notes), P005 (SoloPlay build files: Barbarian V; Amazon, Druid, Assassin Start builds V; the rest S), P010 (SoloPlay Barbarian, SoloIndex Barbarian rules, den, bloodraven, cave, countess, andariel scripts: V). See `docs/research/priorart/REGISTER.md`.

## 8. Open questions

1. Does the bot's Double Swing and Frenzy work with a single weapon in 1.14d? The audit says the Frenzy off-hand rule is U; SoloPlay equips only a sword and keeps dual-wield out of the tier rules for the Start build (U inference).
2. Is a Den at clvl 8 better for our hero than at clvl 4? Only an XP-per-minute comparison of Cave 2 against the Den at clvl 4 to 8 answers it (no data). SoloPlay's own comment only says "xp is bad in den".
3. The proposal file `barb-level-plan-proposal-2026-12-10.md` was not on main when this note was written; the table in section 4 quotes its rows from branch `agent/barbplan` and may drift.
