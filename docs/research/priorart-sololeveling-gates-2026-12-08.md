Author: Claude (research agent, card `slgates`)

# SoloLeveling progression gates: every rule, with file and line (2026-12-08)

> status: research, offline, docs only (no Go, no game, nothing pushed or posted). Owner directive 2026-12-08: re-evaluate all in-game progression gates against prior art and trust the prior art until proven false. This is the gate-by-gate companion to [sololeveling-deep-read-2026-12-05.md](sololeveling-deep-read-2026-12-05.md) and [sololeveling-act2-5-paths-2026-12-07.md](priorart/sololeveling-act2-5-paths-2026-12-07.md). It does not repeat their prose; it lists the rules as rows and adds the ones they missed.

Source: `isid0re/SoloLeveling`, local read-only clone at commit `e938a70` (GPL-3.0: ideas only, no code copied, rules restated in our words). Paths are under `libs/` of that checkout. Target is classic 1.14d offline; the bot is written for the Kolbot D2BS engine and runs expansion first. D2R facts: none needed.

Tags. **clear** = I read the cited line and the rule is what the line says. **inferred** = my reading of the line, or a rule that depends on Kolbot engine code that is not in this repo (S: the engine, `AutoSkill`, `AutoStat`, `Town.needMerc`, `Attack.checkResist`, is not here, so what it does with a value is secondary knowledge). "Ours" is the name of our nearest equivalent as the earlier docs cite it (`actgates.json`, `progression-*.json`, `farm-runs.json`, the knob names, the respec design); I did not re-read our tables in this pass.

## 0. The ten most surprising rules (against a typical hand-written bot)

1. **No level, kit, life or merc gate in front of any boss.** The whole script list runs top to bottom every game. Andariel, Duriel, Mephisto, Diablo and Baal run when their quest bit is open (and, in Nightmare and Hell, every game regardless). Level comes from XP scripts and from list order, not from a floor. `Globals.js:215-404`.
2. **Den of Evil is the first script at clvl 1,** and it also unlocks the respec: the forced respec town trip needs Den done. `Globals.js:219-224`, `MiscOverrides.js:309`.
3. **Teleport is gold-gated.** The bot refuses to teleport while total gold (inventory plus stash) is under 10 000 / 50 000 / 100 000 (by difficulty), or mana is under 20 percent. Teleport is a thing you can afford, not a thing you have. `PatherOverrides.js:136-138`, `ProtoTypesOverrides.js:811-822`.
4. **Low gold sends the next game DOWN a difficulty** (Nightmare or Hell, same limits). Normal-only farms (Countess) also switch on while poor. `Globals.js:451-454, 244`.
5. **The town trip is triggered by "no HP potion in the belt at all" (or no MP potion), not by a count,** from clvl 3 with more than 500 gold and a Town Portal tome; the restock itself fires when a column is two short. Mana potions are bought for the belt from clvl 2. `MiscOverrides.js:309-362`, `TownOverrides.js:357-420`.
6. **Potion pickup is filtered by difficulty:** minor potions only in Normal, light and normal grade only below Hell, rejuvenation only below Hell, greater and super always. `Globals.js:163-189`.
7. **Cure potions are bought at the boss door, unconditionally for Duriel and Mephisto; and the poison/lightning resist tests that guard Andariel and Baal subtract the difficulty penalty a second time,** so in Nightmare and Hell they almost always fire (inferred, section B). `duriel.js:25-27`, `mephisto.js:20-24`, `andariel.js:27`, `baal.js:188`.
8. **Respec is two exact-equality events:** the first at a per-class level (Paladin 19 up to Barbarian 32), the second the moment a named final item is owned (Enigma, Grief, Oath plus Chains, Infinity, four Tal Rasha pieces), never at a level; it needs Den done and the free respec unused. `Globals.js:58-101`, `Quest.js:383-405`.
9. **A cheap temporary Prayer merc in Normal, the real aura merc at Nightmare,** with a gold floor (10 000 in Normal, 100 000 after) and a strip-the-old-merc step; no hire after Baal. `Mercenary.js:51-153`.
10. **The safety layer lives in its own threads and is reconfigured per fight:** potions and chicken in a watchdog thread, the town trip in another that pauses the main script; for the Ancients the bot switches off the town check and merc watch, lowers the chicken line to 5 percent (30 hardcore), raises potion buffers to 15, and deliberately re-rolls the fight through a town trip when an Ancient cannot be hurt. `ToolsThread.js:683-792`, `TownChicken.js:102-125`, `ancients.js:73-111`.

Also worth knowing (one line each): no hardcore build files, only different potion and chicken numbers (section C); no stat-point gate by item requirements (the equip test handles requirements); the repair visit runs from inside the attack loop for the Amazon and the Barbarian only.

## 1. File read status

