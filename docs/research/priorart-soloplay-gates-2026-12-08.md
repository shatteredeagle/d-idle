# Kolbot-SoloPlay progression gates, by our four areas (2026-12-08)

> status: research, docs only (card `soloplaygates`). Request 2026-12-08 (user directive): re-evaluate all in-game progression gates against prior art and trust the prior art until proven false. Nothing here is a decision; each row is "their rule, in our words". Companion to `docs/research/priorart/sololeveling-act2-5-paths-2026-12-07.md` (Acts 2 to 5 script order, already read) and `docs/research/priorart/kolbot-ecosystem-deep-read-2026-12-05.md`.

GPL-3.0 source: only rules, thresholds and orders are restated, nothing is copied. Source: `blizzhackers/kolbot-SoloPlay` at `cf741fd` (shallow clone outside this repo), base `blizzhackers/kolbot` branch `restructure` for three files. All paths are relative to the repo root, line numbers are from that commit. Target is classic 1.14d LoD (SoloPlay runs expansion first and has `me.classic` branches; classic differences are noted). No D2R-only fact is used.

Tags. **V** read in the source at the cited line. **I** my inference from V facts (marked in the confidence column as "inferred"). **U** unverified. Confidence column: clear = the code says it directly; inferred = I derived it.

## 0. File read status

| file | lines | status | what I took |
|---|---|---|---|
| `Tools/SoloIndex.js` | 821 | FULL (Act 1 and the gaps in 2 to 5 re-read; Acts 2 to 5 order already in the 2026-12-07 doc) | script order, every `shouldRun`, `skipIf`, `preReq` |
| `Core/Globals.js` | 1182 | FULL (except `itemSockables`, `bowQuiver`) | chicken and potion config, `Check.*`, `nextDifficulty`, broke, runes, mercwatch, AutoStat and AutoSkill config |
| `Core/LoaderOverrides.js` | 330 | PARTIAL (lines 45 to 215) | run loop, retry, difficulty re-check, Hell Sorceress early stop |
| `SoloPlay.js` | 451 | PARTIAL (lines 30 to 400) | start of game sequence, corpse, broke check, min game time |
| `BuildFiles/<class>/<class>.js` x7 | about 60 each | FULL | respec levels, level caps per difficulty and softcore or hardcore, build phase selector |
| `BuildFiles/sorceress/*Start, *Stepping, *Leveling` | about 180 each | FULL | stat and skill order, attack slots per phase, merc, skip immunity |
| `BuildFiles/{paladin,barbarian,necromancer}/*StartBuild.js` | about 100 | PARTIAL (stat and skill lists) | start phase stat and skill order |
| final build files (Blizzballer, Hammerdin, Frenzy, Whirlwind, Bone, Javazon) | 200 | PARTIAL (only `respec()` and `active()`) | what unlocks the final respec |
| other build files (Druid, Assassin, Amazon, rest of Paladin, Barbarian, Necromancer) | about 40 files | NOT READ except grep of `wantedMerc`, `SkipImmune`, `TownHP` | merc and skip lists only |
| `Core/Me.js` | 1545 | PARTIAL (lines 498 to 960, 1081 to 1500) | danger score, `inDanger`, `canTpToTown`, `needBeltPots`, `needRepair`, `needMerc` |
| `Threads/ToolsThread.js` | 880 | PARTIAL (lines 735 to 880, the main loop) | potion, chicken, merc order |
| `Workers/TownChicken.js` | 413 | PARTIAL (lines 300 to 413) | when it goes to town |
| `Core/TownOverrides.js` | 1170 | PARTIAL (`doChores`, lines 1047 to 1170) | chore order |
| `Core/NPCAction.js` | 877 | PARTIAL (buyPotions, gamble, repair, reviveMerc; shopItems not read) | potion floor, gamble gold, repair |
| `Core/Mercenary.js` | 376 | FULL (lines 50 to 376) | merc table, hire gates |
| `Core/Quest.js` | 746 | PARTIAL (`characterRespec`, `unfinishedQuests`) | respec trigger, quest chores |
| `Core/AttackOverrides.js` | 2594 | PARTIAL (checkResist, canAttack, `clear`, `killTarget` head) | immunity test, 15 attack skip |
| `Core/SoloEvents.js` | 689 | PARTIAL (lines 560 to 689) | Baal wave skips, Diablo dodge, Andariel bug |
| `Core/Mercenary`, `Core/DynamicTiers.js` | 721 | PARTIAL (lines 195 to 330) | tier weights, hardcore variants |
| `Config/Sorceress.js` | 358 | PARTIAL (lines 60 to 140) | dodge, lightning enchant skip, static field gate |
| `Config/<other classes>` | 300 to 600 each | NOT READ (grep for Dodge, SkipImmune, Gamble, MaxAttackCount) | |
| `Scripts/andariel.js`, `den.js`, `ancients.js` | 120, 201, many | PARTIAL (first 100 to 120 lines each) | Andariel and Den gates, Ancients config swap |
| `Scripts/baal.js`, `nith.js` | 339, 70 | NOT READ (grep for hardcore) | hardcore leave rules |
| `Scripts/corpsefire, bloodraven, countess, ...` (about 30) | | NOT READ | only the `SoloIndex` gate, not the in-script route |
| `Core/ClassAttackOverrides/*.js` (7) | 330 to 919 | NOT READ except grep of `inDanger` and `Config.Dodge` | |
| `Core/PickitOverrides.js`, `ItemOverrides.js`, `CubingOverrides.js`, `StorageOverrides.js`, `CharmEquip.js`, `NTIPOverrides.js` | | NOT READ except grep | |
| base kolbot `core/Auto/AutoStat.js`, `AutoSkill.js`, `Config.js`, `Town.js` (`getCorpse`) | | PARTIAL (header docs, `getCorpse`, defaults) | stat and skill allocation semantics, corpse pickup |

