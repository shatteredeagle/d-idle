# decomp54: the Act 2 think differentials replayed at the newest d2d heads (2026-12-09)

> status: current, 2026-12-09 (card decomp54, Sonnet; docs and `tools/emu/d54_*` only: no game, no Go change, fork READ ONLY (`git archive` into scratch, no fork commit), nothing pushed or posted). Method and heads as [decomp52](decomp52-act1-head-replay-2026-12-09.md). Counts: [data/decomp54-counts.txt](data/decomp54-counts.txt). Inputs: [act2-monster-fidelity-a-desert](act2-monster-fidelity-a-desert-2026-12-05.md), [b-dungeons](act2-monster-fidelity-b-dungeons-2026-12-05.md), [c-late](act2-monster-fidelity-c-late-2026-12-05.md), [d-bosses](act2-monster-fidelity-d-bosses-2026-12-05.md) (monfid2), [act2-validation-plan](act2-validation-plan-2026-12-09.md).

Tags: **V run** game.exe's own code run in the emulator against d2d's `rules::mon_think` compiled from each head's tree; **V read**; **D** from the MPQ tables; **S** an earlier proof; **I** inferred; **U** unverified.

## 1. Answer

1. **On upstream/main (0142971cb), `didle/rebase-20261208` (e1c33aac0) and the shipped line `didle-line-20261209` (tag object 50f383ddb, commit e882f88bd) every Act 2 think matches game.exe: 0 of 3,000 cases for each of 23 AI rows, V run** (section 3). That covers Sand Raider, Scarab, Vulture, Mummy, Greater Mummy (Radament, Kaa), Sand Maggot with its other think and the egg, larva and queen thinks, Claw Viper (Fangskin), Panther Woman and Javelin, Baboon, Blunderbore (Pin Head), Sand Leaper, Swarm, Bat Demon with its other think, Vampire, Skeleton Mage, the two curse thinks, Summoner and Duriel. No Act 2 think deviation remains on any of the three heads.
2. **The lab pin (`didle/rebase-20261130`, d7e6d7769) still has two Act 2 deviations: Baboon 954 of 3,000 and Panther Woman 506 of 3,000** (V run): the approach is a `run` act in d2d and a walk in game.exe (`FUN_005ded40` = path type 13, mode WL). Fixed upstream on 2026-12-05 by `43a9c27e1` ("the thinks that call FUN_005ded40 walk there, not run", PantherWoman, Baboon, Thorn Hulk, Doom Knight, Stationary NPC), generator side `2abfe8402`. In rebase-20261208, the line and upstream/main. Taking the next lab rebase closes both.
3. **Act 2 runs nothing in game.exe: across 75,000 game.exe cases no Act 2 AI ever returns a `run` act** (section 4, V run); pursuit is always `walk` plus a pace. The same label lesson as decomp52 (a corpus is a function of the generator's labels): corpora here come from upstream/main's generators (post `2abfe8402`), so the pin's two counts are a real d2d-side difference, not a label artifact, because the pin's own think text still says "runs in" (V read of the diff in `43a9c27e1`).
4. **Ranking (section 6):** nothing in the think layer. The deviations that can still move the Act 2 hero are outside this harness (melee element side parts, Duriel's own record layer, Summoner carried-skill damage, packs and corpse reach, the Black Locust stamina drain); upstream commits since 12-05 may have closed some and are not re-run here. For the Summoner and Duriel drills (act2-validation-plan 1.4) the think layer is clean on all three heads: a drill stall there is not a think deviation (the Summoner `touch_journal` fail is a quest-state check, B3).
5. **No PR candidate** (no d2d deviation on a head that matters: the two found are already fixed upstream).

## 2. Which AIs, and why these (D)

Method: monstats.txt (MPQ, V run via `mpq-cat`), levels.txt rows with `Act` = 1 (the game's Act 2), columns `mon1..mon10`, AI column per id; plus superuniques.txt `Class` for the Act 2 superuniques. Result:

| AI (monstats) | ids placed in Act 2 levels | replayed |
|---|---|---|
| Baboon | baboon1 | yes |
| BatDemon | batdemon1 | yes (AI and its other think) |
| ClawViper | clawviper2, clawviper3 (Fangskin, superunique) | yes |
| GreaterMummy | unraveler1-3, radament, Ancient Kaa (unraveler3) | yes |
| Mummy | mummy1-4, Leatherarm (mummy2) | yes |
| PantherJavelin | slinger1,2,4,5,6 | yes |
| PantherWoman | pantherwoman1-4, Bloodwitch | yes |
| PinHead | blunderbore1-2 | yes |
| SandLeaper | sandleaper1-3 | yes |
| SandMaggot | sandmaggot1-3 (lay eggs: egg and larva thinks, queen: Coldworm) | yes: AI, other think, MaggotEgg, MaggotLarva, SandMaggotQueen |
| SandRaider | sandraider1-3, Fire Eye (sandraider3) | yes |
| Scarab | scarab1-4, Beetleburst (scarab2) | yes |
| Swarm | swarm1-2 (Black Locust) | yes |
| Vulture | vulture1-2 (Black Vulture Nest is the Act 1 nest AI) | yes |
| Vampire | vampire1 | yes |
| SkeletonMage | skmage_* (Act 2 tombs) | yes |
| Summoner, Duriel | summoner, duriel | yes |
| DimVision, Terror | curse thinks (special AI 10, 11), not a row but a think | yes |
| Skeleton, SkeletonBow, Wraith, Zombie, Brute, Goatman, FoulCrowNest | skeleton4-5, sk_archer4-5, wraith3-4, zombie5 (Dark Elder is class zombie5), brute4, goatman4, crownest3 | Act 1 corpora, replayed at the line in this run (section 5) |

Not replayed because no Act 2 level places them (D): Dark Wanderer (not a monstats AI of Act 2), Thorn Hulk (Act 3). Superuniques of Act 2 have no AI of their own: Radament = GreaterMummy, Bloodwitch = PantherWoman, Fangskin = ClawViper, Beetleburst = Scarab, Leatherarm = Mummy, Fire Eye = SandRaider, Kaa = GreaterMummy, Coldworm = SandMaggotQueen, Dark Elder = Zombie, Boneash = SkeletonMage, Icehawk Riftwing = BatDemon (D, superuniques.txt `Class`). Creeping Feature is not in the Act 2 rows of superuniques.txt (U; the monfid2 text calls it a Gargantuan Beast, class not found in the table by this lookup).

## 3. Results: mismatching cases of 3,000 per head (V run)

Corpus: `tools/emu/d54_gen.sh upstream/main OUT/gen-um` (seed 20261204, 3,000 per AI, EVERY case kept, 75,000 lines for 25 generator rows). Replay: each head's own `tests/monsters/test_monster_ai.cpp` with the five monfid1 edits (`d52_patch.py`), compiled from that head's `components` at `-O0` (`d54_replay.sh`), counted by `d54_count.py`. Negative control: 25 of the case lines were corrupted (expected act changed) and the replay reported 25 mismatches (so a count of 0 is a real compare). Full table: [data/decomp54-counts.txt](data/decomp54-counts.txt).

| AI | cases | pin d7e6d7769 | 1208 e1c33aac0 | line e882f88bd | upstream/main 0142971cb |
|---|---|---|---|---|---|
| Baboon | 3,000 | **954** | 0 | 0 | 0 |
| Panther Woman | 3,000 | **506** | 0 | 0 | 0 |
| Panther Javelin, Pin Head, Sand Leaper, Swarm, Vampire, Skeleton Mage, Claw Viper, Scarab, Sand Raider, Mummy, Greater Mummy, Vulture | 3,000 each | 0 | 0 | 0 | 0 |
| Bat Demon (+ other think), Sand Maggot (+ other think) | 6,000 each | 0 | 0 | 0 | 0 |
| Maggot Egg, Maggot Larva, Sand Maggot Queen (Coldworm), Dim Vision, Terror | 3,000 each | 0 | 0 | 0 | 0 |
| Summoner (Act 2 boss) | 3,000 | 0 | 0 | 0 | 0 |
| Duriel (Act 2 boss) | 3,000 | 0 | 0 | 0 | 0 |

First differing case at the pin: Baboon `10 2 4116 1 6 0 1 100 ...` (the case lines in `OUT/n-pin/t/replay.err`, first lines): d2d returns act 6 where the game.exe corpus has the walk act. Panther Woman `6 1 4361 1 28 ...`, d2d `got 6 7 0 0 0 0 0 | 75 0`. Which commit fixed it: `43a9c27e1` (V read: the diff replaces `{ MonAct::run, 7 }` with `{ MonAct::walk, 7 }` in `panther_woman()` and `baboon()`, and it is an ancestor of 1208, the line and upstream/main and NOT of the pin: `git merge-base --is-ancestor`).

Related upstream commits (ancestry V read, same check): `9baf321c1` (12-06, a monster's El life, mana and stamina drains and stun land on the player), `9a5782421` (12-06, a skill's stun element stays a stun), `a561fbcd4` (12-07, kin / alignment / champion / corpse filters in the Act 2 searches: Panther, Sand Raider, Greater Mummy), `623751f05` and `bbd74710d` (12-07, Vulture weak-life threshold), `2d5d4b637` (12-07, `FUN_005fd470` usable gates for Teleport, Leap, Charge, Turret), `746d477eb` (12-05, a Charge target's landing). All in 1208, the line and upstream/main, none in the pin. They carry their own emulator oracles (`6102b0873`, `0ded3398c`); this run did not re-run those oracles (I).

## 4. What game.exe does in Act 2 (V run, from the generator log)

Act labels over 3,000 cases per AI (`act2.log`): `walk` is the pursuit (Baboon 954, Panther Woman 945, Sand Raider 1,512, Scarab 1,755, Mummy 1,541, Duriel 1,524, Blunderbore 505, Claw Viper 848), `run` never appears for any AI. Summoner: skill 644, wander 2,356 (it never walks to the hero in the think; the approach is the teleport and skills, I). Maggot Egg: skill 332 (hatch), die 305. Sand Maggot Queen: spawn 564. Greater Mummy: seq 234 and skill 341 (Resurrect and the corpse search) beside circles and approach.

## 5. Act 1 AIs that stand in Act 2 areas, at the line

The Act 1 corpora of decomp52 (`d52_gen.sh`, same seed) were replayed once more at the line (`d52_replay.sh didle-line-20261209`): Skeleton, Zombie, Brute, Goatman 0 of 3,000 (act1), Foul Crow Nest 0 / 0 (act1 and pace), Wraith 0 and Skeleton Archer 0 (pace corpus; the act1 file's 496 and 1,484 are the known label difference, identical to decomp52). Fallen, Fallen Shaman, Blood Raven, Dark Wanderer not Act 2 ids. So the line equals upstream/main and 1208 on these (V run).

## 6. Deviations, effect and ranking

| id | game.exe | d2d | tag | effect for the Act 2 hero | differential |
|---|---|---|---|---|---|
| D1 | Baboon and Panther Woman approach on a walk (path type 13, WL mode) at pace 75 / Velocity | at the pin `run` (Run column is about twice Velocity: panther women 5-8 vs 10-13, baboon 7 vs 12, D) | V run (count), speed ratio D, effect I | at the pin HARDER: they close roughly twice as fast; which levels hold them is in the monfid2 docs (not re-read here). Fixed in 1208, the line, upstream/main | yes, this harness |
| D2 | the El drains (stamina of Black Locust, mana, life) and stun | skipped by d2d before `9baf321c1` | V read of both (monfid2 B D1), effect I | fixed in 1208, line, um; at the pin EASIER (locusts do not drain stamina; Maggot Lair 3.5 percent of spawn weight) | not re-run: the monsterhit D1 runner design (monfid2 b section 7) |
| D3 | Fire Hit, Jab, Charge hit, Smite: S1/A2 hit with its skill record and stun | `s1_strike`, `charge_swing` | V read both, never run | Sand Raider Fire Hit 100-130 percent of MonLvl damage is as large as the physical hit (monfid2 b L15): the single largest unmeasured Act 2 damage layer | buildable: the `msk_*` skill harness plus a record dump of the hit (monfid2 b D7) |
| D4 | Duriel Holy Freeze slow, stun, the sequence skills' frame lengths; Summoner carried skills Fire Ball, Glacial Spike, Frost Nova | records have no differential on the monster path (monfid2 d, Q3) | U | the Duriel drill (plan 1.4) and the Summoner kill: the think is clean, the skill layer is not measured; direction unknown | buildable: monsterskill harness on rows `duriel` and `summoner` with a player defender |
| D5 | Greater Mummy corpse search (`FUN_005f2a00`) and Scarab pack rally reach | `near_order` and rally; `a561fbcd4` aligned the filters | search V read, reach on populated rooms U | decides how many mummies are raised per fight and whether scarab packs charge together | extend the `mon-wake` harness (monfid2 c D8) |

Ranking by effect on the Act 2 hero (all but D1 are outside the think layer and all U for the newest heads): 1. D3 (damage per Sand Raider / Claw Viper / Scarab hit, the bulk of the Act 2 damage, direction unknown); 2. D4 (Duriel and the Summoner, the two gate bosses); 3. D5 (pack size and raise count in the Halls of the Dead, Tombs, Arcane Sanctuary); 4. D1 only on a binary at the lab pin (harder; gone after the next lab rebase); 5. D2 (fixed in the newer heads). Nothing here is a think deviation at upstream/main.

## 7. Bot findings (described, not changed)

- **B1** `internal/combat/threat.go:174-181`: `runnerAIs` names Act 1 AIs only ("zombie, brute, bloodhawk, corruptrogue, corruptlancer, arach"). Act 2 monsters never `run` in the think (section 4, V run), so `Runs()` returning false for every Act 2 AI is consistent with game.exe at the think level; but the walk Velocity differs widely per row (Sand Leaper 10, Panther Woman 5-8, Sand Raider 5, Scarab 4, Vulture 4, D monstats) and a retreat rule that only asks "runs?" cannot tell a Sand Leaper from a Scarab. Card act2threat (1872) owns it; this finding says the answer is a velocity compare, not a new runner list (I).
- **B2** (card act2targets 1875) raisers and Sand Maggots are not modelled as targets: the think replay shows Greater Mummy `seq`/`skill` acts (234 + 341 of 3,000) and Maggot Egg `skill` (hatch) acts; a raise-aware target rule needs those two acts (I).
- **B3** the Summoner drill failure (`touch_journal` post `quest_state(summoner,done)` not observed, record 13 reading 0x2006, act2-validation-plan 1.4) is not a think question: the Summoner think is 0 of 3,000 at every head including the pin (V run), so look at the quest-state side (U).

No Go file was changed.

## 8. Fork and upstream status

- Newest heads fetched 2026-12-09 (`git -C ~/d2d-lab/fork/src fetch upstream`): upstream/main 0142971cb; rebase-20261208 e1c33aac0; `didle-line-20261209` annotated tag 50f383ddb, peeled commit e882f88bd; the pin d7e6d7769. The line is 186 commits ahead of and 21 behind upstream/main.
- No PR candidate: D1 is a deviation of the pin only and fixed upstream; no mismatches remain on a head that ships. No draft text written.

## 9. Drill recipe (U, nothing run)

With the lab binary of the pin only (to see D1 live): `debug goto` the Far Oasis, `debug spawn` a Panther Woman, step the hero out of aware range and read the monster's velocity while it closes (docs/forkdbg.md, docs/forkcheats.md): at the pin it should move at the Run column rate; on 1208 or newer at the Velocity column rate. For the bosses: `debug goto` Duriel's Lair / the Arcane Sanctuary and read think acts per frame against the V run label counts above; not needed for the 0 counts.

## 10. Matrix-cell updates (proposed text for the matrix owner)

`act2-monster-fidelity-b-dungeons` section 7 rank 10 and the c-late rank 1 ("D2 re-run of the Act 2 think differentials at the head"): replace with "done, decomp54: 23 AI rows, 0 of 3,000 on upstream/main, 1208 and the line; the pin has Baboon 954 and Panther Woman 506 (walk vs run, `43a9c27e1`)". c-late row C11 (Scarab), the Mummy, Sand Raider and Vulture rows, and d-bosses Q1 (Summoner, Duriel 3,000 / 0): add "V run again 2026-12-09 at the line e882f88bd". In act2-validation-plan 1.4 the Summoner row: "the think is not the cause (decomp54)".

## 11. Not done, and glossary

Not run: the skill and record layers (D3, D4), packs and corpse reach (D5), Creeping Feature (class not resolved), Act 2 spawn population at the newest heads. No glossary term missing.

Commands (worker host, nice 19, scratch under `~/d2d-lab/scratch-dp54`): `git -C ~/d2d-lab/fork/src fetch upstream`; `tools/emu/d54_gen.sh upstream/main OUT/gen-um`; `CORP=OUT/gen-um tools/emu/d54_replay.sh REF OUT/n-X` for REF in upstream/main, didle/rebase-20261208, didle-line-20261209, didle/rebase-20261130; `CORP=OUT/gen-um python3 -I tools/emu/d54_count.py OUT/n-X`; Act 1 residents: `CORP=...scratch-dp52/gen-um tools/emu/d52_replay.sh didle-line-20261209 OUT/a1-line`.
