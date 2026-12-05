# Paladin damage experiment, 2026-12-04

> status: measured (card `palexp`, TASK-1790; owner go 2026-12-04, popup "fix the arena mana first, then run all arms"). Arena rows are CHEATED/IMPOSSIBLE setup: mechanics and direction only, never balance evidence (`docs/probes/test-characters.md`). Source plan (on branch `agent/palskill` until it merges): [paladin-skill-usage-audit-2026-12-04.md](../research/paladin-skill-usage-audit-2026-12-04.md) section 7.

Tags: **V** read from a run log, ledger or report of this experiment; **I** my arithmetic; **U** not known.

## Answer in plain words

**Kills of 8 against Andariel, Paladin clvl 14, seeds 620 to 627, one attempt each, judged by the runner:**

| arm | what changes | kills of 8 |
|---|---|---|
| A baseline | nothing | **0** |
| A/A (A again) | nothing; the noise | **0** |
| B | Sacrifice before Zeal (profile) | **0** |
| C | Holy Fire only with 6 or more monsters (knob) | **1** (seed 621) |
| D | skill points moved to Sacrifice and Might (table) | **0** |
| E | B and C together | **0** |

1. **No arm helps beyond the noise.** The best arm kills 1 of 8 and the A/A kills 0 of 8; the bar was 3 kills better than the A/A, or more hero damage in contact with no extra deaths. B and C show more hero damage in contact than A, but A and its twin A2 differ from each other by as much (section 3), so I read it as no effect. Nothing is prepared on `agent/palfix`.
2. **The arena mana fix works and is worth keeping.** The arena hero had 15 max mana at clvl 14 (a played Paladin has about 34); it has 34 now (V ledger and bot logs: `mana x/34`). The Zeal share of the hero's attacks on Andariel went from about 45 percent (earlier arena rows, audit section 2) to 88 to 100 percent in arms A and A2 (V, journal `engage attack`).
3. **Skill choice is not what stops the kill.** Every cell ends like the behaviour measurement: the hero meets Andariel hurt or not at all, retreats through the staging portal (3 to 4 trips a cell) and the 20 virtual minutes run out. That is the door crowd and the merc, not Zeal against Attack (`boss-behaviour-2026-12-04.md` section 5).
4. Sacrifice is only half used when allowed: in B it is 24 percent of the hero's attacks on her, in E 48 percent (the life-price guards of `combat.sacrifice*` switch it off below 70 percent life or without a potion; V).

## 1. The mana fix (V live on the Mac lab)

Cause: the arena sets the level with a raw stat write (`debug stat 12`), which grants none of the per-level gains a level-up gives. Max life and max mana stay at the level-1 values plus what the stat points add: energy stayed 15, so max mana stayed 15 at clvl 14 to 20 (audit section 2).

Fix (`cmd/d2scenario/run.go grantLevelMana`, `internal/scenario/hero/tables.go LevelMana`): after the points and the gear, the setup adds `(level - 1) x charstats ManaPerLevel / 4` to the maximum it reads back (`debug stat 9`, x256) and fills the mana (`debug stat 8`), both ledgered SETUP writes with the reason. The gain comes from the game's own charstats table (Paladin 6 quarter points, 19 at clvl 14), not from a class check. Readback in the run ledger: `maximum mana of clvl 14: 15 plus 19 ... (ManaPerLevel 6 quarter points)` and every state line `mana x/34`. A played clvl 14 Paladin: 15 + 13 x 1.5 = 34.5 (I).

Test (`TestPrepGrantsTheManaOfTheLevel`, fails to compile before the fix): Paladin 25 plus 19 and Sorceress 25 plus 26 against the fake game, one ledgered max write and one fill; tables without gains leave the maximum alone.

Not fixed, same cause (U, offered as a follow-up): max life has no per-level gain either (Paladin 2 per level, +26 at clvl 14: the arena hero has 175 life, a played one about 201). It would shift every arena row, so I left it out of this experiment.

## 2. Method (the measurement controls)