NOT READ files are not evidence of absence. Rows below say where a rule sits in a file I did not open.

## 1. The ten most surprising rules, against a typical hand-written bot

1. **The chicken line is 10 percent of life in softcore, 45 percent in hardcore, and chicken means leave the game, not go to town** (`Core/Globals.js:582`, `Threads/ToolsThread.js:774-780`). Potions fire much higher (80 percent life, 65 percent mana, rejuvenation at 50 percent; hardcore 90, 75, 65; `Core/Globals.js:589-592`). A town trip by hit points is a separate, softer line at 35 percent and is switched off in hardcore (`Core/Globals.js:585`).
2. **A dangerous pack is scored, not listed.** Expected damage over the next 2 seconds from every monster in 40 tiles (from game tables, our resists, a 1 swing per second rate) and every missile on a collision course, divided by the life we hold above the chicken line; 1 or more means danger (`Core/Me.js:578-602, 860-891`). Only three enchants (mana burn, lightning, fire) and two auras (fanaticism, conviction, a 1.5 multiplier) are named hazards. The score steers dodging and refuses item pickup and chest opening, it does not avoid fights.
3. **Leaving a difficulty is by level cap plus positive resists, not by quest alone**: Normal cap 33 (hardcore 36), Nightmare cap 60 to 75 by class (`BuildFiles/*/<class>.js:9-23`), and fire, cold and lightning must be above zero after the next difficulty's penalty; over-level by 2 (Normal) or 5 (Nightmare) overrides bad resists (`Core/Globals.js:931-958`). Quest completion (`me.diffCompleted`) is a precondition, not the trigger.
4. **Respec is gated on owning the final gear, not on a level.** Final build respec waits for Enigma armor (Hammerdin, Bone), Grief plus Breath of the Dying (Frenzy), a Grief sword (Whirlwind), the five Tal Rasha pieces (Blizzballer) or an Infinity (Javazon); classic builds wait for level 75 and Diablo dead (`BuildFiles/paladin/paladin.HammerdinBuild.js:102-107`, `barbarian.FrenzyBuild.js:130-135`, `sorceress.BlizzballerBuild.js:141-153`, `amazon.JavazonBuild.js:96-102`). The early respecs are level based (19 to 32) and need Den of Evil done (`Core/Quest.js:387-390`).
5. **A Sorceress plays Nova and Charged Bolt to level 26, then Blizzard**, with Teleport deferred to level 18 and the Cube deferred with it (`BuildFiles/sorceress/sorceress.StartBuild.js:18-45`, `Tools/SoloIndex.js:304-315`). Paladins and Barbarians respec at 19 and 30.
6. **Den of Evil is skipped on purpose** when the level is above 8 and below 12 (18 for Sorceress): "xp is bad, only run it once we can blast through" (`Tools/SoloIndex.js:67-76`). Inside Den, the run needs level 8 and 1000 gold or it retries next game (`Scripts/den.js:85-88`). Respec cannot happen until Den is done.
7. **Andariel is refused below level 11 (index) and aborted below 12 inside the script**, and in Nightmare and Hell the first Andariel kill is a deliberate "quest bug" run that disables town trips, healing, merc and pickup to force the act change (`Tools/SoloIndex.js:232-243`, `Scripts/andariel.js:20-31, 71-97`).
8. **Money is a gate with a formula.** "Broke" = gold below `500 + 100 x clvl x sqrt(clvl - 1)` (capped at 250000), not applied under level 15 or in Normal before Act 2; it turns on repeat farms in Normal (Bloodraven, Tristram, Countess, Andariel, Radament, Cows) and a melee character with a zero-durability weapon and too little gold drops back to Normal, a caster in Hell to Nightmare (`Core/Globals.js:834-928`).
9. **Merc is a staged purchase**: a temporary Defiance merc in Normal Act 2, a Holy Freeze (or Might for melee and Necromancer) merc hired in Nightmare, no hire when gold is under `((clvl-1)^2 / 2) x 7.5`, never after clvl is 10 above the cap with the wanted skill in hand, and a retry timeout of 3 minutes (`Core/Mercenary.js:30-36, 237-250, 366`).
10. **Absent gates are as informative as present ones.** No resist check before Andariel except poison under 75 (antidote trip, `Scripts/andariel.js:33-37`), no life or gold floor to enter an act, no "wait for level X" to open Act 2 beyond the per-script clvl tests, no monster-aura avoidance beyond the danger score, no "stat point reserve" (`Config.AutoStat.Save = 0`, `Core/Globals.js:62-65`), no merc chicken (`Config.MercChicken = 0`, `Core/Globals.js:584`).

