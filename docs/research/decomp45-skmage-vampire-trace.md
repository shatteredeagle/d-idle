# decomp45: Skeleton Mage (F15) and Vampire (F18), game.exe vs d2d vs our bot (2026-12-09)

> status: current (card decomp45, agent decomp45, Sonnet; docs and `tools/emu/sv45_*` only: no game, no d2d slot, no Go change, nothing pushed or posted). Closes rank 8 of [act1-monster-fidelity-2026-12-04.md](act1-monster-fidelity-2026-12-04.md) section 5 (rows F15 and F18, both UNTESTED there). Builds on [act1-refresh-upstream-main-2026-12-07.md](act1-refresh-upstream-main-2026-12-07.md), [missilediff.md](missilediff.md), [covmissiles2-trace.md](covmissiles2-trace.md), [monster-missile-trace.md](monster-missile-trace.md).

Tags: **V run** game.exe's own code under the emulator against d2d's real compiled code (counts below); **V read** read in a file; **D** the patched 1.14d tables (`~/mmtab`, mpq-cat); **S** an earlier doc of ours; **I** inferred; **U** unverified. d2d = upstream main `32caac449b3859165a08376808f8c5c04b3ca7de` (Release build of the act1refresh card) unless a row says otherwise.

## 0. Answers in short

1. **Think: both MATCH.** 3,000 fresh game.exe cases per AI (seed 20261208) replayed through d2d's real `mon_think`: Skeleton Mage 0 differ, Vampire 0 differ (V run; the earlier 0 of 3,000 on three seeds, act1refresh, S).
2. **The Skeleton Mage raises nothing.** game.exe's think (`FUN_005f96c0`) answered one of idle / A1 / approach / circle / none in 3,000 of 3,000 cases, never a skill, although the scene gave it populated skill slots (V run). Its `Skill1 SkeletonRaise` is never called by the think (I: from that run plus d2d's port, which has no cast branch). Fidelity row F15's "raises skeletons? U" is closed: no.
3. **The Vampire of Catacombs 3 (vampire5, Banished) never casts a Firewall or a Meteor.** Its `aip5` is 1 (D): bit 0 only, so the think offers Skill1 VampireFireball or Skill4 VampireMissile (50 / 50) and nothing else. In the V run with `aip5 == 1` (541 cases) game.exe answered skill slots 0 or 3 only (47 casts), never 1 or 2, and d2d agrees. The fidelity doc's "largest hit in Catacombs 3 is the Vampire's fireball or meteor" does not hold at Normal: Fireball is 3 to 6 fire at skill level 1 (D, row `vampirefireball`, S covmissiles2), the melee swing 4 to 10 plus cold 4 to 6 at 55 percent (D, monster level 12, DM 8).
4. **Skeleton Mage damage record: MATCH.** The owner's elemental pair (its whole attack) from game.exe's missile record equals d2d's `monster_stats` elements in 81 of 81 cases (27 rows x 3 difficulties, at the level game.exe spawned; V run, `sv45_el_run.sh`). Physical part 0 and unblockable: MATCH (S missilediff, `skmage1-4` inside its 36 rows, 0 of 120,000 after).
5. **Not run (U):** the missile's flight, aim and collision (L6); the Vampire shots' launch frame; Firewall and Meteor as casts (they do not occur for vampire5). **No d2d deviation proven, no PR candidate.**
6. **Bot: three findings** (B1 to B3), none changed; the zone danger table gives every Skeleton Mage dps 0.

## 1. Questions

