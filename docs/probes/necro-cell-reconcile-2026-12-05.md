# Necromancer clvl 18 arena: why 7 of 7 in one run and 0 of 8 in another (2026-12-05)

> status: current (card palholy, TASK-2320, branch agent/palholy). Tags: V = run or read this session, S = derived, I = interpretation, U = not shown. All arena cells are CHEATED/IMPOSSIBLE setup (level, tier kit, merc, potions are SETUP writes before the start): mechanics and direction only, never a game-balance claim. Every run below is runner-judged with `writes after start: 0` and `worn_start_ok` true. Seeds: data/seeds/heldout.d/palholy.json (`palholy_necro_reconcile`, reruns of already used seeds on purpose).

## 1. The question
necroready3 got table `necromancer_summoner_normal30` 7 of 7 at clvl 18 (seeds 1216 to 1223, one void) and table A 0 of 6; slotest (docs/probes/sololeveling-builds-test-2026-12-05.md section 4) got 0 of 8 for the same summoner table (seeds 2180 to 2187, 5 deaths, 217 potions) and 0 for the SoloLeveling Start table.

## 2. What the two result sets share and where they differ (V)
Same flags in both (read from the runs' RUN.txt): `bossarena -class Necromancer -axis level -values 18 -build necromancer_summoner_normal30 -gear auto -merc on -retreat on -belt hp1,hp1,mp1,mp1 -from-town -budget 45 -seeds ...`, Mac M4, same lab engine (the M4 lab line, same sha256), kit T18 read back at start and end. Differences: the bot tree (necroready3 ran tree 10ca19161, whose prov hash tree-20b6886 my old-tree rerun reproduces, 10:00; slotest ran tree f055f74a9, 16:00, after nestfight, bossdrink, townbuy and kolbotskills merged), the seeds (1216 to 1223 against 2180 to 2187), `ARENA_PARALLEL` (1 in the necroready3 driver, 2 in slotest's), and the host load.

## 3. The 2 by 2 on the same host (V, M4, 4 seeds each, same flags, ARENA_PARALLEL=2)
| bot tree | seeds 1216-1219 (necroready3's) | seeds 2180-2183 (slotest's) |
|---|---|---|
| necroready3's tree 10ca19161 | 7 of 7 (their run, seeds 1217-1223) | 3 of 4 |
| current main (this branch's tree) | 4 of 4 | 2 of 4, and 2 of 4 again on a second run of the same seeds |
| slotest's tree f055f74a9 | not run | 1 of 4 |

Nothing reproduces 0. Pooled over the four slotest-seed runs 8 of 16 (about 50 percent) on three trees, and the same seeds killed on different seeds each time (run 1 killed 2180 and 2182, run 2 killed 2182 and 2183): the per-seed outcome is NOT reproducible, so a seed number labels a sample, it does not replay one (the same seed under `ARENA_PARALLEL` 1 and 2 and different host load gives different fights; I: the engine's timing, not the bot's decisions, differs, pace 19 to 31 virtual minutes per wall minute in these runs, S from `prov.pace`).

## 4. What separates the reds (V from the result files)
- Seed 2181 is red in 3 of 4 runs (not on the morning tree) after 31 to 32 wall seconds with no merc left (`merc: -`; the hero is at 29 percent life early in the pull, `merc: died`, then the Save and Exit line). Seed 2180 is red three times with no merc at the end. Of 9 reds 5 have no merc at the end and 4 have it; all 8 greens of the slotest-seed runs have the merc alive: merc survival goes with the kill, as one would expect, it does not by itself explain a seed set.
- Seeds 1216 to 1219 gave 4 of 4 greens, all with the merc alive. Which seed makes the merc die early is a property of the seed's pull, not of the table (S).
- Potions: reds drink many (the 217 of slotest's arm are the sum over deaths and floor runs), greens few: the potion count is a symptom.

## 5. Finding (I, with the evidence above)
1. Not a setup defect: kit, merc, retreat, belt, flags and engine are identical; the kit is read back OK in every run.
2. Not a table or class selection mistake: the same table kills 4 of 4 and 7 of 7 on seeds 1216 to 1223 and about half on seeds 2180 to 2183.
3. Not the engine: M4 in all of these. (The M1 mini runs a different engine build; its Necromancer cells were not run here.)
4. The bot tree matters little (3 of 4, 2 of 4, 1 of 4: inside the noise of 4 seeds, Fisher p above 0.4 for any pair) but is not excluded: slotest's tree had the lowest count and the morning tree the highest, 0 of 8 on slotest's own run is below every rerun (about 0.4 percent if the rate were one half), so a load or tree effect remains possible (U).
5. The dominant factor is the seed set (and host-load timing), i.e. the cell is a coin flip around 50 percent on seeds 2180 to 2187 and near 100 percent on 1216 to 1223: eight seeds cannot rank two tables whose true rates differ by less than about 40 points. The "table B 7 of 7 against table A 0 of 6" of necroready3 stands as a difference for ITS seeds; the slotest 0 of 8 is the low tail of the same cell, not a different cell.

## 6. Recommendations
- Never compare two cells run on different seed sets or different days; run both arms on the SAME seeds in one job queue with an A/A.
- Use 16 or more seeds per arm for a necromancer arena arm and report the merc-alive count next to the kills.
- A card to find why merc death at the pull decides the cell (seed 2181 dies 20 wall seconds in) is worth more than another table comparison.
- Not done: rerunning 2184 to 2187, the M1 engine on the same seeds, and a trace of the fatal pull of seed 2181 (U).