## 2. Area A: roads, campaign, leveler

SoloPlay runs ONE ordered list of scripts once per game and each script has a `shouldRun`; the whole list is re-run next game. (`Tools/SoloIndex.js:26-40`, `Core/LoaderOverrides.js:50-175`.)

| # | topic | their rule (own words) | file:line | conf |
|---|---|---|---|---|
| A1 | script order Act 1 | corpsefire, mausoleum, den, bishibosh, bloodraven, tristram, treehead, countess, smith, pits, jail, boneash, andariel, a1chests, cows | `Tools/SoloIndex.js:28-29` | clear |
| A2 | one pass per game, retry once | each script is attempted up to 5 times in a row; failed scripts go on a retry list that is re-run once after the main pass | `Core/LoaderOverrides.js:127-139`; `SoloPlay.js:381-385` | clear |
| A3 | town before each script | leave to town between scripts unless the script is already at its start area; chores at the start of most scripts | `Core/LoaderOverrides.js:62-64`; `Scripts/andariel.js:10` | clear |
| A4 | Den of Evil | skip when done, or when level is above 8 and below 12 (18 for Sorceress); run needs level 8 and 1000 gold else retry; before it, level under 8 runs the Cave (under 6) and, for Sorceress at 2 to 7, Bishibosh | `Tools/SoloIndex.js:67-76`; `Scripts/den.js:58-88` | clear |
| A5 | Den prep | under level 10 with 500 gold buys bows, crossbows, belts; with 1000 gold buys stamina potions; the Cold Plains waypoint is fetched first, scenic route until level 4 | `Scripts/den.js:22-26, 28-31` | clear |
| A6 | Bishibosh | only above level 10, never Sorceress, only when broke | `Tools/SoloIndex.js:77-89` | clear |
| A7 | Blood Raven | Normal: until done, or while broke without Summoner, or Barbarian before Tristram; Nightmare: until done; Hell: always except Lightning, Trapsin, Javazon or a non-final Amazon build (too many light immunes) | `Tools/SoloIndex.js:90-112` | clear |
| A8 | Tristram (Cain rescue) | fail-fast: under level 6 and a game older than 15 minutes, stop; Normal: until done, or under level 12 (under 8 Barbarian expansion), or broke; Nightmare: until done and under level 43, or broke; Hell: every pass unless Paladin or Barbarian are past Act 3 or hold Enigma/Lawbringer | `Tools/SoloIndex.js:113-138` | clear |
| A9 | Treehead | only Paladin, only Hell before Act 3 and without Enigma or an Auradin attack | `Tools/SoloIndex.js:139-150` | clear |
| A10 | Countess | Normal when runes are needed or broke; Barbarian at levels 9 to 11; Barbarian in Hell with Lawbringer; in Nightmare and Hell while it can teleport or level is under 60. Skipped in Hell for classic or an unfinished Sorceress | `Tools/SoloIndex.js:151-167` | clear |
| A11 | Smith (Tools of the Trade) | above level 6, until the quest or the socket is spent | `Tools/SoloIndex.js:168-180` | clear |
| A12 | Bone Ash | skipped under level 10; runs under level 12, or broke, or classic Hell before Diablo | `Tools/SoloIndex.js:214-231` | clear |
| A13 | Andariel | skip under level 11; once done skip for a Nightmare Sorceress who has freed Anya (Nihlathak pays more per minute) and for a non-final Hell Amazon; otherwise run until done, while broke in Normal, classic Hell, or in Nightmare and Hell while teleport exists or level is under 60 | `Tools/SoloIndex.js:232-252` | clear |
| A14 | Andariel inside the script | under level 12 abort with "too early"; poison resist under 75 sends the bot to town for antidotes (thawing too when cold is under 75) then back; walkers walk five fixed points killing Dark Shamans first; teleporters go straight to a fixed point | `Scripts/andariel.js:28-62` | clear |
| A15 | Andariel quest bug | in Nightmare and Hell without the quest done the first run is a deliberate act-change bug: pickup off, town trips off, heal and merc off, then change act | `Scripts/andariel.js:20, 40-47, 74-97`; `Core/SoloEvents.js:601-610` | clear |
| A16 | Cows | needs the quest not done and the difficulty completed; skipped in Normal unless broke; Barbarian only for Whirlwind, Immortal Whirl, Singer builds; Druid skips in Nightmare above 65; Sorceress skips in Nightmare above 50 | `Tools/SoloIndex.js:271-291` | clear |
| A17 | Act 1 chests | not classic, not Normal; skip for Barbarian in several cases; otherwise only at level 70 or more and with teleport | `Tools/SoloIndex.js:253-270` | clear |
| A18 | Hell-only Act 1 | Corpsefire (Hell with Den done, and Andariel not done or broke; its skip test is `me.druid && me.paladin`, which can never be true, so I read it as a typo and no class skips it: inferred); Pits in Hell and by class level (Amazon final build at 85, Sorceress 85); Jail for a Hell Amazon before Mephisto on a non-final build | `Tools/SoloIndex.js:43-54, 181-213` | clear |
| A19 | Hell Sorceress early stop | after Blood Raven in Hell with level under 68, end the pass early ("not ready to keep pushing") | `Core/LoaderOverrides.js:175-179` | clear |
| A20 | Act 2 level windows | Creeping Feature and Beetleburst only from level 12 to 20; Fire Eye from 16 to 23 while Summoner is not done and the Tainted Sun quest is complete; Maggot Lair only Normal, level 21 or less, teleport needed; Seven Tombs only Normal, level 22 or less, Summoner dead | `Tools/SoloIndex.js:292-303, 373-435` | clear |
| A21 | Act 2 core order | cube (Sorceress waits until 18), radament, amulet, summoner, tombs, ancient tunnels, staff, duriel; details in the 2026-12-07 doc, section 2.1 | `Tools/SoloIndex.js:304-460` | clear |
| A22 | Act 3 extras | Lower Kurast chests: Sorceress in Hell below level 90, Barbarian in Nightmare at 50 or more until Voice of Reason is held | `Tools/SoloIndex.js:494-509` | clear |
| A23 | Act 4 level floors | River, Hephasto, Hellforge, Diablo all need level 24 (Normal), 40 (Nightmare), 80 (Hell; 85 for Sorceress Diablo); Hellforge also needs Anya freed in expansion | `Tools/SoloIndex.js:595-687` | clear |
| A24 | Diablo repeats | once dead: Normal only classic, or under level 30, or while the difficulty is not completed; Nightmare while teleporting or level 65 or less; Hell always | `Tools/SoloIndex.js:661-687` | clear |
| A25 | Act 5 order | shenk, savebarby (until Tal, Ral, Ort runes are held), anya, pindle (every pass once Anya is freed), nith (teleport only, not Hell, Normal needs level 30), ancients, baal (needs Ancients), a5 chests | `Tools/SoloIndex.js:688-795` | clear |
| A26 | Orgtorch and key runs | only in Hell, only for Zealer, Smiter, Uberconc builds | `Tools/SoloIndex.js:796-820` | clear |
| A27 | Min game time | each game lasts at least 400 seconds; the bot waits in town if the pass was shorter | `Core/Globals.js:565`; `SoloPlay.js:387-396` | clear |

