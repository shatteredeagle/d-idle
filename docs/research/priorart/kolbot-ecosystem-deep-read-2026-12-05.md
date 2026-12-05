# Kolbot ecosystem deep read: what the public 1.14d bots know that we do not (2026-12-05)

Author: Claude (research agent priorartkolbot). Card `priorartkolbot` (TASK-2020). Consumer: the coordinator and the owner (ten proposed cards, ids 2021 to 2030, all To Do and not pulled).

> status: current, docs only. Nothing here changes Go, data or a knob. Target is classic 1.14d offline; D2R facts are flagged. Sibling work: the SoloLeveling read (another agent, not repeated here) and the older surveys this doc builds on: `docs/archive/prior-art/01-leveling.md`, `docs/research/skill-usage-review-2026-12-04.md`, `docs/research/combat-flow-review-2026-12-04.md`.

Tags: V = read in the cloned repo (path and lines named), S = secondary (search result, README, another doc of ours), I = my inference from V facts, U = unverified. GPL: ideas, numbers and structure only. No code is copied; no snippet is longer than a few words; the one place I quote a literal is a number or a function name.

## 0. Answer in twelve lines

1. Most of what Kolbot does at Andariel is already in our tree. Our boss script (`internal/boss/act1.go`, `andariel()`) carries Kolbot's alternating stand points, the 10 subtile kite, the antidote before the pull under 75 poison resist and the staging portal. The Kolbot read that is still worth money is elsewhere (V, section 2).
2. The biggest unmined difference is how much SoloPlay drinks and carries. Its softcore lines are healing at 80 percent, rejuvenation at 50, town trip at 35, chicken at 10 (V `Core/Globals.js:582-592`). Ours are 55, 35, trip by belt count, chicken 25 (V `docs/knobs.md` combat rows). Its early pack stock is 4 to 8 healing and 4 to 10 mana potions; ours is 4 and 2 (V templates in `BuildFiles/*/*StartBuild.js`, `internal/env/tuning_loot.go:56`).
3. SoloPlay has a running expected damage model for danger: damage the nearby monsters can deal in the next 2 s, from monstats, our resists and missile lanes, as a share of the life above the chicken line, with one threshold (V `Core/Me.js:578-900`). We decide by counts and life percent.
4. SoloPlay never lets a fight start inside a movement that a fight started. Combat moves pass `allowClearing: false`, the town trip worker sets one global stop flag, and its evasive events switch off precast, pickup and town trips first (V, section 2.5). That is the exact defect of the Neo incident, and card 1891 is the right fix; this doc adds the interrupt mask as a second card.
5. SoloPlay enters Andariel at character level 12, after a poison resist check that sends it to town for antidotes and, once per boss, drinks a dozen of them at once (V `Scripts/andariel.js:28-36`, `core/Town.js:1295-1306`). Our floor is 18 to 21 by decision of the owner. SoloPlay's level 12 is a claim with no kill rate attached (U); I do not propose to copy it.
6. For the Sorceress the Kolbot family offers little that we have not taken: Static Field first, a nova or bolt as filler, and Fire Ball at level 12 with ten mana potions in the pack (V Sonic build `Sorceress.Sonic.js`, 2019, S for relevance). The damage lever stays our own Fire Ball table.
7. The Kolbot family gets these wrong for offline 1.14d play: it needs packets (`Packet.flash` resync, packet entity clicks, packet casting), reads a client ping, and its Andariel "bug" is an exploit. None of that transfers (section 4).
8. Ranked ideas, expected effect first: boss drink line, pack potion stock, danger score, antidote stacking, interrupt mask, away cell by density, merc drink line, shrines and wells, stage tile hold, escape crowd control (section 5).

## 1. Sources and method

Clones are under `~/d2d-lab/priorart/` (read only, shallow). The path is outside our repo.