1. Question: do the audit's three changes (Sacrifice, aura rule, skill points) raise the Paladin's kills of Andariel at clvl 14?
2. Measured event: the boss run from the board's Start tap ends in a kill, a death or the 20 virtual minute budget; the runner's `boss_killed` assert reads the kill line of the bot log.
3. Hero entry state: Paladin clvl 14, default table `paladin_normal30_v2` (arms A, A2, C) or the opt-in variant of the arm, fresh from town, gold 5000, Rogue merc clvl 14, quests and waypoints by SETUP words, max mana fixed, full life and mana after the points and the gear.
4. Gear and supply: `Paladin/T10` worn set read back before the start, belt 4 healing, pack 8 healing and 6 mana potions, 4 antidotes, 3 portal scrolls.
5. Seeds 620 to 627, registered in `data/seeds/heldout.json` as `boss_behaviour_3` before any measured run (commit before the first cell); one attempt per seed per arm; n = 8 per arm. Same-seed pairs share only the map (`seed-determinism-and-twin-2026-12-04.md`), which is why the A/A is there.
6. One bot binary and one lab engine (the Mac lab native build) for all 48 cells. IMPORTANT, the tree that ran: this branch's commits on top of `agent/bossbehaviour` tip e3bc98c17 (stairs-room staging, `boss.holdRings` default 1, `boss.behaviour` 1) and the palskill audit, because that branch was not on main yet; main's own boss behaviour is the same without the stairs-room ring clear. The branch as committed here is rebased onto main without those two branches (same palexp code, merged with the arenagates life fill, `fillAgain`, which now also fills mana after my max write). So the numbers hold for stairs-room staging on; they were not rerun on plain main. The arms differ in one factor each:
   - A, A2: none.
   - B: `-build paladin_v2_sac` (same rows as the default table, combat line `palsac`: profile without `avoid: Sacrifice`, `lifePrice: Sacrifice`, band `[Sacrifice, Zeal, Attack]` from clvl 12).
   - C: `-knob combat.holyFireMinMonsters=6` (default 3). Might is already the aura for a single boss in every arm (V: no aura change inside the fight in the audit's clips), so "Might pinned for bosses" is the existing ladder with this threshold.
   - D: `-build paladin_v2_pts` (Prayer, the clvl 10 Holy Fire and Holy Bolt points to Sacrifice 2, Sacrifice 3 and Might 7; the clvl 16 Holy Fire pair to Might 8 and 9; clvl 17 Holy Fire to Holy Bolt so Blessed Hammer stays learnable at 18).
   - E: `-build paladin_v2_sac` and the knob of C. D is left out of the combination on purpose: it did not help and had the most deaths (3, against 1 in A and 2 in A/A), so the brief's condition "each helps or at least does not hurt" is not met for it. B and C did not hurt.
7. Host: the M4 Mac lab, one cell per `tools/labmac.sh run ... bossarena -class Paladin -axis level -values 14 -gear T10 -merc on -retreat off -from-town -attempts 1 -seed S` plus the arm flags; two other runs held the 4 slots for most of the evening (admission refusals, retried with backoff; a cell the Mac refused after the job started, exit 75, was run again and never counted).
8. Judge: the runner. `writes after start: 0` in every cell (the `no_writes` assert held in all 48 cells of the table; V).
9. Can fail: all cells are RED when the boss lives; arm C seed 621 is the one GREEN-kill cell in the run.
10. Decision rule, written before the runs (brief and `heldout.json`): an arm helps when it is 3 or more kills better than the A/A beyond noise, or hero damage in contact is up with no extra deaths. Kills are reported per seed; the pass is a kill (owner rule).

Opt-in data added for the arms (none is a default): profile `palsac` in `internal/combat/classdata/profiles.json`; tables `paladin_v2_sac`, `paladin_v2_pts`, `paladin_v2_sacpts` (`internal/plandata`); the `-knob group.key=number` flag of `d2scenario bossarena plan` (key must be in `docs/knobs.md`).

## 3. Measurements per arm (V from the cell logs, `tools/probes/palexp_metrics.py`)

| arm | cells | kills of 8 | deaths | retreat trips | Zeal share | Sacrifice share | hero dps in contact (proxy) | Andariel lowest life seen (mean) | aura swaps per min |
|---|---|---|---|---|---|---|---|---|---|
| A baseline | 8 | 0 | 1 | 23 | 88% | 0% | 4.1 | 83% | 0.33 |
| A/A (A again) | 8 | 0 | 2 | 23 | 100% | 0% | 9.9 | 82% | 0.39 |
| B Sacrifice first | 8 | 0 | 0 | 27 | 76% | 24% | 10.7 | 83% | 0.34 |
| C Holy Fire at 6+ | 8 | 1 | 1 | 27 | 92% | 0% | 13.8 | 71% | 0.26 |
| D points moved | 8 | 0 | 3 | 26 | 94% | 0% | 5.8 | 88% | 0.00 |
| E = B+C | 8 | 0 | 2 | 26 | 52% | 48% | 9.0 | 81% | 0.28 |

How the columns are made. Kills, deaths and retreat trips are the runner's report. Zeal and Sacrifice share are the hero's attack events on Andariel in the bot journal (`engage attack`). Hero damage per second in contact is a proxy (I, U): Andariel's lowest life percent seen in the `boss view` lines (a periodic line, so it misses dips) times 1024 life (the audit's Normal figure, U) divided by the seconds in which her engage events are at most 3 s apart. It is crude: cells where she was never hurt below 100 percent in a logged line read 0. Aura swaps are `combat aura up` lines per virtual minute.

