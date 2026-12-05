# Prior art reading, round 2 (card priorartround2, 2026-12-05)

> status: research, current. Docs only: no game, no Go change, nothing pushed or posted. Target is classic LoD 1.14d; D2R-only facts are flagged. This round closes the five readings that the register still listed as unread (TASK-2006 to 2009 and the Reddit rerun of `community-knowledge-2026-12-05.md`). It adds new material only; the Kolbot, other-bots, community and engine notes in this folder are not repeated.

Tags: **V** = I read the real file or page this run (path or URL named); **S** = a summary from a fetch tool or a snippet; **I** = my own arithmetic or inference; **U** = unverified. Everything is paraphrased; no code or long text is copied. Koolo is MIT, Kolbot-SoloPlay is GPL-3.0 (ideas and numbers only, nothing enters the tree).

## 0. Honest limits

- Koolo: I read the 2023 clone `dulingzhi/koolo` (last commit 2023-11-27; its `paladin_leveling.go`, `sorceress_leveling.go`, `leveling_act1.go` to `leveling_act5.go`, `andariel.go`) and the 2026 fork `vietdungdev/Koolo-DiobyteVersion` (last commit 2026-02-24: `leveling_act1.go`, `andariel.go`, `leveling_sequence.go`, `sorceress_leveling.go`, `necromancer_leveling.go`). Both are D2R tools (the memory reader, key bindings and `ClassicMode` flags are D2R). Their numbers are what a bot author chose, not game facts. I did not open the Amazon, Druid, Barbarian, Assassin and Warlock leveling files of the fork (warlock is D2R-only).
- Kolbot-SoloPlay tracker: all 38 issues (open and closed) were listed and read with `gh`, bodies and comments cut at a few hundred characters each. I did not read the fix commits except where an issue links one.
- Phrozen Keep: the fetch tool summarises pages, so every PK line is S. The knowledge base turned out to be modding file guides, not monster AI write-ups (section 4).
- Codex checks: read through the GitHub API only; no clone; nothing was run.
- Reddit: see section 5 for what the Arctic Shift API returned.

## 1. Kolbot-SoloPlay issue tracker (card spissues, P002)

V: `gh issue list -R blizzhackers/kolbot-SoloPlay --state all --limit 400` returned 38 issues (numbers 1 to 94, 2022-02 to 2026-09; 14 open). All were read. The tracker is small and mostly about installation, so it is a weak source for "what kills a leveling bot".

### 1.1 Grouped by cause