| name | repo and state read | what I read | tag |
|---|---|---|---|
| kolbot core | blizzhackers/kolbot, default branch, `d2bs/kolbot/libs` | `scripts/Andariel.js`, `core/Misc.js` (shrines), `core/Town.js` (`buyPots`, `drinkPots`) | V |
| SoloPlay | blizzhackers/Kolbot-SoloPlay, head `cf741fd` of 2026-11-27 (the theBGuy repo of the same name is archived since 2022-06 and points here) | `Scripts/andariel.js`, `Tools/SoloIndex.js`, `Core/AttackOverrides.js`, `Core/Me.js`, `Core/Globals.js`, `Core/TownOverrides.js`, `Core/NPCAction.js`, `Core/ClassAttackOverrides/{Sorceress,Paladin}Attacks.js`, `Core/SoloEvents.js`, `Threads/ToolsThread.js`, `Workers/TownChicken.js`, `Tools/CharData.js`, `BuildFiles/<class>/*StartBuild.js`, `Config/{Sorceress,Paladin}.js` | V |
| Sonic | SetupSonic/d2bot-with-kolbot-sonic, 2019-12 | `config/Builds/Sorceress.Sonic.js`; the Andariel sequence is obfuscated and I did not de-obfuscate it | V for the build, U for the sequence |
| Rush scripts | Adpist/horde (2021-07) `tools/RushThread.js` | the Andariel branch, lines 103 to 121 | V |
| others found by `gh search repos kolbot` | jaenster-kolbot, kolbot-autoplay (autosorc, 2020), NICKCHEESE autosmurf, Roger-Takeshita, BartoszJedynak pickits | repo list and a grep for Andariel only; autoplay's Sorceress config lists Andariel only as an example for the Static list (`config/Sorceress.js:340-341`) | S |
| not read | Kolbot D2R forks, D2BotJS profiles, AutoSmurf logic, the pickit corpora | no D2R fork with a leveling script turned up in the search; the pickit files do not bear on a boss kill | U |

Method limit: I read code, not logs. No Kolbot run exists here, so none of their kill rates is known. Every "they do X" is a statement about the code, not about how often it works.

## 2. What the family does, by question

### 2.1 Leveling to Andariel (skill and stat order, attack transitions, aura)

Build files are data: a stat list of (stat, target value) pairs applied in order with a dump sink, a skill list of (skill, target hard points, optional "spend now" flag), and an `AutoBuildTemplate` keyed by character level that rewrites the combat config at that level (V `BuildFiles/sorceress/sorceress.StartBuild.js:15-60`, `AutoBuildTemplate[n]` at 64 and later). The active build is derived from level: Start below the first respec (Sorceress 26, Paladin 19, Amazon 30, Assassin 32; V `BuildFiles/<class>/<class>.js:9`), a stepping build after it, the final build once its respec condition holds (V `sorceress.js:28-60`). `docs/archive/prior-art/01-leveling.md` section 2 already tabled the Sorceress phases; the Start builds of the other classes are new here:

| class | stat order up to the first respec (V) | attack skill by level, Start build (V) | belt and pack stock at that level (V) |
|---|---|---|---|
| Sorceress | energy 40, vit 15, energy 45, vit 20, energy 50, str 15, vit 25, energy 60, vit 40, str 35, rest vit | level 1 Fire Bolt; 2 Charged Bolt boss and trash, Ice Bolt or Ice Blast filler; 12 Nova boss, Charged Bolt filler, Frost Nova and Ice Blast as immune fallback | belt hp,hp,hp,hp at 1; hp,hp,mp,mp from 2; HPBuffer 4, MPBuffer 8 to 10 at 12; Dodge on from the respec level |
| Paladin | vit 80, dex 27, str 47, rest vit | level 1 plain Attack; 2 Attack with Might; 6 Holy Fire aura, Sacrifice as boss skill when it has a hard point, plain Attack otherwise; 12 Zeal with Holy Fire, Charge on | belt hp,hp,hp,hp; HPBuffer 8; at 9 HPBuffer 2 to 4 and MPBuffer 6; cold enchanted elites skipped from level 2 |
| Necromancer | str 20, energy 45, vit 70, str 35, energy 85, rest vit | Teeth from level 2, Bone Spear from 18 with Teeth as the low mana skill | belt hp,hp,hp,hp at 1, hp,hp,mp,mp from 2; HPBuffer 4 to 6, MPBuffer 8 |
| Amazon | str 34, vit 30, dex 47, vit 45, str 47, dex 65, rest vit | Jab 2, Power Strike 6, Charged Strike 18 | belt hp x4 at 1; hp,hp,mp,mp from 6; HPBuffer 4 to 8, MPBuffer 4 to 6 |
| Barbarian | str 35, dex 27, vit 45, str 48, dex 30, vit 55 and on | Bash 2 to 12, Double Swing 12 (low mana skill Double Swing), Frenzy 24 | belt hp x4, then hp,hp,hp,mp at 12 and hp,hp,mp,mp from 13; HPBuffer 6 down to 2 |