## 3. Area B: bosses, areas, kits, plan

| # | topic | their rule | file:line | conf |
|---|---|---|---|---|
| B1 | level cap before the next difficulty | Sorceress 33 / 64 (classic 60) softcore, hardcore 36 / 71 (classic 33 / 67); Paladin 33 / 65 (HC 36 / 71); Necromancer 33 / 70 (HC 36 / 71); Amazon 33 / 70 (HC 36 / 71, classic 65); Barbarian 33 / 75; Druid 33 / 73; Assassin 33 / 65. Hell is 100 (never leaves) | `BuildFiles/sorceress/sorceress.js:11-24`; `paladin.js:11-24`; `necromancer.js:11-24`; `amazon.js:11-24`; `barbarian.js:11-24`; `druid.js:11-24`; `assassin.js:11-24` | clear |
| B2 | advance condition | level at or above the cap, the difficulty's final boss done, and fire, cold, lightning above 0 after the next difficulty's penalty (poison is reported, not gated) | `Core/Globals.js:931-958, 889-905` | clear |
| B3 | overlevel override | if resists fail but level is at least cap + 2 (Normal) or cap + 5 (Nightmare), advance anyway | `Core/Globals.js:947-950` | clear |
| B4 | no advance for mule builds | Bumper and Socketmule final builds never advance; Bumper stops at 40, Socketmule when Siege on Harrogath is done | `Core/Globals.js:933-934, 1117-1126` | clear |
| B5 | difficulty is switched between games | the decision is taken at the start and the end of a pass and written to a file; the next game starts in the new difficulty | `Core/LoaderOverrides.js:52-58, 191-200`; `Core/Globals.js:733-770` | clear |
| B6 | step down | melee with a zero-durability weapon and gold under repair cost goes to Normal; a caster in Hell and short of gold goes to Nightmare; also back to an earlier difficulty to spend an unused Larzuk socket on a held Lidless Wall | `Core/Globals.js:883-928, 1168-1181` | clear |
| B7 | rune kit for farms | Normal: Tal and Eth in hand or a Stealth armor; Nightmare: Tal, Thul, Ort, Amn for casters, or a Spirit sword (Paladin also the Spirit shield), or class cases; Hell: only while Baal is alive, and for a Sorceress only Blova or Lightning | `Core/Globals.js:972-1030` | clear |
| B8 | final-build trigger | final respec waits for the named gear; below level 60 a respec request is ignored (set to 100) with a console note | `BuildFiles/*/*Build.js` (`respec`); `Core/Globals.js:350-364` | clear |
| B9 | boss kit: cure potions | antidote and thawing bought at the boss door by resist under 75 (Andariel poison; Mephisto, Duriel, Izual, Ancients, Baal), details in the 2026-12-07 doc, section 5 (A1) | `Scripts/andariel.js:33-37`; `Scripts/ancients.js:25` | clear |
| B10 | Ancients config swap | before the fight: town check off, merc watch off, town HP and MP off, buffers raised to 15 HP and 15 MP potions (stand-off Sorceress 8 and 22), life chicken 10 (hardcore 25) | `Scripts/ancients.js:25-47` | clear |
| B11 | Baal waves | in Hell a non-Auradin Paladin, any Barbarian, anyone with under 5000 gold, or any build that has not killed Baal yet (outside Bumper) skips selected waves (Achmel for Paladin and for a Barbarian under cap or in hardcore; Lister for Barbarian under cap, hardcore, or anyone under cap with low gold) | `Core/SoloEvents.js:632-686` | clear |
| B12 | hardcore boss leave rules | hardcore leaves the Baal move-in when Soul Killer dolls are near; Nihlathak stops when Tomb Vipers are present | `Scripts/baal.js:272-279`; `Scripts/nith.js:28-36` | clear |
| B13 | Diablo | a gamepacket listener makes the bot dodge Diablo's lightning wave on its packet | `Core/SoloEvents.js:618-624` | clear |
| B14 | merc hire window | Act 2 Guard, Defiance temporary in Normal; wanted aura hired when the difficulty equals the merc's required difficulty (Holy Freeze, Might and Thorns require Nightmare) and Act 2 is open | `Core/Mercenary.js:30-45, 237-250` | clear |
| B15 | merc by build | Sorceress, Paladin, Assassin, Amazon (non-bow), Throw Barbarian: Holy Freeze; Barbarian, Necromancer (bone), most Druid builds: Might; Druid leveling and Griefmancer: Blessed Aim | `BuildFiles/*/*Build.js` (grep `wantedMerc`) | clear |
| B16 | immunity skip per build | each build lists immunities to skip: Sorceress `fire and cold`, `cold`, `lightning and cold`; Paladin Hammerdin `magic` (Hell before Act 5), Auradin `lightning and physical`; Druid `cold and physical`; Amazon `lightning and physical` | `BuildFiles/sorceress/sorceress.LevelingBuild.js:48`; `paladin.HammerdinBuild.js:93`; `druid.LevelingBuild.js:55`; `Config/Amazon.js:242` | clear |
| B17 | lightning enchanted skip | a teleporting Sorceress with lightning resist under 75 skips lightning enchanted monsters except the Chaos Sanctuary seal bosses | `Config/Sorceress.js:93-105` | clear |
| B18 | static field gate | Sorceress casts Static Field only while the target is above a life percent by difficulty: classic 15, Normal 25, Nightmare 33, Hell 50 | `Config/Sorceress.js:113` | clear |
| B19 | skip a stuck monster | a non-unique monster is dropped from the clear list after 15 attacks (not in the Throne), a unique is never dropped by count | `Core/AttackOverrides.js:721-725` | clear |
| B20 | Radament repeats in Hell | Hell Amazon not on final build and classic Sorceress before Diablo still run Radament for XP | `Tools/SoloIndex.js:316-331` | clear |