FULL = read end to end in this pass or the 2026-12-05 and 2026-12-07 studies (V in those docs). PARTIAL = the cited ranges plus a grep for conditions. NOT READ = opened only as a directory entry or not at all. Total about 49 000 lines, 11 000 of them in the 35 build files and 14 class build tables that repeat each other.

| file | status | what I used it for |
|---|---|---|
| `bots/SoloLeveling.js` | FULL | run loop, retry 5 |
| `Functions/Globals.js` | FULL | script list, every `Check.Task`, resist, difficulty, rune stop, respec |
| `Functions/Mercenary.js` | FULL | merc hire rules |
| `Functions/Quest.js` | PARTIAL (1-120, 370-486) | pre-reqs, respec, Larzuk sockets |
| `Functions/TownOverrides.js` | PARTIAL (25-95, 357-480, 559-725, 1036-1060, 1238-1454) | chore order, potions, repair, merc revive, quest hand-ins |
| `Functions/MiscOverrides.js` | PARTIAL (287-375) | `townCheck` |
| `Functions/PatherOverrides.js` | PARTIAL (30-142) | Den and cow exits, teleport gate |
| `Functions/PickitOverrides.js` | PARTIAL (95-125) | low-gold pickup |
| `Functions/ProtoTypesOverrides.js` | PARTIAL (quest-bit getters, `lowgold`) | what "done" means |
| `Functions/ClassAttackOverrides.js` | PARTIAL (grep plus 10-30, 246-282, 1138-1150) | town trips from the attack loop, Static |
| `Functions/AttackOverrides.js` | FULL (87 lines) | skill element, monster counts |
| `Functions/DynamicTiers.js`, `ItemOverrides.js` | PARTIAL (grep; prior doc FULL) | equip rules |
| `Functions/PrecastOverrides.js` | PARTIAL (grep) | buff upkeep is state based |
| `Functions/NTIPOverrides.js`, `CubingOverrides.js`, `RunewordsOverrides.js`, `StorageOverrides.js`, `MuleloggerOverrides.js` | NOT READ | pickit parser, cube, runewords, storage, logging |
| `Tools/ToolsThread.js` | PARTIAL (136-290, 683-792) | potion, chicken, merc watch, viper quit |
| `Tools/TownChicken.js` | FULL | town trip thread |
| `Tools/OOGOverrides.js` | PARTIAL (96-125) | character creation, hardcore flag |
| `Tools/Overlay.js`, `Tracker.js` | NOT READ | display, stats log |
| `Scripts/andariel, countess, den, bloodraven, duriel, mephisto, hellforge` | FULL | boss prep |
| `Scripts/baal`, `ancients`, `diablo`, `templeruns` | PARTIAL (baal 108-285, ancients 40-133, diablo 196-344, templeruns 20-72) | leave rules, config swap, seal routine |
| `Scripts/cube, radament, amulet, staff, summoner, tombs, ancienttunnels, travincal, izual, savebarby, anya, shenk, cows, pits, tristram, eye, heart, brain` | PARTIAL (grep for conditions; prior Act 2-5 doc has the route detail, V) | gating only |
| `Scripts/smith, jail, beetleburst` | NOT READ | not in the run list (smith commented out, `Globals.js:16`) |
| `BuildFiles/*Start*`, `*Leveling*` (14 files) | PARTIAL (stat lists all read; skill lists for Sorceress read; others in prior doc) | stat allocation |
| `BuildFiles/*` final builds (21 files) | NOT READ this pass (prior doc: Paladin, Sorceress, Necromancer, Barbarian read) | final gear and final skills |
| `config/<Class>.SoloLeveling.js` (7) | Sorceress FULL (1-330); the other six PARTIAL (grep of every threshold line) | thresholds |
| `config/Builds/*.Start.js` | PARTIAL (belt, buffers, skip-immune, attack tables by level via grep) | per-level belt, buffers |
| `config/Builds/*.Leveling.js` and final builds | PARTIAL (attack table starts) | per phase attack |

Not-read areas are listed because a missing row is not proof of no rule: the cube and runeword recipes (`CubingOverrides.js`, `RunewordsOverrides.js`) hold the "when do we make X" gates for runewords and I did not read them.

## 2. A. Roads, campaign, leveler