Comparison with ours (V `internal/plandata/build-*.json`, `docs/sme/potion-policy.md`): the Sorceress and Paladin tables already follow the community order; our Sorceress spends fewer points on Energy (24) than SoloPlay's list (to 60); our column plan gives the Paladin a mana column from the start (`hp hp hp mp`), SoloPlay gives it none until 9.

SoloPlay's pre-Andariel route in Normal, from the script index (V `Tools/SoloIndex.js:26-33` order, rules at 66-252): Cold Plains cave below level 6 or `clearLevelUntilLevel(5)` (`Scripts/den.js:80-82`, `Scripts/bloodraven.js:33-38`), Bishibosh for the Sorceress at 2 to 8, Blood Raven, Den only from level 8 with at least 1000 gold and skipped for the Sorceress from 9 to 17 because "xp is bad in den" (`SoloIndex.js:66-72`), Tristram below level 12, Smith above 6, Bone Ash from 10 below 12, then Andariel. A script is a predicate (`skipIf`, `shouldRun`) over level, quest flags and gold; a failed attempt is simply retried in the next game. Our board and leveler cover the same ground with measured XP rates (`docs/research/act1-leveling-curve-2026-12-04.md`).

### 2.2 When it fights Andariel

- Script gate (V `Tools/SoloIndex.js:232-252`): never below character level 11; otherwise whenever her quest is open, in Normal also when broke, in Nightmare and Hell when it can teleport or is below 60.
- Door check (V `Scripts/andariel.js:28-31`): after the walk to Catacombs 4 it leaves again below level 12 ("still too early").
- Resist check (V `andariel.js:33-36`): under 75 poison resist it does a town chore with antidotes (and thawing when cold resist is under 75) and returns by portal. The chore buys 12 potions and drinks all of them in a row (V `core/Town.js:1195-1306`, `Core/TownOverrides.js:1113-1114`); the potion state tracker adds 30 s per potion (V `Tools/CharData.js` and `Threads/ToolsThread.js:279-284`). Whether the game stacks the duration that way is U.
- No merc, potion, gear or resist level gate beyond that. The gold floor `brokeAf` (V `Globals.js:834-850`, `500 + 100 x level x sqrt(level minus 1)` capped at 250000, off below level 15 and in Normal before Act 2) only decides whether to farm gold first.
- Difficulty gate (already in `docs/progression/difficulty.md`): level cap 33 in Normal, all three resists above zero after the next difficulty's penalty, or over level by 2 (V `Globals.js:931-970`, `sorceress.js:9-20`).

### 2.3 How it fights her

