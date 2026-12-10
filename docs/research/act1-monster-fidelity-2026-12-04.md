# Act 1 monster fidelity: every class that spawns in Act 1 Normal, game.exe 1.14d vs d2d (card monfid1, 2026-12-04)

> status: stale rows updated 2026-12-09 from the six traces decomp45 to decomp50 (`decomp45-skmage-vampire-trace.md`, `decomp46-countess-bloodraven-trace.md`, `decomp47-missile-flight-hitrecovery-trace.md`, `decomp48-attack-cadence-trace.md`, `decomp49-fallen-pack-raise-trace.md`, `decomp50-act1-unique-mods-trace.md`); the edit list is section 3 of [decomp45-50-synthesis-2026-12-09.md](decomp45-50-synthesis-2026-12-09.md). Rows F1, F2, F7, F8, F11, F12, F15, F18, F20, F21, F22 and layers L6, L7, L10, L12 now follow it.

> status: research, current (static audit). Owner question 2026-12-04: does d2d behave like game.exe 1.14d for each Act 1 monster class, so that no off-behaviour monster throws our kill rates, danger and gate numbers out of whack? Docs only: no game, no Wine instance, no d2d slot, no Go change, nothing pushed or posted. The first pass (sections 1 to 13) was written in the evening with no emulator job; the night run of 2026-12-04 (23:00 to 23:40 EST, section 14) re-ran the Act 1 think replay and the monster rate and get-hit-length oracles against the fork head and changes the verdicts below as stated there. The Act 2 pass is the follow-on card `monfid2` (not started). Andariel (S1..S5) belongs to `fidstatic`, the live comparison to `fiddyn`; neither is repeated here.

Tags: **V run** game.exe's own code run under the emulator against d2d's code (counts in the cited trace; nothing re-run here); **V read** read in the game.exe disassembly (address) or in the d2d source (file:line, fork head below); **D** derived from the MPQ tables (`tools/emu/mf1_classes.py`, `am_env.sh table`); **S** an existing trace or upstream proof of ours (named); **I** inferred; **U** unverified. A claim a PR or a gate could rest on needs V run; everything else here is a pointer.

d2d read for this card: the fork worktree on branch `didle/navtruth-20261204`, head `c8e3eeeab` (on the private fork remote), 5,929 commits. The older traces compared an OLDER d2d (upstream f8aab0e8 and earlier); section 2 reconciles them with this head.

## 1. Answer in nine lines