| Group | Issues | What happened | Author's answer | Reachable by our bot? |
|---|---|---|---|---|
| Wrong branch or stale copy of Kolbot or SoloPlay | #8, #21, #44, #53 (partly), #64, #66, #70, #73, #79 | reference errors, missing constants, "redeclaration of const" | use the matching `restructure` branches of both, clean install | No: we are one codebase |
| Not reading the readme (build, tags, game name) | #63, #67, #78 | build not chosen, final build not reached, own game name | readme FAQ | No |
| Non-English game client | #37, #53 | a potion-name lookup failed | use English client | No |
| Event hangs | #72, #94 | after the "Diablo walks the Earth" message the bot paused its main script and never resumed; stood in town until restart | open since 2024 (#72); #94 (2026-09) is a trace by a user with the cause named | Yes, in spirit: any pause toggled by an event must be resumed. We have no such world event offline, but our own "hold" states (panel open, portal wait) need the same no-progress timer |
| Town loop | #86 | every character goes to town for merc check and chores, returns by portal, then does it again at once; merc alive, space free, restart helps for a while | open, no answer | Yes: a repeated town round trip without progress is a bug class we can test for |
| Stall in a fight after an internal error | #66 | classic Sorceress clvl 18 Normal, mid-fight on the way to Andariel (Catacombs 3 or 4): an undefined list in the attack code, then "teleporting to town, new max gametime" and it stalls | fixed by moving to the restructure branch | Yes as a class: an exception in the attack step must end in a safe town return, not a stall |
| Pickup and stash flood | #56, #64, #34 | the runeword build files made the bot pick up every wand and shield base until inventory and stash were full; another bot bought many wands and merc gear and dropped it; keys never mulled | fixed in the restructure branch | Yes: junk-base pickup tied to recipes is a risk for our item rules |
| Crafting loop | #34 | endless remove-and-add in the cube | author could not reproduce | Weak |
| Unidentified items sold | #26 | gear put in the stash unidentified was sold before it was identified and equipped | fixed | Weak |
| Attack skill choice | #50 | a sorceress with Meteor from an item did not use it on a cold-immune boss in Nightmare; the author uses fixed known values per skill and ignores skills that come from items, because ranking every skill took too long and led to bad picks | design choice | Yes: do we use item skills when the main element is immune? See card |
| Idle waiting for mana | #31 | a low-level Necromancer stands still waiting for 1 mana to regenerate before casting Teeth (4 mana) once potions run out, and spends all gold on mana potions | closed, fix not described | Yes: matches our clvl 1 to 12 caster pace |
| Hardcore deaths to dolls | #35 | Durance of Hate level 2: hardcore Paladins keep dying to dolls (they explode); the user asked for the avoidance the Baal script has | open, one question from the author | Not for Act 1 Normal (no dolls); for later acts |
| Hardcore and class specifics | #20, #47, #17 | a Whirlwind error, invisible packet-cast spells ("is it attacking?"), a witch that did not attack | fixed or FAQ | No |
| Respawn after death | #76 | a clvl 99 test character restarts the quest list after each death; author: it is a leveling bot, it redoes tasks | by design | No |
| Seals and quests | #40, #46 | Summoner script loop (tp, idle, switch to Tombs, leave), sorceress skipped the last seal, one finished Normal without the socket quest | #40 asked for logs | Weak (Act 2 and 4) |
| Feature requests | #61, #62, #84 | refactor into background workers; use the `players` command for more XP; merc hire and revive fixes | declined `players` ("not out of the box, never likely") | `players 8` is a known single-player XP and drop booster: U whether our fork honours it |

### 1.2 What the tracker says about our numbers

- Nothing in 38 issues reports a low-level boss death in Normal, so the tracker neither supports nor contradicts the Andariel gate. The only Andariel-adjacent report is #66 (a software stall at clvl 18 Normal), and #53 (Den and Andariel script failing with a language error).
- #66 shows a real player running a classic Sorceress into Catacombs at clvl 18 in the same breath as our gate (V, #66 body: "level 18 normal", "on the way to andariel (cata3or4)"); the bot used `Teleport` there, so it is a Kolbot Sorceress with Teleport, not a comparable run.
- #50 and #31 are the two that touch combat quality: item-skill blindness and mana idling.

Proposed action: cards 2253 (progress watchdog for town loops and stalls) and 2254 (do not idle for 1 mana).

## 2. Koolo leveling routes (card kooloroutes, P008)

### 2.1 Act 1 route, 2023 clone (V: `internal/run/leveling_act1.go`, `andariel.go`)

Order in one pass of the loop (all values as written in the file):
1. Den of Evil if the quest is open: Blood Moor, buff, Den, clear the whole area.
2. If clvl is under 13: run the Countess (runs in the Forgotten Tower for runes) instead of anything else. So the author's Andariel floor is clvl 13 (V, line 34).
3. Rescue Cain (Inifuss tree in the Dark Wood, scroll to Akara, then Tristram) if Cain is not in town.
4. Andariel: waypoint to Catacombs 2, buff, walk to Catacombs 3, then Catacombs 4, go back to town at once ("to pick up pots and heal, just in case"), buy antidotes from Akara (4; 8 when the merc is alive), drink the first 4 and hand the rest to the merc by clicking its portrait, portal back, buff, walk to a fixed spot (map coordinates 22561, 9553 in D2R world units), then run the class kill routine, return to town and talk to Warriv.