- Entry: precast forced at the waypoint and again after the stairs (V `andariel.js:25,38`), pick range cut to 5 so it does not wander for loot (`andariel.js:46`), merc watch switched off for the fight (`andariel.js:71`).
- Approach: a Teleporter jumps to one tile; a walker moves along five points toward her lair and kills the Dark Shamans it meets on the way (V `andariel.js:49-68`, world coordinates 22572,9635 up to 22554,9566). The Rush script (horde `RushThread.js:103-121`) stands at 22582,9612, opens a portal for followers, holds the position clearing radius 40 for 3 s, then pulls and kills.
- Kill: `Attack.killTarget` first clears everything within 15 of the boss when it cannot teleport, and only then attacks (V `Core/AttackOverrides.js:354`). The attack loop is the class `doAttack` called up to `MaxAttackCount` (1000 for Sorceress, Paladin, Necromancer; V `Config/*.js:70-88`) times; every 15 attacks a melee class sends a resync packet (`:384`).
- Core Kolbot (not SoloPlay) kites: a classic Sorceress alternates between two tiles at x 22535 and 22560, y 9520, whenever she is within 10 (V `kolbot libs/scripts/Andariel.js` loop). Ours is `Kite{Range:10, Every:1.5 s, Away:12}` with stand points relative to her first sighting, "Kolbot's dance, S" in the code comment (V `internal/boss/act1.go:157-176`).
- Curses and summons: nothing Andariel specific. Class files cast curses by target kind and stop at gold or boss conditions (V `PaladinAttacks.js:43-130`).
- Retreat: no boss row. The town trip worker (section 2.5) fires at 35 percent life like anywhere else; `MercWatch` is off so no merc trip happens in the fight.

### 2.4 Potions, belt, merc

- Drink loop (V `Threads/ToolsThread.js:770-830`): its own thread. Healing below `UseHP`, rejuvenation below `UseRejuvHP`, chicken at `LifeChicken`, mana below `UseMP`, merc chicken at `MercChicken`; antidote whenever the poison state is on and thawing whenever frozen (`:787-789`, from the inventory, not the belt). A healing potion is not drunk again while its own state is active, one per second at most; rejuvenation every 0.3 s (`:158-167`). Our gaps are 1000 and 300 ms with a tier aware still working rule (V `docs/knobs.md`), so the loop itself is at least as good.
- Defaults (V `Core/Globals.js:582-596`): softcore chicken 10, town 35, healing 80, rejuvenation 50, mana 65, merc 75, belt `hp,mp,mp,rv`, heal in town below 99 (`:650`). Hardcore 45, 0, 90, 65, 75. Older kolbot defaults 75, 40, 30 (S `docs/sme/potion-policy.md`).
- Town trip rule (V `Workers/TownChicken.js:344-372`): a background worker polled every 100 ms; trips on life or mana below the town line, or when a belt column is below its floor (`needBeltPots`, `Core/Me.js:1082-1120`) or keys run short. Before leaving it casts Howl or Terror unless the nearest monster is on a short boss class list (`:379-381`).
- Town order (V `Core/TownOverrides.js:1059-1140`): revive merc, heal, identify, clear inventory, tomes, potions, keys, boss potions on request, shop, repair, revive merc again, gamble, cube and runewords, auto equip, hire merc, equip merc, sell, stash, a second potion and repair pass. `docs/archive/prior-art/05-town.md` has the same list.
- Merc: revive is a dialog loop that waits `max(750 ms, 2 x ping)` and stops on "not enough gold" (V `Core/NPCAction.js:780-810`); `me.needMerc` is true only with the revive cost in the purse (V `Core/Me.js:1461-1477`); a merc trip inside a fight is rate limited to one per 5 s (V `PaladinAttacks.js:24-35`).

### 2.5 Swarms, wall pins, nested actions, immunities, loop structure