1. **Class list (D):** 57 monster ids are named in the Act 1 `mon` / `nmon` / `umon` columns of Levels.txt (40 Act 1 levels); 55 of them spawn in Normal (`foulcrow1` Foul Crow and `foulcrow2` Blood Hawk are NM / Hell columns only: in Normal the crows come out of the Foul Crow Nest and Blood Hawk Nest rows), plus the Act 1 superuniques (Bishibosh, Bonebreak, Coldcrow, Rakanishu, Treehead WoodFist, Griswold, The Countess, Pitspawn Fouldog, Flamespike, Boneash; Corpsefire is a zombie1 superunique) and the act bosses Blood Raven, The Smith and Andariel. They fall into 23 behaviour families (section 4).
2. **The rule layers match.** Base stats of every row: 242,220 cases and 85,213 real Normal units, 0 differ (V run, S monster-stats-trace). Wake radius and think cadence: 141,088 and 55,268 cases, 0 differ (V run, S mon-wake-trace). Melee roll, to-hit and get-hit: 100,000 / 100,000 / 100,672 cases, 0 differ (V run, S monster-attack-trace). Velocity: 122,646 cases x 2 seeds, 0 mismatches (V run, S fid-monster-move, matrix MA12). The think of 20 Act 1 AIs was run in game.exe against d2d (V run, S monster-ai-trace, monsterai2-trace, covmonai2-trace, monsterskill-trace).
3. **Most deviations those traces found are already fixed in the fork head (V read, section 2):** the 75 percent base velocity (#171, 2026-11-02), the paces of Zombie, Brute, Blood Hawk, Corrupt Rogue and Lancer, Fetish, the Fallen flee, the shaman corpse reach (#167, 2026-11-02), boss and minion level / experience / mods (#157 and later), monster regeneration (hostile monsters too, `fight/strike.cpp:1031`), missile physical brackets, HitShift, row element and the can-block gate (2026-11-01 and 2026-11-15), Nightmare / Hell area level (`start_level`), ghostly speed. `rule-coverage.md` and the matrix rows still show the pre-fix state.
4. **Verdicts (23 families, after the night run, section 14): 15 MATCH, 3 DEVIATES (Foul Crow Nest label, Fetish back-off, Arach charge), 5 UNTESTED** (section 4 rows are the pre-run text; section 14 lists the changes). After decomp45-50: F15, F18 MATCH, F2 DEVIATES, F20, F21, F22 PARTIAL; the owner recounts from the table. MATCH means: stats V run, think V run, and the head has the rule by V read; the "after the fix" replay of the committed corpora is in the head's CI (S), not re-run here.
5. **Open deviation (D, small):** Foul Crow Nest ends with mode 0 + flag 0x20000, d2d with `die` (521 of 1,500 act labels, effect I).
6. **The risk that remains is in the layers nobody compared, not in the rules:** monster attack and cast cadence in frames, monster missile flight and collision, path and crowd behaviour at doors, pack integration (room scan reach, rally, dying scan), Fallen Shaman Resurrect outcome, and the runtime effects of unique mods. All were U; section 6 ranks them (top 10 with closing steps). After decomp45-50 cadence, flight, Resurrect outcome and unique mods are compared (decomp45-50-synthesis-2026-12-09.md section 3); pack integration partly.
7. **Which monsters could make Normal Act 1 easier or harder than the original (I, section 7):** the Fallen family is 41.5 percent of all kills in the recent lab logs and its think is exact; the families that could move the numbers are the shooters (about 15 percent of kills: flight U, direction unknown, a quarter-turn aim comment in d2d points to EASIER), the shamans (7.7 percent: raise outcome U) and every melee family through the cadence layer (U, either way). A guess at the size is a factor between 0.9 and 1.15 on hero damage taken (I, labelled in section 7).
8. **No PR candidate** (section 9): nothing here is a proven d2d deviation, because no differential was run.
9. **Bot findings B1..B5** (described, not changed, section 8). **Glossary:** no missing term.

## 2. What changed in d2d since the traces (reconciliation, V read of the fork head)

Each row: the trace's deviation, where the head stands, with commit or file:line. "closed" = the head implements game.exe's rule as the trace described it (V read); the post-fix differential is the head's CI replay of the corpora in `tests/mon_ais_*_cases.inc` (S; I did not run CI), so the tag for "after = 0" is S, not V run.

| id | trace | d2d then | d2d head `c8e3eeeab` | tag |
|---|---|---|---|---|
| C1 | monsterai2 D7: stat 0x43 starts at 75 (`0x573f16`), d2d 100 | plain walk 4/3 too fast | `kMonsterVelocityPct = 75` (`game/ai/units.hpp:42`), used `ai.cpp:1944`, pets; commit 8bf07f127 / #171 (2026-11-02) | closed, V read |
| C2 | monster-ai D1..D6, monsterai2 D1 (Fallen flee 50), D8 | Zombie, Brute, Blood Hawk, Corrupt Rogue / Lancer, Fetish, Fallen set no pace | `rules/ai/thinks/act1.hpp:27-34` (Zombie pace 100), `:71-77` (Brute pace 100 less life %), `:53-69` (Blood Hawk aip5), `:88-100` (Rogue aip4), `:170-174` (Fallen flee pace 50), `:420-455` (Fetish pace 50); #167 (2026-11-02) | closed, V read |
| C3 | monsterai2 D3: shaman corpse reach | unique shaman took any corpse within 80 | `ai/act1.cpp:33-60` `shaman_corpse_reach` (aip4 squared, not a champion), 2b1a2f557 | closed, V read |
| C4 | monster-mods D1, D2, G1, E2 | boss rows at +3 level, minions without mods, ghostly slowed, cold enchanted length | life / defence / exp from the MonStats level, level +3 only on stat 12 (`rules/monsters/monsters.cpp:288-309`; 98c248d39 2026-10-31); minion +3, x5, own mods (`uniques.cpp:171-175`); ghostly returns before its speed store (`:198`; b4a1e5da7) | closed, V read (matrix MA06: pr-mods merged) |
| C5 | monster-stats D2: no monster regeneration | none | `monster_regen` set at spawn (`monsters.cpp:303`), applied each frame to a hurt monster (`fight/strike.cpp:1031`); pets: `fight/pets.cpp:85` (commit 0b2086d28, 2026-11-24, `pet_regen.py` runs game.exe's summon regeneration) | closed, V read; V run for summons (S) |
| C6 | monster-stats D1: NM / Hell level from the area | `Level(N)` column | `start_level(type_info, difficulty, area)` (`monsters.cpp:288`) | closed, V read (Normal unaffected) |
| C7 | monster-missile D1..D4 | brackets, HitShift, row element missing; always blockable | `monster_shot_phys` / `monster_shot_stats` (`ai.cpp:3773-3810`): brackets, `<< hitshift`, row element, `unblockable = physical == 0` (02205609e 2026-11-01, 754c69cc5 2026-11-15) | closed, V read |
| C8 | monsterai2 D4..D6 Blood Raven | no pace, own distance only | `thinks/act1.hpp:207-260` `blood_raven_from` (home word, target distance, paces) | closed by port, V read; no "after" differential (U) |

## 3. Method and monster mix

1. **Class list (D):** `bash tools/emu/am_env.sh table levels` and `table monstats`, then `python3 -I tools/emu/mf1_classes.py levels.txt monstats.txt` (the script I committed): every id in `mon`1..10, `nmon`1..10, `umon`1..10 of the Levels rows with Act 0 (40 levels, Rogue Encampment to Catacombs 4), with AI, level, Velocity / Run, MissA, skills, Normal resists, DamageRegen, aidel, `rangedtype`, and the Normal areas. Superuniques from `superuniques.txt` (hcIdx 0..8, 9 and the act bosses).
2. **Monster mix (D + recent logs):** `python3 -I tools/emu/mf1_killmix.py LOG...` over the 31 bot logs of the lab sweeps and the earned-skill runs of 2026-12-04 (Paladin and Sorceress; 95,912 "combat kill" lines). Caveat (I): these runs cover the early areas more than Catacombs; a family's share is its share of kills in those runs, not of a full Act 1 clear. Per-clear populations are in `areamon-table.csv` (V run, 12 seeds).
3. Per family I used: stats (monster-stats-trace R1/R3), think (the AI traces), record (monster-missile-trace, monsterskill-trace), mods (monster-mods-trace, uniqmods-trace), d2d side by reading the head. Nothing below was disassembled again.

Kill share by family (recent logs, % of 95,912): Fallen 41.5, Fallen Shaman 7.7, Zombie 7.5, Skeleton 6.8, Corrupt Rogue 6.8, Crows and nests 6.1, Corrupt Archer 4.7, Quill Rat 3.4, Corrupt Lancer 3.3, Brute 3.0, Skeleton Archer 2.0, Bighead 1.6, Goatman 1.4, Wraith 1.0, Skeleton Mage 0.6, bosses and uniques about 0.5, Fetish 0.3, Arach 0.2, Vampire 0.2, Gargoyle Trap 0.1.

## 4. Per-family verdict rows (the section-7-style cell texts)

Columns: ids (names) and share; stats; AI think; skills / missiles; mechanics; regen / speed / resists (all Normal: regen row 2 = life/2048 per frame, below 1 hp per second for every plain row, I; velocity base 75 percent, C1; resists as D below); verdict. "think V run" counts are from the cited trace; "head" = the d2d head by V read (section 2).

| # | family (ids, names, share) | stats | think | skills / missiles | special mechanics | verdict |
|---|---|---|---|---|---|---|
| F1 | Fallen: fallen1 Fallen, fallen2 Carver, fallen3 Devilkin, fallen4 Dark One (41.5 %; Wilderness 1, Caves 3-5, Crypt 3, Courtyard 2, Jails; Vel = Run 5/5/6/6) | V run (rows and units, 0 differ) | Fallen think 3,000 cases: no command 1,500 / 0 differ, flee 416 of 416 differed in pace only before C2, command word 2 510 of 1,500 (unreachable, I) (V run, monsterai2 Q2, Q3) | A1 only; no ranged | rally to leader (aip1 %, within 15), command 1 to group, flee a dying kin (pace 50, back off 12); wake only inside aip2 = 10 or when hit or rallied (S mon-wake) | **MATCH** at head (C2). Integration: rally goes to the leader's whole group, dead included (decomp49 Q1, Q2: V read + V run); raise keeps the command (E3); dying scan equal except ring overflow (S decomp34) |
| F2 | Fallen Shaman: fallenshaman1 Fallen Shaman, 2 Carver Shaman, 3 Devilkin Shaman, 4 Dark Shaman (7.7 %; Fire res 25 / 30 / 35 / 40 = `ResFi`) | V run | think 1,500 / 0 differ after labels (V run); non-unique shaman raises own-minion corpses at any distance (`FUN_005dcda0`, `near_distance <= aip4^2`, V run 3,844 of 3,844); d2d 24 subtiles Euclid DEVIATES (E1, easier); raise result: life = max, mode S1 about 32 frames (E4); corpse callback `FUN_005f1380` run on 12,000 candidates (V run game side), head matches by read (C3) | Skill1 Resurrect, Skill2 ShamanFire (a missile with no physical record: unblockable, C7) | raise a Fallen / Shaman corpse (aip1 %, within aip4 squared), shoot inside aip5; raised unit: full life, flags 0x4020000 no exp no drop (head `ai.cpp:2473-2487`, V read of `FUN_005cc960`) | **DEVIATES** (small, d2d easier; decomp49 E1 to E4), not UNTESTED. The line test `FUN_005fd470` mask 0x3c01 with real collision were never differenced (monsterskill D1; the head feeds `input.usable`, U) |
| F3 | Zombie: zombie1 Zombie, zombie2 Hungry Dead, zombie3 Ghoul (7.5 %; Vel 1, Run 3 / 4) | V run | 3,000 cases, pace 100 and run missing in the old d2d (649 differ) (V run); head sets both | A1 / A2 | hit or aware inside aip2 = 10 (Hell 20) then runs; always runs in Burial Grounds | **MATCH** at head (C2). Poison res 50 (D) |
| F4 | Skeleton: skeleton1 Skeleton, 2 Returned, 3 Bone Warrior (6.8 %; Cave 2, Crypts, Graveyard, Tristram, Cave 5) | V run | 3,000 / 0 differ (V run) | SkeletonRaise = spawn skill (U) | walk in aip1 %, melee aip3 % | **MATCH**. Poison res 50 |
| F5 | Corrupt Rogue: corruptrogue1 Dark Hunter, 2 Vile Hunter, 3 Dark Stalker (also The Countess), 4 Black Rogue (6.8 %; Vel 5-7, Run 5 / 8 / 10 / 12) | V run | 3,000, 917 differ in pace and run before C2 (V run) | Dark Stalker row carries CountessFirewall@10 (the Countess uses this row; her trigger U) | runs in past `20 - 3 x difficulty` | **MATCH** at head (C2); Countess firewall trigger **UNTESTED** (see F21) |
| F6 | Crows: foulcrow1 Foul Crow, foulcrow2 Blood Hawk (NM / H rows; in Normal they come from the nests) and crownest1 / 2 (6.1 % together) | V run | Blood Hawk 1,686 of 3,000 differed in pace (V run), head sets aip4 / aip5 paces; Foul Crow Nest 521 of 1,500 differ in one act label (V run) | Nest@1 lays crows (Skill1 Nest) | nest lays every aip1 frames while a spot is free, then ends | **DEVIATES** (small): nest ends with mode 0 + flag 0x20000 in game.exe, `die` in the head (`thinks/act1.hpp:207`); effect I (equal if 0x20000 means no loot or exp); crows themselves **MATCH** |
| F7 | Corrupt Archer: cr_archer1 Dark Ranger, 2 Vile Archer, 3 Dark Archer, 4 Black Archer (4.7 %; Vel 4-6, Run 4-9) | V run | 3,000 / 0 differ (V run, monsterskill) | MissA1 cr_arrow1-4 (record V run, C7); no skill slot | second-target search, runs in at distance, back-off under 6, no line test | **MATCH** rule and record. launch, aim, speed, range, hit test equal (decomp47 Q1 to Q4; 400 flights 0 mismatches, V run port; head V read) |
| F8 | Quill Rat: quillrat1 Quill Rat, 2 Spike Fiend, 3 Thorn Beast, 4 Razor Spine (3.4 %) | V run | 3,000 / 0 differ (V run, monster-ai) | MissA2 spike1-4: physical brackets `(level-1) x MinLevDam` (C7) | spikes only when hit or aware inside aip1 = 10 | **MATCH** rule and record; launch, aim, speed, range, hit test equal (decomp47 Q1 to Q4; 400 flights 0 mismatches, V run port; head V read) |
| F9 | Corrupt Lancer: cr_lancer1 Dark Spearwoman, 2 Vile Lancer, 3 Dark Lancer (3.3 %; Run 4 / 6 / 8) | V run | 3,000, 1,656 differed in pace (V run); one input (`params[8] + 0xe`) is unmodelled in both harnesses (U) | A1 | runs in past aip5, strikes on arrival | **MATCH** at head (C2), one input U |
| F10 | Brute: brute1 Gargantuan Beast, 2 Brute, 3 Yeti (3.0 %; Vel 3-4; Yeti Cold res 20) | V run | 3,000, 1,820 differed (it runs, pace 0..60) (V run); head runs with pace (`thinks/act1.hpp:71`) | A1 / A2 | circle 4 in melee | **MATCH** at head (C2) |
| F11 | Skeleton Archer: sk_archer1 Skeleton Archer, 2 Returned Archer, 3 Bone Archer (2.0 %; Bone Archer Cold res 20; poison 50) | V run | 3,000: 1,482 differed before labels, 0 after (V run, monsterai2 Q7) | MissA1 skbowarrow1-3 (record V run) | keep distance (`keep`), shoot aip1 % | **MATCH** rule and record; launch, aim, speed, range, hit test equal (decomp47 Q1 to Q4; 400 flights 0 mismatches, V run port; head V read) |
| F12 | Bighead: bighead1 Afflicted, 2 Tainted, 3 Misshapen, 4 Disfigured (1.6 %; Lightning res 70 / 60 / 40 / 50) | V run | 1,500 / 0 differ (V run covmonai2) | MissA2 bighead1-4 (elemental, no physical: unblockable, I) | closes in above aip1 % life, backs off below (pace 50) | **MATCH** rule; missile record for these four rows not in the 213 launch rows of monster-missile-trace (U); for the four rows launch, aim, speed, range, hit test equal (decomp47 Q1 to Q4; 400 flights 0 mismatches, V run port; head V read) |
| F13 | Goatman: goatman1 Moon Clan, 2 Night Clan, 3 Blood Clan, 5 Death Clan (1.4 %; Vel 5-8; Death Clan magic 30, fire 20) | V run | 3,000 / 0 differ (V run) | A1 | none | **MATCH** |
| F14 | Wraith: wraith1 Ghost, 2 Wraith (1.0 %; Vel 5-6; Ghost phys 20 / poison 50, Wraith phys 30 / poison 50) | V run | 3,000: 494 differed in `keep`'s y label, 0 after (V run) | A1 | drifts to 12 subtiles (`keep`) | **MATCH** |
| F15 | Skeleton Mage: skmage_fire1 / 2 Returned / Bone Mage, skmage_ltng1 / 2 (0.6 %; Fire or Light res 30, poison 50) | V run | none of ours; upstream corpus 48 recorded cases (S: `tests/mon_ais_act1_cases.inc`) | MissA1 skmage3 / skmage4 (elemental, unblockable by C7, I) | raises skeletons: no (V run, 3,000 of 3,000 acts are idle / A1 / approach / circle / none) | **MATCH** (decomp45: think V run 0 of 3,000 fresh seed plus 0 of 3,000 on three seeds; owner El pair V run 81 of 81; physical 0 and unblockable S). Open: shot flight is now covered by decomp47 (equal), launch frame still U |
| F16 | Fetish (Rat Man, Catacombs 1) with fetish1 minions (0.3 %) | V run | 3,000: 182 differed in pace 50 (V run); head sets it (`thinks/act1.hpp:420-455`) | A1; SkeletonRaise spawn skill | pack | **MATCH** at head (C2) |
| F17 | Arach (Catacombs 2; 0.2 %; Vel 6) | V run | 1,500: 378 differed (charge is a run in game.exe 337; Spider Lay at no unit 41) (V run, covmonai2); head: charge = walk + state 2 (`thinks/act1.hpp:312`), run mapping U | SpiderLay@1 | web laying | **UNTESTED** at head (the old differential is pre-fix) |
| F18 | Vampire: vampire5 Banished (Catacombs 3; 0.2 %; Vel 9; physical 20, cold 50) | V run | upstream corpus 88 recorded cases (S); no own run | VampireFireball, Firewall, Meteor, Missile: Fireball / Missile at `ai.cpp:2495-2498`; Firewall and Meteor go through the generic SC path (V read) | flees under 33 % life, casts every 11th think | **MATCH** think (V run 0 of 3,000, 541 cases with vampire5's `aip5` 1). vampire5 never casts Firewall or Meteor (`aip5` 1: bit 0 only, V run 47 casts all slots 0 or 3). Shots 3 to 6 fire at skill level 1. Open: Firewall and Meteor casts for vampire1 to 4, 6 to 9 (Act 2; decomp45 D6, U); launch frame (D5, U) |
| F19 | Gargoyle Trap (Tristram area, 0.1 %) | V run | 1,500 / 0 differ (V run, monsterai2) | spits | stationary | **MATCH** |
| F20 | Act 1 unique and champion mods (Corpsefire, Bishibosh, Rakanishu, Treehead WoodFist, Coldcrow, Bonebreak, Griswold, Pitspawn Fouldog, Flamespike, Boneash; 0.5 %; champion / unique / minion packs) | V run: the mod inits 157,618 cases, boss_level 184,064 cases, 0 real differ after pr-mods (S matrix MA06) | n/a (class think) | enchants, auras | Fire / Cold / Lightning Enchanted, Mana Burn, Stone Skin, Extra Fast / Strong, Teleport, Spectral Hit, Multishot: inits V run, runtime effects (death explosion, spark per hit, teleport, volley) not compared | **PARTIAL** (decomp50): Fire Enchanted blast V run (reads MonLvl HP row, not the unit's life; d2d about 3 times in Normal, harmless, E6); Lightning Enchanted, Cold Enchanted, Cursed, Multiple Shots V read and equal; Spectral Hit and Teleport room spot U. The most dangerous effect for a Normal Act 1 Sorceress is Lightning Enchanted, then Cold Enchanted and Cursed packs (the bot rates neither, synthesis section 2 rank 3) |
| F21 | The Countess (corruptrogue3 superunique, Tower Cellar; also her Firewall) | V run (row base) | her think is the Rogue's (V run); think V run at head (320 scenes, act and seed after), path index and 700-frame reset V run (64 cases, synthetic table); cast aim fixed upstream (#975 / #978); wall lifetime V run (covmissiles2 D3, about 40 s at level 10) and ported; flame count, per-frame fire record and the real Tower Cellar 5 path U (decomp46 D1, D4); CountessFirewall cast via `countess_firewall` (head `ai.cpp:2500`) | CountessFirewall@10 | firewall trigger, rate and tiles | **PARTIAL** |
| F22 | Blood Raven (bloodraven, Burial Grounds; act-boss row; raises up to `8 + 2 x difficulty`) | V run | 4,500 cases, 985 of 1,500 differed (pace 820, target-home 162, boundary 3) (V run, monsterai2 Q8); head is a new port (C8) | arrows from her weapon: arrow = her A1 stat x 128 / 128 including the worn short bow (MonEquip `sbw`, quality 6, D), worn at head (`wear_gear`, V read); spread per spawn seed (I); end-to-end arrow compare and the raise counter's decrement U (decomp46 D2, D3); her raised class is `zombie2`, not skeletons | home leash, stays near the Burial Grounds door | **PARTIAL**: think MATCH (0 of 1,500 at head, section 14) |
| F23 | Griswold, Smith, Andariel | V run | Griswold, Smith 3,000 / 0 differ; Andariel 3,830 / 0 (V run) | Andariel: see fidstatic, boss-fidelity-2026-12-04.md | Smith is an act boss row (no mods) | **MATCH** for Griswold and Smith; Andariel by `fidstatic` |

Count (23 rows): **15 MATCH** (F1, F3, F4, F5, F7, F8, F9, F10, F11, F12, F13, F14, F16, F19, F23), **1 DEVIATES** (F6), **7 UNTESTED** (F2, F15, F17, F18, F20, F21, F22). F1 and F5 are MATCH on the rules with an integration or Countess caveat that is ranked in section 6, not hidden. Resist numbers in the rows are the Normal `ResXx` columns of monstats (D); resists are V run equal for the 123 rows the Act 1 / 2 populations hold (0 of 85,213 units differ).

## 5. Layers that apply to every family (status)

| id | layer | game.exe | d2d head | status |
|---|---|---|---|---|
| L1 | stats rows, level, life roll, exp | `FUN_00573cb0`, `FUN_006538a0` | `monster_stats` | V run, 0 differ |
| L2 | wake radius, `aidel` | `FUN_005dd7f0` 35 subtiles, `FUN_005a73e0` | same | V run, 0 differ |
| L3 | think act and pace | `FUN_005b1740` and MonAI table | `rules/ai/thinks/*.hpp` | V run old, fixes C2, CI corpus (S) |
| L4 | melee roll and get-hit | `0057ec10`, `0057d9b0`, `0057cb00` | `combat.hpp` | V run, 0 differ |
| L5 | monster missile record (damage, element, can-block, to-hit) | `0064af20`, `005ad730` | C7 | V run before, V read now |
| L6 | **missile flight, aim, collision** | `FUN_0064a930` family, `005ae780` | `ai.hpp`, `fight/` missile step, `ai.cpp:2202` aim comment (belonged to the Scattered Bolts caster; commit `7d484917c` removed it) | **MATCH** by read and re-run (decomp47): launch, aim, speed, range, hit test equal. Open: the frame the missile is created on (L7) |
| L7 | **attack and cast cadence**: action frame, mode length, attack rate, recovery | `FUN_005a7c20`, `0062a710`, A1 / A2 / SC / S1 / SQ tables | `npc_timing`, `anim_rate_pct` (`ai.cpp:348-439`) | strike tick equal for every Act 1 class (0 of 3,072 cases, V run vs port); mode end one tick short in d2d for Skeleton at Normal and for rate-modified swings (E5); D3 first marker only, no Act 1 effect (decomp48) |
| L8 | movement speed | stat 0x43 base 75, path speed | C1 | V run 122,646 x 2 |
| L9 | **path finding, door and crowd cases, the 77-subtile cap** | `FUN_005dec80`, `0x5deb60`, `0x621360` | `ai.cpp` path | U (crowd and stuck cases open, MA12) |
| L10 | **hit recovery of a monster (GH length and gate)** | get-hit tier, mode GH | `rules::get_hit`, GH mode length from the tables | gate, bands, GH length and mGH equal by proof (S: hit_rule, hit_len 110,836 cases); one head deviation, a frozen monster flinches (E7, effect near 0); flinch frequency per family in decomp47 Q6 |
| L11 | regeneration | stat 0x4a, `FUN_005a6920` | C5 | V read, formula V run for pets (S) |
| L12 | **pack integration**: room scan reach (`FUN_00619790`), rally, dying scan, active rooms, first think | near rooms | cell radius, `near_order` | rally to the leader's group V read + V run; shaman corpse reach DEVIATES (E1); dying scan S; active rooms and the first think still U (decomp49 Q9, E9) |
| L13 | spawn population | room fill | generator | V run per room, 20 seeds x 4 levels (S MA05) |
| L14 | status effects on monsters | freeze, chill, Static Field | merged | V run equal (S MA11); put rule of curses differs (not Act 1 early); poison and stun not re-run |

## 6. Deviations (open at head) and the top 10 ranked

Deviation list for d2d vs game.exe at the head (rule on both sides; tag; differential):

| id | game.exe | d2d head | tag | differential |
|---|---|---|---|---|
| D1 | Foul Crow Nest ends with `FUN_005ddfc0(0,0,0)` (mode 0, flag 0x20000) | `die` | V run 521 of 1,500 labels; effect I | yes: `mai2_run.sh FoulCrowNest` (built, monsterai2) |
| D2 | Arach: charge is a run (`FUN_005ded40`); Spider Lay casts at no unit | walk + state 2 (`thinks/act1.hpp:312-337`) | V run before (337 / 41 of 1,500); head V read | yes: `covmonai2` Arach cases against the head |
| D3 | Blood Raven: pace 100 on walks, target-home test, boundary `> 50` | new port (C8) | V run before (985 of 1,500); after U | yes: `mai2_run.sh BloodRaven` against the head |
| D4 | shaman Resurrect usable only with corpse target and clear line (`FUN_005fd470`, `0x5fd4b9..0x5fd4f5`) | `input.usable` fed where a think asks (`ai.cpp:1400`) | mask `0x3c01` equal at think and do (decomp49 Q5, closes decomp9 D3); do retests the spot (decomp49 D6, U) | yes, to build: replace the collision scene with a real one |
| D5 | **L6** monster missile flight, speed, collision, aim | engine in `ai.hpp` / `fight/` | closed: equal (decomp47) | none |
| D6 | **L7** attack and cast frames | `npc_timing` | strike equal, mode end deviates (E5; decomp48) | see E5 |
| D7 | **L12** room list reach for dying / rally / corpse / active rooms | cell radius | rally to the leader's group V read + V run; shaman corpse reach DEVIATES (E1); dying scan S; active rooms and the first think still U (decomp49 Q9, E9) | to build (item 4) |
| D8 | unique runtime effects: Fire Enchanted death explosion, Lightning Enchanted spark, Spectral Hit, Teleport, Multishot | mod bits and handlers in head (read, not run) | see F20 row (decomp50 PARTIAL) | harness for E6 |
| D9 | Corrupt Lancer `params[8] + 0xe`, archers' second target `FUN_005ddc30` set equal to the primary in both harnesses | feeds `input.second` | U | extend the scene (item 7) |
| D10 | Blood Raven's arrow damage from her weapon (monster-missile D5) | A1 stat x 128 / 128 | V run spread; formula read and ported (decomp46 Q7) | differential now describable |

Ranked by effect on Act 1 kill rate, hero danger and the gate numbers (share of kills from section 3; I for the effect size). Each has a proposed closing step; none has a fix branch (no differential run).

| rank | item | why | closing step |
|---|---|---|---|
| 1 | Re-run the old Act 1 think differentials against the head (Zombie, Brute, Blood Hawk, Corrupt Rogue / Lancer, Fetish, Fallen flee and command, Arach, Blood Raven, Foul Crow Nest, Wraith, Skeleton Archer) and write the after counts | turns about 40 percent of kills worth of stale "DEVIATES" rows (matrix MA08, ledger) into V run 0; cheap | emulator, existing harness: `tools/emu/mai_ais.py` and `mai2_run.sh` (ours) plus `mon_ais_pace.py` (in the head's tree) with 3,000 cases each, fresh seeds, d2d side = the head's `rules::mon_think`; oracle = act, pace, effects, seed after |
| 2 | **CLOSED (decomp48)** **L7 cadence**: action frame and mode length of A1 / A2 / SC / S1 / SQ / GH per Act 1 class (damage rate is cadence x damage; the riskmap's attack-rate-as-IAS flag) | every melee family and every shooter; Fallen alone is 41.5 percent of kills; a one-frame error in a 12-frame swing is 8 percent | emulator: new `mf1_frames.py`: run `FUN_005a7c20` (mode start) and `0062a710` (frames) for each class and mode with AnimData, record action frame, length and next think frame; oracle = d2d `npc_timing(...)` and `anim_rate_pct` at the same inputs |
| 3 | **CLOSED (decomp47)** **L6 monster missile flight** (arrows cr_arrow1-4, skbowarrow1-3, spike1-4, bighead1-4, skmage3-4, shamanfire, vampire missiles) | about 15 percent of kills are shooters; the aim comment in d2d (`ai.cpp:2202`, "aimed off by up to a quarter turn") suggests d2d misses more (EASIER) | emulator: launch from fixed positions and directions in a real room (the mm_launch Blood Moor bring-up), run the move and collide functions (`FUN_0064a930` family) frame by frame, compare position per frame and hit frame with d2d's missile step |
| 4 | **CLOSED (decomp49, E1 to E4)** **L12 pack integration**: room scan reach for the Fallen dying scan, rally and shaman corpse search; active-room rule; first think | the Fallen packs are 41.5 percent of kills, the rally / flee changes how a pack arrives | emulator: `FUN_00619790` near-room list vs d2d `near_order` / cell radius on populated rooms (extend `mon-wake` harness: replace the hook that returns "none"); oracle = the set of units found |
| 5 | **CLOSED (decomp49)** **F2 raise outcome**: life, mode, delay and group links of a Resurrected Fallen; `FUN_005fd470` line test with real collision | shamans are 7.7 percent of kills and re-raising adds kills per clear: direction ambiguous | emulator: run `FUN_005ccb10` / `FUN_005cc960` on a populated corpse, read stats and flags; D4 line test through the collision scene |
| 6 | **L9 path and crowd at doors and corners** | kill rate is bounded by getting to the monster; MA12 open | emulator: path result and step count for fixed start / target pairs on Blood Moor and Cave 1 (`walk_speed.py` family, `FUN_005dec80`); oracle d2d path |
| 7 | **CLOSED (decomp47)** **L10 monster hit recovery** (GH gate and length when the hero hits) | decides how often a Sorceress's bolts flinch a pack: kill time on every family | emulator: `FUN_0057cb00` with a monster defender across life and hit class, then the GH mode length; oracle = d2d `get_hit` and the GH timing |
| 8 | **CLOSED (decomp45)** **F15, F18** SkeletonMage and Vampire (think, missile records, generic SC casts) | few kills, but premise withdrawn: fireball is 3 to 6 fire at skill level 1; the melee swing is 4 to 10 plus cold 4 to 6 at 55 percent (D, monster level 12, DM 8); vampire5 has `aip5` 1 and never casts Firewall or Meteor (decomp45 section 0 point 3) | existing harness extended: `mon_ais_act1.py` for SkeletonMage and Vampire, 3,000 cases each, plus `mon_missile.py` rows skmage3/4 and the four Vampire skills |
| 9 | **CLOSED (decomp50)** **F20 unique runtime effects** (Fire Enchanted explosion, Lightning Enchanted spark per hit, Spectral Hit, Teleport, Multishot volley) | Normal Act 1 uniques (Bishibosh 0.1 %, Treehead, Rakanishu) are rare kills but the dangerous ones | emulator: run the handlers `FUN_005a1080` family at hit / death on one unique per mod; oracle = missiles and damage records in d2d |
| 10 | **CLOSED (decomp46)** **F21, F22 Countess firewall and Blood Raven arrow damage** | gate-adjacent bosses (Countess for the clvl 18 Sorceress route, Blood Raven for the Rogue) | emulator: `CountessFirewall` cast records and Blood Raven weapon damage per launch (monster-missile D5); oracle = head `countess_firewall`, her arrow record |

## 7. Plainly: could a monster make Normal Act 1 easier or harder than the original?

No monster is known to be off at the rule level in the head (V read plus the earlier V runs). What can still differ is how the rules play out. Direction and size are guesses (I):

- **Easier on d2d, if anything:** shaman corpse reach (E1), rally and raise reset (E2, E3). The aim part is withdrawn (decomp47: factor 1.0 for aim). Also the Foul Crow Nest label (F6): if d2d's nest kills itself where the original's gives no loot or exp the same, the nest is equal (I).
- **Harder on d2d, if anything:** Skeleton mode end (E5), Fire Enchanted blast (E6); pack arrival (F1, 41.5 percent of kills): if d2d's cell radius for rally and the dying scan reaches farther than the original's room list, packs flee and return sooner; Spider Lay and Arach, Blood Raven's flee (old traces, pre-fix); size unknown.
- **Either way:** the cadence layer (L7) and hit recovery (L10) touch every family; a one-frame difference is 4 to 8 percent on the swing rate (I); a missing recovery would raise the clear time. This is the largest single uncertainty, and it is the first emulator step (item 2).
- **Before the fixes (informative, the lab runs after 2026-11-02 contain them):** d2d monsters walked 4/3 too fast (C1) and ran without paces (C2): harder; bosses had 1.9 times the life (C4): harder; no monster regeneration (C5): easier, negligible for plain rows. Any gate number recorded on a binary built before 2026-11-02 for these was measured against harder monsters than the original (I; the run record names the binary).
- **Overall (I):** a factor between 0.9 and 1.15 on hero damage taken and between 0.9 and 1.1 on clear time. L6 and L7 are now the best verified layers; the remaining weight sits on E1 to E4 (pack raise), L9 (path at doors) and L12 active rooms (kept as I).

## 8. Bot findings (described, NOT changed)

| id | where | finding | tag |
|---|---|---|---|
| B1 | `internal/combat/threat.go:145-160` `ShooterPeak` and `internal/combat/fight.go:929` `Hostile.Mon.Ranged` | `rangedtype` is blank for 20 of 53 missile firing Act 1 / 2 rows (monsterskill B1: the four Fallen Shamans, Dark Stalker, Blood Raven ...), so those rows are treated as melee: no shooter peak, kited as melee. F2 and F5 are 14.5 percent of kills | V read (our code) + D (unchanged and still true after decomp45-50; their B items: decomp45-50-synthesis-2026-12-09.md section 2) |
| B2 | `internal/env/tuning_combat.go:76,116` `StandOK 0` | a standing Fallen is dropped as "never in range" while game.exe's Fallen stands until aip2 = 10 or until hit or rallied (S mon-wake, I that this helps the bot): the knob is off until a live drill | S |
| B3 | `internal/env/tuning_combat.go:116` `KiteDistance 10`, `KiteRetreat 12`, `fight.go:628-632` step back | kiting assumes a monster that can be out-walked: Zombie and Brute run with a pace, Corrupt Rogue runs at Run 8 to 12, Fallen runs at pace 50 when fleeing (V run + head C2); with the 75 percent base now in d2d the hero outwalks Fallen (Vel 5 x 75 %) differently than the old logs saw | V run / V read |
| B4 | `internal/bot/recoveryxp.go:54-56` `areaXPPerKill` | monster-stats B1 (0.45 to 1.15 x) is still the bot's number; the kill mix above gives real per-class XP (XP credited per kill at the hero level of those runs: Fallen 11.5, Carver 15.2, Dark One 52) | S + D (unchanged and still true after decomp45-50; their B items: decomp45-50-synthesis-2026-12-09.md section 2) |
| B5 | boss `retreat` rows and early kit values | unchanged from boss-fidelity B1..B3: numbers are against d2d until `fiddyn` reports | S |

## 9. PR candidates

**No PR candidate.** A candidate needs mismatches before > 0 and after the fix 0 with the existing differential; no emulator job was run (outside the allowed window) and every deviation above is either closed in the head already or has no differential built. D1 (Foul Crow Nest label) has an existing differential but its effect is I and the fix is a one-field change whose game side is `0x20000` (meaning U): not proposed. Still true after decomp45-50; E1, E5, E6 are the three that need only a d2d-side harness (decomp45-50-synthesis-2026-12-09.md section 1).

## 10. Drill recipe for the fork verbs (docs/forkdbg.md, docs/d2d-fork.md, docs/forkcheats.md); NOT run

Lab binary only; it shows d2d's side. Each line says what to read and what d2d should show:

- **S1 cadence (D6):** `debug goto 2`, `debug spawn` a Fallen, `monsters` per tick under `step` 1; log the ticks between A1 starts and the hit frame; compare with the AnimData frames (`mpq-cat animdata.d2`): swing length in frames at Normal, no aura.
- **S2 pace (C2):** `debug spawn` a Zombie 12 cells off, `step` 5 at a time, `monsters`: it must close at the Run column x (75 + 100) percent, not 75 percent.
- **S3 regeneration (C5):** `debug spawn` a Brute, `debug mon set <id> life 3`, `step 250`, `monsters`: life rises about life/2048 per frame (about 0.01 per frame at 19 life: below one point in 250 steps; use a boss to see it).
- **S4 raise (F2, D4):** a Fallen Shaman and a dead Fallen (`debug kill`) in the open: `step` 100 at a time; the Fallen must stand up at full life; behind a wall it must not (the check D4 predicts for game.exe, U for d2d).
- **S5 flight (D5):** a Dark Ranger at 8 cells in the open, a fixed hero, 200 steps: count `missiles` launched against hits; repeat with a pillar between.
- **S6 Foul Crow Nest (D1):** place a nest, count crows laid and watch the nest's end (`monsters`): `die` or gone.
- **S7 Arach / Vampire (D2, F18):** `debug goto` Catacombs 2 / 3, `debug spawn` each, read the acts per think.

## 11. Matrix cell updates (proposed text; `fidelity-matrix.md` is not edited here)

- **MA01:** keep; add "R3 populations include the 55 Act 1 Normal ids (D, mf1_classes.py)".
- **MA06:** "mods inits equal after pr-mods (V run); runtime effects (Fire Enchanted death explosion, Lightning Enchanted spark, Spectral Hit, Teleport, Multishot) UNTESTED (act1-monster-fidelity-2026-12-04.md F20)".
- **MA08:** "AI types met in Act 1: 20 AIs run in game.exe (V run, 2026-11-01 / 02); the pace, flee and corpse reach deviations are closed in the fork head (V read; upstream #167, #171); open: Arach charge, Foul Crow Nest label, Blood Raven after-run, SkeletonMage, Vampire (UNTESTED)".
- **MA09:** "melee roll V run 0 differ; attack frame cadence and recovery U (L7, L10)".
- **MA10:** "monster missile record closed at head (C7, V read); flight, aim and collision U (L6); SkeletonMage / Vampire / Bighead records not in the launch table".
- **MA12:** "velocity base 75 closed (#171); path and crowd cases U (L9)".
- **MA13:** unchanged except the pointer to `fidstatic`; add Countess firewall UNTESTED and Blood Raven after-run U.
- `docs/coverage/ledger.tsv` rows for Zombie, Brute, BloodHawk, CorruptRogue, CorruptLancer, Fallen, FallenShaman (corpse), BloodRaven, Fetish, Arach, Diablo are pre-fix: re-run (item 1) and update the result; not edited here.

## 12. Act 2 pass and dead ends

- Act 2 is the follow-on card `monfid2` (To Do): same method on Levels.txt Act 1 (second act column value), Desert, Sewers, tombs, palace, Arcane Sanctuary and the Act 2 bosses; the first pass shows the work is mostly reading the head, then the same cadence, flight and pack items.
- Dead ends: the old trace's Normal resist column print and `Hell Bovine` (Moo Moo Farm) are listed by data but never spawn in a normal run; `Dark Wanderer` has no Normal Act 1 row; `Cain`, `Charsi`, `Akara` etc. are NPCs and not in scope. I did not re-disassemble anything; the head's comments cite game.exe addresses I could not re-check here (V read of source, not of the binary).
- The kill mix is from 31 logs of paladin and sorceress sweeps: it overrepresents the Wilderness and Den areas.

## 13. Reproduce

```
bash tools/emu/am_env.sh table levels   > levels.txt     # patched 1.14d tables (worker host / emulator image)
bash tools/emu/am_env.sh table monstats > monstats.txt
python3 -I tools/emu/mf1_classes.py levels.txt monstats.txt
python3 -I tools/emu/mf1_killmix.py LOG...               # the lab bot logs
```

## Shared-file lines for the merger

Generated from the card (title, result, boxes). No `backlog/merge-lines` file.


## 14. Night run 2026-12-04 (V run against the fork head)

Fork head: branch `didle/navtruth-20261204` at `c8e3eeeab` (the line the lab binary family builds from; the library used for the replay is the build of that tree). Worker host, nice 19, never more than two jobs; no game. Method: fresh game.exe cases (seed 20261204, 3,000 per AI; `mon_ais_act1.py` all 25 Act 1 AIs, and `mon_ais_pace.py` for the 7 AIs whose labels it normalises) replayed through the head's own test source `tests/monsters/test_monster_ai.cpp` (`rules::mon_think`), modified only to count instead of abort (`tools/emu/mf1_replay.sh` lists the five edits; `mf1_count.py` counts). Check: the unpatched head reproduces 923 for Arach with the library build and with a freshly compiled `thinks.cpp`.

**Item 1: think replay, before (old traces) and after (this run), mismatching cases of 3,000:**

| AI (families) | before | after at head | verdict |
|---|---|---|---|
| Zombie (F3) | 649 | 0 | MATCH |
| Brute (F10) | 1,820 | 0 | MATCH |
| Blood Hawk (F6) | 1,686 | 0 | MATCH |
| Corrupt Rogue (F5) | 917 | 0 | MATCH |
| Corrupt Lancer (F9) | 1,656 | 0 | MATCH |
| Fallen with a dying kin (F1, pace corpus) | 416 of 416 dying cases | 0 | MATCH |
| Fallen Shaman (F2, pace corpus; rally pushed for it) | 176 | 0 | MATCH |
| Blood Raven (F22, pace corpus) | 985 of 1,500 | 0 | MATCH (arrow damage D10 open) |
| Wraith (F14), Skeleton Archer (F11), Gargoyle Trap (F19), pace corpus | 494 / 1,482 label families | 0 / 0 / 0 | MATCH |
| Skeleton (F4), Goatman (F13), Quill Rat (F8), Griswold, Smith (F23) | 0 | 0 | MATCH |
| Fetish (F16) | 182 | 14 | DEVIATES (small): d2d asks one more back-off than game.exe recorded (extra ask); 0.5 % |
| Foul Crow Nest (F6) | 521 of 1,500 | 1,018 (pace corpus) | DEVIATES: the label `gone` vs `die` (D1), unchanged; effect I |
| Arach (F17) | 378 of 1,500 | 923 | DEVIATES: 723 charge is a run in game.exe (act 6), walk in the head; 99 Spider Lay at no unit; 101 a back-off that cannot set off (label, unexplained) |

Not comparable by design (harness labels, not claims): Andariel 1,112 (cases with a skill unset), Dark Wanderer 3,000 (quest-record lookup is d2d code outside `mon_think`), and the act-1-file rows of Fallen, Blood Raven, Wraith, Skeleton Archer, Foul Crow Nest, Fallen Shaman, which are re-run normalised in the pace corpus above. Not run: Corrupt Archer, Bighead, Skeleton Mage, Vampire (not in the two generators; only the old traces and the upstream corpus cover them).

**Item 2: cadence, V run (existing upstream oracles; I wrote no `mf1_frames.py`, the oracles below already run game.exe's own code):**

| oracle | game.exe function | cases | differ |
|---|---|---|---|
| `mode_rates.py`: a monster's animation rate in each of its 16 modes (class x mode x skill x stats), FUN_00623f50 | rate = AnimData speed x percent | 100,000 (seed 20261204) | **0** (d2d `rules::monster_mode_rate`) |
| `hit_len.py`: get-hit length of a player or a monster, `FUN_005a7c20` family | length in frames | 110,836 (seed 20261204; kind 1 = monster) | **0** (d2d `test_combat --get-hit-length`) |

So the mode rate and the hit-recovery length of every Act 1 class (any MonStats row) equal game.exe's. What is still not compared: the action frame inside a mode (it comes from AnimData, D equal tables) and the whole fight loop; L7 therefore drops from U to "rate and recovery V run, action frame V run (decomp48)" and L10 to "length V run, gate V run for players; monster gate S".

**Fork fix:** one branch on the private fork remote, `didle/monfid1-arach` (commit `9871b4fef`, local worktree `wt-monfid1`): Arach's charge is `MonAct::run` and Spider Lay is cast at no unit. Before 923, after 101 mismatches of 3,000: the residual 101 are unexplained (I: the back-off label), so the rule "before > 0 and after 0" is NOT met: it is a candidate, not a PR, and was not posted. Its game effect is small (Arach Velocity = Run = 6).

**Updated verdicts:** F1, F3, F5, F9, F10, F14, F11, F19 MATCH (V run, 0 differ at head); F2 think MATCH (raise outcome still U); F22 MATCH (think); F6 DEVIATES (nest label; crows MATCH); F16 DEVIATES (14 of 3,000); F17 DEVIATES (923). Totals: **15 MATCH, 3 DEVIATES, 5 UNTESTED** (F2, F15, F18, F20, F21).

**Matrix and rule-coverage text (proposed, not edited):**
- `docs/coverage/ledger.tsv` rows monster.ai Zombie, Brute, BloodHawk, CorruptRogue, CorruptLancer: TESTED-0-DIFF at head, 3,000 each, seed 20261204 (was TESTED-DEVIATION); Fallen (flee), FallenShaman, BloodRaven: TESTED-0-DIFF 3,000 each; Fetish 14 of 3,000, Arach 923 of 3,000, FoulCrowNest 1,018 of 3,000: TESTED-DEVIATION at head.
- MA08: "Act 1 AI types: 20 AIs run at the fork head, 0 differ for 14 of them; deviations: Arach (charge run, Spider Lay unit), Fetish (14 of 3,000), Foul Crow Nest label".
- MA09 / MA12: "monster mode rate 100,000 and get-hit length 110,836 cases 0 differ (fork head)".

**Not done tonight:** the missile flight (L6), pack integration (L12), path and crowd (L9) and unique runtime effects differentials (items 3 to 10 of section 6); no game was run.