New to us (not in the Kolbot notes): the portal is opened from the arrival of Catacombs 4 and the hero walks back to a known stand point; the antidote count doubles when a merc lives and the merc is fed; the clvl 13 floor.

### 2.2 Act 1 route, 2026 fork (V: `leveling_act1.go`, `andariel.go`, `leveling_sequence.go`)

- Quest first: Den, then Cain if not done (Normal and Nightmare).
- Normal and clvl under 12: Tristram runs; from clvl 6 (and clvl under 12, or under 16 with one extra condition I did not trace) the Countess is farmed for runes (the Barbarian only while its runeword needs them); sorceress clear radius is 4 in Tristram and 15 for the Countess.
- Then Andariel: clear radius 15, belt columns set to 2 healing, 2 mana.
- The Andariel run: waypoint to Catacombs 2, walk to Catacombs 4, return to town, buy and drink antidotes (a constant of 10 per drinker, counted for hero and merc), portal back, then for a leveling character walk eleven fixed points through the room clearing radius 25 then 15 around each, move to an attack point, and only then search for her: if she is not visible, it walks six deeper points (the last ones next to her throne) until she appears. Back-to-town checks (no potions, merc dead, equipment broken) are switched off while it fights and restored after.
- Config the sequence writes at clvl 1 (V, `leveling_sequence.go` 705 to 838): hire a merc once the Blood Raven quest is done or clvl is 8 or more; Normal belt is 2 healing and 2 mana columns, carry 4 healing and 8 mana, no rejuvenation; healing potion at 85 percent life, chicken at 30, leave for town at 50, merc potion at 55 (Normal and Nightmare); Hell raises these to 90, 40, 60 and 80 and adds a rejuvenation column; ShouldHireAct2MercFrozenAura is set (Act 2 merc with an aura).
- Pace gates: Act 2 route waits for clvl 18 before Duriel (2023 clone, `leveling_act2.go:40`; the comment in the file says it wants 21); Act 5 raises difficulty at clvl 46 (Nightmare) and 65 (Hell).

### 2.3 Class kill routines (V)

| Class | File | What it does against bosses |
|---|---|---|
| Paladin, 2023 | `paladin_leveling.go` | Skill order to clvl 21: Might 1, Sacrifice 1, Resist Fire 3, Holy Fire 6, Zeal 1, then Holy Fire to the end of the first block (about 22 points). Stats: Dexterity target 25 and Vitality 150 under clvl 21. Holy Fire is the aura binding below clvl 18; Concentration from 18 once learned. Zeal at distance 1 to 3, one attack per cycle; attack loop cap of ten rounds per target. Respec at clvl 21 when Holy Fire is above 10 points (then Hammerdin: Holy Bolt, Blessed Hammer, Vigor and aura points, Blessed Hammer from clvl 18 once bought). No special Andariel stance. |
| Sorceress, 2023 | `sorceress_leveling.go` | Fire Bolt to 8 points, Frozen Armor, Static Field, Warmth, Telekinesis, Fire Ball from clvl 12, Teleport from clvl 18 or so, Fire Mastery; respec at clvl 25 once Fire Ball is above 10 (to Blizzard). Boss opener: one Blizzard from 25 to 30 tiles, then Static Field at distance 3 to 5 for 8 casts in Normal (6 otherwise), then the normal attack. Stats: all Vitality below clvl 9, then Energy 45 and Strength 25. |
| Sorceress, 2026 fork | `sorceress_leveling.go` | Boss targets (Andariel, Duriel, Izual, Diablo, Baal, Ancients) get: one Blizzard, then Static Field while the boss life is above 40 percent in Normal and Nightmare (70 percent in Hell), only inside 4 tiles, then the main skill. In Normal vs Andariel, when closer than 10 tiles it steps back to one of three fixed tiles on a line (D2R map coordinates 22547 by 9591, 9600, 9609, in that order, once each). Attack loop cap 300 for bosses. |
| Necromancer, 2026 fork | `necromancer_leveling.go` | Bone Armor kept up; Amplify Damage when the target lacks it (every 2 s at most); Teeth (Bone Spear) as the main skill until the clvl 26 respec; vs a boss: Bone Prison when it is within 15 tiles, reposition when it is closer than 6 tiles, or under 50 percent life and closer than 10, or other monsters within 5; safe stand ring of 10 to 12 tiles; retreat (portal out) under 30 percent life. Max 200 boss loops. |