- Sort for walkers (V `AttackOverrides.js` `walkingSortMonsters`, 1408 to 1490): prime evils first, then a list of summoners and shamans, super uniques, then a target that is not a Fallen and has a clear line (`BlockWall | LineOfSight | Ranged` free) before distance. Our reachability rule E3 of the combat review is the same idea and is merged (blocked swings demote a target).
- Per monster counters in `Attack.clear` (V `AttackOverrides.js:497-640`): skill recheck every 3 attacks on one monster, a melee resync every 5 (15 for uniques), a non unique dropped after 15 attacks, a monster behind a wall collision skipped at once, 4 failed casts drop the target, the whole call ends at 300 attacks. Ours: time budget 45 s per target and swing demotion; comparable, different unit.
- Spread: `Attack.deploy` (V `AttackOverrides.js:2311-2366`) builds a grid within the dodge range (15 for a Sorceress), keeps cells that are not wall and have an open missile line to the target, and takes the cell with the fewest monsters within 9; it fires when life is under `DodgeHP` (75 softcore for a Sorceress, 50 at level 12, 65 to 90 Necromancer; V `Config/Sorceress.js:109-111`, `Config/Necromancer.js:76-78,174`).
- Danger: `me.dangerScore` and `me.inDanger` (V `Core/Me.js:578-900`). One hit of a monster is its monstats attack and skill damage as a percentage of the level's base damage (MonLvl table), the element share through our own resists after the difficulty penalty, times 1.5 under Fanaticism or Conviction. Each monster contributes hit x 1 attack per second x (2 s minus its walking time to us); hostile missiles add the shooter's hit when their lane crosses the spot. The score is that sum over the life above the chicken line; 1 or more is danger. Enchanted elites in range also count (`:901-912`). Constants: horizon 2 s, threshold 1, reach 3 melee and 12 ranged, scan 40, lane 3.
- Nested actions: three guards, all explicit. `Attack.stopClear` is set by the town trip worker and read by every clear loop (V `Workers/TownChicken.js:376,401`, `AttackOverrides.js:468,498,875,940`); combat originated moves pass `allowClearing: false` (V `AttackOverrides.js:1335`, `PaladinAttacks.js` reposition) and `allowNodeActions: false` (`:2360`); the evasive events (`SoloEvents.js:522-580`) switch off precast, pickup and the town worker first and set `allowClearing: false, allowTown: false`. The worker also has a re-entrance flag (`Workers/TownChicken.js:336,346,374`).
- Immunities (V `AttackOverrides.js:54-200`): per element from the target's resist (below 100 passes), a seven slot attack array (preattack, boss timed, boss untimed, trash timed, trash untimed, immune fallback timed and untimed), `SkipImmune` lists per build, lower resist counted for casters and necromancers, a conviction aura counted for the Paladin. `killTarget` drops an immune boss (`:328`) unless it can teleport stomp (merc finishes). Already tabled in the skill usage review section 2.1.
- Loop structure: one main loop over the script list (`Loader.run`, V `Core/LoaderOverrides.js:49-170`), three side threads (potion and chicken, town worker, events), each polling at 50 to 500 ms. Ours: goal chain with an in loop safety and a guard goroutine; the side thread idea is the same as our guard's reflex drink.

## 3. Comparison table

| topic | what they do (V) | what we do | verdict |
|---|---|---|---|
| first respec and Start build | Sorceress 26, Paladin 19, data per class | one table, respec planner without a driver | borrow the idea, already queued (skill review gap 2) |
| Andariel level floor | 12 (door check), 11 (script) | 18 for Paladin and Sorceress, 21 without retreat; owner decisions | differs on purpose; their number has no rate behind it (U) |
| poison prep | one trip, up to 12 antidotes drunk at once, reactive drink on poison state in any difficulty | one pre antidote under 75 poison resist in the board script; reactive drink only in Hell for ordinary combat (V `internal/combat/hard.go:84-87`) | borrow (card 2024) |
| heal line | 80, rejuvenation 50 | 55 and 35; boss script 50 | unknown effect; test (card 2021) |
| town line in field | 35 percent life or a column under its floor | staged retreat at 45 for the Paladin Andariel row, trips by belt count | same idea, different numbers; ours is boss specific |
| chicken | 10 | 25 (30 in Hell) | differs; their drink first order is already agreed in the combat review decision 1 |
| pack stock | 4 to 8 healing, 4 to 10 mana at level 1 to 12 | 4 and 2 | borrow (card 2022) |
| danger decision | expected damage over 2 s against life above the chicken line | counts in a radius and life percent | borrow (card 2023) |
| nested actions | explicit flags and an interrupt mask | none; card 1891 pending | borrow (1891 plus card 2025) |
| step away | least crowded open cell inside 15 | farthest from the nearest threat among 10 angles | unknown which is better; test (card 2026) |
| merc potion line | 75 | 50 | unknown; test (card 2027) |
| shrines and wells | scanned on every walk, rules per kind | none in play (V `grep` of `internal/` shows metrics only) | borrow, small (card 2028) |
| boss stage | stage tile 22582,9612, portal, clear 40 for 3 s, pull | staging portal at arrival, rings, stage world tile read at run time (U) | differs; one data point to check (card 2029) |
| escape crowd control | Howl or Terror before the town portal unless a boss is nearest | none | borrow for two classes, small (card 2030) |
| target sort | shamans first, reachable first | kill first plus reachability since `blockedswings` | already merged |
| engagement cancel on level up | quit checked between rooms only | held since `engagefix` (V `internal/bot/loop.go:1251`) | already merged |
| Static Field | cast to a life floor 25 / 33 / 50 by difficulty | `combat.staticFloorNorm` 25 and siblings | same numbers |
| attack choice | expected damage per skill against this monster, mana saver under 50 percent mana | fixed bands | borrow, already ranked in the skill review |
| respecs, gear tiers, merc hire | tables in data | partly done, see `docs/progression/` | no new finding |
| Andariel act bug, baal wave skip | exploits in `SoloEvents.js:473-617` | not wanted | differs on purpose |

