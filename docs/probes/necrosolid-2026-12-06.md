# Necromancer clvl 18 Andariel: why the cell was about 50 percent, and what moved it (card necrosolid, TASK-3077, 2026-12-06)

> status: current. Tags: V = read from a run file or log of this card, S = derived, I = interpretation, U = not shown. Every arena cell is CHEATED/IMPOSSIBLE setup (clvl, T18 kit, potions, merc are SETUP writes before the start): mechanics and direction only, never a balance claim. All cells are runner-judged, `writes after start: 0` and `worn_start_ok` true in all runs (V ledgers and result files). Seeds: data/seeds/heldout.d/necrosolid.json (registered before the runs; two amendments of cell names, also before their runs).

## 1. Setup (V)
`d2scenario bossarena plan -class Necromancer -axis level -values 18 -build B -gear auto -merc on -retreat on -belt hp1,hp1,mp1,mp1 -from-town -budget 45 -seeds S` through `tools/labmac.sh run --host m1 --env ARENA_PARALLEL=1`, 12 new 4-digit seeds per cell, kit T18 read back at start (`worn_start_ok` 12 of 12 in every cell). All cells on the M1 mini (the M4 refused every start for hours: slots 5 of 4; the Linux worker cannot run bossarena; the Windows lab was avoided). Results fetched to `~/.cache/necrosolid/{base,aa,new,fixB,fixBaa}`.

| arm | tree | table | seeds |
|---|---|---|---|
| base | origin/main bd01611b8 | necromancer_summoner_normal30 (B) | 6500-6511 |
| aa | B plus the judge fix (below) | B | 6512-6523 |
| new | aa plus table `necromancer_summoner_solid` | solid | 6530-6541 |
| fixB | aa plus the approach fix (below) | B | 6542-6553 |
| fixBaa | same tree as fixB, other seeds | B | 6554-6565 |

## 2. Cause of the reds (V, `d2why -attempts` and the bot logs of 24 base and A/A runs)
1. **A judge gap, not a fight loss: 4 of the 8 base reds had a dead Andariel.** The runner's `boss_killed` accepts only a `combat kill` line of the boss. When the army kills Andariel after the hero's fight loop has already ended (the loop ended on the stance step, `end=error`), the bot logs `boss run killed:true`, the quest reads done, the loot is picked, the observer logs `killtime monster=Andariel`, and there is no `combat kill` line. Base seed 6500 is the clean example: boss mode 12, life 0 %, 8 items looted, assertion RED `0 lines`. Counted that way the base cell is 4 of 12; with the boss's `killtime` line also accepted (the fix) it is 8 of 12. Minion kills are how this class kills, so the old judge undercounted every minion class (also seen as "boss died but RED" in regress1, seeds 4205 and 4209, and Sorceress 4123).
2. **A navigation failure: 5 of the 24 base and A/A runs never got to attack.** Log signature `boss: attack failed 5 times: combat: gave up on the target` three times in 30 to 60 seconds, then `parked: gave up after 3 tries` for the remaining 25 or more virtual minutes. Cause (V, logs): Andariel stands about 37 subtiles from the staging point, the caster hero approaches in 9-subtile steps along the straight line, the step point falls in a cave mouth's trigger area, `combat move skipped: the point is in a cave mouth` (205 to 338 times in those runs against 0 to 62 in the others), 12 approaches are used up and the fight ignores the boss. The fix is in section 3.
3. **Deaths and supply, the rest (V, 3 to 4 of the 8 true reds in the older arms):** the hero dies in melee reach of Andariel with the skeletons dead and the upkeep held by mana (`golem mana:1; mage mana:1; skeleton mana:1`, pool 65), chickens at 12 %, or after a chicken the purse (2900 gold at the start; 1305 go on town portal scrolls, a tome, antidotes and potions at the first visit, 27 gold per Minor Healing, the only healing the lab shop stocks) cannot buy the 8 healing potions the Andariel road wants, the board holds `needs_potions` or `needs_gold_farm` and parks after 3 refusals. The merc died in 8 of 12 base runs (potion count 20 to 78 per run).