| # | topic | their rule | file:line | ours would be | conf |
|---|---|---|---|---|---|
| A1 | run model | one fixed ordered list of 31 scripts; every game walks the whole list; a script runs when its one-line test passes; no stored progress, the quest bits and the inventory are the state | `Globals.js:15-21`, `bots/SoloLeveling.js:37-80` | quest board chain plus farm table, derived state | clear |
| A2 | list order | Act 1: den, bloodraven, tristram, countess, pits, andariel, cows. Act 2: cube, radament, amulet, summoner, tombs, ancienttunnels, staff, duriel. Act 3: templeruns, eye, heart, brain, travincal, mephisto. Act 4: izual, hellforge, diablo. Act 5: shenk, savebarby, anya, ancients, baal | `Globals.js:16-20` | `act2plan` and board order | clear |
| A3 | retry | a script that returns false is called again, up to 5 tries, then the next script runs; a failed kill is caught and logged, the script still returns true | `bots/SoloLeveling.js:58-62, 73-75`; `andariel.js:42-48` | handler retry budget | clear |
| A4 | "done" test | every quest script is gated by the game's own quest bit read through a getter (Den = quest 1 state 0, Andariel 7, Baal 40, Diablo 26, Cows 4/10, free respec 41) | `ProtoTypesOverrides.js:426-435, 476-485, 666-675, 736-765` | quest-bit reads, `data/questboard` | clear |
| A5 | act reachability | an Act 2 to 5 script runs only if the act is reachable (`accessToAct`); there is NO character level test between acts | `Globals.js:262-392` | act unlock predicate | clear |
| A6 | Den of Evil | runs first, at clvl 1, whenever not done; clears the whole level; leaves the area at once if Corpsefire cannot be hurt by the bot | `Globals.js:219-224`; `den.js:7-32`; `PatherOverrides.js:49-58` | `den` row of the Act 1 road | clear |
| A7 | Blood Raven | Normal only and only while not done; later difficulties clear the Mausoleum instead, every game | `Globals.js:225-229`; `bloodraven.js:20-43` | rogue reward chunk, then a farm row | clear |
| A8 | Tristram | Normal and clvl under 15 (XP road), or Hell for a not-done quest after Baal; nothing in Nightmare | `Globals.js:237-241` | level-band area row | clear |
| A9 | Countess | expansion: runs while the difficulty's rune target is unmet, or, outside Hell, while gold is low (this makes her a gold run too). Below clvl 15 every floor of the Countess dungeon is cleared; at 15 and above the bot only walks through to her | `Globals.js:243-247`; `countess.js:19-35` | `progression-*.json` Countess runes row | clear |
| A10 | rune target (stop rule) | Normal: Tal and Eth in hand (or a Stealth armor); Nightmare: four named runes (Tal, Thul, Ort, Amn read from the item ids) or a Spirit sword, plus a Spirit shield for the Paladin; Hell: only while Baal is alive and never for the Sorceress. Item id to rune mapping is inferred | `Globals.js:461-487` | farm-until-kit stop rule | inferred (ids) |
| A11 | Pits | Hell only, every class but the Sorceress | `Globals.js:249-253` | Hell farm row | clear |
| A12 | Andariel | runs every game in Nightmare and Hell (and in classic Hell); in Normal only until the quest bit is set, and then she is skipped by checking the quest state and changing act | `Globals.js:255-259`; `andariel.js:12-16, 50-52` | boss repeat in `farm-runs.json` | clear |
| A13 | Cows | Hell only, only after Baal (Diablo in classic) and not yet done; the bot leaves at once if it ends up near the Cow King | `Globals.js:393-397`; `PatherOverrides.js:31-41` | Hell farm row | clear |
| A14 | Act 2 order | cube; Radament; amulet (not if staff is already made); Summoner; tombs; Ancient Tunnels; staff shaft; Duriel. The quest bit predicates have no cross terms (Radament does not gate the staff; the amulet does not gate the Summoner) | `Globals.js:261-307` | `data/questboard/act2.json` `requires` | clear |
| A15 | Tombs | Normal and clvl under 24 only (an XP road before Duriel) | `Globals.js:297-301` | level band XP row | clear |
| A16 | Ancient Tunnels | Hell only, never for the Paladin (stated reason: magic immunes) | `Globals.js:285-289` | build rule in a farm row | clear |
| A17 | Act 3 order and Travincal | eye, heart, brain fetched only while the Will is not made; Travincal runs while clvl is under 24 even after the quest is done; Mephisto every game in Nightmare and Hell | `Globals.js:309-343` | farm table owns repeats | clear |
| A18 | lazy relic fetch | before Duriel and Travincal the missing parts are collected by calling the part scripts, up to 5 times each | `Quest.js:9-80` | handler fallback | clear |
| A19 | temple runs | Act 3 and (tome not taken, or Nightmare under clvl 50, or Hell); skip rooms the build cannot clear: a Hell Paladin skips the magic-immune temples, a Hell Amazon the lightning-immune ones | `Globals.js:315-319`; `templeruns.js:29-60` | build-specific area skip | clear |
| A20 | Act 4 | Izual while not done; Hellforge expansion only, never in Normal, once per difficulty; Diablo every game, every difficulty | `Globals.js:345-361, 351-355` | Act 4 farm table | clear |
| A21 | Act 5 | Shenk, Anya every game; barbarians only in Normal and not done; Ancients while not done; Baal every game; no Nihlathak script at all | `Globals.js:363-392` | Act 5 road without Betrayal | clear |
| A22 | quest hand-ins in town | at the start of each town visit the bot consumes pending rewards: Radament's book, the potion of life, the scroll of resistance, drops Wirt's leg and the Hellforge items so they are not sold | `TownOverrides.js:559-720` | quest reward handler | clear |
| A23 | no respec before Den | respec trip needs Den done and the free respec unused | `MiscOverrides.js:309`, `Quest.js:383-385` | respec design `at_clvl` | clear |