## 4. What they get wrong or cannot do for offline 1.14d (our case)

1. Packets. Kolbot injects into the client and uses packets: `Packet.flash` (a position resync used to unstick melee, V `AttackOverrides.js:384,560,715`), packet entity interaction in the portal use (V `Workers/TownChicken.js:66,78`), packet casting (`Config.PacketCasting`, V `Core/Globals.js:576`), packet buying and a ping based delay. We cannot resync; our stand in for the unstick is a short random relocation click, which the combat flow review already lists (P10).
2. Ping. Delays use `me.ping` (revive wait, portal wait). We have no ping offline; fixed waits are correct here.
3. Resource model. Kolbot's player is a softcore character that can chicken out of the game for free and run the same script in a new game. Ours is an idle game where a game exit costs the run state; our higher floors are the owner's answer to that, so SoloPlay's level 12 is not comparable.
4. Hardcore thresholds exist in their tables; the values in section 2.4 I quote are the softcore ones.
5. The danger model's damage numbers assume the monstats damage columns are percentages of the MonLvl base for both classic and expansion (V `Me.js:730-760`). Our data layer already loads the same columns (`internal/data/monsters.go:129-131`) but the percentage reading is U for 1.14d classic Normal; card 2023 starts with that check.
6. The Sonic Sorceress file is from 2019 and obfuscated in its sequences; I treat it as a precedent for Fire Ball at 12, not as a source of numbers.

## 5. The ten ideas, ranked by expected effect on our numbers

"Effect" is about the Andariel kill rate per class and real play behaviour. All numbers about our current state come from the docs named; the arena rows are CHEATED setups (mechanics only), as those docs say. Every test below runs offline first (`mem.Fake`, tables) and keeps the arena for the A/B.

### 1. Boss drink line (card 2021, bossdrink)
- Their line: healing at 80, rejuvenation at 50 (V `Globals.js:589-590`). Ours: the Andariel script drinks at 50 (V `internal/boss/act1.go:175`), ordinary combat at 55 (`combat.drinkLifePct`, range 35 to 80).
- Why it ranks first: the Andariel fight anatomy puts the Paladin's clocks at 1.1 to 1.9 and the heal gained in the fight at 0, 38, 0 and 87 life (S `docs/research/andariel-fight-anatomy-2026-12-04.md` sections 4 and 5); the lever there is the potion decision. A healing potion works over time and is not drunk again while it runs (both bots), so starting the heal clock earlier is the only way to turn the same potions into more total healing in a 20 to 50 s fight (I; the potion duration is U on this install).
- Proposal: an encounter field `drinkPct` per boss row, default today's 50, and an A/B at 70 and 80 in the Paladin 18 arena with the REAL potion kit (the arena kit defect of anatomy section 3 must be fixed first).
- Test: unit test of the row lookup (two classes); then arena cells, 10 seeds per arm, count kills and potions used. A result below the 10 of 10 baseline noise is not a finding.

