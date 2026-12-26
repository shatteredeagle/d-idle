# Verify backlog sorted by proof class (2026-12-26)

> status: current, 2026-12-26. Read-only classification, nothing was run (no game, lab or go test). Every class below is **J** (judgment from title, description, criteria, live_check and result of the card on `origin/main` at 3219e947cd) unless a card says it outright; the only card-stated class is the differential on TASK-710. Cards flagged **U** are guesses (thin or empty live_check, or title only). Source list: `grep -l "^status: Verify" backlog/tasks/*.md` (V, 347 cards).

Classes: **E** engine fact (game.exe 1.14d rule; the decomp oracle, `tools/emu/*.py`, could prove it without a live arm), **L** bot logic (rig test plus assert evaluator on stored Earned arms, `tools/provingground/asserts/`), **O** outcome (rates, deaths, time, gold; Earned arms plus shared control), **N** never closable by oracle or arm (process, platform, UI, owner-read, frozen or deferred). Two letters (LE) mean the card holds a bot rule resting on an engine fact: the E part is the oracle question, the L part still needs the rig.

## 1. Summary

| Class | Cards | Of which U (guess) |
|---|---|---|
| E | 21 | 2 |
| LE | 23 | 7 |
| L | 184 | 20 |
| O | 56 | 3 |
| N | 63 | 3 |
| **Total** | **347** | **35** |

Oracle reach: E plus LE = 44 cards (13 percent) have an engine question; the oracle closes only the E part. Only E cards can close on the oracle alone, and even those still need a card-level result line saying the claim is engine-proven, not played (J). Most Verify cards (L, O) are decided by the bot, not by the game, so the oracle is not the main lever; the stored-arm assert evaluator is.

## 2. Class E: engine fact

