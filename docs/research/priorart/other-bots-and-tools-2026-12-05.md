# Other Diablo II bots, clients and tools: what they teach our bot (card priorartother, 2026-12-05)

> status: current (card priorartother, TASK-2040). Research only: no Go, no live game, nothing posted. Kolbot and SoloLeveling are read by sibling cards (`priorartkolbot`, `sololeveling`) and are not repeated here, except where a shared pickit file is named.

Tags: **V** = read in the cloned code or doc, with file and line (clones in the lab priorart folder, read only, shallow); **S** = repo metadata or secondary text; **I** = my inference; **U** = unverified or from memory. Target is classic 1.14d single player; D2R-only facts are flagged `D2R`. Licences are recorded because several repos are GPL: only ideas, numbers and structure are taken, no code, no data files, and no code block here is longer than three lines.

## 0. Answer in twelve lines

1. Almost every public bot after 2021 is D2R (pixel or memory) and plays an endgame farm loop. Only three trees contain a real leveling path: the old Go Koolo snapshot, the 2026 Koolo fork (`Koolo-DiobyteVersion`, D2R, Go, MIT) and the clientless 1.09d bot of `jcageman` (C#, GPL-3, design doc plus code, a different game version). V, section 2.
2. The 2026 Koolo fork has a JSON leveling sequence with per-difficulty quest lists, `minLevel` and `maxLevel` per run, gold-triggered runs, a promotion test per difficulty and a per-level health table. It is the closest analogue to our act plan data. V, section 3.2.
3. The same fork scores gear with explicit weights (resist points counted only up to the 75 cap, belt slots dominate, class modifiers). `jcageman` scores by distance from the resist cap and by weapon damage per second from animation frames; the shared Kolbot pickit files use decade-separated tiers. Three usable recipes for our equip unlock. V, section 3.5.
4. `jcageman` ships a trace tool whose incident kinds (potions wasted, boss not attacked for 8 s, attacks into a wall, loot left behind, per-phase time with a cause line, xp per minute per game) are the best list of detectors we could add to our own logs. V, section 3.6.
5. `d2bsng` documents two 1.14d engine facts with addresses: a belt pickup race that halts the stock client, and a 31 bit single player clock that stops the simulation after 2^31 ms of host uptime. V, section 3.7. Neither is known to apply to d2d (U).
6. None of the repos has measured kills per hour by area for 1.14d single player. The only measured numbers are our own (`act1-leveling-curve-2026-12-04.md`). No learned agent for Diablo II exists in what I found (S).
7. Where they differ from us, we are mostly ahead: promotion rows (`difficulty_ready.json`), potion stacking, merc aura table, fidelity tests. Where they are ahead: level-banded farm schedules as data, Static Field boss rules written down with numbers, gear score tables, trace detectors, a stuck ladder with an item-on-cursor step.
8. Ten ranked ideas with proposed cards are in section 5 (ids 2041 to 2050).

## 1. Everything found

Discovery: `gh search repos` (queries: botty, koolo, d2r bot, diablo 2 bot, d2bs, clientless, packet, d2gs, pickit, planner, damage calculator, skill calculator, offsets, autohotkey, memory reading, leveling) and `gh api` metadata, 2026-12-05. The search API rate limit cut some queries short (S); no query for XP tables or leveling spreadsheets returned a repo (V: empty result). `last push` is the GitHub `pushed_at` date.

Read depth: **D** deep (files read, numbers taken), **M** medium (structure and key files), **L** light (README and listing), **N** metadata only.

| Name | URL (github.com/...) | Licence | Last push | Game | Relevance to us | Depth |
|---|---|---|---|---|---|---|
| Koolo fork "DiobyteVersion" (of kwader2k/koolo) | vietdungdev/Koolo-DiobyteVersion | MIT | 2026-02-24 | D2R, Go | high: leveling sequence JSON, autoequip scores, supervisor watchdog, sorceress leveling | D |
| koolo (old snapshot, Go) | dulingzhi/koolo | MIT | 2023-11-27 | D2R, Go | high: health and belt, move-or-fight rule, level gates; the original hectorgimenez/koolo and d2go are gone (404 on clone) | D |
| botty (archived) | johannes-do/botty (aeon0s/botty is gone) | MIT | 2022-07-10 | D2R, Python | medium: health monitor, game recovery, consecutive fail cap | M |
| Safe-d2r-bot (Koolo fork) | Botty-d2r/Safe-d2r-bot | MIT | 2024-12-14 | D2R, Go | low: older Koolo derivative, same structure | N |
| Diablo2Clientless1.09 (D2NG fork) | jcageman/Diablo2Clientless1.09 | GPL-3.0 | 2026-11-29 | 1.09d clientless, C# | high: leveling bot design doc, plan allocator, trace KPIs, pickit | D |
| D2NG | dkuwahara/D2NG | GPL-3.0 | 2021-07-01 | clientless, C# | low: base of the above, Battle.net heavy | L |
| d2bsng | ResurrectedTrader/d2bsng | MIT | 2026-11-30 | 1.14d, C++ DLL | high for engine facts: belt race, clock rollover, simulator faster than real time | M |
| D2BotNG | ResurrectedTrader/D2BotNG | none | 2026-12-05 | 1.14d manager, C# | low: process and profile manager, no play logic | L |
| d2bs (original) | noah-/d2bs | none | 2021-04-06 | 1.14d, C | background only (Kolbot card owns it) | N |
| pickits (shared NIP files) | blizzhackers/pickits | none | 2026-03-30 | 1.14d, data | medium: autoequip tier formulas; overlaps the Kolbot card | M |
| Diablo2PacketsData | blizzhackers/Diablo2PacketsData | none | 2026-01-03 | docs site | low: packet reference, not read | N |
| blacha/diablo2 | blacha/diablo2 | MIT | 2023-03-06 | clientless map and sniffer, TS | low: map rendering and packet sniffing; we read memory | L |
| D2MOO | ThePhrozenKeep/D2MOO | MIT | 2026-12-03 | 1.14d reimplementation, C++ | background: struct and function names for our memory doc | N |
| DiaFlow | floowsnaake/DiaFlow | none | 2020-12-15 | Median XL, AutoHotkey pixels | none: other mod, pixel bot | L |
| D2EM | michaelhuang8192/D2EM | none | 2017-01-23 | 1.x, Python scripts | none: chicken script only (README) | L |
| d2r-chicken-bot | GitMyCode/d2r-chicken-bot | none | 2022-09-26 | D2R, C# | low: quit at 35% life, README states the default | L |
| autod2r | huangyiyang89/autod2r | MIT | 2021-10-13 | D2R, Python | none: 72 KB, not read | N |
| diablo2-autohotkey-lib, d2au3 | seanfisk/diablo2-autohotkey-lib, ormaaj/d2au3 | none, GPL-3.0 | 2015, 2012 | classic, AHK and AutoIt | none: input macros | N |
| Diablo2Bot (Rust), python_bot | kasparses/Diablo2Bot, patrickfcarey/python_bot | GPL-3.0, MIT | 2025-02, 2026-04 | pixel and OCR | none: not read | N |
| D2GS family | tesseract2048/d2gs, pvpgn/d2gs109, espenmjos/d2gs | mixed | 2015 to 2026 | game server for 1.09 to 1.14d | low: private server for Battle.net, not our case | N |
| planners and calculators | Moreina/planner, lexicongaming/d2planner-skills, many PD2 planners | none, GPL-3.0 | 2020 to 2026 | skill planners, mostly Project Diablo 2 | none: our `build-*.json` already carry skill data; PD2 is another mod | N |
| leveling optimizers, XP per hour tables | none found | | | | Gap: only our own act1 curve doc exists | N |

## 2. What the search found about the field (V from metadata, I from the pattern)

- Nobody publishes measured kills per hour by area for 1.14d single player. Botty keeps an XP per hour counter for display (`johannes-do/botty` `src/game_stats.py:187`, V) and `jcageman` computes xp per minute per game (section 3.6), but neither ships a table.
- Koolo, Botty and Safe-d2r-bot are D2R only: real mouse and keyboard, 4 belt columns with a 4 row belt (D2R) and bindings; their coordinates, UI offsets and positions are useless to us.
- Our `internal/plandata` already holds the structure they hand-code (act gates, boss levels, builds). What they add is values and rules we can compare against, listed below.

## 3. Deep reads

### 3.1 Koolo old snapshot (`dulingzhi/koolo`, MIT, 2023-11-27, Go, D2R)

- **Health manager** (`internal/health/health_manager.go`, V): rejuvenation is checked first (life at or below the rejuvenation line, or mana below its line), a 2 s gap; otherwise chicken at the chicken line (leave the game), healing potion at its line with a 4 s gap, mana potion with a 4 s gap; merc: rejuvenation gap 2 s, merc chicken line, merc healing with a 6 s gap. Town is skipped.
- **Defaults** (`config/config.yaml.dist:20-28`, V): healing potion at 75, mana potion at 10, rejuvenation at 50 life, merc healing at 80, merc rejuvenation at 30, chicken at 30, merc chicken at 10.
- **Belt** (`internal/health/belt_manager.go:63`, V): buy when healing or mana in the belt is under 75% of the target (columns times rows); the potion is chosen by the first one found, key bound per column.
- **Move or fight rule** (`internal/action/move.go:177-215`, V): while walking, the bot attacks the closest monster when more than 5 normal monsters are within 6 tiles, or any elite within 20 tiles (leveling only), or when stuck (moved under 5 between iterations) with any monster near, or on a narrow map with any monster near. It skips the attack when a closed door lies on the path to the monster. Compare our `nav.pursuitMinLifePct` and pursuit rule (`docs/knobs.md:61`).
- **Potion trip while leveling** (`move.go:128-137`, V): in the field, with no healing or no mana potion in the belt and more than 1000 gold, the bot returns to town and shops first. We have `town.tripMinHPPotions` (2) and `tripMinMPPotions` (1) instead; the gold condition is a cheap addition (I).
- **Stuck in a walk** (`internal/action/step/move_to.go:104-130`, V): when no progress, the last tile of the cached path goes on a blacklist and the path is recomputed around it; with no path at all the bot walks a random step. Timeout per walk 30 s.
- **Attack loop budget** (`internal/character/blizzard_sorceress.go:17`, V): at most 10 attack rounds per target, then the sequence ends and the caller decides. Paladin leveling uses 10 as well (`paladin_leveling.go`, V).
- **Sorceress leveling** (`sorceress_leveling.go`, V): stats: all Vitality below clvl 9; from 9 to 14 cap Energy 45 and Strength 25 with the rest Vitality; from 15 Energy 60, Strength 50. Skills: Fire Bolt to 10, Frozen Armor, Warmth, Static Field, Telekinesis, Fire Ball from the first point it allows, Teleport, then a respec at clvl 25 when Fire Ball has more than 10 points (line 26 to 31), into Static Field, Teleport, Glacial Spike, Ice Blast, Blizzard, Cold Mastery. If mana is under 15% and the clvl is under 15 it uses the primary attack for one round.
- **Boss openers** (`sorceress_leveling.go:202-250` and `481-488`, V): Static Field casts before the main attack on Andariel, Duriel and Mephisto: 8 in Normal, 6 otherwise (Andariel also opens with one Blizzard from range 25 to 30 and Static from 3 to 5). The Mephisto moat trick is commented out (dead code).
- **Level gates** (`internal/run/leveling_act1.go:34`, `leveling_act2.go:40`, `leveling_act5.go:32-36`, V): Countess farm until clvl 13; in Act 2 Tal Rasha's tombs until clvl 18 before Duriel; difficulty goes up after Baal when clvl is at least 46 (Normal) or 65 (Nightmare). The modern fork changes these numbers (3.2).

### 3.2 Koolo fork 2026 (`vietdungdev/Koolo-DiobyteVersion`, MIT, 2026-02-24, Go, D2R)

299 Go files; it is a fork of `kwader2k/koolo` (S: its README says so; that repo was not fetched). Read: `config/template/sequences_leveling/default_sequence.json`, `internal/run/leveling_sequence.go`, `internal/character/sorceress_leveling.go`, `internal/action/autoequip_tiers.go`, `internal/action/fight_tools.go`, `internal/health/*`, `internal/chicken/chicken.go`, `internal/bot/single_supervisor.go`.

**Leveling sequence as data** (`default_sequence.json`, `leveling_sequence.go:23-80`, V). Per difficulty: `quests` (ordered runs), `beforeQuests`, `afterQuests`, `nextDifficultyConditions` or `stayDifficultyConditions`, and `configSettings` keyed by clvl. A run entry may carry `minLevel`, `maxLevel`, `lowGoldRun` (run it only while gold is short), `exitGame`, `stopIfCheckFails`.

Normal, quests in order: den, Blood Raven, rescue Cain, Andariel, Radament, cube, staff, amulet, summoner, Duriel (minLevel 24, stop if the check fails), jade figurine, Khalim's three parts, Lam Esen, Travincal, Mephisto, Izual, Hell forge, Diablo, Shenk (minLevel 30), rescue barbarians, Anya, ancients, Baal. Before the quests, in this order: early gold farm at the Cairn Stone in Stony Field (maxLevel 23, lowGold, leave the game after), Lower Kurast chests (lowGold), Tristram (maxLevel 9), Countess (maxLevel 9), Andariel (maxLevel 11), Tal Rasha's tombs (maxLevel 23), Travincal (lowGold). After the quests: Baal. In Nightmare: early gold farm, Lower Kurast chests, Countess (maxLevel 59 and again from 70), Diablo (maxLevel 49), Travincal; Hell: gold farms and Mausoleum (maxLevel 84).

Promotion: Normal to Nightmare needs clvl 41, fire resist at least 0 (current value, penalty included), and gold above a threshold. Nightmare to Hell needs clvl 70, fire and lightning resist at least 0, gold. Hell carries a `stayDifficultyConditions` row (clvl 70 and gold not low); its exact meaning was not read (I).

**Per level health table** (`default_sequence.json`, Normal, V): base values heal 40, mana 25, rejuvenation 0, merc heal 25, chicken 7, town chicken 15, merc chicken 0; at clvl 4: heal 85 and town chicken 25; at clvl 24: merc heal 55, chicken 30, town chicken 50. Hell block: heal 90, rejuvenation 70, merc heal 80, merc rejuvenation 40, chicken 40, town chicken 60. "Town chicken" is a separate, higher line that opens a portal and goes to town while the hard chicken line quits the game (`HealthLevelingSettings`, `leveling_sequence.go:61-82`, V). Compare ours: drink 55, rejuvenation 35, chicken 25 (30 in Hell), crowd drink 65 (`docs/knobs.md:67-78`).

**Static Field rule for bosses** (`sorceress_leveling.go:372-395`, V): cast Static Field while the boss life share is above 40% (Normal, Nightmare) or 70% (Hell), only within 4 tiles (`StaticFieldEffectiveRange`), one cast per tick and never while the player is mid cast. Boss targets: Andariel, Duriel, Izual, Diablo, Baal crab, the ancients. Attack loop budget 50 normal, 300 for those bosses (`sorceress_leveling.go:27-28`, V). For Andariel in Normal, when she is within 10, it steps back along three fixed tiles in a column (`:176-215`, V). Ours: `combat.staticCasts` 4, floors 25 / 33 / 50 (`docs/knobs.md:101-105`).

**Cold immune targets** (`:430-470`, V): one Blizzard from range (two for super uniques), then Static Field until dead; if the merc is dead the target is skipped.

**Merc** (`internal/action/leveling_tools.go:441-500`, V): in Normal, in Lut Gholein, hire the mercenary whose skill is Prayer; in Nightmare an optional run re-hires one with Frozen Aura (Holy Freeze) after unequipping the old one (`run/frozen_aura_merc.go`, V). Ours: aura table Defiance, Prayer, plus Might or Holy Freeze in Nightmare (`docs/merc.md:14`). Same idea, we are consistent.

**Chicken on curses and auras** (`internal/chicken/chicken.go`, V): the bot leaves the game when the player has Amplify Damage, Decrepify, Lower Resist or Blood Mana, or when a monster within 25 tiles carries Fanaticism, Might, Conviction, Holy Fire, Blessed Aim, Holy Freeze or Holy Shock (each switchable per character). We have an affix response only for Hell (G11 in the combat review).

**Supervisor watchdog** (`internal/bot/single_supervisor.go:33-34, 400-520`, V): every 15 s compare the player position; after 90 s unchanged, click to drop an item stuck on the cursor; after 3 minutes unchanged, restart the client. The timer is reset while the last action is a stat or skill allocation, a respec, a cube action or gambling and the matching panel is open. A sustained high ping also ends the game. Compare our nav stuck ladder and the lost-control hook; we have no "item on the cursor" step (U: grep not done for the cursor check).

**Early Act 1 details** (`internal/run/leveling_act1.go`, V): a 9 slot belt at clvl 9 (line 104 and `gambleAct1Belt`: gamble only at more than 3000 gold and clvl 9 to 11); when Normal and gold under 300 before Blood Raven, the Cairn Stone gold farm; Countess farm for runes at clvl 6 to 11 (Paladin and Necromancer to 15). Ours: `town.beltBuyLevel` 10 buys the cheapest bigger belt (`docs/knobs.md:159`), so the same.

### 3.3 Botty (`johannes-do/botty`, archived, MIT, last push 2022-07-10, Python, D2R)

(`aeon0s/botty` is gone; this is a snapshot copy, 571 stars.) V:
- `src/health_manager.py:90-135`: potion delay 9 to 10 s (random) between drinks unless life is at least 99%; rejuvenation gap 1 s for life and 2 s for mana; chicken is ignored for the first 6 s of a game "to give a healing potion time and avoid an endless loop of chicken"; merc heal gap 4 s, merc chicken by percentage; an open inventory or skill panel seen twice in a row triggers a chicken to dismiss it.
- `config/params.ini:104-116`: belt of 1 healing column, 1 mana column, 2 rejuvenation columns; heal 80%, mana 50%, rejuvenation 40% life, chicken 35%, merc heal 70%, merc rejuvenation 20%, merc chicken off. Compare ours: we hold 2 healing columns and the mana column plan by class (`docs/beltfix.md`).
- `config/params.ini:21-22`: `max_consecutive_fails` 5 and `max_game_length_s` 380. Game recovery (`src/game_recovery.py`) walks a fixed ladder: wait out loading, handle the death screen, press save and exit, press Escape, give up after 30 s.
- Run scripts (`src/run/pindle.py`, `shenk_eld.py`): approach, wait for a template of the boss, pre buff, move to a fixed "safe distance" node, kill, pick up. The only reusable idea is the named safe node per boss; our encounter rows can hold the same.

### 3.4 Safe-d2r-bot, D2R chicken bot, autod2r, DiaFlow, D2EM (L or N)
Listed in section 1. One datum: `d2r-chicken-bot` README states a default chicken line of 35% (V).

### 3.5 Item scoring recipes (three sources, all ideas only)

**A. Koolo fork** (`internal/action/autoequip_tiers.go`, MIT licence but D2R and Koolo specific, V). Score of an item for a slot is `1 + general + resist + skill`. Weights (lines 18-72): skill bonuses all skills 200, class skills 175, a tab 125, a single skill 40; resist points fire 3, cold 2, lightning 3, poison 1 per point; max resist 8, 8, 6, 4 per point; cannot be frozen 25; faster cast rate 5; faster hit recovery 3; faster run 2; block 2.5; mana recovery 2.5; strength 1, dexterity 1, vitality 1.5, energy 0.5; life 0.5, mana 0.25; life per level 3 and mana per level 2 (multiplied by clvl over 2048, `calculatePerLevelStats`; the fixed point scale is U for 1.14d); magic find 1; defense 0.05. Class modifiers are added to those (Sorceress: cast rate 5, life 1, mana 1, hit recovery 2, energy 1.5, resists 1; Barbarian: attack speed 4, cast rate minus 4.5). Resist points count only up to the 75 cap after removing the equipped item and the difficulty penalty (Normal 0, Nightmare 40, Hell 100; lines 242-246 and `calculateEffectiveResists:507`). Belts score by slot count so that no stat can beat a bigger belt (1000 per tier: 8, 12, 16 slots; lines 328-355). Broken ethereal items lose 10000. Mercenary gear has its own weights (life steal 20, crushing blow 3, damage 3, attack speed 3.5, resists 2 to 3).

**B. jcageman design** (`docs/leveling-bot.md`, "Gear", V; GPL, ideas only): weights per build for skills, cast rate, life and resists, "resistances by how far the character is from the cap in the current difficulty", breakpoints as steps, weapon damage per second from animation frames, base weapon speed and increased attack speed for physical builds, leech weighted heavily for melee; an item counts if the character meets its requirements now or will soon by plan; pickup by score against the whole party; gold is scarce while leveling so the pickit takes anything that sells, ranked by sell value per inventory cell, and the bar for junk rises as gold stops being short.

**C. Shared Kolbot NIP autoequip files** (`blizzhackers/pickits` `custom/autoequip/classic_sorc.nip`, no licence stated, V, overlaps the Kolbot card): the tier of each slot is a sum of stats times decade weights so the order is lexicographic: resists x1000 on amulets and rings, x10000 on armor, belts, gloves and shields, x100 on helms; strength and dexterity x100, life and mana x10, faster cast x1; set pieces get 10e10 for a named stat so they always win. Merc gear uses stepped tiers (enhanced damage in steps of 20 for polearms).

Use for us: recipe B plus the cap logic of A for the unlock; the weights of A are D2R numbers (D2R changed some affix ranges), so they are starting points only (U).

### 3.6 jcageman clientless (`jcageman/Diablo2Clientless1.09`, GPL-3.0, pushed 2026-11-29, C#, 1.09d clientless)

Clientless means the bot reads game state from server packets, so it knows exactly what the server told its client: monsters in range, positions and life changes, items, quest words (S, `src/D2NG.Core`; the packet layer was not read in depth). Our bot reads game memory, so we know at least as much. What matters here is the design and the tooling.

**Leveling design** (`docs/leveling-bot.md`, V, "agreed design, November 2026", not all built): a quest driven table per difficulty with the lowest level the party needs per step, and a farm spot per level range below a gate. Its monster level table for Normal: clvl 1 to 6 Den, Cold Plains caves, Burial Grounds; 6 to 12 Tristram, Forgotten Tower, Jail to Catacombs, Andariel; 12 to 18 Sewers, Halls of the Dead, Arcane Sanctuary, Tal Rasha's tombs; 18 to 25 Jungle, Kurast, Travincal, Durance; 25 to 28 River of Flame, Chaos Sanctuary, cows (area levels from `levels.txt`, Nightmare plus 25 and Hell plus 50 "still to be checked", S). Our Normal A2 numbers are measured and finer (`act1-leveling-curve-2026-12-04.md` section 4); the two agree that Act 2 beats Act 1 from clvl 14 to 18.
**Plan allocator** (`src/D2NG.Leveling/Plans/Allocators.cs`, `BuildPlan.cs`, V): skills spent in plan order; a skill takes at most (character level minus the skill's required level plus 1) hard points; a step whose skill is not open yet keeps the points (a `save` step holds all points until a level) and its missing prerequisites take only their single point; stats have a `base` always spent first, a `cap`, and one `rest` stat; between base and cap, points go only to the requirement of an item the character wants to wear. A plan check runs before spending (1.09 has no respec). Compare `docs/leveler.md` and `docs/autoalloc.md`: our leveler spends in a fixed order; the "points follow the next wanted item's requirement" rule is new.
**Exploration tour** (`D2NG.Leveling/Exploration/ExplorationTour.cs`, V): one point per grid cell, reachable on foot, each next stop the nearest by walking distance (a breadth first search), because nearest in a straight line sends the party "through a wall's far side and back down the corridor". Ours: `internal/nav/explore.go:132` takes the nearest frontier cell or the biggest frontier; whether the distance is walking distance is U (not read).
**Trace tool** (`tools/Trace`, `.claude/skills/d2-trace/SKILL.md`, V): every game is recorded and replayed through the same game class. Detectors worth copying as log analyzers: potions wasted (healing within 1.5 s of the last, mana within 5 s, or drunk at full life or mana); boss not attacked (8 s or more with an act boss or super unique alive within 30 and no attack at it); attack into a wall (target across unwalkable ground, nothing hit); attacks hitting nothing; skill move went nowhere (under 3 moved); loot left behind (magic or better drop within 40, never picked up); stuck cursor; item overlap or desync between client and server. Time per phase (town, travel, kill, loot, return) with a `cause:` line (stuck at a wall, death, chicken or out of potions, portal refused, path failure, long town stay) for the slowest games; xp per minute per game and a "leave after N seconds" curve (cow games peaked 130 s after the first gain, +2.6%, 20 Nov 2026); party idle and spread; mana ledger per skill; "chicken biggest hit names the curses on the client".

### 3.7 d2bsng engine facts (`ResurrectedTrader/d2bsng`, MIT, pushed 2026-11-30, C++ injected DLL, 1.14d)

Vibe coded with Claude per its README (V), built on D2MOO names. Docs read: `docs/belt_pickup_race.md`, `docs/lod_timing.md`, `docs/baal_progression.md`, `docs/lod_read_pacing.md`; the README advertises `d2bs-sim.exe`, a console simulator that runs bot scripts "faster than real time" on 1.14d, with a public leaderboard (S, not fetched). That is the same idea as our lockstep clone, from the stock engine.
- **Belt pickup race** (V, with IDA addresses in the doc): a belt drink and a pickup of a potion into the same belt column in the same server frame leave the 1.14d client with an orphan potion; the next drink that moves it halts the client (`CITEMS_ItemAction_UpdateStats`, `FOG_DisplayHalt`). Their workaround compacts the client column on the receive path. For us: the stock client only (U for d2d, a reimplementation). Cheap bot side guard: never issue a ground potion pickup and a belt drink for that kind in the same tick (I).
- **Single player clock rollover** (V): the server step masks `timeGetTime` to 31 bits and compares signed, so after 2^31 ms (about 24.86 days) of the clock the simulation stops advancing. The fix is two byte patches. For us: any measured or oracle run on the stock `game.exe` on a host whose clock is near the boundary (U whether Wine's `timeGetTime` starts at wineserver start).
- **Baal progression cache** (V): the lobby caches progression 5 plus 4 per difficulty after Baal while the server stores 5 plus 5 per difficulty, so Hell cannot be created without re-selecting the character. Battle.net lobby only; not our case (offline), listed for completeness.
- `lod_read_pacing.md`: Storm's resource read worker is paced; they remove the pacing for speed (V). Possibly relevant to our lockstep clone load times (U).

## 4. Compare with our docs

| Topic | Others | Ours | Verdict |
|---|---|---|---|
| Potion lines | Koolo base heal 40 then 85 from clvl 4, chicken 7 then 30 from clvl 24; botty heal 80, chicken 35 | drink 55, rejuvenation 35, chicken 25, Hell 30; crowd drink 65 | no consensus. Koolo's low chicken rests on cheap restarts in D2R; with us a death costs a hero. Banding by clvl is the new thing |
| Town versus quit | Koolo splits `townChickenAt` (portal out) from `chickenAt` (leave) | one chicken line plus crowd and portal rules | partial gap (P1 of the combat review) |
| Attack loop budget | 10 rounds per target (old), 50 normal and 300 boss (modern) | time limits 45 s and 12 s no progress | combat review G1 and G8 already cover this |
| Static Field | Normal 8 casts (old); until boss life under 40% (Normal and NM) or 70% (Hell) (modern); range 4 | 4 casts, floors 25 / 33 / 50 | different margins; needs an A/B on the arena (card 2042) |
| Level gates | Andariel after clvl 12 (modern, Countess farm below 12) or 13 (old); Tal Rasha's until clvl 23 (modern) or 18 (old); Duriel at 24; Shenk at 30 | `actgates.json` has one row, Andariel in Normal: casters 18, melee and summoners 15 (14 with a merc); no Duriel row | their Sorceress takes Andariel 5 to 6 levels earlier with Static Field and a fixed step back lane (3.2); by our table that is about 400 game minutes saved (clvl 14 to 16 costs 228, to 18 costs 637, Sorceress default table). Ours is the unattended safety margin; their lane technique is the lever (card 2042). Duriel and Tal Rasha's have no gate row yet (card 2041) |
| Promotion | clvl 41 (NM), 70 (Hell), fire (and light) resist at least 0 now, gold threshold | clvl 38 Sorceress, post penalty resists at least 20, life, kit, merc, deaths in the last hour | ours is stricter and richer; adopt only the gold threshold idea (U) |
| Merc | Prayer in Normal, Frozen Aura (Holy Freeze) in NM | Defiance, Prayer; NM Might or Holy Freeze | same |
| Gear score | weights, cap logic, belt slots first | no scorer yet (equip unlock is later) | card 2045 |
| Stuck | tile blacklist, random step, 90 s cursor drop, 3 min restart with exemptions | stuck ladder and 15 s safety context (neo incident) | card 2046 adds the cursor step and an in-fight no progress watchdog |
| Measurement | Trace detectors | `combat fight.tick` lines, evidence rows | card 2043 |

## 5. The ten ideas, ranked by expected effect on our numbers

Expected effect is judged against the numbers in `act1-leveling-curve-2026-12-04.md` (the default Sorceress needs 2,459 game minutes from clvl 14 to 21; the Paladin 850) and the engagement defects in `combat-flow-review-2026-12-04.md`. All effects are I or U until measured. Each card below exists as a To Do file under `backlog/tasks/` (ids 2041 to 2050, assignee left for the coordinator, no milestone chosen).

| Rank | Idea | Source | Expected effect on us | Card |
|---|---|---|---|---|
| 1 | Level banded farm schedule as data: ordered runs with `minLevel`, `maxLevel`, `lowGold` per difficulty, Tal Rasha's tombs and the Act 2 fields as the bridge from clvl 18 to 23, a gold farm entry only while gold is short | Koolo fork sequence JSON | Largest: our own table says Act 2 pays 2 to 4 times more per kill from clvl 18; the Sorceress loses over 1,500 minutes to Act 1 fields | 2041 `farmband` |
| 2 | Boss opener rules for the Sorceress as profile fields: Static Field count per difficulty, stop at a life share, range 4, one Blizzard from range, fixed step back lane | Koolo (old and modern) | Medium to large: lets the Sorceress take Andariel 5 to 6 clvl earlier (about 400 game minutes by our table, I) and helps Duriel; our default table kills her 0/3 at clvl 16 and 18 in the arena | 2042 `staticboss` |
| 3 | Log analyzers for the Trace detectors: potions wasted, boss not attacked 8 s, attack into a wall, attacks hitting nothing, loot left, phase time with cause, leave after N seconds | jcageman Trace | Enables every tuning card; closes combat review G6 | 2043 `tracekinds` |
| 4 | Level banded health table (heal, mana, rejuvenation, chicken, town line, merc lines) as data keyed by clvl and difficulty | Koolo fork `configSettings` | Medium: fewer low level deaths or fewer wasted potions, only by A/B | 2044 `bandhealth` |
| 5 | Item score table for the equip unlock: resist points capped at 75 after the difficulty penalty, belt slots dominate, lexicographic tiers, class modifiers as data, merc weights | Koolo fork, Kolbot pickits, jcageman | Medium, later: gates the equip unlock; none today | 2045 `itemscore` |
| 6 | No progress watchdog: tile blacklist on a stuck path, random step, item on the cursor step, exemptions by last action, and an in-fight "attacks 0, life falling" watch | Koolo fork supervisor and move_to | Medium for rare costly freezes (neo incident: 15 s) | 2046 `progresswatch` |
| 7 | Curse and aura chicken or avoid rows: Amplify Damage, Decrepify, Lower Resist, Holy Fire, Fanaticism, Conviction as data per difficulty | Koolo chicken.go | Medium in Nightmare and Hell, none in Normal | 2047 `affixrows` |
| 8 | Allocator rule: stat points follow the requirement of the next wanted item, hold points for an unopened skill, cap by clvl minus required level plus 1 | jcageman allocator | Low to medium: fewer wasted points, supports the respec and the equip unlock | 2048 `pointrules` |
| 9 | Early game small rules: low mana and low clvl uses the primary attack, fire immune under clvl 12 uses the primary attack, potion trip when no healing or no mana in the belt and gold over a line, Cairn Stone gold farm | Koolo old and modern | Low to medium for clvl 1 to 12 | 2049 `earlyrules` |
| 10 | Host and engine hazards: clock rollover check before stock engine oracle runs, belt pickup and drink same tick guard, simulator comparison note | d2bsng | Low, avoids a rare dead run | 2050 `enginehaz` |

### 5.1 Test sketches

1. `farmband`: a table test over `internal/plandata` with two classes (Sorceress, Paladin): for each clvl from 12 to 30 the schedule returns one run; assert Tal Rasha's only below its `maxLevel`, Duriel only at or above its `minLevel` and the retreat gate; assert gold entries appear only when gold is under the line. Replay `act1-leveling-curve` numbers in a simulated XP calculator (no game).
2. `staticboss`: two arena scenarios (default Sorceress and Fire Ball Sorceress, plus one non Sorceress profile that has no Static Field returns an error naming the class). Compare kills, potions and minutes over the held-out seeds for casts 4 versus 8 in Normal. Proof stays offline until the owner opens live use.
3. `tracekinds`: golden log excerpts from `combat fight.tick` and potion lines; each detector has one positive excerpt and one clean excerpt; test that "potions wasted" flags a 1.2 s repeat and not a 1.6 s one.
4. `bandhealth`: table test that a clvl lookup returns the right band and unknown clvl or difficulty returns an error; arena A/B at clvl 8 and 16 with the default line versus the band, deaths per 100 fights.
5. `itemscore`: unit tests with three equipped sets and a candidate each: resists past the cap add nothing, a 16 slot belt beats a 12 slot belt with better stats, and the ordering is the same for two builds (Sorceress, Paladin).
6. `progresswatch`: nav walk test with a wall (path blocked: blacklist then new path, then random step); fight scenario with eight monsters at a wall: the watch triggers fight in place within a fixed number of seconds, no nested fight deeper than one.
7. `affixrows`: table test with a monster that has Holy Fire and a hero with fire resist under 0 at clvl 30: the row says avoid at Nightmare; Normal row empty; two classes.
8. `pointrules`: allocator unit tests: a hold step keeps points while the skill is closed; a stat goes to Strength only up to the next item requirement; both classes.
9. `earlyrules`: scenario at clvl 6: mana under 15% picks the free attack; a fire immune target at clvl 10 picks the primary attack; at clvl 20 neither rule fires.
10. `enginehaz`: unit test of the clock check with fake clock values at 2^31 minus 1 hour and minus 30 days; a tick test that a drink and a belt pickup for the same column are not issued in one tick.

## 6. Open questions and limits

- Koolo values are D2R and tuned for a fast restart loop; a death costs a hero for us. Every number is a starting point for an arena A/B, not a setting (I).
- The modern Koolo fork is a downstream fork; the main project (`kwader2k/koolo`) was not fetched (S).
- `aeon0s/botty`, `hectorgimenez/koolo` and `hectorgimenez/d2go` return 404; their code is read only through the snapshots listed (V).
- jcageman's trace claims (+2.6% for leaving cow games after 130 s) are the author's own measure on 1.09d (S) and mean nothing for our single player runs.
- Not read: the packet layer of the clientless libraries, `D2BotNG`, `blacha/diablo2`, the D2R only UI code, the two Koolo run scripts for Duriel and Mephisto beyond the character files, planner repos.
- GitHub search was rate limited once; a repo with no stars and no topic could be missing from section 1 (I).

## 7. Sources

Clones (read only, in the lab priorart folder, shallow, outside this repo): `dulingzhi_koolo`, `vietdungdev_Koolo-DiobyteVersion`, `johannes-do_botty`, `jcageman_Diablo2Clientless1.09`, `ResurrectedTrader_d2bsng`, `ResurrectedTrader_D2BotNG`, `blizzhackers_pickits`, `Botty-d2r_Safe-d2r-bot`, `dkuwahara_D2NG`, `blacha_diablo2`, `GitMyCode_d2r-chicken-bot`, `floowsnaake_DiaFlow`, `michaelhuang8192_D2EM`, `blizzhackers_Diablo2PacketsData`. All URLs are `https://github.com/<owner>/<repo>` as in section 1. Our docs: `docs/research/act1-leveling-curve-2026-12-04.md`, `docs/research/combat-flow-review-2026-12-04.md`, `docs/knobs.md`, `docs/merc.md`, `docs/beltfix.md`, `docs/leveler.md`, `internal/diffready/difficulty_ready.json`; `docs/probes/neo-incident-2026-12-05.md` on branch `agent/neoincident` (V: read with `git show`).