## 3. Changes (card owns list)
- `internal/scenario/logline.go`: `boss_killed` accepts the observer's `killtime` line of the boss as well as `combat kill`. Test `TestBossKilledAssertAcceptsObserverKill`. Judge-side, class independent. The official row regex in `official.go` is NOT changed (release certificate; decision for the coordinator, a Necromancer official row would need the same).
- `internal/combat/fight.go`, `position.go`: the approach point turns around the target by 25, 50 and 80 degrees when the straight point is in a cave mouth (`approachPointClear`). Class independent (every ranged or caster hero). Test `TestApproachPointClearTurnsAroundAMouth` (geometry, no class). Not run on a second class in the lab (U).
- `internal/plandata/build-necromancer_summoner_solid.json` (selector `necromancer_summoner_solid`, catalog variant): table B with the 15 stat points of clvl 14 to 16 moved from Vitality to Energy, from the mana holds above (S: Kolbot and SoloLeveling keep more Energy). Measured: no gain, see section 4. Table B stays the default. The table gave no gain and was removed again (data file, catalog entry, golden rows); the measurement stays in the table below.
- The SoloLeveling necromancer tables (`sololeveling_necromancer_{bone,start,summon}`) were not run again: slotest measured them 0 of 8 under the old judge and no cell here changes that reading (U).

## 4. Results (kills of 12, Clopper-Pearson 95 %; all CHEATED setup)
| cell | host | seeds | runner GREEN | deaths of the hero (V `deaths` counter) | note |
|---|---|---|---|---|---|
| base, old judge | M1 | 6500-6511 | 4 | 0 | the cell as the owner saw it, about a third |
| base, re-judged with killtime from the same logs | M1 | 6500-6511 | 8 (35 to 90) | | 4 of the 8 reds had a dead boss |
| aa (judge fix, table B) | M1 | 6512-6523 | 8 (35 to 90) | 1 | A/A on the same host, pooled B: 16 of 24 (45 to 84) |
| new (table solid) | M1 | 6530-6541 | 6 (21 to 79) | 3 | no gain: 6 against 8, 8 |
| fixB (approach fix, table B) | M1 | 6542-6553 | 11 (62 to 100) | 1 | 0 seeds with `attack failed 5 times` (5 of 24 before); mouth skips 0 to 18 per run |
| fixBaa (same tree, other seeds) | M1 | 6554-6565 | 10 (52 to 96) | 1 | A/A of the fix; 0 seeds with `attack failed 5 times`; its 2 reds are first-contact deaths and a retreat misfire |
| fixB pooled | M1 | 6542-6565 | 21 of 24 (68 to 97) | 2 | against the judge-fixed B arms pooled 16 of 24 |

Fisher exact, one-sided: fixB pooled 21 of 24 against the pooled B 16 of 24 p = 0.08; the two fixB arms agree (11 and 10 of 12, p = 0.5 between them) and each is at or above 8 of 10. At n = 12 one cell cannot separate 67 from 92 percent; the two A/A arms of table B (8, 8 of 12) agree with each other, and the mechanism (5 of 24 runs lost to the approach loop, 0 of 12 after) is the evidence, not the p value.

## 5. Verdict
The 50 percent was two defects and not the table: the judge missed minion kills (about a third of the cell) and a mouth-blocked approach parked the boss quest (about a fifth). With both fixed the cell reads 11 and 10 of 12 on two fresh seed sets (21 of 24, 88 percent): 8 of 10 or better holds in each arm, the lower bound of the pooled interval is 68 percent, so the claim is kit-solid arena (setup-equipped), direction only. What still fails (V, section 2.3): hero deaths in the first contact (potion, mana and merc economy of the T18 setup), `to-catacombs: not ready` parks after a death empties the purse (gold 0), and one nav no_exit. These are the next lanes: (a) a chore restock-before-park rule (the board parks after 3 refusals while gold farming is still working), (b) the merc revive priority against potions after a chicken, (c) Bone Armor and Weaken for the boss pull.

## 6. Not done
- The M4 and a second host; the SoloLeveling necromancer arms; a Paladin and Sorceress control for the approach fix (their cells are 10 of 10 and rarely reach the loop); the official row judge (`official.go`) was not touched; the real-time twin; an earned-path run.
- No `combat kill` is emitted by the bot for a minion kill; the judge was widened instead (the minimal change). A bot-side line would also feed the telemetry that counts `combat kill`.