## 4. Area C: combat, safety, retreat, chicken, potions

| # | topic | their rule | file:line | conf |
|---|---|---|---|---|
| C1 | life chicken | leave the game at 10 percent life (softcore) or 45 percent (hardcore); Ancients override 10 and 25 | `Core/Globals.js:582`; `Scripts/ancients.js:46` | clear |
| C2 | chicken means quit | the exit is `exit(true)` from the tools thread, i.e. leave the game, never "go to town and rest"; the next game starts in town | `Threads/ToolsThread.js:774-781` | clear |
| C3 | mana chicken, merc chicken | both 0 (disabled) | `Core/Globals.js:583-584` | clear |
| C4 | town trip by health | walk to town (portal) when life is under 35 percent in softcore; 0 (never) in hardcore; also on belt or key need with the portal tome available | `Core/Globals.js:585`; `Workers/TownChicken.js:350-379` | clear |
| C5 | town trip not allowed | no portal in towns, Arreat Summit, Uber Tristram; none when dead or the event flag disables it; must own a portal tool | `Core/Me.js:498-511` | clear |
| C6 | potion drink lines | life potion under 80 (HC 90), rejuvenation under 50 (HC 65), mana under 65 (HC 75), mercenary potion under 75; stamina under 20 percent or when walking, antidote when poisoned, thawing when frozen | `Core/Globals.js:589-592`; `Threads/ToolsThread.js:771-790` | clear |
| C7 | danger score | `damage expected within 2 s / (life above the chicken line)`; each monster in 40 tiles counts from the time it can reach us (melee reach 3, ranged 12, speed from monstats), 1 swing per second; missiles within 3 tiles of our spot count once, shooters not already scored; threshold 1 | `Core/Me.js:578-602, 860-891` | clear |
| C8 | what damage is counted | a swing is the mean of the monster's attack and skill damage from the level table, elements ride only the attack modes they are assigned to, our resists after the difficulty penalty (20/50 classic, 40/100 expansion, not for magic) and 75 + max-resist cap, physical reduction capped at 50 | `Core/Me.js:717-812` | clear |
| C9 | aura and enchant weighting | fanaticism and conviction multiply a monster's hit by 1.5 (unmeasured); mana burn, lightning and fire enchanted monsters within 10 make `inDanger` true regardless of score; stone skin, cursed and others are not weighted | `Core/Me.js:593-599, 899-909` | clear |
| C10 | where `inDanger` is used | to leave melee range before a pick (`unit.distance < 8 || inDanger`), to tp away (Sorceress), to refuse item pickup and chest opening while in danger | `Core/ClassAttackOverrides/SorceressAttacks.js:541,682`; `Core/PickitOverrides.js:795,924`; `Core/MiscOverrides.js:86` | clear |
| C11 | dodge | casters step away when life is at or under `DodgeHP`: Sorceress 75 (HC 90), Necromancer 90 (65 in a later phase), Assassin 75 with Lightning Sentry; range 15 for a Sorceress after level 26; in the Start build's level 12 phase dodge at 50 percent life with range 7 (15 once Blizzard is learned) | `Config/Sorceress.js:109-111`; `Config/Necromancer.js:76-78`; `Config/Assassin.js:98-100`; `BuildFiles/sorceress/sorceress.StartBuild.js:91-92` | clear |
| C12 | dodge is off early | Sorceress dodge turns on only at the first respec level (26) | `Config/Sorceress.js:109` | clear |
| C13 | skip by immunity | `canAttack` is true if any configured attack slot is not resisted; a Sorceress can attack if any of its slots is not immune; immunity test is monster resist below 100 (no Lower Resist: need less than 100; with Lower Resist, a necromancer or a unique with more than 500000 gold in hand discounts it) | `Core/AttackOverrides.js:133-223` | clear |
| C14 | gold for Lower Resist | the discount for non-necromancers only applies to elites when gold is above 500000 (a curse is spent only when rich) | `Core/AttackOverrides.js:182-190` | clear |
| C15 | belt layout | four columns: hp, mp, mp, rejuvenation; Sorceress Start build uses four health columns until the first respec, then hp, hp, mp, mp | `Core/Globals.js:595`; `BuildFiles/sorceress/sorceress.StartBuild.js:51, 62` | clear |
| C16 | buffer in the pack | health and mana potion buffers are computed from the belt size and the mana and life pool (caster 80, melee 50 for mana; caster 65, melee 80 for life, divided by the square root of the pool); rejuvenation buffer 4; Ancients fight 15 and 15 | `Core/Globals.js:430-440, 661`; `Scripts/ancients.js:36-44` | clear |
| C17 | potion tier to buy | five tiers; below the low-gold limit in Normal buy the smallest tier that heals at least half the pool | `Core/NPCAction.js:117-130` | clear |
| C18 | do not buy under 450 gold | the potion buy returns with nothing if gold is under 450 or the portal tome is missing | `Core/NPCAction.js:66` | clear |
| C19 | town trip for potions | the town worker goes when the belt has an empty column of a needed kind or the key stock is low; the potion check needs level above 2 and gold above 1000 | `Workers/TownChicken.js:363-371`; `Core/Me.js:1081-1100` | clear |
| C20 | before the trip | a Barbarian with Howl or Terror in hand casts it first unless the nearest monster is on a short list of classes | `Workers/TownChicken.js:379-391` | clear |
| C21 | death handling, softcore | no walk back. The game ends by chicken or death; the next game starts in town and `Town.getCorpse` clicks the player corpse that lies within 20 tiles or in town, retrying for 30 seconds, then stops the profile | `SoloPlay.js:255`; base `libs/core/Town.js:1641-1684` | clear |
| C22 | death handling, hardcore | the dead character is reported with level and runtime and the profile is remade under a new name | `OOG/OOGOverrides.js:67-100, 896-910` | clear |
| C23 | experience loss as death signal | a drop in experience since the last saved game counts as a death and is logged | `SoloPlay.js:219-228` | clear |
| C24 | ping quit | quit when ping stays over 600 ms for 10 seconds | `Core/Globals.js:571` | clear |
| C25 | iron golem chicken | a Necromancer config knob exists (chicken at a percent of 128 hit points of the golem), not set by default | `Threads/ToolsThread.js:801-813` | clear |
| C26 | no skip of Hell auras or curses | no `SkipEnchant`, `SkipAura` or boss-affix skip list is set anywhere (grep), only the danger score and the Sorceress lightning enchant skip | grep over `Config/`, `BuildFiles/`, `Core/` | inferred |