| Q | Question | Answer | Where | Tag |
|---|---|---|---|---|
| Q1 | Which think functions, which data? | SkeletonMage think `FUN_005f96c0` (27 monstats rows), Vampire think `FUN_005f4a70` (9 rows: vampire1..9). Skeleton Mage rows: `aip1..8` = 35 / 9 / 30 / 5 / 0 / 18 / 20 / 5 (rows 1-4 and pois 5 to 7; skmage_fire5/6/7, ltng5/6/7, cold5/6 have `aip2` 15, `aip6` 15), `Skill1 SkeletonRaise` (`seq_skeletonraise`), `MissA1` skmage1 (pois) / 2 (cold) / 3 (fire) / 4 (ltng) or skmagepois / cold / fire / ltng, `El1` A1 100 % of the element at 70 to 120 (fire) percent of the MonLvl DM row. Vampire rows: `Skill1 VampireFireball`, `Skill2 VampireFirewall`, `Skill3 VampireMeteor`, `Skill4 VampireMissile` (all `SC`, level 1 for vampire5, 2 to 5 for 1 to 4), `aip1 / 2 / 3 / 4 / 5` = 85 / 40 / 28 / 25 / **1** for vampire5, 55 / 20 / 24 / 25 / 3 for vampire1, 7 for vampire3, 4 and 6 to 9, melee `El1` cold 55 to 75 % | monstats.txt | D |
| Q2 | Where do they spawn in Act 1? | Skeleton Mage: Tamoe Highland (skmage_fire1), Monastery Gate (ltng1), Barracks and Jail 1 (fire2), Jail 3 and Inner Cloister (ltng2); the lists are the same in all difficulties. Vampire: Catacombs Level 3 (vampire5) only; vampire1 is Act 2 (tombs, Arcane Sanctuary, Duriel's lair). Shares of Normal Act 1 kills: 0.6 % and 0.2 % | levels.txt; shares S fidelity doc section 3 | D, S |
| Q3 | What does the Skeleton Mage think do? | Second target (`FUN_005ddc30`) by distance: past `aip2` `aip3` % closes in (pace 10); within `aip4` `aip5` % backs off 5 (pace 25; blocked: A1); within `aip6` `aip1` % shoots (A1 = MissA1). Otherwise past `aip2` `aip3` % approaches, else `aip7` % circles 4, else stands `aip8` | d2d `thinks/act1.hpp` `skeleton_mage` (comment names `FUN_005f96c0`); game side acts V run | V run (acts: idle 1,415, circle 498, approach 495, a1 425, none 167; no skill) |
| Q4 | What does the Vampire think do? | `aip5` bit 0 lets it shoot (Skill1 or Skill4 at even odds, at the second target within 20), bit 1 cast Skill2 (Firewall), bit 2 Skill3 (Meteor), `aip4` % each, 11 thinks apart (`state3`); flees under 33 % life backing off 8; in melee `aip1` % A1 (30 % a shot when it may shoot); hit: state machine with `state2` | d2d `thinks/act1.hpp` `vampire` (`FUN_005f4a70`) | V run (3,000 cases: idle 1,210, none 636, a1 454, walk 359, circle 255, skill 86 = slot 0: 33, 3: 45, 1: 5, 2: 3) |
| Q5 | Does the corpus reach vampire5's real `aip5` and the casts? | The harness draws `aip` values at random (0, 1, 2, random, 100); 541 of 3,000 cases have `aip5 == 1`; with it only slots 0 and 3 were answered (47); Firewall and Meteor appear only where bit 1 or 2 is set | `sv45_run.sh` corpus decoded by `sv45_acts.py` and a one-off tally | V run |
| Q6 | What does the Skeleton Mage's shot carry? | MissA1 row, Vel 9 to 14, Range 40, SrcDamage 128, no MinDamage: physical record 0, so the shot is **not blockable** (`FUN_005ad730` can-block = record physical != 0); its damage is the owner's El1 pair in A1 mode: Normal fire 4-7 (fire1), 4-8 (fire2), 7-12 (fire3), 7-13 (fire4); lightning 2-9, 2-10, 4-15, 4-16; cold 3-6 to 6-12; poison per frame x length (pois3 30 x 200 frames = 23.4 points). Level in NM / Hell is the area's | `FUN_0059fa30` -> `0059f900` -> `0064b860`, mode overlay `FUN_005a4f50` | V run (this card, Q7), S |
| Q7 | Does d2d give the same pair? | **81 of 81 equal**: every Skeleton Mage row at Normal / NM / Hell, element type, min, max (256ths >> 8), poison per frame and length (d2d El convention x 10 per frame, 2 x duration frames). Normal levels 8, 10, 14, 17; the game's NM / Hell level in the harness boot is the area's (36, 67), d2d compared at that level | `sv45_el.py` game, `sv45_el_d2d.cpp` d2d `rules::monster_stats`, 0 differ | V run |
| Q8 | The Vampire's shots: records and path? | `VampireFireball` -> srvmissile `vampirefireball` (Vel 14, Range 30, fire 3-6 at level 1, +12 a skill level by the `MinELev1..5` / `MaxELev1..5` columns), `VampireMissile` -> `firehead` (Vel 14, Range 40, fire 3-6, same steps); no physical part (unblockable). Records: d2d's `row_damage` equals game.exe's at skill levels 1 to 60 (`andariel_missile` path, `ai.cpp` `monster.skill == fireball`) | covmissiles2 Q1 / Q3 / Q6 (0 differ), `0059fa30` | V run on the older `sorcrest-d2d` tree (U which commit), S for the head |
| Q9 | Firewall and Meteor of the Vampire | `VampireFirewall` srvdofunc 24 (`FUN_005c9ea0`: maker row `vampirefirewallmaker` Vel 12 Range 10, wall `vampirefirewall` fire 2-3 a frame, Range 90), `VampireMeteor` srvdofunc 28 (`FUN_005ca3e0`: `vampiremeteorcenter`, fire fall `vampiremeteorfire` 10-14 fire, Size 2). d2d casts them through the generic SC path (`castable`, `countess_firewall`, `missile_at_target`). Not reachable for vampire5 (`aip5` 1); reachable for vampire1 to 4 and 6 to 9 (Act 2, Arcane Sanctuary) | d2d `ai.cpp` castable / `kMissileWall` / `kMissileAtTarget`; the wall and Meteor rules traced in sk-ground2-trace | V read; wall V run for the player's Fire Wall (S sk-ground2-trace Q17 / Q18), the monster cast U |
| Q10 | Cadence of the SC cast and flight | monster mode rate: 100,000 cases 0 differ (act1refresh, the mode rows include SC, I); the action frame of Sk*mode `SC` for the vampire rows and the launch point and aim: not run | `mode_rates.py` | S, U |

## 2. Deviation list (d2d vs game.exe)

| D | Rule in game.exe | Rule in d2d | Tag | Differential |
|---|---|---|---|---|
| D1 | Skeleton Mage think `FUN_005f96c0`: no cast, shoots MissA1 | `skeleton_mage` the same | MATCH, V run 0 of 3,000 (seed 20261208) plus 0 of 3,000 on three seeds (S) | yes, exists: `sv45_run.sh` (this card; act1refresh recipe for the two AIs) |
| D2 | Vampire think `FUN_005f4a70` | `vampire` the same | MATCH, V run 0 of 3,000 plus 0 of 3,000 on three seeds (S) | yes, exists: same |
| D3 | Skeleton Mage owner El pair (the shot's damage) | `monster_stats` elements | MATCH, V run 81 of 81 | yes, exists: `sv45_el_run.sh game|cmp` with `sv45_build.sh` |
| D4 | Skeleton Mage / Vampire spawn in Nightmare and Hell at the AREA's level | at the row's own `Level(N)` / `Level(H)` (monster-stats-trace D1, 41 and 46 percent of units) | V run elsewhere (S); here the numbers differ only by level, e.g. skmage_fire1 NM game at area level 36 is 21-52 against d2d 23-56 at its own level 40 | yes, exists: `ms_stats.py` / `sv45_el.py` at a chosen level; not Normal, not on the Normal Act 1 path |
| D5 | Vampire shot launch: the SC action frame, start point, aim, flight | `andariel_missile` at `dx, dy`, `monster_update` SC event | U (L6, L7 of the fidelity doc) | to build: run `FUN_005a7c20` and `0059fa30` for the SC mode of vampire5 at fixed positions, record start point, heading and frame; d2d `monster_update` on the same scene; oracle = the missile list per frame |
| D6 | Firewall (do 24) and Meteor (do 28) of vampire1 to 4, 6 to 9 | `countess_firewall` / `missile_at_target`, wall and fall rows | V read d2d vs the disassembly comments; the run exists only for the player's Fire Wall (S) | to build from `skg_blast_diff.py` / `sk_ground_run.sh`: owner = a Vampire unit, skill 170 / 171 at level 1..5 |

## 3. Does it matter for Normal Act 1 and Catacombs 3?

- **Kill rate.** No difference found: Skeleton Mage is 0.6 percent of Act 1 kills and Vampire 0.2 percent (S); both thinks MATCH, so how often they close, back off and shoot is the original's (V run).
- **Hero danger.** Skeleton Mage: fire 4 to 12 or lightning 2 to 16 per shot at Normal, unblockable, same numbers on both sides (V run); the unknown is only whether shots land as often (L6, U). Vampire5: shots are 3 to 6 fire, never a Firewall or a Meteor (D); its melee is the larger part. If anything the premise "largest hit in Catacombs 3" was too high (I).
- **Nightmare and Hell** are off the target of this card; D4 is the known level difference.

## 4. Bot findings (described, not changed)

| B | Where | What | Tag |
|---|---|---|---|
| B1 | `internal/danger/generate.go:106-112` | `stats` adds only A1, A2 and S1; `n == 0` returns before the El loop at line 113. All 27 Skeleton Mage rows have no A1 / A2 / S1 (D), so their zone entries carry `Dmg 0` and `Dps 0` although the whole attack is the El pair (fire 4-12 at Normal, unblockable). The table is shipped zero-scaled today (`combat.dangerScore` is 0 by user decision 2026-12-08), so the effect is on readiness and power margins that read it: U | V read, D; effect U |
| B2 | `internal/danger/generate.go:106-108` | A Vampire's Fireball, Firewall and Meteor (skill-sourced) are not in `dmg`: only A1 and El1 (melee cold). For vampire5 that is fine (shots 3-6 fire); for vampire1 to 4 and 6 to 9 the Meteor (fire 10-14 fall) and the Firewall are missing | V read, D |
| B3 | `internal/danger/unblockable.json` (keys line 13) | Lists `vampire1` only; `vampire2` to `vampire9` are missing although their shots (`vampirefireball`, `firehead`) have no physical record (V run, covmissiles2 Q1 / Q3: `fails for every vampire row`). `vampire5` is the one on the Normal Act 1 path (Catacombs 3). Skeleton Mage rows listed: fire1-4, ltng1-4, pois3, cold4; missing pois1 / 2 / 4 to 7, cold1 to 3 / 5 / 6, fire5 to 7, ltng5 to 7 (not Normal Act 1) | V read, D |
| B4 | `internal/combat/target.go:76` | `killFirstNames` has no `skmage`; the mages are the biggest unblockable single hits of the Normal Act 1 and 2 shooters (S monster-missile-trace B4). Unchanged finding | S |

## 5. PR candidates

**No PR candidate.** No d2d deviation is proven on a path of Normal Act 1 or Catacombs 3: D1 to D3 are 0 differ; D4 is the known NM / Hell level difference (monster-stats-trace D1); D5 and D6 have no differential yet.

## 6. Drill recipe (fork verbs; not run)

Lab binary and verbs: [../forkdbg.md](../forkdbg.md), [../forkcheats.md](../forkcheats.md), [../d2d-fork.md](../d2d-fork.md). One hidden slot, a fresh throwaway Sorceress, `debug goto 2` for the shape, then `debug goto` the area.
- **S1 (D1, the raise question):** `debug goto` Tamoe Highland (Normal), `debug spawn skmage_fire1 3`, `step 10` at a time for 500 ticks, `monsters` per step: no skeleton may appear, the modes are only NU / WL / A1.
- **S2 (D5, shot launch):** `debug spawn vampire5` in Catacombs 3, `debug mon set <id> life` large, a fixed hero 10 cells off, `step 1`, `debug missiles` each tick: count `vampirefireball` and `firehead` starts, their start cell and speed (14), and the ticks between casts (expect more than 11 thinks); never a `vampirefirewall` or `vampiremeteorcenter`.
- **S3 (D6):** `debug spawn vampire1`, same, in Act 2: the wall's two makers plus the wall on the hero's spot, the meteor's `vampiremeteorcenter` and fall.
- **S4 (B1):** read the danger table row for `skmage_fire1` after a fresh generation: expect `dmg 0`.

## 7. Matrix cell updates (proposed text; `fidelity-matrix.md` and the fidelity doc are not edited here)

- F15 row: verdict **MATCH** (think V run 0 of 3,000 fresh seed plus three seeds; El pair V run 81 of 81; physical 0 and unblockable S missilediff). "raises skeletons" -> no (V run: never a skill act). Open: shot flight and aim (L6, U).
- F18 row: verdict **MATCH** for the think (V run 0 of 3,000, 541 cases with vampire5's `aip5` 1); vampire5 never casts Firewall or Meteor (D, V run); shots 3 to 6 fire at skill level 1 (records S); open: launch frame and flight (D5, U), Firewall and Meteor casts for vampire1 to 4, 6 to 9 (D6, U).
- MA08: "Skeleton Mage and Vampire think: 0 of 3,000 each on four seeds (V run)". MA10: "skmage1-4 records MATCH (S); the owner El pair MATCH, 81 of 81 (V run)".
- Rank 8 of the audit closes except the L6 flight part.

## 8. How to repeat (V run, the worker host)

- Think: `tools/emu/sv45_run.sh 20261208 3000` (needs `~/.cache/act1refresh/{up,build}`: the upstream clone and its Release build of the act1refresh card). Result lines: `act1 SkeletonMage 3000 0 {}`, `act1 Vampire 3000 0 {}`; `sv45_acts.py` prints the act kinds.
- El pair: `tools/emu/sv45_build.sh` (d2d side into `/tmp/sv45-out`), `tools/emu/sv45_el_run.sh game /tmp/sv45-out/game.tsv`, `/tmp/sv45-out/sv45_el_d2d | grep -E '^[0-9]' > d2d.clean`, `tools/emu/sv45_el_run.sh cmp game.tsv d2d.clean` -> `cases 81 differ 0`.
- Heavy runs were at nice 19 through `tools/agentrun.sh`.

## 9. Dead ends and limits

- The first decode of the act1refresh corpus indexed the AI names with the wrong names file; the act counts in Q3 and Q4 come from this card's own run (`mf1_count.py` name table of the same run).
- The El pair compare covers Skeleton Mage rows (MissA1 carries them). A Vampire's El1 is a melee cold bonus rolled on a seed percent; no missile carries it, so it is not compared (U).
- The skill level a monster's cast gets (`Sk1lvl` plus a difficulty term) was not run on game.exe (covmissiles2 dead end, still open).
- Glossary: no missing term.