### 2.4 How it bears on our numbers

- Gate: both Koolo versions go to Andariel after Den, Cain and Countess farming at clvl 12 to 13 for a Paladin and a Sorceress. Our gate is 18 (V `internal/plandata/actgates.json`). The same gap the community note found (C1) shows in bot code, but Koolo has a merc and a belt of 4 healing potions plus antidotes, and it clears the room first. The nearest thing to our "stairs room staging" is the walk through eleven clear points (2026).
- Static Field in Normal: our decomp record says Static Field does nothing at or under the floor, 0/33/50 percent for Normal/Nightmare/Hell (V `docs/decomp-queue.md:59`, `docs/research/pr-static-draft.md`). The 2023 clone's 8 casts in Normal match a floor of 0: each cast takes 25 percent of current life, so 8 casts leave about 10 percent (I: 0.75 to the power 8 is 0.100; 6 casts leave 0.178). The 2026 fork stops at 40 percent, which is a floor it guessed or chose for safety, not our value. Our own `docs/andarielsme.md` says Static Field is not an opener by default (V file). Koolo is the first working bot that opens with it. This is the Static Field opener question; card 2255 asks for the measured drill the SME note demanded.
- Potion lines: Koolo's 85 percent heal and 30 percent chicken are not ours to copy; our retreat knobs live in the contracts (not read here). The merc potion line (55 percent) and the 4 plus 8 belt are the data points.
- Merc feeding: the portrait click that hands antidotes to the merc is D2R interface; in 1.14d the same action exists (S: Arreat Summit hireling text; U for our UI route).

## 3. Codex check corpus (card codexchecks, P009)

V: GitHub API read of `Nugwa628/d2-114d-codex` (pushed 2026-10-30). No clone exists in the repo or the lab (`~/d2d-lab/priorart` has none); in our docs "codex" otherwise means our own in-game codex screen.

- Licence: `LICENSE` is MIT but explicitly covers the `tools/` directory only; the checks, specs and facts sit under `LICENSE-DOCS` (not read), the decompiler output is unlicensed. Owner rule (`docs/process/gamecode-guard.md`): read for reference, never copy. So nothing here may be copied; the format and the list of ideas are fine.
- Size: `traces/checks/` holds 1,425 hand-authored `.check` files at the top level and 2,577 generated ones in `traces/checks/gen/` (V, tree listing: 335 per monster class, 571 objects, 368 missiles, 184 states, 136 levels, 66 super uniques, 64 monster skills, 42 unique modifiers, 39 waypoints, 210 player skills: 30 per class) plus 141 cube checks. That is the "about 4,100" of the README.
- Format (V, three files read): a text script, not a trace with expected values. Header lines (save template, class, level, seed), a tick count, channels to compare (`state`, `packets`, `rng`), a warp target (`poke warp 2` is the Blood Moor, with a variant that empties its population), pokes at ticks (`poke spawn <class> @x+3 @y normal`, `poke seed-game`, `poke stat @player 6 ...` to set life, `poke missile ...`), and optional scripted input (`clickunit`, `key 1`, `rclick`). The expected outcome is not in the file: it is recorded by running the script on the real 1.14d game and on the reimplementation and diffing (spec path `specs/tools/scenario-diff.md`). So a check is a reproducible scenario, which is the useful part for us.
- Normal Act 1 relevance: about 42 `a1-*` files, mostly warp checks per level; Blood Moor fights: `combat-melee-fallen` (clvl 3 Barbarian with a short sword, a Fallen party spawned 3 sub-tiles east, a click to attack), `combat-fallen-hits-player` (monster melee, hit recovery, damage), `combat-potion-midfight` (set life to 10 points, drink a belt potion), `combat-champion-pack` (champion Fallen pack and Fire Bolt), `combat-monster-missiles`, `combat-arrow-quillrat`; `mon-andariel-cs` spawns class 156 (Andariel) 4 sub-tiles from a clvl 30 Sorceress in the Blood Moor and compares packets while she uses her poison spray (it checks the spray at frame 130 to 177 and reports that the local player life diverges after frame 178, a client side hit points gap). No check puts the real Andariel in her room or measures a kill.
- Which ten could run against our fork now: none run as they stand, because the `poke` and `scenario-diff` tools are theirs (cloud-game runner, trace recorder); our emulator and lab have no equal poke channel (U: not checked in the fork). They are a list of ten scenarios to rebuild with our lab setup writes (ADR 0014 SETUP): (1) Fallen melee at 3 tiles, clvl 3, (2) Fallen hits the player, (3) belt potion at 10 life mid fight, (4) champion Fallen pack with Fire Bolt, (5) the monster missile pack, (6) Quill Rat arrows, (7) Andariel spray from 4 tiles, (8) an unpopulated Blood Moor baseline, (9) poison cloud trap, (10) the cold plains waypoint pack. Card 2259 proposes them as our own no-regression drills.
- Nothing in the corpus contradicts a number of ours; it contains no assertions.