## 5. Area D: town, economy, gear, respec, stat and skill allocation

| # | topic | their rule | file:line | conf |
|---|---|---|---|---|
| D1 | chore order | revive merc first (a dead merc makes his gear look unwanted), Cain or tome identify, heal, identify, clear inventory, tomes, potions, keys, cure potions when asked, shop, repair, revive, gamble, cube, runewords, autoequip, hire merc, equip merc, sell, stash, re-buy if gold arrived, sort, respec check | `Core/TownOverrides.js:1059-1165` | clear |
| D2 | heal threshold | heal in town when life or mana is at or under 99 percent, and when poisoned, frozen, weakened, amplified, decrepit or lower-resisted; skipped at 90 percent or more when the healer is more than 10 tiles away | `Core/Globals.js:650`; `Core/Me.js:938-948` | clear |
| D3 | low gold, per difficulty | `Config.LowGold` 25000 / 50000 / 100000; `Check.gold()` true if Normal before Act 2 or above that limit | `Core/Globals.js:574, 816-826` | clear |
| D4 | broke | gold below `min(500 + 100 x clvl x sqrt(clvl - 1), 250000)` and, from level 15, not above half of that when also above the repair cost; false under level 15 and in Normal before Act 2. At clvl 30 about 16700, clvl 60 about 46600 (my arithmetic) | `Core/Globals.js:834-856` | clear |
| D5 | broke effects | broke = run the farm scripts in section 2 and request gold on the pickit; the weapon check: durability at or under 30 with no merc, level 15 or more, Hell, gold under 1000; broken at 0 | `Core/Globals.js:845-880` | clear |
| D6 | merc revive affordability | `mercwatch`: gold above `500 + 150 x clvl x sqrt(clvl - 1)` (cap 250000) and above the revive cost; stale in an area: merc watch disabled for Andariel, Duriel, Ancients | `Core/Globals.js:331-337`; `Scripts/andariel.js:71`; `Scripts/duriel.js:30` | clear |
| D7 | merc hire gold floor | no hire when gold is under `((clvl-1)^2 / 2) x 7.5`; on failure a 3 minute timeout; the wanted merc must be affordable at the shop or the floor is raised to its cost | `Core/Mercenary.js:237-250, 316-324, 366` | clear |
| D8 | gamble | start at 1250000 gold, stop at 750000; classes gamble amulets and rings (Necromancer and Druid also circlets and coronets); never in Act 3 | `Core/Globals.js:600-601`; `Core/NPCAction.js:620-646`; `Config/Necromancer.js:35-40` | clear |
| D9 | repair | repair when any item is at or below 40 percent durability (base default) and the gold covers the whole cost; also arrows and bolts under that percentage | `Core/Me.js:1397-1455`; base `libs/core/Config.js:328` | clear |
| D10 | stash gold | stash at `clvl x 1000` | `Core/Globals.js:655` | clear |
| D11 | tier scoring (gear) | each item scores by weights; hardcore doubles or more the weight of fire and lightning (5 vs 3), poison (5 vs 1), damage resist (5 vs 2) and magic resist (6 vs 3); Sorceress weights faster cast 5 per point, 0.5 for melee | `Core/DynamicTiers.js:214-262` | clear |
| D12 | charm scoring and imbue | charms scored by their own table (skills 175 to 300 points, life 1.75 per point, strength and dexterity 1, dexterity 3 for Amazon) | `Core/DynamicTiers.js:266-292` | clear |
| D13 | build phases (Sorceress) | Start until 26, "Stepping" (Blizzard) from 26 to 63 (60 classic), "Leveling" (Blizzard plus Meteor, fire) after, final build when its gear exists; a respec is in progress when unspent skill points are at least the character level | `BuildFiles/sorceress/sorceress.js:9-45` | clear |
| D14 | build phases (others) | Paladin Start until 19, Leveling after; Necromancer Start until 26 then Leveling; Amazon Start until 30, Stepping to 64; Barbarian Start until 30, Stepping to 74; Druid Start until 26; Assassin Start until 32 | `BuildFiles/paladin/paladin.js:9-10`; `necromancer.js:9-10`; `amazon.js:9-10`; `barbarian.js:9-10`; `druid.js:9-10`; `assassin.js:9-10` | clear |
| D15 | respec trigger | at level equal to the first respec level in the Start phase, at the second respec level in Stepping, at the final-gear level in Leveling; refused until Den of Evil is complete; done by packet at Akara first and by menu second; then the bot quits the game and restarts | `Core/Quest.js:380-428` | clear |
| D16 | free respec only | the respec quest is used, no gold is ever spent on a respec | `Core/Quest.js:380-428` | inferred |
| D17 | stat allocation | ordered list of "stat to value" goals; points are spent into the first unmet goal, `"all"` takes the rest, dex can be `"block"` meaning raise dex only until a target block chance (57 percent, 75 for Paladin), unspent reserve 0, bulk spending on | `Core/Globals.js:62-66`; base `libs/core/Auto/AutoStat.js:10-30, 555-600` | clear |
| D18 | stat lists, Sorceress Start | energy 40, vit 15, energy 45, vit 20, energy 50, str 15, vit 25, energy 60, vit 40, str 35, vit all (energy first: mana for Nova); Stepping/Leveling expansion: energy 69, str 48, vit 165, str 61, vit 200, str 100 to 127, vit 252, dex for block, vit all | `BuildFiles/sorceress/sorceress.StartBuild.js:18-22`; `sorceress.SteppingBuild.js` (`build.stats`) | clear |
| D19 | stat lists, Paladin and Barbarian Start | Paladin vit 80, dex 27, str 47, vit rest; Barbarian alternates str 35, dex 27, vit 45 up to str 71, dex 49, vit rest | `BuildFiles/paladin/paladin.StartBuild.js:20-25`; `barbarian.StartBuild.js:23-29` | clear |
| D20 | skill allocation | ordered `[skill, count, satisfy]`: spend into the first entry whose count is unmet; `satisfy=false` lets later entries start before this one is done; missing prerequisites are taken first; a skill is taken only if the points already placed are not above `charlvl - skill required level` | `Core/Globals.js:67-72`; base `libs/core/Auto/AutoSkill.js:9-60` | clear |
| D21 | skill order, Sorceress Start | Charged Bolt 3, Ice Bolt, Frozen Armor, Telekinesis, Frost Nova, Static Field 4, Nova 7 (clvl 17), Static 6, Ice Blast, Glacial Spike; Teleport at 18; attack slots Fire Bolt then Charged Bolt and Ice Blast/Bolt, Nova from level 12 | `BuildFiles/sorceress/sorceress.StartBuild.js:25-64` | clear |
| D22 | skill order, Paladin and Barbarian and Necromancer Start | Paladin: Might, Sacrifice, Holy Fire 6, Resist Fire 20, Smite, Zeal 5, Charge, then respec at 19; Barbarian: Bash, Howl, Double Swing 6, Sword Mastery up to 9, Taunt, Iron Skin, Battle Cry, Frenzy 1; Necromancer: Teeth 7, Amplify Damage, Clay Golem, Bone Armor, Weaken, Dim Vision, Golem Mastery, Iron Maiden, Corpse Explosion, Bone Wall 3, Bone Spear 20 | `BuildFiles/paladin/paladin.StartBuild.js:26-37`; `barbarian.StartBuild.js:31-47`; `necromancer.StartBuild.js:23-39` | clear |
| D23 | quest rewards used | Radament's skill book and the Lam Esen's Tome are consumed at start of game chores; Scroll of Resistance and Potion of Life used; Larzuk socket and Charsi imbue are spent on the best candidate; Mephisto's soulstone and Hellforge hammer dropped | `Core/Quest.js:588-740` | clear |
| D24 | what is NOT gated | no resist target for entering an act, no minimum life, no "do not pick up when full of potions" rule seen, no merc requirement to enter an act, no minimum gold to take a portal, no stat reserve | grep of `Core/`, `SoloIndex.js` | inferred |
| D25 | starter items | at level 1 the buckler is dropped (to keep a free hand for a bow or skills) | `SoloPlay.js:304-306` | clear |
| D26 | field identify | a Sorceress Start build uses a field identify scroll until the Cain quest is done | `BuildFiles/sorceress/sorceress.StartBuild.js:54, 66` | clear |

