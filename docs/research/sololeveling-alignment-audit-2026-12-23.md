# SoloLeveling alignment audit: Acts 1 to 5, and every place we still differ (2026-12-23)

> status: research, docs only (card `slaudit`, TASK-75581, branch agent/sl-audit). No Go, no data, no game, nothing pushed. Owner questions 2026-12-23: (A) "do the rest of the acts, not just Act 2": what SoloLeveling does for Acts 1 to 5; (B) "have we left any meat on the bones, have we aligned as much as we can?". Owner rules applied: 2026-12-22 (emulate SoloLeveling for every class, gear weights and builds, `docs/decisions.md` line 284), the 2026-12-23 relays (no cap on the number of alignment items; we may disagree only where a game patch broke SoloLeveling's logic) and the freeze (AGENTS.md: no new Act 3 to 5 quest chains; reading and planning them is allowed).

Tags. **V** = read in the cited file at the cited line in this run. **S** = taken from one of our earlier docs that read it (the doc is named; I did not re-read the source line). **U** = unverified or my inference. Reason classes (owner rule 2026-12-23): **P** patch drift (accepted disagreement, must cite a patch), **E** environment (offline single player, d.idle product rules), **H** our harness (memory and input driving, no D2BS API), **B** SoloLeveling bug (evidence in its code), **N** no reason (align it). E, H and B are listed in section 4 for the owner; N items are the meat list in section 3.

## Sources and what was not redone

- **KS** = `~/d2d-lab/priorart/Kolbot-SoloPlay` at `6ce7462`, paths under `libs/`. This is the Kolbot-SoloPlay generation that still uses one `Check.Task` switch (`SoloPlay/Functions/Globals.js:417-732`, V) and the script list `SetUp.scripts` (`Globals.js:112-118`, V). It is the primary source here: it is the maintained descendant of SoloLeveling and it is the checkout our safety-band and gear-score studies read. Its README tells users to apply 1.14d patches (`README.md:160-164`, V: `"Version":"1.14d"` for ladder runewords and map regeneration), so it targets the game version we run.
- **SL** = `~/d2d-lab/priorart/SoloLeveling` at `e938a70` (isid0re). Read in full by [sololeveling-deep-read-2026-12-05.md](sololeveling-deep-read-2026-12-05.md) and [priorart-sololeveling-gates-2026-12-08.md](priorart-sololeveling-gates-2026-12-08.md); cited S through them.
- **BH** = `~/d2d-lab/priorart/SoloPlay-bh` at `cf741fd`, the newest SoloPlay (`Tools/SoloIndex.js` with `preReq/skipIf/shouldRun`). Read by [priorart/sololeveling-act2-5-paths-2026-12-07.md](priorart/sololeveling-act2-5-paths-2026-12-07.md) and [priorart-soloplay-gates-2026-12-08.md](priorart-soloplay-gates-2026-12-08.md); cited S through them.
- Started from, not redone: the deep read (12 topics, ten ideas, section 5 "what they get wrong"), the two gate docs and addenda, the Barbarian read, the skill matrix, the Acts 2 to 5 paths doc (which already has the per-act step tables for SL and BH; section 1 below adds the KS predicates and Act 1, and condenses Acts 2 to 5), the 2026-12-21 synthesis ([../probes/sololeveling-synthesis-2026-12-21.md](../probes/sololeveling-synthesis-2026-12-21.md), 25 ranked cards, most now filed), [gearscore-derivation-2026-12-23.md](gearscore-derivation-2026-12-23.md), `internal/gearscore/SOURCES.md`, `docs/gear-score-equip.md`, and the 2026-12-23 probe studies (amazonboss2, amazonbowup, druidlev, potiontier, safetybands, sorcdoor1).
- **Act 2 detail is not here.** `docs/research/act2-verification-plan-2026-12-23.md` is being written on branch agent/act2plan (present in that worktree, not on origin/main at the time of writing, V `git ls-tree origin/main`). Act 2 rows below are one line each and point there.

## 0. Answers in plain words

**(A) Acts 1 to 5.** SoloLeveling runs one ordered list of 40 scripts (KS `Globals.js:113-117`) every game. Each script has a one-line "run me now" test, almost always "quest not done", and a few farm tests on level, gold or runes. There is no stored chain state: the game's quest bits and the inventory are the state. Act 1 is Den, Blood Raven, Tristram (also a level farm to clvl 12), Countess (a rune and gold farm), Tools of the Trade, Andariel. Act 2 is cube, Radament, amulet, Summoner, Tombs (a farm under clvl 24), staff, Duriel. Act 3 is Lam Esen, temple runs, the three Khalim parts fetched one by one, Travincal (a farm under clvl 25), Mephisto. Act 4 is Izual, Hellforge, Diablo (repeated in Normal under clvl 35). Act 5 is Shenk, the barbarians (only if runes are missing), Anya plus Pindleskin, Ancients, Baal. Boss prep is: town chores at the start of every script, a precast, a walk, and at the boss door a town trip for 10 thawing and or 10 antidote potions when cold or poison resist is under 75, then portal back and kill. There is no level, kit or life gate in front of any boss. The difficulty step is: last boss dead, clvl at or above the class cap (33 Normal, 65 Nightmare), fire, cold and lightning not negative after the next penalty, with a +2 / +5 over-level override.

**(B) Meat on the bones.** Builds and weights are mostly aligned on paper (all SL tables are in `internal/plandata/build-sololeveling_*`, the SL drink lines are on six of seven classes, the Andariel level gate is "none" for all seven, belt-trigger and tome-first are SL). What is NOT aligned falls in three groups:
1. **Shipped defaults still differ from SL** although the data exists: the default build tables are not the SL tables (card slbuildsdata, Proposed), `leveler.gearScore` defaults to 0 (`docs/knobs.md:673`, V), the respec into the SL Leveling build is dark for every class (`respec.driver` 0, `docs/knobs.md:660`, V; every SL Start table has `respec.enabled false`, V JSON load), the Paladin has no SL drink row (safetybands section 3, S).
2. **SL's economy and gear loop is mostly absent**: vendor gear shopping by tier with a gold reserve, merc gear by tier, charms, runeword making, resist-potion upkeep in town, potions from the newest act, the low-gold pickit. The amazonboss2 study shows the cost: a clvl 19 Amazon wore the starting Short Bow all night while 150 717 gold went to potions and scrolls (S amazonboss2 findings 2 and 5).
3. **SL's boss fight is flat; ours is staged.** SL walks in, kills, and lets a separate town-chicken thread leave at 35 percent life. We run staged retreats, door potion checks above SL's (Paladin 6, Necromancer 4, V `internal/boss/encounters.json` rows), and the board level knob 11. The Amazon log shows 55 retreat decisions and no kill (S amazonboss2 finding 3).
Section 3 lists 41 items in three tiers. About half already have an open card; section 3 names it instead of a new one. Patch drift (class P) explains none of our differences: SoloPlay targets 1.14d itself (README above), so every difference is E, H, B or N.

## 1. Acts 1 to 5: SoloLeveling's map, with our coverage

Columns: **#** list position (KS `Globals.js:113-117`, V). **Predicate** is the KS `Check.Task` case (line, V) in our words; BH or SL differences are added where they matter (S, the docs above). **Steps** are what the script does (KS script file, V where a line is given, else S from the paths doc). **Ours** is the board chain in `data/questboard/actN.json` (V chain ids, read with a JSON load this run), plandata or boss rows. **State**: built (the board chain or farm row exists), partial, missing, FROZEN (Act 3 to 5 implementation, not allowed now).

Every script starts with `Town.townTasks()` or `Town.doChores()` (KS `TownOverrides.js:100-205`, V; chore order in section 2 row T1) and a `Precast.doPrecast(true)` before the first fight (V den.js:33, bloodraven.js:15, tristram.js:24, countess.js:12 and others).

### 1.1 Act 1 (Normal relevant; this is where every earned run lives)

| # | Script | Predicate (KS line) | Steps (KS, V) | Ours | State |
|---|---|---|---|---|---|
| 1 | corpsefire | Den done, Hell, Andariel not done or broke, not Druid or Paladin (430) | chores plus 10 thawing and 10 antidote, Cold Plains WP, Den, kill Corpsefire (corpsefire.js:8-15) | none | Hell only, out of scope |
| 2 | den | Den not done (424). BH: only from clvl 8 and 1000 gold (S barb read); owner 2026-12-10: "Den at clvl 8", no gold | no Cold Plains WP: clear Blood Moor until clvl 2, walk to the Den entrance, portal, take Cold Plains WP, clear until clvl 3 (den.js:19-27); then chores, portal back, clear 50 yards, enter the Den, clear the level up to 5 attempts until the quest bit, talk to Akara, spend the skill point at once (den.js:29-56) | `den_of_evil` chain; Den floor and the arms of card denpair (Verify) | built; the clear-until-level 2/3 grind is partial (row F3) |
| 3 | bloodraven | Normal and not done, or broke before Summoner, or Barbarian before Tristram (436-438) | Stony Field WP; if new, clear Stony Field until clvl 6; Cold Plains to Burial Grounds, kill Blood Raven at preset 805, pick, talk to Kashya (Normal: free Rogue); Mausoleum in later difficulties (bloodraven.js:7-48) | `sisters_burial_grounds` | built; "clear until clvl 6" partial (F3) |
| 4 | tristram | Normal and (not done, or clvl under 12, Barbarian under 6, or broke); later difficulties only for named gear gaps (456-460) | Dark Wood WP, Tree of Inifuss scroll, Akara; Stony Field, kill Rakanishu, open the stones, take the portal; in Tristram clear seven fixed points, open the gibbet, Akara, then clear 14 points of Tristram for XP on every pass (tristram.js:13-95) | `search_for_cain` (5 chunks); no repeat | partial: the repeat level farm under clvl 12 is missing (meat M12) |
| 5 | treehead | Hell Paladin rules (444) | kill Treehead Woodfist | none | Hell, out of scope |
| 6 | countess | expansion: runes for the difficulty missing (Normal: Tal and Eth, or a Stealth armour), or broke (467-468; runes test 842-872) | Black Marsh WP; under clvl 15 clear every level on the way down to the Countess, else walk straight; kill the Countess at preset 580; pick (countess.js:11-27) | the Countess chain of `act1.json` once; farm row Countess in `internal/plandata/farm-runs.json` (V run names) | partial: the rune stop rule and the clear-every-floor under 15 are missing (M13, M27) |
| 7 | smith | Tools of the Trade not done (450) | Outer Cloister WP, Barracks, kill the Smith at preset 108, take the Malus, Charsi, back (smith.js:10-28); the imbue is used by the bot itself later (`TownOverrides.js:1019-1023`) | `tools_of_the_trade`; imbue is a player choice (decision 2026-12-07) | built; imbue E (section 4) |
| 8 | pits | Hell, class rules (474-478) | Tamoe Highland, Pit 1 and 2 | none | Hell |
| 9 | jail | Hell Amazon before Mephisto (484) | | none | Hell |
| 10 | boneash | Hell classic before Diablo (490) | | none | n/a (expansion) |
| 11 | andariel | not done; Nightmare while teleporting or clvl 60 or less; Hell rules (496-500) | if Normal and the quest is only open for travel, change act; Catacombs 2 WP, walk to level 4; if poison resist under 75: chores, buy and drink 10 antidotes, portal back; precast; pick range 5; walk five fixed points clearing monster class 61 on the way unless teleporting (name of 61 U); merc watch off; kill; wait 2 s for minions; pick; change act (andariel.js:9-75) | `sisters_to_the_slaughter`; gate row "none" for all seven (`internal/plandata/actgates.json:37`, V); encounter rows with 8 antidotes always (`internal/boss/encounters.json`, V load), staged retreat rows | partial: board knob `quests.andarielGateLevel` 11, door potion checks 6 (Paladin) and 4 (Necromancer), staged retreat, conditional cure, approach clear (M1, M4, M5, M14) |
| 12 | a1chests | clvl 70 with teleport, or Hell Barbarian rules (506-508) | | none | late |
| 13 | cows | Diablo or Baal done (`me.diffCompleted`), cows not done; Normal only while broke; Nightmare class rules; Hell always (685-705) | Stony Field, Tristram for Wirt's leg, cube the portal, clear (cows.js) | Hell row in `progression-hell.json` (V grep) | missing in Normal (Act 4 needed first: FROZEN in practice) |

SL differences in Act 1 (S deep read 2.2): SL has no corpsefire, treehead, smith, jail, boneash, a1chests; SL runs Tristram only under clvl 15 in Normal and Countess when runes or gold are short.

### 1.2 Act 2 (one line each; detail: the Act 2 plan doc on agent/act2plan, and the paths doc section 2.1)

| # | Script | Predicate (KS line) | Steps in short | Ours (`act2.json` chain) | State |
|---|---|---|---|---|---|
| 14 | cube | Act 2 open, no cube (514). BH: a Sorceress waits until clvl 18 | Halls of the Dead 2 WP, level 3, chest, cube | `horadric_staff` chunk cube; admission floor Halls 20/22 (`admission.json:13`, V) | built; floor differs (card act2slfloors) |
| 15 | radament | not done, plus Hell rules (520) | Sewers 2 WP, level 3, kill, book read at once (`TownOverrides.js:1036-1042`) | `radament` | built |
| 16 | amulet | no amulet, staff or Horadric staff (532) | Lost City WP, Valley, Claw Viper 1-2, chest, Drognan | `tainted_sun` | built |
| 17 | summoner | not done (545). BH: needs Tainted Sun done | Arcane WP, telepads, kill, journal, Canyon WP | `summoner` (requires `arcane_sanctuary`) | built; floor inversion card act2summfloor |
| 18 | tombs | Normal, clvl under 24 (551) | Canyon WP, all seven tombs, a town trip after each | no repeat farm row | partial (Act 2 plan) |
| 19 | ancienttunnels | Hell, class rules (539) | | none | Hell |
| 20 | staff | no shaft, staff or Horadric staff (526) | Far Oasis WP, Maggot Lair 1-3, chest | `horadric_staff` chunk shaft; requires `radament` | built; the Radament requirement is ours only (paths doc D1) |
| 21 | duriel | not done (557) | fetch missing parts (`Quest.preReqs`), cube the staff, Canyon WP, true tomb, place the staff, chores, buy and drink 10 thawing unconditionally (duriel.js:8-21), merc watch off, kill, Tyrael, Jerhyn, change act | `seven_tombs`; encounter row Duriel empty (V) | partial: thawing (card act2thawing), lazy fetch with 5 retries (card act2retry5) |

### 1.3 Act 3 (FROZEN for implementation; map only)

| # | Script | Predicate (KS line) | Steps in short (S paths doc 2.2 unless a KS line is given) | Ours (`act3.json`) | State |
|---|---|---|---|---|---|
| 22 | lamessen | no tome, and a melee Paladin or classic (575); otherwise temple runs pick it up | Kurast Bazaar WP, Ruined Temple, altar, tome, Alkor, stat points spent at once (`TownOverrides.js:1066-1074`) | `lam_esen` | data built, FROZEN |
| 23 | templeruns | tome missing, Nightmare under clvl 50, Hell; not a caster Paladin (569) | seven temples in a fixed order with chests | none | FROZEN |
| 24 | lowerkurast | Nightmare Barbarian gear rule (581) | | none | n/a |
| 25-27 | eye, heart, brain | part missing and no Will, Travincal not done (563, 587, 593) | eye: Spider Forest, Spider Cavern, town for 10 antidotes, chest (eye.js:12-25); heart: Kurast Bazaar, Sewers 1-2; brain: Flayer Jungle, Flayer Dungeon 1-3 | `khalims_will` chunks eye, brain, heart | data built, FROZEN |
| 28 | travincal | not done, or clvl under 25, or Normal 25+ while gold under 25 000 before Baal (599-604) | fetch missing parts, Travincal WP, kill Ismail, clear, take the flail, cube the Will, wield, smash the orb, re-equip, Durance 1 to 2 WP (travincal.js:8-98) | `blackened_temple` chunk council, `khalims_will` assemble and orb | data built, FROZEN; repeat farm missing |
| 29 | mephisto | not done; Normal while gold low or difficulty not done; Nightmare while teleporting or clvl 65 or less; Hell always (610-619) | Durance 2 WP, level 3, town for 10 thawing and 10 antidote when cold or poison under 75 (mephisto.js:34-37), merc watch off, kill, red portal | `guardian`; encounter row Mephisto empty; farm row Mephisto (V) | data built, FROZEN |

Ours only: `blade_old_religion` (Gidbinn) and `golden_bird` are chains on our board (V). KS has no Gidbinn script at all and handles the Jade Figurine and Golden Bird only when the item is already in the bag (`TownOverrides.js:1044-1064`, V). That is a planning note for the unfreeze, not a card now.

### 1.4 Act 4 (FROZEN)

| # | Script | Predicate (KS line) | Steps in short | Ours (`act4.json`) | State |
|---|---|---|---|---|---|
| 30 | izual | not done (624) | chores, buy and drink 10 antidote and 10 thawing unconditionally (izual.js:11-12), City of the Damned WP, Plains of Despair, kill, Tyrael | `izual` | FROZEN |
| 31 | hellforge | not done (648). SL: not in Normal; BH: Anya freed and clvl 24 / 40 / 80 | 10 antidote, 10 thawing (hellforge.js:10-11), River of Flame WP, Hephasto, forge, hammer from Cain, smash | `hellforge` optional | FROZEN |
| 32-33 | river, hephasto | Barbarian and classic Sorceress gear rules (630, 636) | | none | n/a |
| 34 | diablo | not done; Normal under clvl 35 (or classic); Nightmare teleporting or clvl 65 or less; Hell always (642) | River of Flame WP, cold or poison under 75: 10 thawing, 10 antidote (diablo.js:340-343); seals Vizier, De Seis, Infector with safe stand points, wait at the star, retry in reverse, merc watch off, kill, Act 5 portal (S paths doc A5) | `terrors_end` (seals, diablo); encounter row Diablo empty | FROZEN; Normal repeat under 35 missing |

### 1.5 Act 5 (FROZEN)

| # | Script | Predicate (KS line) | Steps in short | Ours (`act5.json`) | State |
|---|---|---|---|---|---|
| 35 | shenk | Act 5 open, every game (not a Druid over 70) (654) | Frigid Highlands WP, Eldritch, Bloody Foothills, Shenk (shenk.js:12-24) | `siege_harrogath` | FROZEN |
| 36 | savebarby | not done and one of Tal, Ral, Ort still wanted (661) | Frigid Highlands, break the cages | `rescue_arreat` | FROZEN |
| 37 | anya | every game (667) | Crystalline Passage WP, Frozen River, Malah, Anya; afterwards Pindleskin through the red portal every pass (anya.js:13-61) | `prison_of_ice` (5 chunks) | FROZEN |
| 38 | ancients | not done (673) | chores, 10 thawing, 10 antidote, 10 stamina (ancients.js:56-58), Ancients' Way WP, Summit; town again for the same; then town check off, merc watch off, HP and MP buffers 15, chicken 10 (ancients.js:78-90); altar; SL rerolls an immune Ancient by leaving and re-touching | `rite_of_passage` requires only `siege_harrogath` (V) | FROZEN; our rule "never split the chunk" differs (paths doc D11) |
| 39 | baal | Ancients done (679) | Worldstone 2 WP, throne, cold or poison under 75: cures (baal.js:268-271), Nightmare souls quit under lightning 70 (baal.js:261), waves, Baal | `eve_of_destruction` | FROZEN |
| 40 | a5chests | Baal done, not Normal (710) | | none | late |

Nihlathak: KS has `Scripts/nith.js` (35 lines, V `wc`) but it is not in `SetUp.scripts` (V line 117); SL has none (S paths doc D8). Our `betrayal_harrogath` is a chain of its own and no longer gates `rite_of_passage` (V requires list). Aligned.

### 1.6 Boss prep rules (all acts, KS)

- Cures at the boss door when the resist is under 75: Andariel antidote (andariel.js:17-21), Mephisto, Diablo and Baal both (above); unconditional: Duriel thawing, Izual, Hellforge and Ancients both, Eye antidote (V lines above). Ten potions, drunk in town, then portal back.
- Merc watch off for the fight (no town trip to revive mid-boss): andariel.js:47, duriel.js:23-24, mephisto.js:45-54, diablo.js:367, ancients.js:85 (V).
- No level, life, kit or merc check before any boss (V: no such term in any boss predicate, `Globals.js:495-683`). Failure handling is the retry of the next game.
- Town upkeep between scripts: if gold over 10 000 and cold or poison resist under 75, buy and drink 10 thawing or antidote whenever the old dose has under 5 minutes left (`TownOverrides.js:786-795`, V).

### 1.7 Difficulty transition (KS `Globals.js:815-840`, V)

Advance when `me.diffCompleted` (last boss dead; how the flag is set is U, paths doc question 6), clvl at or above `Config.levelCap` (33 / 65 / 100 in every class file, for example `config/Amazon.SoloPlay.js:30-38`, V), weapon not broken (`Check.broken`, 761-776), and fire, lightning and cold each at least 0 after the next difficulty's penalty (`Check.Resistance`, 778-795). Over-level override: cap + 2 in Normal, cap + 5 later (826). KS has no step down (V); SL steps down on low gold (S deep read 2.2). Ours: predicate plus an owner go, never down (`docs/diffready.md`, S deep read). Row D1 in section 2.

## 2. Alignment inventory

State: **A** aligned, **Pa** partial, **No** not aligned, **Dd** a decision doc says we differ. Reason class per the header. Effort S/M/L. Value is for the bot's goal (earned kills per class, fewer deaths, less gold starvation) with evidence; "U" where none exists.

### 2.1 Builds, skills, stats, respec

| Row | Feature | SoloLeveling | Ours | State | Class | Effort | Value and evidence |
|---|---|---|---|---|---|---|---|
| B1 | Build tables (Start, Leveling, final) per class | `BuildFiles/<class>.<Phase>Build.js` (KS, V ls: 47 files) | all imported as `internal/plandata/build-sololeveling_*.json` (V ls) | A as data | - | - | - |
| B2 | Those tables are the shipped default | SL plays them | defaults are our tables; card slbuildsdata (Proposed), palsldefault (Proposed), necroslstart (Proposed) | No | N | S each | High: the only earned Paladin kills ran the SL table (decisions.md 2026-12-17, V) |
| B3 | Respec into the Leveling build at `respecOne` (Paladin 19, Druid 24, Amazon 25 SL / 30 KS, Necromancer 26, Sorceress 28, Assassin 30, Barbarian 32) | `SetUp.getBuild` (`Globals.js:183-197`, V); respec in chores `Quest.characterRespec` (`TownOverrides.js:136, 191`, V); a Stepping build between `respecOne` and `respecOneB` (`Globals.js:190`, KS Amazon 30 / 64, `config/Amazon.SoloPlay.js:28-29`, V) | `respec.driver` 0 [dark-launch] (`docs/knobs.md:660`, V); SL Start tables carry `respec.enabled false` (V JSON load); cards respecdriver (To Do), palrespec19 (Proposed), respecgear (Verify) | No | N | M | High from clvl 19 to 32: every class past `respecOne` plays the wrong build in Act 2 and later (U: no run) |
| B4 | Final-build respec when the gear is owned | build file `respec()` (for example `paladin.HammerdinBuild.js:89-98`, V) | respecgear (Verify), dark | Pa | N | S | Low before Hell |
| B5 | Skill points spent at once after Den and Radament's book | den.js:56, `TownOverrides.js:1041` (V) | planner spends from the table (U whether same visit) | A (U) | - | - | - |
| B6 | Stat order | SL stat lists | slstat-arms (Verify, arm only) | Pa | N | S | U; all evidence CHEATED (synthesis T9) |
| B7 | Attack table per clvl (which skill, boss vs trash, immune fallback) | `config/Builds/<Class>.<Phase>.js` (S deep read 2.1) | profiles bands; slband-ratchet (Proposed), slband-sltables (Verify), barbband, druidstartband, amazonband, necroband (various) | Pa | N | M | Medium; plan and profile disagree for Barbarian, Necromancer, Druid (synthesis T6) |
| B8 | Precast and buffs before each area and after town | `Precast.doPrecast` (V lines in 1.1; `TownOverrides.js:144, 195`) | upkeep lists in profiles (for example Frozen Armor, `internal/combat/classdata/profiles.json:61`, V); precast on area entry U | Pa (U) | N | S | Medium for Barbarian shouts and Necromancer Bone Armor (U) |
| B9 | Curses, golem, Bone Armor in the loop | S deep read 2.1 | necro-dim-curse (Proposed) | Pa | N | S | U |
| B10 | Dodge (kite) per class: Amazon bow 5, Assassin 10, Sorceress from 28 at life 90 or less; none for others | S deep read 2.4 | amakite (Proposed), sorckite-arm (Proposed), drustartband-bot (Proposed, Druid kite none) | No | N | M | Medium; Sorceress and Druid kite where SL does not |

### 2.2 Gear, items, economy

| Row | Feature | SoloLeveling | Ours | State | Class | Effort | Value and evidence |
|---|---|---|---|---|---|---|---|
| G1 | Gear weights | `DynamicTiers.js` (S gearscore-derivation section 1) | `internal/gearscore/weights.json`, three adapter departures (S derivation section 2); card gswtsl and family | Pa | N (three departures) / B (cap 175, CBF overwrite) | S | High: owner decision 2026-12-22 |
| G2 | Gear score on by default | SL always | `leveler.gearScore` 0 (`docs/knobs.md:673`, V) | No | N | S | High; earned Paladin kills ran with 1 (decisions.md 2026-12-21 D4, V) |
| G3 | The bot decides gear | SL always | `resource.gearDecisions` 0 = the player decides, measured runs set 1 (`docs/knobs.md:552`, V) | Dd | E | - | Product rule (gear policy); section 4 |
| G4 | Vendor gear shopping by tier, gold reserve 10 000 / 20 000 / 30 000 | `Town.shopItems` (`TownOverrides.js:800-907`, V), `Config.MiniShopBot = true` (`config/Amazon.SoloPlay.js:43`, V) | ADR 0004 "no early vendor gear" (decisions.md:45, V); with `gearScore` 1 the leveler's `PlanBuys` rates vendor stock (`internal/leveler/shop.go:46`, V; `docs/gear-score-equip.md`); belt buy only otherwise (`internal/town/beltbuy.go:33`, V) | Pa | E (ADR 0004) | M | High: amazonboss2 bought no weapon or armour after 04:45 while 150 717 gold went to consumables (S findings 2, 5) |
| G5 | Launcher upgrade (bows) | tier compares all weapons (S amazonbowup) | fixed by card amazonbowup (Verify) | A (not live) | - | - | - |
| G6 | Merc gear by tier | `Item.autoEquipMerc` in chores (`TownOverrides.js:131, 186`, V), merc tiers in DynamicTiers (S derivation) | own weights, "U judgments" (`internal/merc/gear.go:5-10`, V) | No | N | M | Medium: merc dies 10 times in the Amazon run (S amazonboss2 finding 7) |
| G7 | Charms carried and scored | `Item.autoEquipCharms` (`TownOverrides.js:129, 184`, V); sort charms right (`Globals.js:146-154`, V) | no charm path in leveler or gearscore (V grep finds only a judge comment, `internal/leveler/judge.go:105`); design doc `docs/design/charm-management-2026-11-27.md` exists | No | N | M | Low in Normal Act 1 (few charms drop), medium later (U) |
| G8 | Runeword making from a build list | `Runewords.makeRunewords()` twice per visit (`TownOverrides.js:124-126`, V), `Config.MakeRunewords = true` (`config/Amazon.SoloPlay.js:55`, V); Normal stop rule Tal + Eth or Stealth (`Globals.js:849`, V) | advisor only (`internal/advisor/advisor.go:46`, V); ladder runewords on (decisions.md:261, V) | No | E (gear policy) / N | M | Medium: Stealth and Ancient's Pledge are the SL Normal targets (U value) |
| G9 | Cubing (gems, upgrades, crafted) | `Cubing.doCubing()` (`TownOverrides.js:125`, V; recipes `CubingOverrides.js:108-130`, V) | player vault recipes (`internal/cuberecipes`, `internal/watch/vaultrecipesapi.go`, V ls) | Dd | E | M | Low before Nightmare (U) |
| G10 | Gambling 1 250 000 down to 750 000 | `Town.gamble` (`TownOverrides.js:909-1008`), `config/Amazon.SoloPlay.js:118-120` (V) | no code path (`internal/decide/default_rules.json:58`, V); F8 dropped gambling as a sink (decisions.md:89, V) | Dd | E | S | None before high gold (U) |
| G11 | Imbue and socket rewards used by the bot | `TownOverrides.js:1019-1023, 1116-1117` (V) | the player picks (decisions.md:189, V) | Dd | E | - | section 4 |
| G12 | Low-gold pickit: take sellable items by gold per cell under a floor | `brokeAf` adds a gold pick line (`Globals.js:747-759`, V); SL `PickitOverrides.js:103-111` (S deep read 2.3) | goldfloor (Deferred, TASK-1907); junk-sale economy on (decisions.md:270, V) | Pa | N | S | Medium: Druid 6283 lived "in poverty all night" (S druidlev 2.1) |
| G13 | Gold thresholds: `Check.Gold` 25 000 / 50 000 / 100 000 drives Mephisto and Travincal repeats; `brokeAf` 10 000 / 25 000 / 50 000 from clvl 15 drives Blood Raven, Tristram, Countess, Cows | `Globals.js:734-759` (V) | card brokefarm (Verify): Andariel row only | Pa | N | S | Medium in Act 1 (Tristram and Countess as gold farms) |
| G14 | Stash gold clvl x 100, repair always in Normal, heal | SL config (S deep read 2.3); `repair(true)` in townTasks (`TownOverrides.js:120`, V) | slsmall-town (Verify) | Pa | N | S | Low |

### 2.3 Town, supply, merc

| Row | Feature | SoloLeveling | Ours | State | Class | Effort | Value and evidence |
|---|---|---|---|---|---|---|---|
| T1 | Chore order: heal, identify, sell, tome, potions, fill tome, shop, keys, repair, revive merc, gamble, cube, runewords, equip, charms, hire merc, merc equip, stash, junk, sort, respec | `TownOverrides.js:156-191` (V) | identify, equip, sell, ammo, belt, repair (`internal/town/chores.go:396`, V) | Pa | N | S | Low alone; it matters because equip runs before shopping in ours, so a shopped item waits a visit (U) |
| T2 | Tome first | buyBook before potions (V 170-172) | aligned (decisions.md:270, V) | A | - | - | - |
| T3 | Town trip only on an empty belt | S `MiscOverrides.js` | `town.beltTrigger` 1 (`docs/knobs.md:224`, V) | A | - | - | - |
| T4 | Potions from the newest act town (Normal, act under 4) | `TownOverrides.js:739-741` (V) | `PotionActFor` exists, not wired (`internal/town/potionact.go:9-12`, V; potiontier finding 5, S); card potionact (To Do, TASK-1908) | No | N | S | High from Act 2: Light Healing from Act 2, Healing from Act 3 (S potiontier finding 3); nil before Andariel |
| T5 | Belt columns per clvl, `MinColumn` = belt size minus 1 | `config/Amazon.SoloPlay.js:94-98` (V) and per-level build blocks (S) | beltroad (Verify), barbbelt (Proposed) | Pa | N | S | Medium |
| T6 | Pack buffer (HP 2 to 8, MP 2 to 10 early) | `TownOverrides.js:694-784` (V), per build (S safetybands) | withdrawn after 8 to 15 deaths of 24 seeds (synthesis 0.2, S); decision D5 2026-12-21 "not a default" (decisions.md:275, V); `loot.potionBuffer` 4 / mana 2 (`docs/knobs.md:258-259`, V); slmana-arm (Proposed) | Dd | H (measured in our drink loop, which has no potion-state lock; see S3) | S | U |
| T7 | Resist potion upkeep in town (cold or poison under 75, gold over 10 000) | `TownOverrides.js:786-795` (V) | none; cures at the Andariel door only (V encounter rows) | No | N | S | Low in Normal before Duriel; medium from Act 2 (U) |
| T8 | Stamina potions in Lut Gholein and Kurast | `TownOverrides.js:138-140` (V); Barbarian rule under clvl 18 (S barb read) | none found (V grep: stamina only in observe and attrs code) | No | N | S | Low |
| T9 | Keys | `buyKeys` (V 174) | `town.keyTarget` exists (`docs/knobs.md:794`, V mention) | A (U) | - | - | - |
| T10 | Act 1 merc: Cold Arrow Rogue after Blood Raven when gold at least clvl x 250 | `Mercenary.js:35-54` (V) | free Rogue after Blood Raven (owner 2026-12-14; S synthesis T8); mercchores (Verify) | A (KS); SL hires nothing in Act 1 (S) | - | - | - |
| T11 | Act 2 merc: Normal temporary Defiance, wanted aura at `mercDiff` (Nightmare), gold clvl x 500 outside Normal | `Mercenary.js:38-56` (V), build file `mercDiff`, `mercAuraWanted` (`paladin.HammerdinBuild.js:14-16`, V) | `act2plan.json` merc: Defiance at clvl 12 (S paths doc 3); palmercprayer (Proposed) asks for SL's Prayer | A in Normal (KS); Nightmare swap missing | N | S | Low until Nightmare |
| T12 | Merc revive avoids Act 3 | SL `TownOverrides.js:1243-1245` (S deep read 2.3) | U | U | - | S | Low |
| T13 | Merc watch off during boss fights | V 1.6 | U (no mid-boss merc trip is known) | U | - | S | Low |

### 2.4 Combat safety, chicken, death, anti-stall

| Row | Feature | SoloLeveling | Ours | State | Class | Effort | Value and evidence |
|---|---|---|---|---|---|---|---|
| S1 | Drink lines 75 / 40 / 55 (Sorceress 75 / 50 / 65; KS Sorceress life 80) | S safetybands section 1 | six classes equal; Paladin has no row (55 / 25 from knobs) and the Sorceress rejuv is 40 (S safetybands section 3) | Pa | N | S | Medium for the Paladin (heals 20 points later) |
| S2 | Chicken 10 percent leaves the game | `config/<Class>.SoloPlay.js:83` (S safetybands) | 25 / 30 with a softcore reflex (`docs/knobs.md:89`, V; owner 2026-12-14, S safetybands) | Dd | E | - | section 4 |
| S3 | Potion lock: no second healing potion while the potion state is on (1000 ms gap) | `Tools/ToolsThread.js:210-232` (S safetybands) | 1000 ms gap, but below 30 percent a heal is allowed while one works (`potionEmergencyPct`, S safetybands) | Pa | N | S | Medium: the Druid burned a potion a second in a crowd at the 75 line (S druidlev 2.5) |
| S4 | Town-portal chicken at 35 percent life, in its own thread | `Tools/TownChicken.js:175-176` (S safetybands) | portal early 40, crowd lines 65 / 70 / 55 (S safetybands section 2) | Pa | N | S | Medium: our crowd portal rule ended the Druid's Andariel pull at 73 percent life (S druidlev 2.6) |
| S5 | Flat boss fight, no staged retreat | V 1.1 andariel.js; deep read 2.4 | staged retreat rows (`internal/boss/encounters.json`, Paladin `onByDefault`), `boss.retreat` 0 with rows (`docs/knobs.md:413`, V) | No | N | M | High for Amazon: 55 retreat decisions, no kill (S amazonboss2 finding 3); the Paladin kills ran with its row on (U effect) |
| S6 | Door potion check | none (V) | `pullMinPotions` 6 Paladin, 4 Necromancer, 1 others (V JSON load); cards sorcdoor (Proposed), necrodoor (Proposed) | Pa | N | S | Medium |
| S7 | Board level knob before Andariel | none (V 495-503) | `quests.andarielGateLevel` 11 (`docs/knobs.md:632`, V), kept by owner D1 2026-12-21 | Dd | N (the decision names no patch) | S | U; section 4 |
| S8 | Cure count and condition at Andariel | 10 when poison under 75 (KS), 8 when under cap (SL, S paths doc 7) | 8 always (V rows) | Pa | N | S | Low |
| S9 | Approach clear on fixed points before the boss | andariel.js:30-46 (V) | `clearOuter` in the unscoped row; skipped in the Druid run, 15 hostiles awake (S druidlev 3e) | Pa | N | S | Medium |
| S10 | Road and area floors | none in KS (no area level or life test outside farm predicates, V predicates) | `internal/plandata/admission.json` rows (V: melee 180 life on line 9, Act 2 dungeons 14 to 22 levels); `route.roadFloorsOff` 0 (`docs/knobs.md:505`, V); upfloor (Verify) removed the caster Underground Passage floor; act2slfloors (Proposed) | Pa | N | S | High: the Sorceress lost 48 percent of 4000 game minutes to a road floor (S sorcdoor1 verdict 1) |
| S11 | Retry: a failed script runs up to 5 times (SL), or joins a retry list (BH); missing quest parts fetched lazily | S paths doc section 1 and A6 | act2retry5 (Proposed); Act 1 retry U | Pa | N | S | Medium |
| S12 | Clear-until-level grinds (Blood Moor to 2, Cold Plains to 3, Stony Field to 6) | den.js:21-25, bloodraven.js:11 (V) | levelplan rows and farm areas (S levelplan3 Verify) | Pa (U) | N | S | Low |
| S13 | Death | the game ends, next game restarts the list | death pause, corpse retrieval (corpseidea Verify) | Dd | E | - | section 4 |
| S14 | Max attack count 1000 per target | SL config (S deep read 2.4) | yield timeouts (S deep read 2.4) | Pa | H | - | - |

### 2.5 Progression and difficulty

| Row | Feature | SoloLeveling | Ours | State | Class | Effort | Value |
|---|---|---|---|---|---|---|---|
| D1 | Difficulty step: clvl cap 33 / 65, resists not negative after penalty, over-level +2 / +5, weapon not broken | `Globals.js:815-840` (V) | predicate plus owner go; Hell has no resist gate; never down (S deep read 2.2) | Dd | E (owner go is a product rule) | S | Nightmare entry timing (U) |
| D2 | Rune stop rules per difficulty | `Globals.js:842-872` (V) | Countess runes row (`progression-nightmare.json:30`, S deep read) | Pa | N | S | Low in Normal |
| D3 | Repeat farms in Normal: Tristram under 12, Tombs under 24, Travincal under 25, Diablo under 35, Mephisto while gold low | V predicates in section 1 | farm rows Countess, Andariel, Mephisto, Pindleskin, Eldritch+Shenk, Baal (V `farm-runs.json`) | Pa | N | M | Medium: XP under the level the next boss wants (U) |
| D4 | Quest order inside an act (cube first, staff last, lazy relics) | section 1 | board `requires` free order (paths doc D1 to D13) | Pa | N | S | Act 2 plan doc |
| D5 | Gidbinn and Golden Bird as chains | KS skips Gidbinn; bird only on drop (V 1.3) | chains on our board | No | N | S | FROZEN (Act 3) |

## 3. Meat on the bones: every N item, tiered

Rule used: only N items are here. An existing card is named instead of a new one; a new card name is a proposal (the coordinator files it). Lane from `python3 -I tools/lanes/check.py --lane-of <path>` this run (V). Flags: **SAFE** data or tests only, or an arm with no default change; **NEEDS OWNER** a policy or default change; **FROZEN** Act 3 to 5 implementation. Dependencies name open cards only.

### Tier 1 (high expected value)

| # | Item (rows) | Proposed card (existing or new) | Lane | Owns | Size | Depends on | Flag |
|---|---|---|---|---|---|---|---|
| M1 | Ship the SL tables as every class default (B2) | slbuildsdata (Proposed), palsldefault (Proposed), necroslstart (Proposed) | bot | `cmd/d2bot/class.go`, `internal/plandata/build-catalog.json` | S | palrepl (Proposed) for the Paladin | NEEDS OWNER (freeze rule 6: needs a reading) |
| M2 | `leveler.gearScore` 1 by default with the SL weights (G1, G2) | gswtsl (Proposed) then new `gsdefault`: flip the knob, two-class equip test | hero (weights), bot (`internal/leveler/score.go`) | `internal/env` knob row, `internal/leveler/gearscore.go` | S | gswtsl, gsarm (Proposed) | NEEDS OWNER |
| M3 | Respec into the SL Leveling build at `respecOne`, `>=` test, Den guard (B3) | respecdriver (To Do, TASK-1661) and palrespec19 (Proposed); new `slrespecon`: set `respec.enabled true` in the seven SL Start tables, enable `respec.driver` for them, two-class test | bot | `internal/plandata/build-sololeveling_*_start.json`, `internal/bot/respecset.go` | M | respecdriver | NEEDS OWNER (dark-launch knob) |
| M4 | Flat boss fight arm: `boss.retreat` off for every row (S5) | new `slbossflat`: one arm group, Amazon and Paladin rows, same pin and seeds | commons (scenario) | `tools/provingground/scenarios/levelfresh.json` | S | amazonandyrow (Verify) | SAFE (arm), default change NEEDS OWNER |
| M5 | Door potion checks equal to SL (none) for Paladin 6 and Necromancer 4 (S6) | sorcdoor, necrodoor (Proposed); new `paldoor` for the Paladin row | bot | `internal/boss/encounters.json` | S | palrepl | SAFE (data), the Paladin row NEEDS OWNER (it earned with 6) |
| M6 | Vendor gear shopping by tier with a gold reserve (G4) | new `slshop`: the town buys a tier-better wearable from the open vendor when gold minus cost stays above 10 000 / 20 000 / 30 000 (two-class test: Amazon bow, Paladin armour) | hero | `internal/town/shop.go`, `internal/leveler/shop.go` (bot, a second card) | M | gswtsl | NEEDS OWNER (ADR 0004 says no early vendor gear) |
| M7 | Potions from the newest act's town (T4) | potionact (To Do, TASK-1908): wire `PotionActFor` | hero | `internal/town/potionact.go`, `internal/town/chores.go` | S | none | SAFE |
| M8 | Remaining road floors off (S10) | new `slroadfloors`: `route.roadFloorsOff` 1 as default, or drop the life floors from `admission.json`; act2slfloors (Proposed) for the Act 2 rows | bot | `internal/plandata/admission.json` | S | upfloor (Verify) | NEEDS OWNER (default change) |
| M9 | Paladin SL drink row and Sorceress rejuv 50 (S1) | new `slpaldrink`: `drink {lifePct 75, manaPct 55}` on the five Paladin profiles; a `rejuvPct` field on `DrinkRule`, Sorceress 50 | hero | `internal/combat/classdata/profiles.json`, `internal/combat/drinkrule.go` | S | goalpatch (Proposed) | NEEDS OWNER for the Paladin (its earned kills ran on 55), SAFE for the Sorceress |
| M10 | Attack bands equal to the SL per-level table, all classes (B7) | slband-ratchet (Proposed) and the class band cards | hero | `internal/combat/classdata/profiles.json`, new test | M | none | SAFE (test), band changes need arms |
| M11 | Merc gear by SL tiers (G6) | new `slmercgear`: score merc items with the SL merc weights, replacing the U judgments | hero | `internal/merc/gear.go` | M | gswtsl | SAFE (data plus test) |

### Tier 2 (medium)

| # | Item (rows) | Proposed card | Lane | Owns | Size | Depends on | Flag |
|---|---|---|---|---|---|---|---|
| M12 | Tristram repeat in Normal under clvl 12 (Barbarian 6) or while broke, with the 14-point clear (1.1 row 4, D3) | new `sltristfarm`: a farm row with SL's predicate | bot | `internal/plandata/farm-runs.json` | S | none | SAFE (data) |
| M13 | Countess while runes are missing (Tal and Eth, or Stealth) or broke (1.1 row 6, D2) | new `slcountessrunes`: stop rule on the Countess farm row | bot | `internal/plandata/farm-runs.json` | S | none | SAFE |
| M14 | Approach clear on fixed points before Andariel, always (S9) | new `slapproach`: encounter rows carry the approach clear for every class; read why the Druid run skipped `outer-clear` first | bot | `internal/boss/encounters.json` | S | none | SAFE |
| M15 | Potion lock as SL: no heal while one works, no emergency exception (S3) | new `slpotlock`: `potionEmergencyPct` 0 as one arm | commons (arm), hero (default) | `tools/provingground/scenarios/levelfresh.json` | S | none | SAFE (arm) |
| M16 | Town-portal line 35 and crowd portal rule (S4) | new `slportal35`: one arm with portal early 35 and the crowd portal rule off | commons | `tools/provingground/scenarios/levelfresh.json` | S | none | SAFE (arm) |
| M17 | Low-gold pickit (G12) | goldfloor (Deferred, TASK-1907): un-defer | hero | `internal/loot/rules.go` | S | none | SAFE |
| M18 | `brokeAf` and `Check.Gold` thresholds drive the Act 1 gold farms (G13) | brokefarm (Verify) follow-up `slbrokefarms`: Blood Raven, Tristram, Countess rows read the same broke line | bot | `internal/plandata/farm-runs.json`, `internal/plandata/progression-normal.json` | S | brokefarm | SAFE |
| M19 | Resist potion upkeep in town (T7) | new `slresupkeep`: buy and drink thawing or antidote when resist is under 75 and gold over 10 000, refresh under 5 minutes left | hero | `internal/town/chores.go`, `internal/supply/profiles.json` | S | none | SAFE |
| M20 | Duriel thawing and lazy part fetch with 5 retries (1.2 row 21, S11) | act2thawing, act2retry5 (Proposed) | bot | per card | S | Act 2 plan doc | SAFE |
| M21 | Kite where SL does (Amazon) and not where SL does not (Sorceress, Druid) (B10) | amakite, sorckite-arm, drustartband-bot (Proposed) | hero / commons | per card | M | none | SAFE (arms) |
| M22 | Runeword making for the SL Normal targets (G8) | new `slrunewords`: the bot makes Stealth and Ancient's Pledge when it owns the runes and a base | hero | `internal/advisor`, `internal/town` | M | none | NEEDS OWNER (gear policy, class E part) |
| M23 | Precast on area entry and after town (B8) | new `slprecast`: check that upkeep buffs are cast on area entry; if not, add it | hero | `internal/combat/skillrows.go` | S | none | SAFE after the read |
| M24 | Charms (G7) | new `slcharms`: keep the best small, large and grand charms by SL charm score | hero | `internal/leveler` is bot; `internal/gearscore` hero | M | gswtsl | SAFE (data plus test) |
| M25 | Chore order: shop and equip after buying, respec last (T1) | new `slchoreorder` | hero | `internal/town/chores.go` | S | slshop | SAFE |
| M26 | Stat order arms (B6) | slstat-arms (Verify) | commons | scenario rows | S | none | SAFE |

### Tier 3 (low or later)

| # | Item | Proposed card | Lane | Owns | Size | Depends on | Flag |
|---|---|---|---|---|---|---|---|
| M27 | Countess: clear every level on the way to her under clvl 15 | `slcountessclear` | bot | `internal/boss` or the area plan | S | M13 | SAFE |
| M28 | Clear-until-level grinds in Den and Blood Raven (S12) | `slearlygrind` after a read of the level plan | bot | `internal/plandata/progression-normal.json` | S | none | SAFE |
| M29 | Andariel cure: 10 and only when poison under 75 (S8) | slantidote8 (Proposed) re-scoped | bot | `internal/boss/encounters.json` | S | none | SAFE |
| M30 | Stamina potions in Act 2 and 3 towns; Barbarian under clvl 18 (T8) | `slstamina` | hero | `internal/town/chores.go` | S | none | SAFE |
| M31 | Merc watch off in boss fights (T13) | read first, card only if a mid-boss merc trip exists | bot | `internal/bot` | S | none | SAFE |
| M32 | Nightmare merc swap to the wanted aura, strip the temp merc's gear (T11) | mercplan idea (deep read card 1906) | bot | `internal/plandata/act2plan.json` | S | none | SAFE (Nightmare only) |
| M33 | Belt layouts and `MinColumn` per class (T5) | barbbelt (Proposed), beltroad (Verify) follow-ups | bot / hero | per card | S | none | SAFE |
| M34 | Final-build respec on owned gear (B4) | respecgear (Verify) | bot | per card | S | M3 | SAFE |
| M35 | Rune stop rules for Nightmare and Hell (D2) | part of M13 | bot | `farm-runs.json` | S | M13 | SAFE |
| M36 | Normal repeat farms of Tombs (D3) | Act 2 plan doc | bot | `farm-runs.json` | S | none | SAFE |
| M37 | Normal repeat farms of Travincal under 25 and Mephisto while gold is low (D3) | none now | bot | `farm-runs.json` | S | unfreeze | FROZEN |
| M38 | Diablo repeat in Normal under clvl 35 (D3) | none now | bot | `farm-runs.json` | S | unfreeze | FROZEN |
| M39 | Act 3 order: temple runs instead of Lam Esen alone, no Gidbinn chain, bird only on drop (D5) | none now | bot | `data/questboard/act3.json` | S | unfreeze | FROZEN |
| M40 | Boss cures for Mephisto, Izual, Hellforge, Diablo, Ancients, Baal (1.6) | none now | bot | `internal/boss/encounters.json` | S | unfreeze | FROZEN |
| M41 | Ancients reroll by leaving and re-touching the altar; fight config (buffers 15, chicken 10, no town check) (1.5 row 38) | none now | bot | `data/questboard/act5.json`, `internal/boss` | M | unfreeze | FROZEN |

Expected value ranking inside Tier 1 (U, my judgement from the probe studies): M8 (the Sorceress road floor cost half a night), M6 and M2 (the Amazon starved on gear), M4 (the Amazon retreat loop), M1 and M3 (builds), M7 (only after Andariel), M5, M9, M10, M11.

## 4. Not aligned for a reason other than N: the owner decides each

Patch drift (P): **none found.** KS targets 1.14d (`README.md:160-164`, V), its skill and item ids are the 1.14d ids our tables carry (S deep read 5), and our repo has no patch note that changes a value SoloLeveling relies on (the only patch note cited in our docs is 1.13's respec, which SoloLeveling uses as we do, `docs/design/respec-2026-11-30.md:18`, V). Potion values: our potion model and the Akara stock come from the 1.14d game files (S potiontier finding 3); no patch moved them after SoloPlay's target. So under the owner's rule no current difference is an accepted disagreement by itself.

| # | Difference | Class | Evidence | Still stands? (my reading, U) |
|---|---|---|---|---|
| O1 | Resist cap 175 for every difficulty in the gear score | B | SL `DynamicTiers.js` line 229 (S deep read 2.5) and S derivation section 2 | yes: a Normal hero gets resist headroom it cannot use |
| O2 | The "cannot be frozen" bonus overwritten | B | SL `DynamicTiers.js:189-190` (S deep read 2.5) | yes: copying the bug changes nothing useful |
| O3 | Holy Bolt treated as non-magic against magic immunes | B | SL `AttackOverrides.js:26-33` (S deep read 2.4) | yes for non-undead immunes |
| O4 | Respec only on `charlvl ==` respecOne | B | SL `Quest.js:379-405` (S deep read 2.6) | yes: use `>=` (respecgear) |
| O5 | Our chicken 25 / 30 with a softcore reflex against SL's 10 leave-game | E | `docs/knobs.md:89` (V); owner 2026-12-14 (S safetybands) | owner's call: offline leaving the game is possible too, so the reason is the idle product, not the game |
| O6 | Never step down a difficulty | E | `docs/diffready.md` (S); KS has no step down either (V 815-840) | moot: aligned with KS, only SL steps down |
| O7 | Difficulty step needs the owner's go | E | `docs/diffready.md` (S) | owner's call |
| O8 | The player decides gear (`resource.gearDecisions` 0) and imbue and sockets | E | `docs/knobs.md:552` (V), decisions.md:189 (V) | owner's call; measured runs already set 1 |
| O9 | No early vendor gear (ADR 0004) | E | decisions.md:45 (V) | owner's call; it blocks M6 |
| O10 | No gambling | E | decisions.md:89 (V) | low value either way |
| O11 | Pack buffer withdrawn (D5) | H | 8 to 15 deaths of 24 seeds (S synthesis 0.2); our drink loop lacks SL's potion-state lock (S3), so equal buffers spend differently | re-test after M15 |
| O12 | Board knob `quests.andarielGateLevel` 11 kept by D1 | N with a decision | decisions.md:275 (V) | no patch reason: owner question 1 |
| O13 | Stricter act gates in general | was N | now "none" for all seven (`actgates.json:37`, V) | resolved, except O12 and the door checks (M5) |
| O14 | Death handling and corpse runs | E | SL restarts; we keep the hero (AGENTS.md CRUTCH and earned rules) | stands: not comparable |
| O15 | Engine timing, packet casting, `getIntoPosition`, `MaxAttackCount` | H | all seven 2026-12-21 audits, "not comparable" (S synthesis 4.11) | stands |

Where SoloLeveling is wrong or stale for 1.14d offline, deep read section 5 (S): Battle.net features (muling, ladder, ping), end-game items out of reach in Normal 30, the 175 cap and the overwrite (O1, O2), no readiness check (now adopted by owner choice), softcore chicken 10 (O5), and builds that are one player's choices with no published kill or death data.

## 5. Owner questions

1. The board knob `quests.andarielGateLevel` 11 has no patch reason (O12). Drop it to SoloLeveling's none, keeping the game's own boss floor?
2. Vendor gear (M6) needs ADR 0004 "no early vendor gear" lifted for the bot when it decides gear. Lift it for `resource.gearDecisions` 1?
3. Turn the respec on (M3): the hero respecs at SoloLeveling's per-class level into the Leveling build, which changes every class's skills from clvl 19 to 32. Go, after one earned replication per class, or keep it dark?
4. Flat boss fights (M4): run one arm with the staged retreat off for every row, the Paladin included, and flip the default if it kills at least as often?
5. The class E list (O5, O7, O8, O10): keep each as a product rule, or align to SoloLeveling (leave the game at 10 percent, advance difficulty without a go, the bot uses imbue and gambles)?

## Appendix: files read this run (V)

KS: `libs/SoloPlay/Functions/Globals.js:100-249, 417-886`; `TownOverrides.js:100-209, 678-1133`; `Mercenary.js:32-62`; `config/Amazon.SoloPlay.js:25-42` plus grep lines; `Scripts/den.js`, `bloodraven.js`, `tristram.js`, `countess.js`, `smith.js`, `andariel.js` in full; grep of the other 23 scripts for town, potion, waypoint, kill and quest calls; `BuildFiles/paladin.HammerdinBuild.js` grep; `CubingOverrides.js` grep; `README.md:160-165`. Ours: `data/questboard/act1.json` to `act5.json` (chain ids and requires), `internal/plandata/actgates.json` (lines 2-37), `internal/boss/encounters.json` (rows), SL Start build JSON keys, `internal/plandata/farm-runs.json` (run names), `admission.json:2-14`, `docs/knobs.md` (lines cited), `docs/decisions.md` (lines cited), `internal/merc/gear.go:1-15`, `internal/town/potionact.go:9-12`, `internal/town/chores.go:396`, the open card list (grep of `backlog/tasks`), lane checks. Prior docs listed in "Sources".