## 4. Phrozen Keep (card phrozenkb, P003)

S for every line (fetch tool summaries, `d2mods.info`). The site answered; I saw no login wall this time (the Wayback Machine and Fandom were not tried).

- The knowledge base is a modder's file guide set (about 20 categories; the game mechanics category holds one article, on the `/time` switch). Searches for AI, aggro, hit recovery and bosses returned none; a forum title search for "monster aggro hit recovery" returned 0 results. So P003 is not the source for monster AI that the register hoped.
- Useful facts that I could use:
  - `MonStats.txt` guide (a=360): the Boss flag makes a monster ignore area-based levels and use its own level columns, a super unique boss gets 3 more levels, bosses are immune to stun and Crushing Blow does half effect; resistances are per difficulty, 100 or more is immunity, 5 points of reduction per 1 percent above 100; "Threat" ranks AI targeting, which is why a merc picks an egg first. It does not cover aggression or hit recovery.
  - `DifficultyLevels.txt` guide (a=160): `StaticFieldMin` is the maximum share of monster life Static Field can remove (0 restores classic behaviour), `MonsterSkillBonus` adds skill levels to monsters, `HireableBossDamagePercent` is the share of damage a mercenary does to act bosses, and Unique and Champion damage bonuses are coefficients. No values are listed. Our own table values (0/33/50) come from game.exe reads, so this page only confirms the knob exists.
  - `SuperUniques.txt` (a=162): `hcIdx` over 65 gives a plain boss; Mod1 to Mod3 are modifier ids; minion counts are a range; higher difficulties add one (Nightmare) and two (Hell) extra abilities. This fits the "extra modifier by difficulty" rule in our super unique notes (U against them, not compared here).
  - `MonStats2` (a=359): `mGH` 0 means instant hit recovery (golems), `mKB` governs knockback, small units take full knockback and large units 25 percent.
  - `Hireling.txt` (a=285): hit points, defence, resistances and damage per hireling level; the experience threshold uses Exp/Lvl times level squared times level plus 1; the hire cost "compounds by level" with no formula.
  - A forum thread (viewtopic t=69614) is a hex patch that restores the AI of Uber Baal, Mephisto and Diablo in 1.14d; it shows the monster AI is selected by the bosses' stat rows and that the 1.14d executable overrides it (S, one line).
- Refused or empty: no `Experience.txt` penalty text, no Andariel thread found, no aggro range page. Hit recovery and aggro stay with `d2-recon` and the codex specs (V in the register).

## 5. Reddit rerun (Arctic Shift API, curl only)