| Card | Task | Title | Class | Reason / oracle question |
|---|---|---|---|---|
| sensestarget | 186 | d2d source never sets Snapshot.Hovered, so the minimap target bar never shows | E U | d2d never sets the hovered-unit field; the fact is what the game stores for hover. Q: What does game.exe keep as the hovered/targeted unit (the unit the minimap target bar reads, UI hover unit global) and can it be set without mouse input? |
| cain45 | 639 | CAIN-4/5a cairn stones solver and the Tristram portal | E | cairn stone solution comes from level generation. Q: Which stone order/positions open the Tristram portal in the Stones of Jordan-like Cairn Stones quest (the object state machine in D2Game, seeded by level seed) and is the order derivable from a seed? |
| countess3 | 710 | Countess found from the fork''s monster-preset read (debug levelmonsters) | E | card names a differential: fork debug levelmonsters vs game preset read, 0 differences. Q: Where does game.exe place the Countess preset monster in Forgotten Tower level 5 (level preset monster list, D2Common drlg) and does the fork levelmonsters read equal it? |
| skillhand | 1040 | cmd skill sends the hand the game reads | E | which hand/skill slot game.exe reads for a cast issued by cmd skill (Zeal/Smite). Q: Which skill slot (left/right hand) does the cast path in D2Client/D2Game read when a skill is selected with `cmd skill <id> x y -1 1`, and does Zeal/Smite swing use it? |
| imbueslot | 1608 | weigh the Smith imbue slot choice by class | E | which slot the Charsi imbue picks and what the game allows is a quest/item rule. Q: Which item slots/types can Charsi`s imbue reward apply to in game.exe (quest reward item rules) and what is the default slot choice? |
| monrange | 1732 | treat Fallen Shamans, Dark Stalker and other blank-rangedtype | E | which monsters shoot is monstats rangedtype/AI. Q: Which monsters (Fallen Shaman, Dark Stalker) have blank rangedtype in monstats.txt but ranged behaviour at runtime (AI function, missile)? |
| monkite | 1734 | kite and step-back rules assume monsters that can be out-walked | E | runner monsters are a monstats Run-column fact. Q: Which monsters have a nonzero Run speed in monstats.txt and what is their effective speed vs the hero walk/run speed (D2Common speed calc)? |
| act2threat | 1872 | Act 2 runners and shooter peak: runnerAIs lists Act 1 AIs only, ShooterPeak reads percent  | E | which Act 2 monsters run is monstats data plus AI. Q: Which Act 2 monsters have monstats.txt Run set (and which AI function drives shooter behaviour) so the runnerAIs list matches the game? |
| durielaura | 1876 | Duriel ColdAura step-away uses a life percent and radius 7, the aura is on from the first  | E | Duriel cold aura reach and effect. Q: What is the radius and per-tick effect of Duriel`s Holy-Freeze-like aura (skills.txt/monstats for the aura skill) and does it need a life percent trigger? |
| navact25 | 10100 | transition tables for Acts 2 to 5 from the game tables, with the | E | transition tables for Acts 2 to 5 come from the game level tables. Q: Which level warps/exits (levels.txt Vis/Warp, DRLG exit tiles) connect areas of Acts 2 to 5 and where are the exit tiles per seed? |
| hopreview | 29950 | offline review of the Act 1-2 and 2-3 hops, failure tests, kill-to-sail drill row | E | act hop gate is a quest-state bit rule. Q: Which quest-word bit (Act 1 bit 0 for Warriv boat) gates the Act 1 to 2 travel in game.exe, and does the travel work without a Talk click? |
| padfix | 36101 | Arcane Sanctuary pad hop handles all four pad classes, twin and jump from the pad | E | Arcane Sanctuary teleport pad linkage is a level/object rule. Q: Which pad object leads to which pad (target tile/room) in the Arcane Sanctuary and what are the four pad classes and their jump rules (object/teleport handling in D2Game)? |
| w-hop | 42300 | W-HOP: act hop gates on quest bit 0 of the live difficulty, never clicks Talk (HELD until  | E | act hop gate is a quest-state bit rule. Q: Which quest-word bit (Act 1 bit 0 for Warriv boat) gates the Act 1 to 2 travel in game.exe, and does the travel work without a Talk click? |
| w-mercprice | 56901 | hire gates use the real hire price by act and level | E | merc hire price by act and level is a hireling table and formula. Q: What is the hire cost formula for mercenaries by act, difficulty and character level (hireling.txt/ D2Game hire price function)? |
| resistpen | 57700 | d2d Player.Resist is the displayed value, do not add the difficulty penalty twice | E | whether the displayed resist already includes the difficulty penalty is an engine fact. Q: Does the resist stat read from the player (D2Common stat call) already include the Nightmare/Hell -40/-100 penalty, and what does the UI show? |
| akaraheal | 65215 | free Akara heal before shopping, smaller mana top-up (L1) | E | Akara free heal restores life and mana? NPC heal rule. Q: Does an NPC Heal (Akara/Charsi/Kashya) in game.exe restore both life and mana, free or paid, and is it quest/level gated? |
| amaquiver | 75303 | restock arrows at 40 percent and skip the trip budget for ammo | E | ammo consumption and quiver/launcher rules are item engine rules. Q: Does firing a bow/crossbow consume one quiver unit per shot, can a bow attack with an empty quiver, and what is the quiver quantity/refill rule (D2Game item quantity on attack)? |
| potiontier | 75547 | the shop buys the best healing tier the vendor stocks | E | vendor potion stock by tier and level is a shop rule. Q: Which healing/mana potion tiers does each Act 1 vendor stock at which character level (game.exe shop generation, ilvl)? |
| mercnocurse | 75768 | d2dmerc FillScore takes the no-curse classes from d2.NoCurseFor | E U | which mercs are curse-immune is a hireling/monster data fact. Q: Which mercenary types in hireling.txt/monstats.txt resist or ignore curses (no-curse flag)? |
| portalms | 75790 | bot.portalCastMs and bot.portalWalkMs defaults 3000 -> 2000 | E | town portal cast time is a skills.txt/frame fact. Q: What is the cast time (frames) of Town Portal and the delay after portal open until it can be entered (skills.txt castframe/D2Game portal object)? |
| quivercheck | 75802 | Amazon bow read as launcher without quiver | E | ammo consumption and quiver/launcher rules are item engine rules. Q: Does firing a bow/crossbow consume one quiver unit per shot, can a bow attack with an empty quiver, and what is the quiver quantity/refill rule (D2Game item quantity on attack)? |

## 3. Class LE: bot rule on an engine fact

| Card | Task | Title | Class | Reason / oracle question |
|---|---|---|---|---|
| countess | 699 | walk to her known spawn when the preset and hint fail on d2d | LE | Countess known spawn is a level-preset fact; walk logic is bot. Q: Where is the Countess preset spawn in Forgotten Tower level 5 for a given level seed (DRLG preset)? |
| dlv-upkeep-state | 722 | upkeep driver, state-observed | LE | Holy Shield state observed: differential row names a state and upkeep timing. Q: How long does the Holy Shield state last and what is its refresh rule (skills.txt duration, state table) so the upkeep driver can observe it? |
| navdodge | 1141 | Barracks return opens the door toward the unproven strip; missile-dodge evidence says why  | LE U | missile dodge evidence concerns monster missile behaviour. Q: How does game.exe move and hit with ranged missiles (missile speed/hit check) so a side step avoids them? |
| potgrade | 2469 | in-fight belt refill, several pack potions per panel visit (combat.fightRefillN) | LE | belt click behaviour: shift-click refill, lift of worn belt, column free rules are inventory-panel engine rules plus bot logic. Q: When the cursor holds a potion and the click lands on a belt slot (or on the worn belt rectangle), what does game.exe do (swap, lift the worn belt, reject) and how are belt columns indexed? |
| beltgrade | 2476 | belt takes the best healing grade from the pack | LE | belt click behaviour: shift-click refill, lift of worn belt, column free rules are inventory-panel engine rules plus bot logic. Q: When the cursor holds a potion and the click lands on a belt slot (or on the worn belt rectangle), what does game.exe do (swap, lift the worn belt, reject) and how are belt columns indexed? |
| brokengear | 4300 | a broken worn item rates 0, so a whole piece replaces it | LE | a broken worn item rates 0: durability 0 effect is an item rule. Q: Which item stats stay active at 0 durability (D2Common item stat/durability check) so a broken piece rates 0? |
| beltslotlift | 5420 | belt grade click puts a lifted worn belt back | LE | a click on the belt lifts the worn belt: inventory click semantics plus bot skip rule. Q: When a belt-grade click hits a worn belt, which D2Client inventory handler picks up the belt item instead of swapping a potion? |
| questbot | 7460 | quest talk and hand-in through the d2d quest verbs, clicks as fallback | LE U | quest talk by verb vs click is an engine path; mostly bot logic. Q: Does the quest verb in d2d invoke the same D2Game quest-talk handler as an NPC click (same quest word effects)? |
| imbuepick | 8601 | an item-service pick the game ignores is retried from a fresh read of the pack | LE | item-service pick the game ignores: engine ignores pick under conditions, bot retries. Q: Under what conditions does game.exe ignore an NPC item-service pick (imbue choice) and require a fresh pack read? |
| strfloor | 25755 | the app allocator applies the class Strength floor (body armor wearable) | LE | Strength needed to wear body armor is an item table fact. Q: What are the strength requirements of body armors (armor.txt reqstr and the hero Str by level) so the class Strength floor wears armor by clvl 8? |
| act2chain | 46900 | Act 2 chain bot fixes (tomb hint, chest look-then-click) | LE | which tomb holds the Staff orifice is a level-generation fact; the hint is bot data. Q: How does game.exe choose the real Tal Rasha tomb among the seven (level seed rule) and what does the tomb hint equal? |
| ladderrw | 74791 | items.ladderRunewords defaults ON (owner decision 2026-12-16) | LE U | ladder-only runewords are an engine gate. Q: Which runewords are ladder-only in game.exe 1.14d (runes.txt ladder flag) and are they creatable in offline play with d.idle mode? |
| sr-p0-merge | 74969 | P0 merge the d2d fork line with upstream main (plan section 4 P0) | LE U | Tyrael door drill: scenario runner merge; engine door rule. Q: What opens Tyrael`s door in the Pandemonium/Act 4 sequence (quest-state bit gate) in game.exe? |
| liferespawn | 75021 | life-zero-alive tolerates a respawn | LE U | respawn timing after death is an engine rule. Q: How many frames after a death does game.exe set life above zero and mark the player alive (respawn sequence in D2Game)? |
| portalclick | 75029 | find why the town portal click is dropped (portalfix AC2) | LE U | why a portal click is dropped: portal object click rules. Q: When does game.exe ignore a click on a town portal object (range, state, cast lock, ownership by player)? |
| drinkgate | 75186 | no second healing or mana potion within the spacing window across | LE U | spacing between potion drinks is a game cooldown/animation fact. Q: Is there a minimum spacing between two potion drinks in game.exe (quaff animation/lock) and what is it in frames? |
| beltrepair | 75275 | free an over-plan healing column so mana regains its columns | LE | belt click behaviour: shift-click refill, lift of worn belt, column free rules are inventory-panel engine rules plus bot logic. Q: When the cursor holds a potion and the click lands on a belt slot (or on the worn belt rectangle), what does game.exe do (swap, lift the worn belt, reject) and how are belt columns indexed? |
| barbduals | 75305 | Barbarian wears a second one-hand weapon in the off-hand | LE | dual-wield for Barbarian is an item-slot/skill requirement. Q: Which weapon pairs may a Barbarian wear in both hands for Double Swing (itemtypes, left-hand allowance) and what makes Double Swing castable? |
| beltmp | 75337 | belt repair frees a mana column for the caster | LE | belt click behaviour: shift-click refill, lift of worn belt, column free rules are inventory-panel engine rules plus bot logic. Q: When the cursor holds a potion and the click lands on a belt slot (or on the worn belt rectangle), what does game.exe do (swap, lift the worn belt, reject) and how are belt columns indexed? |
| beltgrade2 | 75339 | belt grade path stops clicking the belt rectangle | LE | belt click behaviour: shift-click refill, lift of worn belt, column free rules are inventory-panel engine rules plus bot logic. Q: When the cursor holds a potion and the click lands on a belt slot (or on the worn belt rectangle), what does game.exe do (swap, lift the worn belt, reject) and how are belt columns indexed? |
| barbduals-wire | 75341 | ChooseGear puts SecondWeapon in the left hand | LE | dual-wield for Barbarian is an item-slot/skill requirement. Q: Which weapon pairs may a Barbarian wear in both hands for Double Swing (itemtypes, left-hand allowance) and what makes Double Swing castable? |
| shopsecondweapon | 75404 | shop planner buys and keeps the second weapon | LE | dual-wield for Barbarian is an item-slot/skill requirement. Q: Which weapon pairs may a Barbarian wear in both hands for Double Swing (itemtypes, left-hand allowance) and what makes Double Swing castable? |
| beltskip | 75425 | skip a unit whose click lifted the worn belt in later chores | LE | belt click behaviour: shift-click refill, lift of worn belt, column free rules are inventory-panel engine rules plus bot logic. Q: When the cursor holds a potion and the click lands on a belt slot (or on the worn belt rectangle), what does game.exe do (swap, lift the worn belt, reject) and how are belt columns indexed? |

## 4. Class L: bot logic

| Card | Task | Title | Class | Reason |
|---|---|---|---|---|
| beltplan | 164 | belt plan knob for mixed and mana-only belts | L | live check: drain night with a mana-only or mixed belt hero: run docs/belt-plan.md drill checklist (to |
| questdrill | 198 | live drill for the quest-giving UNSURE items | L | live check: run the checklist in docs/quest-hints.md section Live drill on a lab slot and record each  |
| invui | 212 | inventory page with sell and keep marks, player equip and slot pins | L | live check: follow the live drill checklist in docs/inventory-ui.md on a lab hero: player equip pins t |
| packfight | 233 | melee-profile classes swing instead of backing off when out of mana | L | live check: Paladin with 0 mana in a pack of 6 or more: success = fight.tick lines show action attack  |
| packfight2 | 239 | basic Attack fallback when gear rules out the build skill, fight.tick telemetry | L | live check: Paladin without a shield (build skill refused by gear): success = fight.tick lines logged  |
| cain5b | 643 | CAIN-5b free Cain from the cage and report to Akara | L | live check: cain.cage Paladin 11 and Sorceress 3 with real archers: success = cage opened (quest word  |
| bulkid | 654 | bulk identify, Cain trip planner, mass reveal | L | live check: same Cain drill as TASK-658 (design sections 9 and 11): success = bulk identify Cain trip  |
| bulkid2 | 658 | bulk identify town adapters, scroll path, Ether payer | L | live check: live Cain drill of docs/design/bulk-identify-2026-11-18.md sections 9 and 11 on a lab slot |
| cainfix3 | 680 | scenario-backed Search for Cain bot fixes (ban, crowd, recovery, start priority) | L | live check: cain.chain Paladin seed 11 on a lab slot, three runs: success = GREEN 3 of 3 with the d2bo |
| countess2 | 705 | sound Countess scenario setup (full belt, Sorceress build) and the | L | live check: rerun the Countess scenario pair on the builder with the fire-build Sorceress and the Pala |
| andariel1 | 708 | why Andariel is not offered at clvl 26, and the Monastery road nav | L | live check: Proving Ground row on a lab slot (tools/live.sh d2scenario -id <row>, scenario file tools/ |
| boardprereq | 709 | accepting a chunk accepts its unmet prerequisite chain, a lone | L | live check: Proving Ground row on a lab slot (tools/live.sh d2scenario -id <row>, scenario file tools/ |
| chores2 | 711 | shop buys healing to the route guard kit minimum | L | live check: Proving Ground row on a lab slot (tools/live.sh d2scenario -id <row>, scenario file tools/ |
| pgtaps | 738 | scripted taps and API calls on the virtual clock inside the bot | L | live check: run one board scenario twice with d2bot --scripted-taps FILE on the lab: success = equal D |
| vaultreveal | 778 | pay gold to reveal vault items (the bot buys the scrolls) | L | live check: Proving Ground row on a lab slot (tools/live.sh d2scenario -id <row>, scenario file tools/ |
| bsm7 | 781 | quest board SM kit-belt (the guard kit reads the supply plan under | L | live check: Proving Ground row on a lab slot (tools/live.sh d2scenario -id <row>, scenario file tools/ |
| vaultwire | 791 | d2d wires VaultKeep, equip fresh pack, item mover lockstep | L | live check: Proving Ground row on a lab slot (tools/live.sh d2scenario -id <row>, scenario file tools/ |
| handinbtn | 801 | quest row offers Hand in / Start for awaiting_handin, tapper presses the row''s button | L | live check: Proving Ground row on a lab slot (tools/live.sh d2scenario -id <row>, scenario file tools/ |
| equipswap | 807 | Vault equip swap to the stash, recall-now scenario, Sail east reads | L | live check: Proving Ground row on a lab slot (tools/live.sh d2scenario -id <row>, scenario file tools/ |
| sellall | 816 | Vault Sell all button, two-tap confirm, scope all_sellable | L | live check: Proving Ground row on a lab slot (tools/live.sh d2scenario -id <row>, scenario file tools/ |
| allocfix | 846 | auto-alloc skills before stats, summoner Vit-first, Points page says | L | live check: earned Paladin or Sorceress run from clvl 1: success = the first skill point is spent befo |
| ticklog | 981 | T4 recorded sessions: one tick line per second with the facts, | L | live check: set bot.tickLogSec on one sandbox night, replay it with d2arbiter -follow and document the |
| faultstall | 1035 | the bot keeps making progress under the fault proxy | L | live check: soak row under the mixed fault set on the worker host (night window): success = minute lin |
| auraupkeep | 1037 | Paladin auras run through the upkeep driver | L | live check: Paladin with combat.deliveryUpkeep 1 in an earned drain night: success = `upkeep shadow` l |
| casthold | 1038 | d2d controller hold verb and the fighter casts through the input | L | live check: hidden instance with the forkcaps build, input.planner=1, Paladin holds Zeal: success = lo |
| upkeepcmp | 1039 | shadow mode counts every comparison, not only disagreements | L | live check: sandbox Paladin with combat.deliveryUpkeep 1: success = the minute line carries upkeep=aur |
| palzeal | 1042 | quest skill points spent on grant and the main attack selected by | L | live check: fresh zealot-lite Paladin reaches clvl 12 in an earned run: success = bot log shows last_s |
| prereq | 1047 | the leveler buys missing prerequisites before a planned skill | L | live check: earned Paladin run past clvl 12: success = the leveler buys the missing prerequisite befor |
| cellar3gate | 1084 | Tower Cellar 3 cut-off gate, pocket walk and no_path park | L | live check: capture the real Tower Cellar 3 grid on a lab hero by the checklist in docs/probes/cellar3 |
| navbarracks | 1102 | no route from the Barracks up to the Outer Cloister when the hero starts in the Barracks | L | live check: Proving Ground row on a lab slot (tools/live.sh d2scenario -id <row>, scenario file tools/ |
| cainspin | 1103 | cain.chain seed 11 with bot.portalRetryWaitSec 0 spins on ''run finished'' and is cut by t | L | live check: lab: tools/provingground/run.sh -id cain.chain -class Paladin -seed 11 with tuning bot.por |
| bsmnight | 1106 | board.sm.restart-mid-chain and stop-cascades RED on both classes: | L | live check: lab: tools/provingground/run.sh -id board.sm.restart-mid-chain,board.sm.stop-cascades -cla |
| townnight | 1108 | town.plan stage 4 and 5 REDs of the lab night (route kept the list, Charsi talk not credit | L | live check: lab: tools/provingground/run.sh -id town.plan.one-visit -class Paladin -seed 11; success:  |
| fix1b | 1114 | item flows judged by bytes not unit id, held rule, merc key per | L | live check: sandbox with vault verbs, throwaway hero (copy of a played hero): do a direct Equip, a Car |
| boardsidestart | 1120 | a quest chunk started while the hero stands in a side level parks as gave_up within one se | L | live check: lab: tools/provingground/run.sh -id board.sm.restart-mid-chain -class Paladin -seed 11; su |
| savesafe | 1132 | rolling character file backup, startup repair and disk guard | L | live check: sandbox: copy hero, stop the bot, truncate its .d2s, start; success: 'save repair' in the  |
| replan | 1143 | level-up re-plans once on every target path (poverty, gold order, gear gate) | L | live check: read andyrecert night 2026-12-18 row F run level.fresh-andariel-b-recert-6140 (Paladin see |
| ownerdec | 1144 | owner decisions 2026-11-28 (player-claimed rewards, starter weapon, ticklog text) | L | live check: sandbox, live Questy: passes Akara with the Cain reward pending; success: no reward claim  |
| towerguard | 1327 | mid-route verdict for the 3-mana-potion Forgotten Tower guard | L | live check: earned Paladin run that enters the Countess dungeon (Forgotten T.) with a 3-mana-potion ki |
| vaultclear | 1328 | d2bot ops vault clear and flip.py --clear-vault (old vault | L | live check: sandbox with a copy hero: `d2bot ops vault-clear` and `flip.py clear-vault`; success: old  |
| act2fix | 1539 | open-act gate, class-plan Act 2 floors, tombs slice held back | L | live check: earned Paladin run past Andariel: success: allowedActs offers Act 2 only once its town way |
| stagefix | 1575 | clearinv before staged gear tier, act gate stall log | L | live check: lab: SETUP-EQUIPPED held-out row Paladin T18 seed 101 (tools/provingground/run.sh); succes |
| adaptsave | 1597 | save point in place, corpse guard, adaptive spacing (dark) | L | live check: earned Paladin run with a worthwhile unretrieved corpse at a save point: success: log show |
| navbot | 1643 | nav inference measurement and bot-only nav fixes | L | live check: lab: rerun the nav sweep (docs/probes/nav-sweep-2026-12-03.md seeds) on main with the bot- |
| engagefix | 1650 | melee fights finish: fight completion, no mid-fight cancels, target stickiness, melee back | L | live check: lab: labrun BUILDER --lane long --detach --notify -- tools/provingground/run.sh -dir tools |
| palgatefix | 1817 | Paladin Andariel act gate clvl 18 (T18 kit, merc on, retreat on) | L | live check: Earned Paladin andyrecert row level.fresh-andariel-b-recert, a registered seed, shipping e |
| respecgear | 1905 | respec trigger on owned gear and a greater-or-equal level test (SoloLeveling idea) | L | live check: After TASK-1661 (respecdriver) merges and fills the owned-gear input: a fresh earned run c |
| townbuycure | 2190 | bosscure carry: antidote counts per boss as encounter-row data (Andariel: drink 1 on arriv | L | live check: Earned Paladin andyrecert row, registered seed, shipping engine; success: before the Andar |
| nestdepth | 2240 | a fight started inside a fight on the Sorceress runs: bound the depth | L | live check: d2why -detect over the bot log of an earned Paladin run; success: nested episodes (nested  |
| pinfight | 2241 | pinned fights with 0 attacks: fight in place when wedged | L | live check: d2why -detect over the bot log of an earned Paladin run on a build with pinFight; success: |
| palskills | 2420 | Paladin skill rows, aura conditions and hammer stand spots from the | L | live check: Earned Paladin andyrecert row, registered seed; success: the bot log shows no cast that br |
| wiredeliv | 2440 | call the Kolbot research deliverables (shrines, hammer spots, evasive mask, field stall ru | L | live check: Earned Paladin run; success: `shrine used` appears at least once per game with a shrine se |
| corpseretrieve | 4010 | corpse decision by level reach, per-spot run limit, gear-first run, honest retrieval check | L | live check: Earned Paladin run with deaths; success: at least some `corpse attempt` lines show retriev |
| monkgate | 4163 | Monastery Gate deaths: fight before the retry wait of a failed field | L | live check: Earned Paladin run through Monastery Gate; success: no death within seconds of the arrival |
| parkletgo | 4910 | the quest board releases a parked chunk after a short wait and | L | live check: Earned Paladin run where a quest chunk parks and waits; success: after quests.parkReleaseM |
| andykit | 5430 | Andariel gate chores buy the antidotes the gate checks | L | live check: Earned Sorceress andyrecert row (only run 6118 exists, a3f2e9006, RED); success: before th |
| casterrestock | 6110 | gate kit short in the field holds for gold, then walks home to restock; caster mana floor  | L | live check: Earned Sorceress andyrecert row (only run 6118 exists); success: a gate kit short in the f |
| questdrink | 6450 | a failed quest board step spends its time in a watched pause, so the hero drinks during qu | L | live check: Earned Paladin run with a failed quest step (for example Tools of the Trade at Catacombs L |
| stopstartunpark | 6520 | a player Start lifts the task executor block | L | live check: Earned Paladin or scenario tapper run: Stop on a chunk, then Start; success: the chunk run |
| farsidetp | 6850 | a walk out blocked by a shut door of the neighbour level leaves by town portal at once | L | live check: Earned Paladin run through the Inner Cloister; success: a `door_far_side` failure is follo |
| rewardheal | 7020 | a pending quest reward never blocks town healing or any service chore | L | live check: Earned Paladin run with a pending quest reward in town; success: the hero heals, shops and |
| rewardpaid | 7200 | the feed says when a town service paid a pending reward in passing | L | live check: Earned Paladin run: a town chore run pays a pending reward in passing; success: one feed l |
| builddrift | 8330 | every hero stays on its build table (held points, free start skill, build-drift invariant) | L | live check: Triage first: the runtime invariant fired in an Earned Paladin run. In the bot log of leve |
| gameclock | 8417 | boss slices and bounded fights on game time in the lockstep lab | L | live check: In an Earned run that reaches the Andariel boss runner (Paladin or Sorceress row of andyre |
| navid | 8560 | a breakable barrel found by preset gets its unit id, so the sealed gate opens | L | live check: An Earned run that crosses Tower Cellar 3 to 4 (barrel-sealed gate): grep the bot log for  |
| navexec | 9610 | one transition executor with a single obstacle handler (Act 1 table) | L U | no live_check text; classified from the title only |
| corpseidea | 11400 | five corpse-retrieval prior-art ideas in the bot | L | live check: Ideas 1 to 3 and 5 are still unseen live. Death summary (idea 4) is verified live: 'death  |
| earnedsave | 22600 | Andariel row that starts from the earned Sorceress before_andariel save | L | live check: Run row arena.andariel.sorceress.from-earned-save (seeds 3600-3607) on the lab d2d, first  |
| qwait | 25769 | guard refusals hold the quest instead of giving up | L | live check: earned andyrecert drain night: bot.log has 'quest board: hold needs_potions' followed by a |
| vaulttab | 25771 | per-tab Identify all and Sell all, manual Tidy, earned auto Tidy | L | live check: vault ledger move lines after a manual Tidy on an earned hero and the town-visit tidy log  |
| resistown | 26411 | the board''s resist floor is read from the code gate | L | live check: Nightmare hero: board reason reads 'have a weak resist (<res> resist N after the Nightmare |
| placerwire | 27312 | wire Keeper.Placer and Footprint in production (player chain) | L | live check: row vault.placer-player-chain (TASK-27380) run live GREEN with writes after start 0: an Eq |
| placerlive | 27380 | live drill row for the vault player chain (displaced piece, stowed charm, Tidy 0 moves) | L | live check: night window: tools/provingground command in docs/probes/placer-live-2026-12-10.md for row |
| whywait | 47500 | say why a held story quest waits (road guard clvl floor) | L | live check: GET /api/glance on a hero held below the Monastery level: needs row id training:<quest>, k |
| bosscap | 50901 | cap boss purse and merc revive gold on a failing optional quest | L | live check: earned run where an optional quest fails 12 slices: log line 'quest board: gave up spendin |
| mercplayer | 52400 | mercplayer2: merc.autoHire gate, merc:dead row, claim errand trip, Andariel word check | L | live check: earned Act 2 run with merc.autoHire off by default: needs rows merc:dead and merc:claim on |
| bosscapneeds | 53600 | needs-you row when the bot gives up on an optional quest | L | live check: same trigger as TASK-50901: GET /api/glance has needs row quest:gaveup:<id>; Try again lif |
| w-rogue | 53601 | name the gate when the free Rogue claim is blocked | L | live check: earned drain night: bot.log line 'merc: free rogue claim blocked' carries a gate=<reason>; |
| w-hirereader | 56700 | Offers() reads the hire window rows from the d2d menu verb | L | live check: capture of a full hire window through the d2d menu verb with aura and rows 8 to 10 (box 2) |
| w-brcount | 58700 | Blood Raven attempts ended by the hero''s own safety exit count | L | live check: earned drain night: a Blood Raven run cut by a safety exit counts as an attempt (attempt l |
| orderproof | 67605 | regression test that the rig cleanup joins the feed loop | L U | no live_check text; classified from the title only |
| splitpromote | 74334 | runs stopped after a split record writes_after_start so d2splits promote accepts them | L | live check: d2splits promote the act2_entry snapshots for both classes from a run stopped by D2SCEN_ST |
| tidy019 | 74356 | loot.rulesEngineLate defaults to 1 (tidy stage on) | L | live check: earned run with loot.rulesEngineLate 1 (the default): success = tidy chore stash and drop  |
| casterband | 74375 | caster farm band Tamoe 14, Pit 1 16 (life 140), Pit 2 18 or 170 | L | live check: next earned night run: success = farm band pick log line with id caster_*_late (Tamoe 14-1 |
| mercfieldsbot | 74643 | the merc view carries name, level, lifePct and kind as Go | L | live check: earned or lab run with a merc alive: GET /api/merc (wire exposure in TASK-74644); success: |
| brokehero2 | 74821 | a hero with no town portal and gold below the kit is not sent to a | L | live check: earned row with a hero that has no portal scroll or tome and gold under resource.recoveryK |
| beltroad | 74998 | town.beltTrigger default 1, the SoloLeveling road kit (empty belt | L | live check: earned night row, grep bot.log 'town trip' reasons; success: a trip only on an empty belt  |
| drinkC | 75005 | rejuvenation potion line 35 to 40 (SoloLeveling parity) | L | live check: earned Paladin row, grep 'potion: drinking' lines for rejuvenation; success: rejuvenation  |
| corpsefix | 75006 | corpse pickup reports taken only when the body is gone, pending | L | live check: earned row with a Paladin death: grep 'corpse: recovered in town' vs 'not found in town, g |
| skillkey | 75007 | a skill learned mid-game is usable on d2d without a pseudo key | L | live check: earned Paladin or Sorceress row where a buff/summon skill is learned after prepare: succes |
| sorcattack | 75014 | Sorceress casts Fire Bolt about half the time though Charged Bolt | L | live check: earned Sorceress row clvl 6 to 12: count Charged Bolt vs Fire Bolt casts in bot.log; succe |
| restockloop | 75016 | failsafe for the endless npc visit failed loop in Restocking | L | live check: earned row that ends in self-pause after 8 deaths: success: bot.log shows no endless 'npc  |
| sldrink | 75017 | SoloLeveling drink thresholds as per-class profile data (Sorceress | L | live check: earned Sorceress row on sololeveling_sorceress_start: success: bot.log potion drink lines  |
| portalfix | 75028 | a town portal opened by the safety decision must be entered, not fought through | L | live check: next earned Sorceress lab run on the Monastery and Catacombs cell: count deaths that follo |
| replanboard | 75052 | one level re-plan per level on the board and hold paths (cancel storm) | L | live check: next earned or zero-write lab run of either class: count 'action cancelled: re-plan why=ch |
| fkverbfiles | 75130 | fork verbs live in fork-only files | L | live check: dxwirelive passes and the fork verb tests pass, wire unchanged (box #2 of the card) |
| bosstry | 75158 | count a boss try only when the hero enters the boss area, not at | L | live check: Seed 6186 replay on a pin containing bosstry (merge 1069e6e966; the running arms RT6186-RT |
| repairgold | 75165 | a repair in a town visit may not spend the gold of the town portal | L | live check: Seed 6186 replay on a pin with repairgold (merge 4d7ea5b909; in the running arms RT6186-RT |
| brokefarm | 75173 | a hero under the kit line farms the best area it can survive and | L | live check: Seed 6186 replay: zero \"dead\" in areas 33/34/35 while \"route waive fire\" is active, an |
| tpbuyfirst | 75180 | a hero that needs a portal scroll and can pay for it buys the | L | live check: Arms that repeat the RK6186C shape on a pin with tpbuyfirst (merge 9312f76683): no mode-no |
| bossgoldgate | 75185 | an emergency potion trip does not cancel an active boss run when | L | live check: RT6186-RT6188 (pin fb48b7cfa, running): \"boss trip held\" lines present, boss runs cancel |
| bosstriplog | 75188 | one rate-limited info line per boss-run emergency trip held by | L | live check: First arm on a pin containing bosstriplog (merge c37275e4cd): one \"boss trip held\" line  |
| necroband | 75217 | ratchet test, plan attack equals profile band for all 12 Necromancer tables, fix the summo | L | live check: planner shadow agree line true from clvl 15 in the earned run |
| shrinemode | 75240 | an object whose mode is unknown (-1) is a candidate for shrineStep | L U | no live_check text; classified from the title only |
| crowdtrip | 75242 | a crowd-abandon town trip that makes no progress is broken after N | L U | no live_check text; classified from the title only |
| stalldump | 75244 | goroutine dumps on the next 1,216 s stall episode | L | live check: next stall episode over 1,216 s: two goroutine dumps 30 s apart, one status read, d2dtrace |
| causefields-bot | 75246 | one cause line per town entry | L | live check: On an earned arm log count lines msg=\"town entry\" against area changes into a town (msg= |
| panel2 | 75247 | fixed-age pre-boss panel in one command | L | live check: lane-lab reads one real arm folder with the command and its numbers match the hand read |
| upfloor | 75263 | drop the caster minMaxLife 100 floor of the underground_passage road | L U | no live_check text; classified from the title only |
| manafull | 75264 | after the free heal the town mana top-up must not shrink below the | L U | no live_check text; classified from the title only |
| leavefall | 75265 | a leave verdict that cannot run falls to the next rung | L | live check: lane-lab reads: no repeated unexecuted leave verdicts in the next arm group; deaths per ar |
| causefields-hero | 75266 | emitter and cause on every potion, safety and portal cast | L | live check: lane-lab: in the next arms, every combat potion, safety decision and portal cast line carr |
| threatobs | 75267 | portal guard expected damage bounded by observed damage | L | live check: lane-lab: refused portal casts per vh under 2 in the next arm group; deaths per arm not ab |
| linesgold | 75269 | offline golden of every drink threshold each consumer reads today | L | live check: golden used as the proof for the first drink-source change (the card that moves a Runner c |
| census2-hero | 75271 | census pass P2 (hero): switches that never vary become code | L | live check: commands-only pair identical before/after on two recorded journals (tools/d2ddet/pair.sh - |
| floorback | 75272 | restore the caster minMaxLife 100 floor of the underground_passage | L U | no live_check text; classified from the title only |
| navmerc | 75274 | the navigator's stalled-by-monsters pack must not count the hero's | L U | no live_check text; classified from the title only |
| stallroot | 75279 | a broke hero refused for no town portal must earn gold instead of | L | live check: in the arms' bot logs, no run of 'no town portal' step refused lasts over 60 virtual s wit |
| slgate-none | 75294 | Andariel gate row is none for Amazon, Assassin, Barbarian, Druid, | L | live check: lane-lab: the first earned recert run per class shows the gate reading ready at clvl 11 (c |
| slband-ratchet | 75304 | plan attack equals a profile band for every class and table | L | live check: lane-lab: metric of the card read on the next arm group |
| causefields-portal | 75328 | note the town intent on a fight-loop portal cast | L | live check: lane-lab: share of town entries with emitter=fight/none in the next arm group |
| census2bh | 75331 | graduate the switches that only a test turns off: hero (6) | L | live check: the commands-only pair (tools/d2ddet/pair.sh --compare) is identical before and after, and |
| census2bb | 75332 | graduate the switches that only a test turns off: bot (12) | L | live check: the commands-only pair (tools/d2ddet/pair.sh --compare) is identical before and after, and |
| portalwire | 75334 | wire Fighter.OnTownIntent to Runner.NoteTownIntent so fight-loop portals carry emitter=fig | L | live check: lane-lab: after the next pin, town entries from a fight-loop portal show emitter=fight wit |
| slband-sltables | 75342 | bandratchet covers the sololeveling tables | L | live check: lane-lab: metric of the card read on the next arm group |
| bossrun-cancel-race | 75343 | boss runner cancel races the guard town-portal click | L | live check: an Andariel boss run with no 'd2d portal: context dead, not clicking' line |
| bossrun-elapsed-clock | 75344 | boss run elapsed 4h9m51s for a 90 s run | L | live check: a boss run whose logged elapsed matches its duration |
| stallroot3 | 75349 | a broke hero is not offered hero-gated farm rows behind the closed road | L | live check: a Sorceress at clvl 18+ with no scroll and under 190 gold farms a field it may walk (no 'r |
| census3h | 75352 | census pass P3 hero: one source for each quantity held twice | L | live check: commands-only pair (tools/d2ddet/pair.sh --compare) identical before and after on the same |
| census3b | 75353 | census pass P3 bot: one source for each quantity held twice | L | live check: commands-only pair identical before and after on the same seed |
| jnllean | 75363 | lean command journal mode for scenario runs (pure-read verbs skipped) | L | live check: a Paladin scenario run in lean mode: journalWrites equals the full-mode count and d2ddet c |
| observeonce | 75364 | do not diff a snapshot against itself in observe | L | live check: the minute line counts looks that reused a pointer; the next soak shows no change in XP-fa |
| drinkevents | 75372 | potion: drank log line per drink and drinks per life bin in rowmetrics | L | live check: On a Sorceress group: no hp drink below the 75 line reported by rule runner (rowmetrics -- |
| splitsledger | 75383 | d2splits promote reads Earned provenance from out/ledger.jsonl | L | live check: lane-lab promotes QD6112 with -stopped-ledger and its door run loads the snapshot |
| wirefix | 75385 | replace the differing golden wire blocks, wire the wirecheck verb | L | live check: tools/d2ddet/wirecheck.sh on the worker host against the lab default binary, exit code 0 o |
| stoponfight | 75388 | door bench ends a lost first fight (stop_on boss_killed_or_death) | L | live check: a door run with a death ends within StopGraceS and is recorded died |
| necrogate | 75389 | Necromancer Andariel row stages with an empty kit | L | live check: earned arm level.fresh-andariel-necro-b seeds 2860-2863 on the shipping engine: boss decis |
| kitcountmp | 75393 | kit gate counts pack mana potions like it counts pack healing | L | live check: lane-lab arm group: kitgate-trip lines whose reason is mana potions 0/N while the pack hol |
| amazonassassinrows | 75399 | earned Andariel rows for Amazon and Assassin | L | live check: d2scenario validate passes and one earned Amazon and one Assassin run starts |
| freshgame | 75416 | a corpse pickup is not burned when the fresh game was refused | L | live check: earned run: no 'fresh game ignored' followed by a pickup that gives up (not seen in the 20 |
| tripcancel | 75428 | emergency trip cancel of a boss run, design and fix | L | live check: a necro Andariel arm shows fewer 'cancelled from outside ... town trip due' lines per atte |
| belthprootcause | 75432 | belthp-rootcause: why a Necromancer reaches the Andariel door with 0 healing potions | L | live check: a necro Andariel arm after the fix card shows zero boss decisions with potions 0 while gol |
| doorladder | 75445 | potion-ladder stage variants kit-hp4 .. kit-mid-hp3 in the door | L | live check: lane-lab: the ladder grid runs and door_table.py lists the six kit-* rows |
| econstall | 75450 | rowmetrics --panel counts paused minutes (a frozen Paused hero is a | L | live check: rowmetrics --panel on the SXB6115 log reports paused_min about 2690 |
| itemsreply | 75451 | bot copes with the runner-line items reply (+50% Damage to Undead tooltip line) | L | live check: a runner-line lab run starts with the new d2d and the bot reads items without a parse erro |
| goldenmark | 75452 | wirecheck markers verb-absent-on-shipped and line-reply | L | live check: tools/d2ddet/wirecheck.sh exit 0 on the shipped default and on d2d.cmdfeed-ff1c0d9c-clean- |
| leavefallog | 75461 | log each leave-fall to the next rung | L | live check: an earned run logs 'leave-fall: rung <action>' lines when a leave verdict cannot run |
| notifywire | 75476 | cmd/d2bot creates NotifyAPI, binds the desk and sets Fun.Notify | L | live check: GET /api/notify on a running bot answers 200 with the three events (not 503 off) once a de |
| gsadapter | 75492 | leveler fills the new gearscore Item stats and Hero.Build so the | L | live check: an earned run's gear decision log shows a score that moved by a new term (FCR, IAS, leech, |
| notifyassign | 75493 | cmd/d2bot assigns the persisting notify desk to ladder.notify | L | live check: GET /api/notify on a running bot answers 200 with the events and a POST survives a restart |
| returnfieldwalk | 75515 | returnToField must not take the portal after a refused | L | live check: an earned Amazon 6210 rerun: no 'back to field: walk failed, taking the portal' into a bos |
| amazoncastbug | 75517 | Amazon 6210 run R cast only plain Attack (155400 hits, 1 Fire | L | live check: an earned Amazon rerun logs Magic Arrow or Exploding Arrow skill hits, not only Attack |
| andyhold | 75518 | a closed road makes the Andariel start a hold, not three strikes | L | live check: an earned Sorceress Andariel arm: a Start tap while the Underground Passage road is closed |
| savepointforget | 75519 | forgetGame after a savepoint so the second Save and Exit | L | live check: an earned arm log: relaunchBy savepoint count no longer paired with an extra newgame withi |
| amazonlauncher | 75521 | the leveler slots a bow or crossbow for a class whose build | L | live check: an earned Amazon rerun logs Magic Arrow or Exploding Arrow hits and the equipment lines sh |
| amazonrebuy | 75525 | poverty rebuy also fires when the worn weapon cannot use the | L | live check: an earned Amazon run whose hero wields a melee weapon buys a bow without dying first |
| backfieldhero | 75529 | Town.BackToField refuses a standing portal whose recorded source differs from the wanted l | L | live check: an earned Druid/Amazon rerun logs no 'wanted N, in M' landing after a walk home |
| backfieldbot | 75531 | returnToField walks out when BackToField refuses a stale portal, never lands on the boss f | L | live check: an earned Druid/Amazon rerun logs no landing on Andariel's floor outside a board run |
| amazonrebuybot | 75532 | rebuyDue also sends a non-naked hero whose weapon cannot use | L | live check: an earned Amazon run whose hero wields a melee weapon makes a gear rebuy trip and buys a l |
| gswire | 75533 | leveler adapter for the derived gear-score interfaces and a | L | live check: a gsarm earned arm with leveler.gearScore=2 logs derived gear decisions next to the weight |
| gsarmlog | 75536 | a per-decision gear score log line with both scores (weights and derived) and gear_score a | L | live check: a gsarm arm with leveler.gearScore=2 logs one line per gear decision with both scores and  |
| amazonbowup | 75544 | the sololeveling Amazon upgrades her bow before the first boss | L | live check: an earned Amazon run shows zone entry dmg above 1-4 before the first board run |
| potionpackbelt | 75553 | put the best pack potion tier into the belt | L | live check: an earned Amazon run shows a pack hp2 potion moved into the belt before the first board ru |
| slandgate | 75586 | drop quests.andarielGateLevel 11 (SoloLeveling has none) | L U | no live_check text; classified from the title only |
| slshop | 75589 | vendor gear shopping by tier with a gold reserve, town side (M6) | L U | no live_check text; classified from the title only |
| slpaldrink | 75596 | Paladin SL drink row 75/55 and Sorceress rejuv 50 (M9) | L U | no live_check text; classified from the title only |
| slchoreorder | 75608 | chore order shop then equip, respec last (M25) | L U | no live_check text; classified from the title only |
| act2fix1 | 75707 | act2verify R1 asserts: quest word 9 bit 0 instead of a log text that | L | live check: Rerun act2v.paladin.r1.from-earned-save on the worker host: boss_killed and quest_bits rec |
| act2fix2 | 75709 | quest_bits set_any (any-of mask), R1 rows accept quest word 9 bit 0 | L | live check: Rerun act2v.paladin.r1.from-earned-save seed 6700 judgement: word 0x803e now GREEN on ques |
| townnpcretry | 75734 | re-resolve a town NPC after the level presets load instead of | L | live check: lane-lab reruns an Act 2 R1 row (Druid 6725) and the town chores complete after a chicken  |
| portalstale | 75736 | a stale standing portal return (portal leads elsewhere) walks | L | live check: lane-lab arm shows no 'standing portal leads elsewhere' loop notes across a boss-stage tri |
| loopguards | 75737 | copy the Amazon Andariel loop guards (maxPreAttackRetreats, | L | live check: lane-lab Barb or Necro arm shows fewer pre-attack retreats per Andariel run |
| kitrelaxlog | 75746 | skip the kit relax step and its misleading log when | L | live check: an arm on defaults has no 'road floor is now' lines |
| giveupfix | 75749 | gate refusals and a parked run must not count toward the 3-try | L U | no live_check text; classified from the title only |
| supplyknob | 75766 | dark town.classSupply, per-class supply rows | L U | no live_check text; classified from the title only |
| supplywire | 75769 | bot sites read the belt trigger through town.SupplyPolicy | L U | no live_check text; classified from the title only |
| refuselog | 75781 | portal cast refusal line carries obsKnown, obsDps, static incoming, | L | live check: one paired arm (lab card) reads the new fields at refusal |
| sidecarglob | 75784 | pprof_sidecar2.py globs level*/out only, so act2v and other non-level rows never get profi | L U | no live_check text; classified from the title only |
| stalldump2 | 75788 | goroutine dump while the runner is stalled, not after (SXPR6394) | L U | no live_check text; classified from the title only |
| tspilotlines | 75816 | town entry cause and supply hold lines for pilot 1 | L U | no live_check text; classified from the title only |
| giveupfix2 | 75848 | the colon-form guard refusal 'not ready: route guard (no town | L U | no live_check text; classified from the title only |
| invclock | 75857 | a virtual-clock jump across a game relaunch must not fire | L | live check: an Earned Sorceress arm with deaths and relaunches: zero 'invariant mode-no-exit' with for |
| minuteredfix | 75861 | TestMinuteLineWeaponAmmo needs game tables CI does not have | L U | no live_check text; classified from the title only |
| tspilotfix | 75867 | log_line assert allows an explicit min 0 | L | live check: the next Barbarian pilot treatment runs with zero fights read GREEN on assert 2 |

## 5. Class O: outcome

| Card | Task | Title | Class | Reason |
|---|---|---|---|---|
| levelplan3 | 414 | level plan v3 as per-class data (XP table, survival gates, sim) | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; compare the newest row of docs/probes/firsthour.md (fresh Paladin, 60  |
| zonek | 1135 | the Sorceress margin arm earns 0.36 of the legacy XP with the supply cap on; the hero part | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; lab: rerun the zone5 checklist of docs/survival/zonemodel.md section 8 |
| bossarena | 1547 | boss Testing Ground, field-start boss rows and a one-parameter | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; lab: tools/provingground/bossarena.sh plan then report for one small s |
| sorcfields | 1618 | Sorceress leveler starts a fresh game instead of poor Act 1 fields | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; lab: Sorceress fresh Andariel row (tools/provingground/run.sh -id leve |
| sweepnight | 1632 | standing route sweeps over every Act 1 and 2 quest and area | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; lab: tools/sweeps/nightly.sh -act 1 -n 20 -window 0 -parallel 2 (seeds |
| potpack | 2022 | class and level rows for the pack potion stock (healing and mana) | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; staged tier run, Paladin and Sorceress, before (rows off) and after (r |
| andystage | 2200 | Andariel staging gaps (pull hold, merc potion line 75) | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; Arena or earned Paladin and Sorceress Andariel rows, 8 seeds per arm w |
| farmsched | 2230 | level banded farm schedule table and loader, shipped on (knob leveler.farmSchedule default | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; Proving Ground leveling rows, knob leveler.farmSchedule 0 against 1, 4 |
| slgear | 2560 | gear score equip knob and fresh Paladin to Andariel A/B | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; andyrecert rows level.fresh-andariel-a and -b, registered seeds 2600 t |
| navbridge | 10500 | Teleport hero arrives at stairs gates (no more "already there: | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; An Earned Act 2 run (Sorceress or other Teleport hero) crossing Act 2  |
| gatefloors | 21100 | opt-in treatment that lifts road and Forgotten Tower floors | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; Paired Earned rows level.fresh-andariel-b-nofloor (seeds 2740-2745) an |
| chickenprior | 21300 | opt-in prior-art potion and chicken lines, chicken range to 10, paired earned rows | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; Paired Earned rows level.fresh-andariel-b-chicken (seeds 2820-2825) an |
| necroearned | 21500 | earned Necromancer rows level.fresh-andariel-necro-b and -c (fresh hero to the Andariel ki | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; Run Earned rows level.fresh-andariel-necro-b (seeds 2860-2865) and lev |
| denpair | 22300 | opt-in Den of Evil gate treatments (SoloLeveling clvl 1, SoloPlay clvl 8) and paired earne | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; Paired Earned rows -den1 and -den8 for Paladin and Sorceress (6 regist |
| phase2arms | 25200 | paired earned rows for the keep line and merc revive caps, and the list of phase-2 arms no | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; Paired Earned rows level.fresh-andariel-b-keep / -sorc-b-keep / -b-mer |
| andyrecert | 27520 | G1 recertification of Andariel kills on the shipped engine, 20 control runs | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; G1: the 20 control rows (10 Paladin, 10 Sorceress) through tools/provi |
| past30b | 57300 | clvl 31-45 Nightmare farm bands for Paladin and Sorceress, gated (0.1.9, held) | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; Nightmare run at clvl 38-44 for Paladin or Sorceress: gated farm band  |
| leanloop | 59908 | a lean hero from clvl 13 farms far-below areas | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; run the 0.1.9 recert row for a Normal lean hero (no portal, under 4 po |
| potionA | 71911 | potion policy A, heal-only trips stop burning portal scrolls | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; earned recert run: success = fewer town trips with reason heal-only an |
| deathholdfarm | 75067 | a held level goal keeps farming below the death areas | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; Earned arm with a level goal that reaches MaxDeaths: idle minute share |
| leavetime | 75096 | portal on time left, not on life percent (including while walking) | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; Paired earned arms at combat.leaveTime 1 vs 0 (castGuardMode 3 in both |
| necrorecert | 75218 | earned Necromancer Andariel rows level.fresh-andariel-necro-b-recert (SoloLeveling Start)  | O U | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control |
| manatripgate | 75268 | mana trip fires on the SoloLeveling rule, old 60 gold gate deleted | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; one lightning group on panel2, 14 days: trips per vh, scroll gold boug |
| slantidote8 | 75295 | eight antidotes carried and drunk at the Andariel door | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; lane-lab: one arm group on the earned Andariel run; read poison damage |
| sldrink-one-hero | 75296 | one exported drink-line resolver (profile row, else the | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; lane-lab: metric of the card read on the next arm group |
| sldrink-one-bot | 75297 | the Runner''s drink sites read the same line as the Fighter | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; lane-lab: metric of the card read on the next arm group |
| sldrink-rows | 75298 | SoloLeveling drink rows on the class profiles | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; lane-lab: one arm group (profile rows on vs off, same pin and seeds);  |
| palrepl | 75299 | one earned Paladin replication on the SoloLeveling setup, current tip | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; lane-lab: 5 registered seeds, one pinned tip, earned label (docs/proce |
| sorcdoor | 75302 | Sorceress door potion check equals the board gate | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; lane-lab: Sorceress arm with the row at 1 vs control; attempts started |
| drustartband-hero | 75307 | Druid SoloLeveling attack bands | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; lane-lab: one arm group, kill time per pack. |
| slstat-arms | 75316 | SoloLeveling stat order as a paired arm per class | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; lane-lab: paired arm per class. |
| slmerc-arm | 75317 | Act 1 merc with and without the free Rogue (no default change) | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; lane-lab: one paired arm. |
| slsmall-town | 75319 | stash gold, repair and heal constants at SoloLeveling values | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; lane-lab: one paired arm. |
| necrodoor | 75333 | door potion check equals the board gate for Necromancer and the unscoped row | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; lane-lab: Necromancer, Amazon, Assassin and Druid arms with the door r |
| goalpatch | 75336 | goal.go reads the drink lines through the hero resolver | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; lane-lab arm group: Runner drink lines of Sorceress/Amazon/Necromancer |
| manasupply | 75351 | caster spare mana in the pack, kit gate counts pack mana | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; fresh sololeveling_sorceress_start arm, zero writes after start: kit t |
| doorbench | 75373 | Andariel door bench rows and batch driver | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; run doorbench.sh on the worker host for one doorbench-* key x baseline |
| doorvariants | 75374 | Andariel door bench variant switches (data + applier) | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; run the door bench rows per variant on the worker host (lane-lab): one |
| act1endrow | 75376 | earned Paladin Andariel kills as the Act 1 verdict data | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; a lab row that stops on act1_done word 7 and records area 40 reads GRE |
| doorstage | 75379 | door bench stage writes on a from_save row (bench_stage) | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; run a staged door bench variant (potions-high, merc-on) on the earned  |
| act2entryrow | 75380 | earned Paladin recert row continues past boss_killed to Act 2 entry (word 7, area 40) | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; an earned Paladin run shows the Act 2 entry assert GREEN with writes a |
| doorreconcile | 75386 | door bench branches reconciled, one variants schema and one Go | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; lane-lab runs the full door bench grid from the merged tree on the wor |
| act2row2 | 75433 | Act 2 entry row act2b asserts the landing from the log and the saved word, deaths only in  | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; an earned Paladin run of level.fresh-andariel-b-recert-act2b (seeds 62 |
| doorwins | 75447 | what wins at the Andariel door for the Sorceress (kit first, switches second) | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; lane-lab runs the doorbench arms on 30 registered seeds; potion-kit ar |
| gsarm | 75505 | earned arms compare the derived gear score against the | O U | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control |
| amazonandyrow | 75516 | Amazon-scoped Andariel retreat row in the boss encounter data | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; an earned Amazon 6210 rerun: the Andariel board run no longer retreats |
| amazonrowline | 75543 | Amazon scoped Andariel row back to the evidence line (45/60) | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; an earned Amazon Andariel arm shows retreats later than 51-67 percent  |
| bosskitbudget | 75545 | cap Town Portal spending and keep a boss-kit gold reserve | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; an earned Amazon arm shows fewer economy-stall lines and TP spend belo |
| amazonretreatloop | 75546 | fewer retreats before the first attack and per run | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; an earned Amazon Andariel arm averages fewer than 1.6 retreats per boa |
| darkonecrowd | 75548 | outer clear with the kite on at the Catacombs lair door | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; an earned Amazon arm has fewer Catacombs 4 door deaths than the 9 of s |
| act2rows1 | 75582 | Act 2 R1 rows (Paladin from earned act2 entry save, Sorceress fresh, Sorceress vitfirst co | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; lane-lab earned runs of the R1 rows on seeds 6700-6707, writes after s |
| act2rows2 | 75716 | Act 2 R1 fresh rows for Necromancer, Barbarian, Amazon, Assassin | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; scenario validate plus first R1 arm per class started by lane-lab |
| act2r1enter | 75760 | R1 means Entered Lut Gholein (earned); drop the Radament kill and quest-bit asserts from t | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; lane-lab starts one R1 arm per class under the new rule and reads it a |
| firedefault | 75775 | Fire Ball profile is the Sorceress Act 1 default (hero half) | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; earned lab arms: 3+ seeds level.fresh-andariel-sorc-b, Andariel killed |
| manapoints | 75776 | Necromancer Bone Spear band and Amazon energy for the mana classes | O | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control; earned arm per class: castsPerSec and mana-end fight share from the co |
| baregold | 75803 | Barbarian bare-gold survival, dark knobs | O U | claim is a rate, comparison or earned-run verdict (deaths, trips, time, gold, kills); needs Earned arms and a shared control |

## 6. Class N: never closable (process, platform, UI, owner, frozen, deferred)

| Card | Task | Title | Class | Reason |
|---|---|---|---|---|
| sessions | 246 | H4/H1, H3 and 4-hour away runs with one record format | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; run one H1 session and one 4-hour away run through the session recorde |
| awaydrill | 248 | 4-hour away run and return-screen read | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; one 4-hour unattended run of a fresh Paladin, then read the return scr |
| viewerfps | 536 | viewer game picture fps diagnosis and fixes | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; headless browser against the fixture server with /stream?fps=N for N i |
| faultsoak | 979 | P12 fault-injection soak on lockstep (T5) | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; in the night window on the worker host: d2scenario soak -id soak.fault |
| autorevert1 | 994 | flip, 24 h watch, auto-revert tool for dark knobs | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; on a sandbox: tools/flip/flip.py flip a dark knob, force a breach, suc |
| fix4 | 1100 | security fixes from fable review 4 (scrubber, watch token, difficulty go, flip run check,  | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; on a sandbox: open /watch?t=<token> in a headless browser, success = t |
| patchwire | 1415 | opt-in 1.14d patch download wired to the pinned vendor source and to d2d | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; live run of the launcher with the patch option on, on a lab host: succ |
| bundleuserdir | 1454 | didle launcher sets D2D_USER_DIR=<bundle>/data on every OS | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; on the test PC: tools/agentrun.sh winsmoke --ttl 5400 -- tools/winsoak |
| d2denvfix | 1960 | honor a caller D2D_USER_DIR on macOS (bundle regression) | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; Mac mini app start with D2D_USER_DIR set in the caller's environment;  |
| uijourney | 14650 | the Journey page names finished and current quests in plain words | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; On a host with google-chrome-stable: tools/uishots.sh --fit journey* p |
| fightmerc | 18300 | the Fighting summary shows the hired mercenary and the gear line | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; After the fightcheck.py regex fix named on TASK-17300: python3 -I tool |
| fightdesk | 19200 | the real desk fills the Fighting merc and gear lines | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; A running hero (Earned Paladin run or the packaged app): GET /api/load |
| didleon | 25709 | the packaged app plays in d.idle mode (overlay and ladder runewords on) | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; next bundle soak (Mac or Linux stand-in): grep the d2d log for 'ladder |
| w-lastchar | 54700 | resume the last played hero on the packaged app | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; bundle on the lab Mac or Windows PC: switch hero, restart the app; suc |
| relfix | 74302 | didle-release sign and draft skipped when mac is skipped | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; dispatch didle-release with the Mac job skipped (dry run): success = t |
| flactions | 74347 | interactive quests, pause, needs actions | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; on the lab Mac against a real running bot (labrun, ui/tools/realbot2.s |
| livegame | 74379 | live gameplay view (stall, overlay, fullscreen, responsive Live) | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; run the d.idle app against a real bot with -watch-video: success = liv |
| uirc | 74380 | RC packaging for the d.idle Flutter window | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; on the lab Mac run ui/tools/mac.sh dmg (console unlocked): success = D |
| uiact | 74382 | UI actions, first RC is more than read-only | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; against a real bot (ui/tools/realbot2.sh pattern) place, charter and c |
| uigo | 74383 | the launcher starts the d.idle window with the watch address and token | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; start the d.idle launcher with a real bundle: success = ui-token file  |
| uiwire3 | 74385 | RC wiring (fullscreen, vault verbs, merc, address file) | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; against a real bot: Vault Sell (quote, confirm), Equip, Identify, merc |
| vault404 | 74391 | Vault and Characters routes on the Game.exe backend | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; labrun a build of d2bot from main, start the Game.exe-backend line wit |
| uivideopolicy | 74399 | game video keeps playing when the window is unfocused | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; start the Flutter app against a bot run with --watch-video (docs/ui-rc |
| h264prod-go | 74428 | H.264 live video server side (contract 1.7, relay wired, ffmpeg | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; d2bot --watch-video-codec h264 with the real ffmpeg on the worker host |
| uilaunch | 74458 | Flutter folder bundle bin/didle-ui/ in the launcher | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; on a Linux desktop (DISPLAY set) extract the linux tar of a dry run an |
| uici | 74480 | a ui job in ci.yml for ui-only diffs, non-blocking; Go tests skip them | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; gh run view on the next push that changes only ui/ shows job `ui` run  |
| ui110-launcher | 74512 | window by default, display check, 3 s liveness fallback, | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; same drill as TASK-74458 plus DIDLE_UI=browser and DIDLE_UI=app; succe |
| uiresp8 | 74669 | native minimum window size | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; run the built app on the lab Mac (ui/tools/mac.sh) and on Linux, drag  |
| laneworker | 75151 | supervise.sh worker opens a card's worker as a tab in the lane | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; Lane-lab check from the result text: start a worker through the app wi |
| lanewatch | 75152 | a watcher that tells the owner when a lane session stops, plus a | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; Install lanewatch.sh on the lane host and let one lane session stop: t |
| codegraphdeploy | 75277 | deploy the code-graph helper (pinned install, MCP entry, how-to) for the lane sessions on  | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; restart lane-bot or lane-api, confirm the codegraph server is listed,  |
| procard | 75320 | card by construction, new_task --worker and finish.py | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; the next 5 worker cards created with --worker and closed with finish.p |
| prochyg | 75321 | hygiene ratchet as a hermetic delta against main, check.sh path | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; the next 5 queue adds show no ratchet refusal from main drift; mergeq  |
| procpre | 75322 | incremental gamecode in preflight, sentinel packages, leakcheck | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; the next 5 queue adds after merge: preflight shows gamecode_guard incr |
| procq | 75323 | merge-queue process changes (fold default, lock self-clear, events log, diff-scoped add) | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; after the coordinator deploys procq-ops, the next 20 queue merges show |
| lockcap | 75326 | age cap and needs-you line for an unjudgeable merge lock | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; a merge lock older than the cap with an unjudgeable owner produces one |
| agentsptr | 75327 | AGENTS pointer to worker cards and runbook baseline line | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; the next worker brief follows the pointer: its card is created with ne |
| stopread | 75354 | lab arm groups stop at the decision read, one sentinel arm runs to | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; one lightning group stops its arms at game minute 600 and the sentinel |
| hygexempt | 75368 | verify_all_ticked exempts play-change Verify cards that carry a | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; after the ops merge, a play-change merge leaves a Verify card with a d |
| act1epicdoc | 75377 | epic-act1 Blockers and act page to the real state | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; none beyond the lab re-run of card act1rowrefresh |
| skpevidence | 75394 | give the 21 skp-* proof cards a real evidence line | N U | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it |
| queuefeeder | 75395 | background script that adds finished agent/* branches to the merge queue one at a time, pl | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; owner starts the feeder under agentrun, one listed branch is added and |
| gatemarkers | 75406 | G6 and G8 gates pass on a file existing; a missing go skips | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; worker host: run tools/didle-gate-check.sh and see G6 and G8 as PARTIA |
| startstamp | 75410 | new_task.py --worker stamps started: when the card's branch is | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; worker host: create a throwaway card and read the started line |
| codegraphdoc | 75411 | codegraph verdict doc from the measurement worker reports | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; owner reads the verdict and says keep or drop the helper |
| alsomain | 75413 | a failing hygiene check says whether it also fails on main | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; worker host: preflight a branch while main has a known-bad card and re |
| startstamp2 | 75427 | finish.py compares a result''s date with the branch''s first commit and the evidence dates | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; next worker card finishes with the new finish.py refusal active |
| orphandocs | 75436 | the 135 orphan-docs WARNs in docs hygiene have a one-line fix or a | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; tools/ci/docs_hygiene.py reports fewer orphan WARNs on main after merg |
| cgdeploy | 75463 | codegraph usage recording, init helper and counter for the 2027-01-19 review | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; a lane lead runs tools/codegraph-init.sh in its worktree, uses codegra |
| cloneleak | 75464 | test_generators_env clones with --shared so a killed run leaves a few KB, not 860 MB in /t | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; after merge a killed test_generators_env run leaves a /tmp/tmp*/clone  |
| remotectl | 75467 | supervise.sh removes --remote-control from CLAUDE_ARGS for every lane except the coordinat | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; owner restarts a non-coordinator lane from a shell that has CLAUDE_ARG |
| bossready-ui | 75469 | act meter and boss readiness line on the Live quest strip | N U | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it |
| notifyui | 75473 | Settings switch per notify event | N U | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it |
| safetybands | 75504 | STUDY ONLY, SoloLeveling safety thresholds per class versus ours, | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; n/a: doc only; the owner decides adopt-or-not after reading it |
| slkitfloor | 75727 | does SoloLeveling hold Act 1 areas back on a low potion kit? | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; owner reads the doc and decides keep, align or remove the kit self-hea |
| slretreat | 75731 | why Sorc/Necro/Barb retreat at the Andariel door at 45-54% life 20k | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; owner reads the doc and decides the retreat rule change |
| slresupply | 75733 | why the town resupplying state never completes with a near-empty | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; owner reads the doc and decides the fix (skip/degrade resupply when go |
| act2seeds2 | 75735 | register Assassin R1 seeds 6728-6731 and Druid R1 seeds 6732-6735 on the new tree | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; lane-lab starts one Assassin and one Druid arm on the new seeds |
| groom1224 | 75741 | full backlog grooming pass, phase 1: a read-only inventory with | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; owner reads the proposal and picks the actions to apply in phase 2 |
| adrglossary1224 | 75748 | record the ladder differential exception (PR1 to PR3, not | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; owner reads the diff before merge |
| adr1224r1 | 75761 | record that rung R1 (Act 1 done overall) means Entered Lut Gholein, | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; owner reads the one-line diff |
| verifybatch1 | 75773 | offline and stored-log Verify checks, card batch | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; each Done card carries a verified: line naming command or log line and |
| buffbylevel | 75793 | armor and aura buff groups pick by skill level, not list order | N | process, platform, UI, owner-read doc, frozen or deferred; no oracle or arm closes it; none, by design: no shipped buff group has two members, so there is no |

## 7. Top 15 oracle questions ranked by cards unlocked and bot value

Ranking is J: card count first, then how often the answer changes a bot decision (deaths, trips, gold). Card ids are TASK numbers.

| # | Question (one sentence) | Cards | Why it matters |
|---|---|---|---|
| 1 | When the cursor holds a potion and the click lands on a belt slot or on the worn belt rectangle, what does game.exe do (swap, lift the belt, reject) and how are belt columns indexed? | 2469, 2476, 5420, 75275, 75337, 75339, 75425 | the belt-chore click loop is the most repeated Verify cluster; one fact retires the lift loops |
| 2 | Which monsters have a nonzero Run value, a blank rangedtype with ranged behaviour, and which AI drives shooters (monstats.txt, AI table)? | 1732, 1734, 1872, 1141 | kite, back-off and missile-dodge rules all assume it |
| 3 | Does firing a bow or crossbow consume one quiver unit per shot, can it fire with an empty quiver, and what is the quiver refill rule? | 75303, 75802 | Amazon ammo trips and launcher rebuy |
| 4 | Which weapon pairs let a Barbarian wear two one-hand weapons and what makes Double Swing castable? | 75305, 75341, 75404 | Barbarian dual-wield cluster |
| 5 | Which quest-word bit gates the Act 1 to 2 boat hop and the Act 4 Tyrael door, and does travel need a Talk click? | 29950, 42300, 74969 | act hop and entry rows |
| 6 | What is the Town Portal cast time and when can the opened portal be entered or clicked (range, ownership, cast lock)? | 75790, 75029 | portal cast ms knob, dropped portal clicks, safety exits |
| 7 | What is the mercenary hire cost by act, difficulty and level, and which mercenaries are curse-immune? | 56901, 75768 | hire gates and merc fitness |
| 8 | Does the player resist the engine reports already include the Nightmare or Hell penalty? | 57700 | resist gates for Nightmare readiness (also 26411 text) |
| 9 | Does an NPC Heal restore mana too and which potion tiers does each vendor stock at which level? | 65215, 75547 | free Akara heal and potion tier purchase rules |
| 10 | Where does game.exe place the Countess preset monster in Forgotten Tower level 5 (card names the differential: 0 differences)? | 710, 699 | already framed as a differential; cheapest to close |
| 11 | Which pad object leads to which pad in the Arcane Sanctuary, which tomb is the real one, and in what order do the cairn stones open the Tristram portal? | 36101, 46900, 639 | level-generation facts, one oracle family |
| 12 | Which level warps connect areas of Acts 2 to 5 (levels.txt, DRLG exit tiles)? | 10100 | nav tables for Acts 2 to 5 |
| 13 | What are the radius and per-tick effect of Duriel`s cold aura and the Holy Shield duration and refresh rule? | 1876, 722 | Duriel step-away, aura upkeep |
| 14 | What is the minimum spacing between two potion drinks and how many frames after death does the player respawn alive? | 75186, 75021 | drink gate and life-zero-alive invariant |
| 15 | Which slot and items can Charsi imbue apply to, what stats stay active at 0 durability, and which slot does cmd skill use for Zeal and Smite? | 1608, 8601, 4300, 1040 | imbue pick, broken gear, hand of a cast |

Also listed in the tables but not ranked (one card each): ladder runewords offline (74791), Strength requirement of body armor (25755), hovered unit field (186), quest talk by verb vs click (7460). Opening the oracle on #1, #2 and #10 first covers 12 cards.

## 8. Cards where the class is a guess (U)

Flagged U because the card has no live_check or a one-line live_check, so class came from the title alone, or because the engine question itself is uncertain.

| Card | Task | Class | Note |
|---|---|---|---|
| sensestarget | 186 | E | d2d source never sets Snapshot.Hovered, so the minimap target bar never shows |
| navdodge | 1141 | LE | Barracks return opens the door toward the unproven strip; missile-dodge evidence |
| questbot | 7460 | LE | quest talk and hand-in through the d2d quest verbs, clicks as fallback |
| navexec | 9610 | L | one transition executor with a single obstacle handler (Act 1 table) |
| orderproof | 67605 | L | regression test that the rig cleanup joins the feed loop |
| ladderrw | 74791 | LE | items.ladderRunewords defaults ON (owner decision 2026-12-16) |
| sr-p0-merge | 74969 | LE | P0 merge the d2d fork line with upstream main (plan section 4 P0) |
| liferespawn | 75021 | LE | life-zero-alive tolerates a respawn |
| portalclick | 75029 | LE | find why the town portal click is dropped (portalfix AC2) |
| drinkgate | 75186 | LE | no second healing or mana potion within the spacing window across |
| necrorecert | 75218 | O | earned Necromancer Andariel rows level.fresh-andariel-necro-b-recert (SoloLeveli |
| shrinemode | 75240 | L | an object whose mode is unknown (-1) is a candidate for shrineStep |
| crowdtrip | 75242 | L | a crowd-abandon town trip that makes no progress is broken after N |
| upfloor | 75263 | L | drop the caster minMaxLife 100 floor of the underground_passage road |
| manafull | 75264 | L | after the free heal the town mana top-up must not shrink below the |
| floorback | 75272 | L | restore the caster minMaxLife 100 floor of the underground_passage |
| navmerc | 75274 | L | the navigator's stalled-by-monsters pack must not count the hero's |
| skpevidence | 75394 | N | give the 21 skp-* proof cards a real evidence line |
| bossready-ui | 75469 | N | act meter and boss readiness line on the Live quest strip |
| notifyui | 75473 | N | Settings switch per notify event |
| gsarm | 75505 | O | earned arms compare the derived gear score against the |
| slandgate | 75586 | L | drop quests.andarielGateLevel 11 (SoloLeveling has none) |
| slshop | 75589 | L | vendor gear shopping by tier with a gold reserve, town side (M6) |
| slpaldrink | 75596 | L | Paladin SL drink row 75/55 and Sorceress rejuv 50 (M9) |
| slchoreorder | 75608 | L | chore order shop then equip, respec last (M25) |
| giveupfix | 75749 | L | gate refusals and a parked run must not count toward the 3-try |
| supplyknob | 75766 | L | dark town.classSupply, per-class supply rows |
| mercnocurse | 75768 | E | d2dmerc FillScore takes the no-curse classes from d2.NoCurseFor |
| supplywire | 75769 | L | bot sites read the belt trigger through town.SupplyPolicy |
| sidecarglob | 75784 | L | pprof_sidecar2.py globs level*/out only, so act2v and other non-level rows never |
| stalldump2 | 75788 | L | goroutine dump while the runner is stalled, not after (SXPR6394) |
| baregold | 75803 | O | Barbarian bare-gold survival, dark knobs |
| tspilotlines | 75816 | L | town entry cause and supply hold lines for pilot 1 |
| giveupfix2 | 75848 | L | the colon-form guard refusal 'not ready: route guard (no town |
| minuteredfix | 75861 | L | TestMinuteLineWeaponAmmo needs game tables CI does not have |

## 9. Honesty notes

- All classes are J. Reasons for L cards quote the card`s own live_check; they were not tested.
- Many L cards also depend on an engine fact in passing (for example potion thresholds); I called them L when the card asks only whether the bot rule fires.
- A card moves from O to L when its claim is cut down to "the rule fires" (the Barbarian pilot pattern of the test-scope plan, section 4); the split here follows the card text as written.
- No card was changed; this doc and its board card are the only files written.