Per seed (kill, died, retreat trips, Andariel's lowest life seen in percent):

| arm | 620 | 621 | 622 | 623 | 624 | 625 | 626 | 627 |
|---|---|---|---|---|---|---|---|---|
| A | no - 7 65% | no - 2 78% | no - 1 100% | no - 3 88% | no D 1 100% | no - 2 89% | no - 2 62% | no - 5 81% |
| A/A | no - 5 74% | no - 1 98% | no - 2 96% | no D 3 90% | no - 4 84% | no - 3 84% | no D 3 62% | no - 2 64% |
| B | no - 5 57% | no - 2 87% | no - 3 83% | no - 3 88% | no - 4 93% | no - 2 100% | no - 1 66% | no - 7 89% |
| C | no - 2 77% | KILL - 4 0% | no - 5 77% | no - 2 100% | no - 3 71% | no - 7 68% | no - 3 79% | no D 1 95% |
| D | no - 5 91% | no - 2 83% | no - 2 100% | no D 4 72% | no D 5 90% | no D 3 76% | no - 3 97% | no - 2 96% |
| E | no - 4 63% | no - 1 86% | no - 4 74% | no - 2 100% | no - 5 76% | no D 3 95% | no - 4 78% | no D 3 79% |

Cell text: kill or no, `D` when the hero died, retreat trips, Andariel's lowest life seen.

Reading (I):
- The noise is large. A and A2 are the same arm: their proxy dps are 4.1 and 9.9, their mean lowest-life 83 and 82 percent. A difference of that size between two arms is zero.
- B and C have the highest proxy dps (10.7 and 13.8), E has 9.0, D the lowest of the changed arms; none is outside what A and A2 show between themselves. B has no death in 8 cells; C has the only kill, with Andariel's life reaching 0 in the seed 621 cell.
- D has the most deaths (3 against 1 in A and 2 in the A/A, which is inside the noise). It also never swaps auras (0.00 a minute): without Holy Fire learned the ladder holds Might from the start. That removes the swaps and gains nothing measurable.
- Aura swaps are few over a whole cell in every arm (0.26 to 0.39 a minute, none in D), so the audit's "12 swaps in 25 s" burst was local to one stretch of trash clearing.
- Zeal is not worse than Attack here: with the mana fixed it is 88 percent or more of the hero's attacks on her in A, A2, C and D. In B and E Sacrifice takes 24 and 48 percent of the attacks and the dps proxy does not move out of the noise.

## 4. What this settles and what it does not

- Settled (V): the arena hero had half the mana a played one has; fixed. Zeal runs in about nine of ten attacks once the mana is there.
- Settled (V, n = 8 each): none of the three skill and aura changes moves the kill count of Andariel at clvl 14 out of 0 to 1 of 8, with or without the others (arms B to E).
- Not settled (U): whether Sacrifice is cancelled by block in the d2d (matrix D8), who delivers the 40-life hits, and the damage per second in contact (the proxy is too coarse to see a 20 to 40 percent change; a damage log from the engine would settle it).
- Direction for the next card: the lever is survival and contact time (the door crowd, the merc dying, 175 life), as the behaviour measurement already said. A per-level life gain for the arena hero (section 1) is the one cheap setup fidelity step left.
- palfix: not prepared (no arm clearly helps). If the owner wants the C knob or the Sacrifice line as a default anyway, the data is ready as opt-in: C is the knob default `combat.holyFireMinMonsters` 3 to 6, B is the `palsac` profile replacing `avoid: Sacrifice`; either needs the two-class tests of the fast lane.

## 5. Evidence

Job ids and fetched runs are under the lab's run store of the Mac (7 days); the per-cell numbers above come from `tools/probes/palexp_metrics.py ARM=DIR` on the fetched jobs. Commands: see section 2 item 7 and the arm flags of item 6. Branch tip named in the card result.

## 6. Round 2: arena life fixed, plain main, clvl 14 only (owner decision 2026-12-04)

Thesis tested: a properly built clvl 14 Paladin can kill Andariel. **It does not hold: 0 of 8 in every arm.**

| arm (seeds 640-647, one attempt each, runner judged) | kills of 8 | deaths (cells) | Andariel hurt below 50 percent | hero life at the pull (mean of first attacks on her) | retreat trips |
|---|---|---|---|---|---|
| A baseline (main default, `boss.behaviour` 1) | 0 | 2 | 0 of 8 (mean lowest life seen 78%) | 73% | 22 |
| A/A (A again) | 0 | 3 | 0 of 8 (82%) | 72% | 17 |
| C `combat.holyFireMinMonsters` 6 | 0 | 1 | 0 of 8 (76%) | 80% | 21 |
| N no staging (`boss.behaviour` 0) | 0 | 3 | 0 of 8 (82%) | 69% | 15 |

(V, `tools/probes/palexp_metrics.py` on the 32 fetched cells; per-cell values in the run store of the Mac lab, 7 days. The seeds were registered as `boss_behaviour_4` before any run; `writes after start: 0`, the `no_writes` assert held in all 32 cells. "Hurt" and "life at the pull" come from logged lines, so a short dip is missed (U). Zeal was 78 to 99 percent of the attacks on her.)

- Life fix (V live): `grantLevelMana` now also adds `(level-1) x charstats LifePerLevel / 4` to max life (`debug stat 7`) and fills it; ledger in all 32 cells: `maximum life of clvl 14: 175 plus 26` and `maximum mana of clvl 14: 15 plus 19`; the state lines read `life 201/201` and `mana 34/34`. The grant runs after the second fill, because that fill read the old maximum (first live cell started at 175 of 201). Tests: `TestPrepGrantsTheManaOfTheLevel` now covers life (Paladin 8 quarter points, Sorceress 4) and failed to compile before.
- Tree: plain main (bossbehaviour is merged there; the stairs-room ring clear `boss.holdRings` is not) plus my fixes; the round 1 cells ran with the ring clear, these do not.
- Reading (I): with 201 life, 34 mana and Zeal in use the hero still never takes her below about 60 percent in any cell (lowest seen 62 percent). She is reached late and hurt (pull at about 73 percent life), the hero retreats 1 to 6 times and the 20 virtual minutes run out. Turning the staging off (N) changes nothing; the A/A differs from A by one death. The limit is not the hero's build at clvl 14 in this setup (T10 gear, Rogue merc) but how she is reached (door crowd, merc dying) and the gear: the thesis "a clvl 14 Paladin with the right life and mana kills her" is refuted for this kit and these behaviours. A kill needs either a stronger kit or the crowd handled; the earlier field-start duel kill (`boss-behaviour` section 4) had no crowd.

## 7. Round 3: capability (Andariel alone) and a level sweep with the crowd (owner decision 2026-12-05)

Setup as in round 2 (life and mana of a played level-up written by SETUP and read back, worn set read back, `no_writes` held in all 40 cells, runner judged, plain main plus these fixes, no opt-in arm). Seeds registered before any run as `boss_behaviour_5` (650-657) and `boss_behaviour_6` (660-667, 670-677, 680-687). Each seed is counted once.

**Capability, Paladin clvl 14, Andariel alone: 4 of 8 kills** (95 percent interval 16 to 84 percent). The A/A on the same seeds gave the identical 4 of 8, seed for seed, so there was no noise to measure here; it is one sample of 8, not 16 (same-seed pairs repeat exactly when no crowd is in the way).

"Alone" is the `clear_spare` setup (CHEATED, mechanics and capability only): a field start in the Catacombs Level 4 and the verb `debug kill spare andariel`, a ledgered SETUP write that kills every other monster of the level before the run; the row is tagged `monsters-cleared` and `position`. The hero then plays on main's default behaviour (the board's "Kill Andariel" step, boss run).