## 3. B. Bosses, areas, kits, plan

| # | topic | their rule | file:line | ours would be | conf |
|---|---|---|---|---|---|
| B1 | boss readiness | none. No level, life, potion count, resist, merc or gear test before any boss; readiness is an accident of order and XP scripts | `Globals.js:255-392` (no such term in any case) | `actgates.json` is stricter; theirs is a missing gate and a decision | clear |
| B2 | Andariel cures | walks to the door, then goes to town for chores plus 8 antidotes and drinks them when poison resist is under 75 plus a max-resist stat term. The test uses the value already reduced by the difficulty penalty (stat 46 is added as the max-resist bonus) | `andariel.js:27-32`, `Globals.js:420-426` | boss door cure routine | inferred (see B3) |
| B3 | penalty applied twice | `Resistance()` subtracts the difficulty penalty (0 / 40 / 100 expansion) from a game stat that, on my reading, already includes the penalty. For the next-difficulty check at `Globals.js:414` the subtraction is the right one (it asks "will it be non-negative after the next penalty"); for the report lines and for the Andariel and Baal tests the second subtraction makes the test fire almost always in Nightmare and Hell. Needs a stat read to confirm what `getStat(39..45)` returns | `Globals.js:406-427`, `andariel.js:27`, `baal.js:188` | resist headroom helper | inferred |
| B4 | Duriel | collect missing amulet or shaft first, cube the staff, walk to the real tomb, hold the spot 3 s (the securing call), place the staff, then town for chores plus 8 thawing, drink, portal back, wait for the portal object; no condition on resist | `duriel.js:8-34`; `Quest.js:9-40` | Duriel gate chunk | clear |
| B5 | Mephisto | at the door: chores, 8 thawing, drink, 8 antidotes, drink, portal back, precast, kill; unconditional; after the kill walks to the portal | `mephisto.js:18-41` | boss door routine | clear |
| B6 | Mephisto repeat | `!me.normal || !me.mephisto`: every game in Nightmare and Hell | `Globals.js:339-343` | repeat boss in the farm table | clear |
| B7 | Izual, Hellforge | Izual once; Hellforge once per difficulty after Normal: clear Hephasto, clear the forge, town, Cain, equip the hammer, smash | `izual.js:20-30`; `hellforge.js:7-91` | Act 4 quest chunk | clear |
| B8 | Diablo | every game in every difficulty; open the seals in a fixed order (Vizier two, De Seis one, Infector two), stand at a safe point per layout, if Diablo is missing run the three seal bosses again in reverse; "seal not found" leaves by portal and re-enters | `diablo.js:196-331` | `terrors_end` chunks | clear |
| B9 | Ancients | before the fight: 8 thawing, 8 antidotes, potions, tome; swap the live config (no town check, no merc watch, no status heal, no town trip at low HP or mana, potion buffers 15 below clvl 40 else 8, merc rejuvenation at 25, chicken at 5 percent softcore or 30 hardcore); touch the altar; if an Ancient is immune to the hero make a portal, restock, come back and touch the altar again (re-roll); restore the config after | `ancients.js:49-119` | `rite_of_passage` controlled retry | clear |
| B10 | Baal | town chores at the throne entrance, then precast and clear; in Hell: if a Soul Killer doll is present leave the game; if Burning Souls are present and lightning resist is under the cap leave the game; the wave loop clears the throne, steps off hydras, waits for the portal; only the Paladin file sets the flag that clears dolls inside the throne rectangle first | `baal.js:108-135, 159-285` | Hell boss abort rules | clear (cap test inferred, see B3) |
| B11 | Hell kill failures | a failed boss kill does not abort the run: caught and printed, the next script goes on, and the quest bit is re-read next game | `andariel.js:42-48`, `baal.js:273-277` | boss retry from town | clear |
| B12 | difficulty advance | all of: Baal dead (Diablo dead in classic), clvl at or above the cap for the current difficulty, and fire, cold and lightning all at or above the NEXT difficulty's penalty; the over-level override advances anyway at cap + 5. Caps are 33 Normal and 65 Nightmare for all seven classes (the Hell value of 100 is, on my reading, a never-advance placeholder) | `Globals.js:429-448`; `Sorceress.SoloLeveling.js:61` (every class file line 58 to 61) | `diffready`, `progression/difficulty.md` | clear |
| B13 | difficulty down | in Nightmare or Hell with total gold under the limit, the next game starts one difficulty lower, "for gold recovery" | `Globals.js:451-454`; `ProtoTypesOverrides.js:811-822` | not allowed in ours (user decision) | clear |
| B14 | resist penalty table | classic 20 / 50 / 50, expansion 40 / 100 / 100; poison is reported, never required | `Globals.js:408-426` | resist gate | clear |
| B15 | repeat bosses | Diablo, Baal, Shenk, Anya, Andariel (NM/Hell), Mephisto (NM/Hell) are farmed every game, with no XP-per-minute choice | `Globals.js:255-392` | farm table | clear |
| B16 | Normal level floors on hard areas | only three level-based area rules exist: Tristram under 15, Tombs and Travincal under 24, temple runs under 50 in Nightmare | `Globals.js:238, 298, 316, 334` | level-band rows | clear |
| B17 | magic-immune handling per class | Paladin skips Ancient Tunnels and the magic-immune temples in Hell; Amazon skips lightning-immune temples; a build can set a skip list of immunities (Druid fire at start; Paladin magic only in Hell without Act 5; Sorceress cold builds a fire-and-cold or cold list) | `Globals.js:285-289`; `templeruns.js:35-58`; `Builds/Druid.Start.js` (line 43 region); `Builds/Paladin.Leveling.js:51-52` | class immunity skip data | clear |
| B18 | merc and boss | no check that the merc is alive before a boss; revive is a town chore only | `TownOverrides.js:25-86` | merc gate | clear |
| B19 | quit rules per area | the only game-leaving rules in the area scripts: Baal dolls and souls (Hell), Tomb Vipers (a config option, off in the files read), Corpsefire immune in Den (goes to town), Cow King nearby (goes to town) | `baal.js:180-193`; `ToolsThread.js:773-780`; `PatherOverrides.js:31-58` | per-boss abort rule | clear |
| B20 | area clearing mode | `ClearType` 0 and clear-path range 30 for all classes; bosses are given priority; the bot clears an area only where a script says (Den, Mausoleum, temples, Tunnels) | `Sorceress.SoloLeveling.js:219-225` | clear mode in plan | clear |
| B21 | opening chests | all chests when not in Hell, half-speed policy in Hell (value 2), also done around the path | `Sorceress.SoloLeveling.js:71` | chest policy | inferred (what 2 means) |
| B22 | game time | minimum 400 s, maximum 7200 s per game | `Sorceress.SoloLeveling.js:64` (class files near line 60) | none | clear |