Method (V, curl to `https://arctic-shift.photon-reddit.com/api/posts/search` and `/api/comments/search?link_id=t3_<id>` only; no browser, mirror or MCP). Results: the API answered "Timeout. Maybe slow down a bit" for most calls, in under a second, which looks like rate shedding rather than a slow scan. What worked was one request at a time, a retry every 30 to 45 seconds up to eight times, windows of about a year, `limit` 40 and `fields=id,title,score,num_comments,created_utc`. About 2 in 3 calls passed that way. The `title` filter matches a phrase, so "Andariel too hard" over 2021-09 to 2026-12 returned nothing in five year windows on r/diablo2 (V: empty `data` arrays).

What came back (S, titles and top comments; paraphrased):
- r/diablo2, title "kill Andariel": 11 threads in five windows (2021 to 2025). The only ones on topic: "Do you guys kill the elite packs on the way to Andariel and Mephisto or skip" (2021, 19 comments), "how long does it take you to kill Andariel on NM single player" (2022, 13), and "Best way to kill Andariel" (2025, 34 comments). Everything else is drop reports, a Steam Deck post and a Martial Artist Assassin one-hit video.
- r/diablo2resurrected, "Andariel", "kolbot" and "leveling guide" over 2022 to 2025: 6 threads, none on early survival (visage and drop threads, one "Level 1 HC Andariel" clip whose comments say the clip used fire potions and gained only a sliver of XP at level 1). Kolbot search: 0 posts in four windows (one window failed), SoloPlay experience posts: none found.
- r/diablo2 "leveling guide": 6 threads (Maxroll Act V Nightmare Sorceress trouble, Necromancer and Barbarian guides, a Wind Druid offline guide). Not read beyond titles.

What the comments of the three on-topic threads say (S, I, endgame players, D2R and 1.14d mixed, not Normal clvl 12 to 18):
- Elite packs on the way (2021): most commenters kill them for drops; several skip the Mephisto packs because of exploding dolls; one kills packs on the way to Andariel only when a mana potion was used and a restock is wanted. Three mention that a pack in her room dropped a high rune. Bears on staging: killing the middle room before the pull is common practice, for loot and to avoid dying "somewhere in between" (matches `stairs-room staging`, card 2063).
- "Best way" (2025): fire is the favourite element ("she is scared of fire", fireball or hydra kill her almost at once; one Sorceress uses Meteor, then Static Field to half life, with a Teleport stomp); Blizzard works in two casts for another. The same Static Field before the main spell idea as Koolo, from an independent source (S, one commenter, endgame gear).
- A Paladin player dropped Hell Andariel rewards on a Steam Deck: no strategy content.

Findings that count: (1) no Reddit thread supports or contradicts the gate 18 or any kit number, because none is about Normal at clvl 12 to 18; (2) the independent mention of Static Field to half life backs card 2255; (3) the community note's "none read" remains true for early survival. Gap: the API cannot be searched by loose phrases in this window, so a later sweep should use single-word title filters in 3 month windows ("Andy", "Andariel") and read comment trees for threads with 10 or more comments.

## 6. Contradictions with our data