### 2. Pack potion stock (card 2022, potpack)
- Theirs: HPBuffer 4 to 8 and MPBuffer 4 to 10 in the Start templates, Sorceress MPBuffer 8 to 10 at level 12 with Fire Ball in Sonic's file too (V templates, `Sorceress.Sonic.js` level 12 block). Ours: `loot.potionBuffer` 4, `potionBufferMana` 2 for every class (V `internal/env/tuning_loot.go:56`). SoloPlay defines a formula, healing `floor(65 or 80 / sqrt(max life)) + 2 x (4 - belt rows)` and mana `floor(80 or 50 / sqrt(max mana)) + the same term`, but nothing calls it in this snapshot (V grep for `SetUp.buffers`: no caller), so the live numbers are the template literals.
- Worked example (I): a Sorceress with 83 mana and no belt gets 14 mana potions by the formula against our 2.
- Why: the Sorceress is mana limited on the Fire Ball table (skill review gap 8, `docs/research/skill-usage-review-2026-12-04.md`), and the Paladin's clocks need healing in the pack.
- Proposal: class and level rows in the tuning data, not a formula in Go. Caution: pack cells; the kit already competes with loot (`FreeCellsKeep`).
- Test: table test of the buffer for two builds at three levels; staged tier run measuring mana trips (roadmanasupply card TASK-1792 owns the Sorceress mana question; this card gives it a number to try).

### 3. Danger score (card 2023, dangerscore)
- Theirs: section 2.5. Ours: `crowdN` 8 within 8 subtiles, `crowdFarN` 5, life percent lines (V `docs/knobs.md` combat rows) and a missile threat table (`internal/combat/threat.go`).
- Why: the Neo incident was a count rule (crowd 8) that picked a retreat the hero could not walk; a damage rule would have said "stay and swing, you lose 3 life per second here" or "leave now". Andariel alone is a damage rule case: one monster, 17 to 23 per hit (S anatomy section 4), and our rules see a crowd of one.
- Proposal: a pure function in a new file that takes the hostile list, hero resists and life and returns a score; wire it as one more input of the existing safety decision behind a knob, off first. First task: check the percent reading of the damage columns against the 17 to 23 per hit measured for Andariel (that is the unit test: model within 30 percent of the measured hit).
- Test: table test with three monsters (Fallen pack, Andariel, a ranged Dark Archer pack) for two classes (the resist term differs).

### 4. Antidote stacking and a Normal reactive drink (card 2024, antidotestack)
- Theirs: section 2.2. Ours: one pre antidote in the board script under 75 poison resist (`PreAntidoteBelow`, V `internal/boss/act1.go:174`), `AntidotesToCarry` is Hell only (V `internal/resource/hell.go:61-67`) and the Normal kit buys 2 within two levels of the floor (V `internal/bot/loop.go:1082-1096`), and ordinary combat drinks none in Normal (V `internal/combat/hard.go:84-87`).
- Why: the anatomy clips lost 40 to 100 life to poison before the first pull (S anatomy section 4) and Andariel is the poison boss. The cheap, testable part is the drink on poison state in ordinary combat in Normal; the stack of many is the part that needs a probe.
- Probe (U, one cheap lab check): drink three antidotes in a row on a throwaway hero and read the state timer and poison resist twice; the stacking claim is only worth a card if the timer adds.
- Test: `mem.Fake` poisoned hero in Normal drinks one antidote once per duration; the Hell test stays unchanged.

### 5. Interrupt mask (card 2025, evademask)
- Theirs: section 2.5. Complements card 1891 (nested fight depth) of the Neo incident: that card stops a fight inside a retreat walk; this card makes the retreat walk a protected section in which buff upkeep, the gold interlude, pickup and the yield hook are off, as SoloPlay does around its evasive events. Depends on 1891.
- Test: count interrupts in a mover whose `GoTo` calls every hook; zero for the Paladin and the Sorceress.