## 4. C. Combat, safety, retreat, chicken, potions

| # | topic | their rule | file:line | ours would be | conf |
|---|---|---|---|---|---|
| C1 | thread split | a watchdog thread drinks potions and chickens; a second thread does the town trip by pausing the main script and resuming; the attack function never decides to leave | `ToolsThread.js:683-792`; `TownChicken.js:36-125` | safety layer outside the attack loop | clear |
| C2 | potion order each tick | softcore: health potion below 75 percent life, rejuvenation below 40 (Sorceress 50), life chicken at 10, mana potion below 55 percent mana (Sorceress 65); merc potion below 75 percent merc life | `ToolsThread.js:689-770`; `Sorceress.SoloLeveling.js:98-108`, other classes line 95-105 | `combat` potion knobs | clear |
| C3 | hardcore | the same code with different numbers: health 90, rejuvenation 65 (Sorceress 65), mana 75, chicken 60, no town-trip life threshold; Ancients lowers chicken to 30 | `Sorceress.SoloLeveling.js:98-108`; `ancients.js:82` | hardcore profile | clear |
| C4 | town-trip life line | softcore: go to town at 35 percent life, and only after the hero owns a Town Portal tome; hardcore: off | `Sorceress.SoloLeveling.js:101`; `Builds/Sorceress.Start.js:63-64` (re-set from clvl 2) | crowd portal knob | clear |
| C5 | mana chicken, merc chicken | both off (0) | `Sorceress.SoloLeveling.js:99-100` | none | clear |
| C6 | potion drink gap | 1 s between health or mana drinks and skipped while the "already drinking" state is on; 0.3 s between rejuvenations; 8 s between merc health potions (default branch), 2 s for merc rejuvenation; never drinks while dead, in a block or transition mode, or mid-leap | `ToolsThread.js:213-240` | potion spacing | clear |
| C7 | which potion | highest item class id first, so the best grade goes first; potions in the pack are drunk before the belt (inventory first) | `ToolsThread.js:136-161` | potion pick order | clear |
| C8 | merc watch in the attack loop | at every attack call: if the merc is dead (and merc watch on) go to town and revive; Amazon and Barbarian also go to town when `needRepair` says gear is low (their melee or bow durability) | `ClassAttackOverrides.js:19-22, 1146-1149`; other classes `195, 698, 1021, 1283, 1582` | merc and repair trigger | clear |
| C9 | repair threshold | Normal: repair on every town chore pass; Nightmare and Hell: only when durability is under the Kolbot `RepairPercent` (value not set in this repo, Kolbot default not read) | `TownOverrides.js:45` (always in Normal), `1343` | repair rule | inferred |
| C10 | skill choice per monster | boss, champion or unique index versus normal index; immune target falls to an immune fallback; low mana falls to a low-mana skill; the immune test is the engine's `checkResist` | `ClassAttackOverrides.js:1087-1117`, same pattern in each class | skill ladder | clear |
| C11 | skip immune monsters | a build-level list of immunities to skip is set only for Hell (Paladin without Act 5), Druid early fire, Sorceress cold finals | `Builds/Paladin.Leveling.js:51-52`; `Builds/Druid.Start.js:43` | immune skip data | clear |
| C12 | mana floor for curses and crowd skills | Necromancer casts its curse set only while mana is above 30 percent; same floor for every caster precast in the attack functions | `ClassAttackOverrides.js:42, 100, 217, 238, 708` | mana floor | clear |
| C13 | Static Field | a Sorceress casts Static only against a boss list, until the target is under a life percent (25 Normal, 33 Nightmare, 50 Hell), and only if lightning works on the target | `Sorceress.SoloLeveling.js:259-260`; `ClassAttackOverrides.js:246-282` | `combat.staticFloor*` knobs | clear |
| C14 | kite | `Dodge` on for the Sorceress from the first respec level (range 15, only at 90 percent life or below), the Assassin when she has Shadow Master (range 10), the Amazon with a bow (range 5); never for Paladin, Barbarian, Druid; Necromancer explicitly off | `Sorceress.SoloLeveling.js:255-257`; `Assassin.SoloLeveling.js:264-266`; `Amazon.SoloLeveling.js:256-258`; `Necromancer.SoloLeveling.js:255` | kite rule | clear |
| C15 | attack loop bound | at most 1000 attack iterations per target | `Sorceress.SoloLeveling.js:219` | stuck guard | clear |
| C16 | what they do not have | no retreat step, no swarm test, no wall test, no life-based abort inside a fight apart from chicken | search of `ClassAttackOverrides.js`, `ToolsThread.js` | absent | clear |
| C17 | chicken action | leave the game (not a town portal); the town portal trip is the gentler action at 35 percent | `ToolsThread.js:698-706`, `TownChicken.js:102-125` | exit vs portal | clear |
| C18 | death handling | none in this repo: no corpse run, no death counter, no loop breaker. A death ends the game (inferred); the next game's town chores start from the town (corpse retrieval is a Kolbot start-up call, not here). A hardcore run just stops | no hit for corpse, death, dead handler except abort-if-dead guards: `PatherOverrides.js:254, 312, 522, 708`; `MiscOverrides.js:303`; `PickitOverrides.js:130, 149, 258` | death rule | clear (absence) |
| C19 | Ancients fight settings | see B9: lower chicken, bigger buffers, merc rejuvenation 25, no town check; restore after | `ancients.js:73-119` | per-boss safety profile | clear |
| C20 | cure state | thawing and antidote drunk at the door only; no mid-fight cure rule found | `duriel.js:25-27`, `mephisto.js:20-24` | cure | clear |
| C21 | holy shield, buffs | buffs are state based: every precast call re-casts only missing states; Holy Shield is kept up inside the attack function; Battle Command twice for a Barbarian | `PrecastOverrides.js:15-110`; `ClassAttackOverrides.js:1025-1027` | precast list | clear |
| C22 | Paladin Redemption | pair 45 and 25 (life and mana percent, my reading) enables Redemption after a kill | `Paladin.SoloLeveling.js:256` | aura swap | inferred |