| # | Source says | Ours | Verdict |
|---|---|---|---|
| R1 | Koolo (2023 and 2026): Andariel at clvl 12 to 13 for Paladin and Sorceress with merc, antidotes, room clear | gate 18 (V actgates.json) | A bot author's timing with a merc; it supports measuring a lower gate (card 2061 stands) |
| R2 | Koolo Sorceress opens a Normal boss with Static Field, 8 casts, then fights | `docs/andarielsme.md`: no opener; pinned by a test | Contradiction in design; arithmetic says the floor of 0 allows it. Needs a drill (2255) |
| R3 | Koolo gives antidotes to the merc as well (4 plus 4, or 10 each in 2026) | board kit 2 antidotes for the hero (docs/research/community-knowledge C5) | Ours is thinner; 2064 plus 2251 |
| R4 | Koolo hires the merc once Blood Raven is done or at clvl 8 | our leveler hires when the plan row says (U) | Not checked; card 2256 |
| R5 | SoloPlay author uses fixed per-skill values and ignores item skills (#50) | our attack picker not read here | Open; card 2254 |

## 7. Proposed cards (2251 to 2259, hand written under `backlog/tasks/`)

All are To Do, lane later, `verified: U`, kind research or drill, one owned file each. Each carries the concrete rule and a no-regression sketch.

| Card | Title | Source | Concrete rule | No-regression check |
|---|---|---|---|---|
| 2251 | mercantidote | Koolo 2023 and 2026 (V) | When the merc lives, buy 8 antidotes (4 hero, 4 merc) and give the merc its share before the pull | arena at fixed clvl with merc: poison life lost per fight and merc deaths, with and without the merc share; hero kit unchanged |
| 2252 | stageonce | Koolo (V) | Walk to the Catacombs 4 arrival, return by portal, restock, return, walk to one fixed stand point, then pull | check that a staged restock adds no more than N game minutes and removes at least one retreat per attempt |
| 2253 | townloopguard | SoloPlay #86, #66, #72, #94 (V) | A watchdog: two town round trips without a kill, pickup or area change turn on a no-return hold and raise a log line; any exception in the attack step ends in a town return | scripted fake with a merc check that keeps failing: the run must end the loop within N trips |
| 2254 | manaidle | SoloPlay #31, #50 (V) | Below clvl 12 a caster with no mana potion switches to its basic attack instead of waiting for one mana; item skills are used when the main element is immune | arena clvl 5 to 10 caster: idle seconds per kill drop, kills per game minute do not fall |
| 2255 | sfopener | Koolo 2023 and 2026 (V) | Sorceress opener on Andariel: one ranged skill, then Static Field within 4 tiles until the floor (Normal floor 0 so cast until life is low, with a per cast retreat rule), then main skill | arena cells with and without the opener at clvl 15 to 18: win rate, kill seconds, life at the end; no cell may do worse than the no-opener table |
| 2256 | mercwhen | Koolo 2026 (V) | Hire a merc when the Blood Raven quest is done or at clvl 8, whichever first | pace tables: clvl 8 to 15 minutes with the early merc; deaths and gold per hour |
| 2257 | necrostance | Koolo 2026 (V) | Necromancer boss stance: Bone Armor up, Amplify Damage on the boss, stand 10 to 12 tiles away, Bone Prison inside 15, back off below 6, portal out below 30 percent life | arena Andariel clvl 16 and 18 with and without; deaths and kill seconds |
| 2258 | palfirezeal | Koolo 2023 (V) | Compare our Paladin point order to the Holy Fire route (Might, Sacrifice, Resist Fire 3, Holy Fire 6, Zeal) to clvl 13 as the pull level | a table diff plus an arena run clvl 13 and 15; never lowers our current gate pass rate |
| 2259 | codexscenarios | codex checks (V) | Rebuild ten of the codex Blood Moor scenarios as our own setup scripts (list in section 3) | each runs twice with the same seed and gives identical output; none reads the codex files |

## 8. Proposed register changes (the register itself is edited in this branch, see the commit)

- P002 SoloPlay issue tracker: N MISSED to V (38 of 38 issues read, fix commits not read).
- P008 Koolo routes: M to V (act 1 to 5 route files and the Paladin, Sorceress files of the 2023 clone; Necromancer, Sorceress, Andariel files of the 2026 fork; Amazon, Druid, Barbarian, Assassin not read).
- P009 codex checks: S to V for format and corpus shape (about 12 files read); nothing run.
- P003 Phrozen Keep: N to S (KB read, no AI content); P026 Reddit: N to S (about 25 searches and 3 comment trees read; nothing on early survival).
- New rows: `vietdungdev/Koolo-DiobyteVersion` is already in the lab; add as a row of P008 (MIT, last commit 2026-02-24).
- Not read: Koolo Amazon, Druid, Barbarian, Assassin and Warlock leveling files, the SoloPlay fix commits, Phrozen Keep forum threads (only the KB and one search page).