## 6. What we should check (all inferred, for the consumer to decide)

1. Chicken line versus our retreat line: ours is not compared here; theirs is 10 percent leave, 35 percent town trip, 80 percent potion. Our consumer can check the numbers in `docs/knobs.md`.
2. Difficulty gate: their cap by class is the number to compare with our `docs/progression/difficulty.md`; the resist gate counts the next difficulty's penalty.
3. Den of Evil skip window and the Andariel floor of 11 and 12 are directly comparable to our road floors.
4. Respec by owned final gear is a design we do not copy blindly; our builds are data tables.
5. Danger score is the single most reusable idea: expected damage in 2 s over life above the chicken line.
6. Hardcore differences (chicken 45, no HP town trip, higher potion lines, higher level caps, gear tier weights, boss leave rules) matter only if we play hardcore.

## 7. Dead ends and gaps

- I did not open the seven class `Core/ClassAttackOverrides/*.js` or the in-script routes of corpsefire, bloodraven, countess, mausoleum, baal (only gates). The rows above are gates, not tactics.
- `Config/<class>.js` for Paladin, Barbarian, Necromancer, Druid, Amazon, Assassin were only grepped for dodge, gamble and skip fields. A per class difference (for example a Paladin charge rule) could be missing.
- Reddit and Arctic Shift were not used.
- Corpsefire's `skipIf` returns `me.druid && me.paladin`, which cannot be true: probably a typo for "or"; the effect is that no class ever skips Corpsefire in Hell (`Tools/SoloIndex.js:48-50`).