## 5. D. Town, economy, gear, respec, stat and skill allocation

| # | topic | their rule | file:line | ours would be | conf |
|---|---|---|---|---|---|
| D1 | chore order | heal, identify, clear inventory, book, potions, tome fill, shop, keys, repair (always in Normal), merc revive, gamble, autoequip, merc hire, merc equip, stash, junk, sockets, sort, respec; run at the start of every script | `TownOverrides.js:25-86` | `townvisit` order | clear |
| D2 | belt layout by level | clvl 1: four HP columns for every class; clvl 2 (Necromancer, Assassin, Sorceress), clvl 6 (Paladin, Amazon, Druid, Barbarian with three HP): two HP and two MP; Barbarian goes to two and two at clvl 24; the late belt is hp, mp, mp, rv for most classes and hp, mp, rv, rv for the Paladin | `Builds/*.Start.js` (clvl 1, 2, 6, 24 blocks); `Sorceress.SoloLeveling.js:111`; `Paladin.SoloLeveling.js:111` | belt columns by level | clear |
| D3 | pack buffers | extra potions kept in the pack, bought when short: clvl 1 values HP/MP per class: Sorceress 2/10, Necromancer 6/6, Paladin 8/0, Barbarian 6/0, Amazon, Assassin and Druid 4/2; from the two-column stage 2/6; late builds 0/0 and a rejuvenation buffer of 4 unless the charm limit is met | `Builds/*.Start.js`; `Sorceress.SoloLeveling.js:118-120` | pack buffer | clear |
| D4 | restock trigger | in town, a column is refilled when it is two or more short of full (min column = belt size minus 1, at least 1); the trip itself is requested from the field when the belt has no health potion at all or no mana potion (only for columns that want them), from clvl 3 with over 500 gold and a Town Portal tome | `TownOverrides.js:357-420`; `MiscOverrides.js:297-362` | belt restock rule | clear |
| D5 | vendor act | in Normal the bot buys potions in the newest unlocked act's town (Act 2 once reachable and Act 3 not, then 3, then 4) | `TownOverrides.js:421-431` | vendor routing | clear |
| D6 | key stock | key restock check is part of the field town-trip test when chests are on | `MiscOverrides.js:357` | keys | clear |
| D7 | pickup of potions | only the grades appropriate to the difficulty (see surprising rule 6); gold worth picking is `charlvl * 3 * diff` and above; tomes, scrolls capped at 20, keys at 12, one perfect gem of each kind, runes from Pul up | `Globals.js:163-189` | pickit | clear |
| D8 | low-gold loot | when gold is under the low-gold limit (25 000 / 50 000 / 100 000) the bot also picks any unwanted item that sells for 10 gold per inventory cell or more, and sells it | `PickitOverrides.js:103-117`; `TownOverrides.js:1036-1052`; `Sorceress.SoloLeveling.js:72` | poor-hero loot rule | clear |
| D9 | stash gold | stash all gold above `clvl * 100`; gamble from 1.25 million (Amazon, Barbarian, Sorceress) or 2 million (the rest) until 750 000 | `Sorceress.SoloLeveling.js:94, 175-177` | gold use | clear |
| D10 | merc hire | act 2 reachable; not in classic; not after the wanted difficulty; stop if Baal is dead; Normal hires a temporary Prayer merc (the Normal and Nightmare hire lists carry different aura ids); at the wanted difficulty hire the wanted aura merc; gold floor 10 000 in Normal else 100 000; strip the old merc's gear before replacing | `Mercenary.js:51-153` | `merc` plan | clear |
| D11 | merc aura per build | Holy Freeze for Sorceress, Paladin, Amazon-type builds (mercDiff 1 Nightmare), Might for Barbarian and Necromancer; final-build files can set later difficulties | `BuildFiles/sorceress.StartBuild.js:12-14` and the other build files | merc target | clear (Sorceress), inferred (rest) |
| D12 | merc revive | revive happens in town chores whenever dead (no gold floor of its own); the merc town is Act 2 to avoid the Act 3 healer; then re-buffed if a Call to Arms or Battle Orders exists | `TownOverrides.js:1238-1295` | revive | clear |
| D13 | repair | see C9; arrows and bolts bought when the quiver is low | `TownOverrides.js:1299-1351` | repair, ammo | clear |
| D14 | equip policy | equip when the candidate's tier score beats the worn item's; swap-tier and merc-tier separate; never replace Khalim's Will; requirement test is the engine's `canEquip` | `ItemOverrides.js:238-300`; `DynamicTiers.js` | `gear-policy.md` (player decides) | clear |
| D15 | resist headroom in gear score | a candidate's resist counts only up to the cap minus what the rest of the gear already gives (computed after removing the replaced piece) | `DynamicTiers.js:205-260` (prior doc V) | resist-aware tier | clear |
| D16 | final gear wins | named final pieces get a score of 100 000 plus their tier so they always replace leveling gear | `Builds/*` final builds (prior doc, Paladin Smiter) | final kit | clear |
| D17 | first respec | at a per-class level, equality test: Paladin 19, Druid 24, Amazon 25, Necromancer 26, Sorceress 28, Assassin 30, Barbarian 32; trip is forced from the field at that level if Den is done and the respec unused; Akara menu, reset, belt cleared, the main script reloaded so the new phase loads | `Sorceress.SoloLeveling.js:62`, other class files near line 59-61; `Quest.js:383-405`; `MiscOverrides.js:309` | respec design | clear |
| D18 | second respec | when the final build's key item is owned (Witchwild String; Infinity; four Tal Rasha pieces; Enigma; Grief; Grief and Breath; Oath and Chains of Honor; Grief and Bramble), the respec level is set to the current level; otherwise 100 (never). Classic uses a fixed 75 (85 for the Paladin) | `Globals.js:58-101`; class files line 60-63 | item-triggered respec | clear |
| D19 | respec is level-exact | the trigger is an equality test, not at-least; it works because the forced town trip happens at that level | `Quest.js:383`; `MiscOverrides.js:309` | `>=` test plus trip | inferred (risk) |
| D20 | stat allocation (engine) | build files hold cumulative stat targets in order, the last entry "all remaining into vitality"; the Kolbot auto-stat spends toward them as points arrive; a block-chance target can be a stat entry (Sorceress dexterity `block`, class value 57) | `BuildFiles/*.js` stats lists; `Sorceress.SoloLeveling.js:236-240` | stat plan | clear (data) / inferred (engine) |
| D21 | start stats (before first respec) | Paladin vitality 80, dexterity 27, strength 47; Sorceress energy 40, vitality 15, energy 45, vitality 20, energy 50, strength 15, vitality 25, energy 60, vitality 40, strength 35, then vitality; Barbarian vitality 55, dexterity 35, strength 61; Necromancer and Druid vitality 70, strength 35, energy 85; Assassin vitality 70, strength 47, dexterity 46, energy 50; Amazon vitality 35, strength 40, dexterity 45, vitality 75, strength 45 | `BuildFiles/<class>.StartBuild.js` lines 15-27 | `stat plan` rows | clear |
| D22 | leveling stats (after first respec) | Paladin: vitality 60, dex 30, str 27 then rising to dex 147 at 25 gear levels; Sorceress: energy 50, str 48, vit 165, str 61, vit 252, str 95, dex for block, then vitality; Barbarian: dex 35, str 61, vit 127, then 60/96/177, then 136/118; Necromancer: str 48, vit 165, str 61, vit 252, str 156; Druid: the same plus dex 35 and 73; Assassin: str 47, dex 46, vit 166, str 61, vit 241, str 79, dex 79; Amazon: ladder of dex, str, vit pairs ending dex 147 | `BuildFiles/<class>.LevelingBuild.js` | stat plan | clear |
| D23 | skill allocation | cumulative targets in order per phase; the Start phase buys one point prerequisites early (Sorceress Telekinesis and Frost Nova at once, Teleport before clvl 18) | `BuildFiles/sorceress.StartBuild.js:28-43` | skill plan | clear |
| D24 | when allocation holds | `AutoSkill.Save` and `AutoStat.Save` are 0 (never keep points); nothing holds back for a later purchase | `Sorceress.SoloLeveling.js:236-246` | allocation hold | clear |
| D25 | attack skill by level | one table row per clvl for the Start phase (Sorceress: Fire Bolt 1, Charged Bolt 2, Frost Nova and Static precast from clvl 6 and 7, Nova from 12, Blizzard with Nova filler from 24); Leveling phase is flat (Blizzard, Fireball fallback, Meteor and Glacial Spike for immunes) | `Builds/Sorceress.Start.js:36-330`; `Builds/Sorceress.Leveling.js` | skill plan by level | clear |
| D26 | Larzuk sockets | after the quest, socket one specific item: Normal and Nightmare a unique polearm and the Spirit base sword; Hell Andariel's Visage and the Harlequin Crest if unsocketed; a "Socket" final build stops the bot after the socket run | `TownOverrides.js:559-720` (Act 5 block); `Quest.js` hole-punch routine (about 407-486) | socket reward | clear |
| D27 | cube and runewords | cube recipes and runeword makers run twice per chore pass; recipes depend on the final build; NOT READ | `TownOverrides.js:25-35`; `CubingOverrides.js` (NOT READ) | cube plan | NOT READ |
| D28 | gold on pickup of potions in town | town visits drink spare Stamina potions in Acts 2 and 4 (town area ids 40 and 75) | `TownOverrides.js:25-86` | stamina | clear |
| D29 | tome and keys | keep a Town Portal tome and fill it every chore pass; one key quantity cap 12; keys only when chests are on | `TownOverrides.js:25-86`; `Globals.js:179-181` | consumables | clear |
| D30 | hardcore | the files do not branch; only potion, chicken and town-trip numbers use the player type, plus a hardcore tag in pickit lines | `NTIPOverrides.js:207-208`; config class files 95-105 | hardcore profile | clear |