### 6. Step away by density (card 2026, awaydensity)
- Theirs: least crowded open cell with a clear missile line inside the dodge range. Ours: `awayPoint` takes the farthest point from the nearest threat among 10 angles at three radii (V `internal/combat/position.go:32-84`) and was the walk that did not move in the Neo log.
- Unknown which is better; it is a test card: replay the Neo pin on `mem.Fake` with walls and eight adjacent monsters; the density rule must return a cell the mover can reach, or report none.

### 7. Merc drink line (card 2027, mercdrink)
- Theirs: merc potion at 75 (`Config.UseMercHP`, V `Globals.js:591`). Ours: `merc.potionLifePct` 50. The merc died during the run in 3 of 8 anatomy cells (S anatomy section 5, whole run, not the fight window).
- A/B in the arena with a living merc, 50 against 75, count merc deaths in the fight window and hero potions used. Low expected effect on the kill rate, so rank 7.

### 8. Shrines and wells (card 2028, shrinewell)
- Theirs: `Misc.shriner` scans the unit list while walking, within 5 (15 with Telekinesis) and takes a shrine by rule: health below 80, mana below 80, refilling below 85, experience when no experience state is on, never when the same state has more than 30 s left (V kolbot `core/Misc.js:560-640,755-835`, call at `PatherOverrides.js:92`). Ours: none in play.
- Expected effect on Andariel: small and unmeasured; real play effect: free healing and some experience on the way. Test: `mem.Fake` objects with shrine ids, rule table check; a lab walk through Cold Plains to count shrines per game before any code.

### 9. Stage tile and hold (card 2029, stagehold)
- Theirs: stage tile 22582,9612, portal there, clear radius 40 for 3 s, then pull (V horde `RushThread.js:103-121`). Ours: stage at arrival with rings; the world tile "is read at run time" (V `internal/boss/encounters.json` note). One concrete check: does our arrival tile match theirs and does the 3 s hold with a radius 40 clear add anything over our rings. Docs plus one lab read; no code until the read.

### 10. Escape crowd control (card 2030, escapecc)
- Theirs: Howl (Barbarian) or Terror (Necromancer) before the town portal unless the nearest monster is on a boss class list (V `Workers/TownChicken.js:379-381`). Ours: Terror exists in profiles as a normal skill row (V `profiles.json:644`), no use as an escape step. Two classes, Normal Andariel rarely needs it; rank last.

## 6. Already known, so not re-proposed

Clear the escorts first for walkers (P11 of the combat flow review), target sort and reachability (`blockedswings`), the level up cancel (`engagefix`), expected damage skill choice (skill review gap list), Static Field floors (`combat.staticFloor*`), the 1 s potion gap, difficulty gates and merc hire rules (`docs/progression/`), the respec driver (skill review gap 2), antidote before the pull in the board script.

## 7. Open questions

1. Does the game add antidote durations when drunk back to back? (probe in card 2024).
2. Is the monstats damage percentage reading right for 1.14d classic Normal? (first step of card 2023).
3. SoloPlay's real Andariel kill rate at level 12 is unknown. If the owner wants it, run it: it would need a Kolbot lab, which this repo does not have and which GPL and the no outside contact rule make a poor fit. I recommend against.
4. Should the pack stock be a table per class and level (my proposal) or a formula like theirs? The table keeps the "builds are data" rule of AGENTS.md.

## 8. Cards

`backlog/tasks/task-2020 ...` is this research card. Proposed, To Do, hand written from the TASK-1623 template: 2021 bossdrink, 2022 potpack, 2023 dangerscore, 2024 antidotestack, 2025 evademask, 2026 awaydensity, 2027 mercdrink, 2028 shrinewell, 2029 stagehold, 2030 escapecc. Each names its own test; none is pulled.