| seed | result | how |
|---|---|---|
| 650 | no kill, no death | the boss run was cancelled by the safety chicken after 55 s with 2 healing potions left; the hero went back to town, Andariel at 98 percent |
| 651 | death | died after one hit (Andariel 99 percent), no retreat |
| 652 | kill in 51 s | 1 hit taken, merc alive |
| 653 | death | 136 hits taken, 13 potions, merc died, 2 retreat trips, Andariel to 47 percent |
| 654 | kill in 71 s | 93 hits taken, 13 potions, merc died, hero down to 27 percent |
| 655 | kill in 75 s | 20 hits, merc died, hero down to 34 percent |
| 656 | kill in 64 s | 2 hits, merc alive |
| 657 | death | died after 2 hits (Andariel 98 percent), merc died |

So without the crowd the clvl 14 hero kills her in half the seeds, in about a minute when it works; the failures are an early burst death (651, 657), a chicken exit (650) and one long losing duel (653). The earlier single duel kill (round 1 doc) was not luck, and it is not reliable either.

**Level sweep with the normal arena pack (from town, `-gear auto`):**

| clvl | gear tier | kills of 8 | 95% interval (Clopper-Pearson) | deaths (cells) | retreat trips | hero life at the pull |
|---|---|---|---|---|---|---|
| 14 (round 2, A arm, for reference) | T10 | 0 | 0 to 37% | 2 | 22 | 73% |
| 16 | T10 | 1 | 0 to 53% | 1 | 21 | 78% |
| 18 | T18 | 7 | 47 to 100% | 0 | 7 | 86% |
| 20 | T18 | 8 | 63 to 100% | 0 | 3 | 86% |

Per seed, 16: kill on 660 only; 18: no kill on 672 only; 20: all eight. (V, `tools/probes/palexp_metrics.py` and the runner report on the fetched cells.)

- 20 is 8 of 8, so the lowest level that reaches 8 of 10 expectancy by the runner's interval is not shown by this data: the lower end of the 95 percent interval at 20 is 63 percent, and at 18 it is 47 percent. 8 of 8 is the best a sample of 8 can show; it supports "at least about 63 percent" and the 8-of-10 yardstick (80 percent) needs about 10 or more seeds without a miss, so I do not name a level as meeting it (I). On the observed counts the first level with 7 or more of 8 is 18, the first with all eight is 20.
- Confound, stated plainly: `-gear auto` moves from the T10 kit at clvl 16 to the T18 kit at 18 and 20, so the jump from 1 of 8 to 7 of 8 is level and gear together (U which part). Round 2's 0 of 32 at clvl 14 was all T10.
- Infrastructure note: the Mac disk filled during this run (the lab's per-job build copies); 22 cells failed to build and were rerun, none counted from a failed job. I removed my own finished job directories on the Mac.