## 6. Things I could not settle (open questions)

1. Does a D2BS stat read of resistance include the difficulty penalty? Decides B3 (double subtraction). Needs one live read on a Nightmare character; the doc relied on my reading.
2. What does `Town.needMerc` test (gold, act, merc alive)? It is Kolbot code, not in the repo. The gold rule for revive is therefore unknown here.
3. What is the Kolbot default `RepairPercent`? Not set in this repo.
4. `CubingOverrides.js` and `RunewordsOverrides.js` were not read: their "when to make a runeword" gates are the main missing piece for the D area.
5. The final build files (21 of 35) were not re-read; their gear tier rows are the final-kit gates and the prior doc covers four classes only.

## 7. What this adds to the earlier two docs

New against the 2026-12-05 deep read: the teleport gold gate (`PatherOverrides.js:137`), the potion pickup difficulty filter (`Globals.js:163-189`), the exact town-trip trigger (belt has no HP potion, `MiscOverrides.js:313-362`), repair from inside the attack loop for the Amazon and the Barbarian only, per-class potion thresholds (the Sorceress differs from the others: rejuvenation 50 and mana 65), the per-class gamble start and the 10-gold-per-cell low-gold loot rule, the hardcore Ancients chicken at 30, and the double penalty subtraction in the resist test. New against the 2026-12-07 Act 2 to 5 doc: nothing contradicts it; B2 and B10 refine its section 7 (the Andariel antidote test is conditional in form and almost always true in practice).
