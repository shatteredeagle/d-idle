# Barbarian Andariel from town: kit, builds and levels (card barbarianfull, 2026-12-05)

Author: Claude (agent barbarian, TASK-2410). Status: measured on 8 seeds per cell (void runs not counted); read the "Not done" list.

## Method (V)
`d2scenario bossarena plan -class Barbarian -axis level -values L -build TABLE -gear auto -merc on -retreat on -belt hp1,hp1,mp1,mp1 -from-town -budget 45 -seeds S` (one fresh game per seed, 8 seeds per cell), on the Mac lab (jobs through `tools/labmac.sh run`), runner-judged (`boss_killed`), `writes after start: 0` on every run (assertion `no_writes`, all green). Setup is CHEATED (level, the fixed Barbarian kit `data/gearTiers/barbarian.json` = SETUP-EQUIPPED, potions, Rogue merc): mechanics and direction only, not evidence of what a played Barbarian survives (docs/process/labels-and-claims.md). Seeds were registered before any run in `data/seeds/heldout.d/barbarian.json` (key `barbarian_andariel`); 4-digit seeds only (V: a 5-digit seed makes a 16-character hero name and every run is BLOCKED at the prep save; the first registration, 12000 to 12149, died that way with no outcome seen and was replaced).
Tree: the cells ran on the commits of this branch at launch time (the shout rows changed between cells: the clvl 18 default cell and the frenzy cell ran before the shout data was merged with the palskills skill rows; shouts are not bought before clvl 24 anyway, V: table row order, so the Andariel cells below clvl 24 cast Shout at most).

## Results (kills of n valid runs, Clopper-Pearson 95 percent)
| cell (table, clvl) | n | kills | 95% CI | deaths | notes |
|---|---|---|---|---|---|
| default barbarian_melee_normal30, 14 | 6 (2 void) | 0 | 0-46% | 3 | route deaths |
| default, 16 | 7 (1 void) | 0 | 0-41% | 0 | |
| default, 18 | 8 | 2 | 3-65% | 1 | median ttk 198 s; potions 40 per run |
| default, 20 | 8 | 0 | 0-37% | 0 | |
| default, 22 | 8 | 0 | 0-37% | 0 | |
| default, 24 (T24 kit) | 7 (1 void) | 1 | 0-58% | 1 | median ttk 131 s |
| barbarian_warcry_endgame90, 18 | 8 | 0 | 0-37% | 1 | Bash only below clvl 30 |
| barbarian_frenzy_guide, 18 | 8 | 1 | 0-53% | 1 | build comparison |
| default, 18, belt hp1,hp1,hp1,hp1 | 8 | 1 | 0-53% | 0 | belt arm: not better |

Reading (V for the counts, I for the reading): with the T10/T18 kit the Barbarian does not clear Andariel from town at clvl 14 to 22 (0 to 2 kills of 8 per cell; the clvl 18 cell at 2 of 8 is inside noise of 0 at 20 and 22, no A/A was run). The Paladin kit-solid cell at clvl 18 killed 10 of 10 (actgates.json tags). The runs end by the 45 virtual-minute budget ("other"), not by death: deaths are 0 to 1 per cell except clvl 14. V (bot logs of the clvl 14 to 22 cells): the hero leaves the game by the safety chicken 3 to 6 times per run, nearly always on Catacombs level 4 (area 37, 18 to 29 events per cell against 1 to 5 elsewhere), at 10 to 25 percent life, with 8 pack potions it never drinks (belt empty), and Andariel's own life stays at 78 to 100 percent in most runs. So the failure is surviving the lair crowd and the door packs with Minor Healing potions and a two-column belt, not the boss's damage.

## Build decision (default for Normal): NOT changed
The comparison at clvl 18 (default 2 of 8, frenzy guide 1 of 8, war cry table 0 of 8) does not separate the tables (intervals overlap completely). The default stays `barbarian_melee_normal30` (it is the larger table and buys the shouts) until a better lever is found; the War Cry table is an endgame table (Bash only below clvl 30, `docs/classes/barbarian.md`). Not measured: whirlwind (no table selects it).

## Gate row PROPOSAL (not written; the coordinator decides)
No Barbarian level from 14 to 24 has a kill rate to stand on (best cell 2 of 8 at 18, 1 of 7 at 24; 0 of 8 at 20 and 22, upper bound 37 percent). The melee archetype row (15/14 in actgates.json) is therefore not supported for the Barbarian by any measurement here (U for its pass rate, V for the fail at 14 to 22 in this kit). Proposed class row, provisional and U, as a placeholder that keeps the board from auto-starting her early: `"barbarian": {"level": 26, "levelMerc": 26, "potions": 6, "torso": true, "minResist": 0, "requiresRetreat": true, "provisional": true}`; 26 is not a measurement, it is above the highest level tested (24) and must be replaced by a cell that reaches 7 of 8. Do not copy it to another class.

## Not done
- A/A on one cell (never launched: the Mac lab was full and the Windows PC watchdog kills jobs while the owner uses the PC, rc 143, so no cell ran there); clvl 26; the hp2 belt arm (launch refused after start, rc 75); Taunt, Battle Cry, Howl, Find Item rows (card 2125 owns them); merc choice (the Rogue only); deaths through `d2why -attempts` (the deaths are 0 or 1 per cell except clvl 14).
- Levers not tried and suggested: a belt refill from the pack during the lair fight (card beltrefill), a better potion grade, a larger weapon tier (the tier weapons are normal quality Double Axe and Military Pick), Battle Orders from clvl 24.

# Follow-up 2026-12-05 (late): survival analysis and the stance lever
Author: Claude (agent barbarian, TASK-2410). Status: analysis V; the lever is data and measured as far as the labs allowed (see "Measurement").

### 1. What kills or chases the hero (V: d2why and bot logs of the clvl 22 cell, seeds 7240 to 7247, job 20261205-214259-192ae2-14a39f)
- Safety decisions over the 8 runs: 23 chicken, 54 crowd-retreat, 2 crowd-abandon, 3 town-portal. 19 of 23 chickens happen on Catacombs level 4 (area 37) at 16 to 28 percent life. Andariel stays at 100 percent life in 199 of her views.
- Every chicken line is preceded by `belt=hp=0`: the six Minor Healing potions in the two healing columns are drunk by the reflex guard inside about 17 s of a crowd fight (a Minor Healing Potion is 12 percent of a 377 life hero), while 8 to 11 more potions sit in the pack. A fight cannot drink the pack; the field belt refill (card beltrefill) only runs with no hostile near, which a crowd fight never has. `belt0` log lines per run: 0 to 16.
- `d2why -fights`: 234 fights, many 23 to 25 s fights with 0 kills and 0.2 to 0.4 attacks per second. Idle time by cause: 665 s `anim_lock` (hit recovery under the crowd), 123 s `preempted_by:reposition`, 53 s `preempted_by:upkeep`. `d2why -detect`: 8 pinned episodes (142 s without a swing) in one run, `combat melee: backing off` with `surrounded: true` at 57 to 62 percent life and 6 to 7 hostiles near, `combat pinned: evasive moves go nowhere`.
- Shout is cast again on every fight start (60 `combat buff` lines, `Shout: no_effect` 28 times in one run): the Barbarian buff states are not read (docs/process/barbarian-support.md B3), so the clock recasts it. Small cost (one animation each), not the cause.
- The merc is dead in 34 of the logged merc lines of one run (revive is a town chore).
Reading (I): the hero is not killed, it is worn down by a crowd of weak hits that lock its swing animation, it backs off while surrounded (no gain, free hits), runs through six weak potions, and leaves by chicken; each leave costs a walk back through four Catacombs levels inside a 45 minute budget.

### 2. What the proven community Barbarians do (S, ideas only: docs/research/kolbot-skill-matrix-2026-12-05.md, sololeveling-deep-read-2026-12-05.md)
Kolbot SoloPlay: shouts precast (Battle Command, Battle Orders, Shout; the default table cannot buy them before clvl 24), Double Swing or Frenzy as the attack, Whirlwind only in the final build (clvl 30 plus, an unsupported driver here), a pack buffer of 6 healing potions, potion at 75 percent life, chicken at 10, no melee retreat or dodge for the Barbarian at all (SoloLeveling reading section 2.4). The Barbarian does not back off from a crowd; it fights on with potions and a merc.

### 3. Candidates and what was done
| candidate | data home | state |
|---|---|---|
| Fight on in a surround (surround 6 below 50 percent life, the warcry profile's numbers; was 4 below 65) | `internal/combat/classdata/profiles.json` default `barbarian` melee block | TRIED, then REVERTED (commit fadb3c446, reverted in the next commit): 0 of 8 kills, no gain, see section 4 |
| Shouts before clvl 24 (Howl, Shout, Battle Orders rows earlier in the table) | `build-barbarian_melee_normal30` table | NOT done: the kit setup is cheated and the shout rows are bought by table order; moving them costs attack skill points at clvl 14 to 22 (U); needs its own cell |
| Whirlwind against crowds | profile `barbarian/whirlwind` exists | NOT done: no table selects it, the driver is unsupported (docs/process/barbarian-support.md B4), fidelity A6 unrun |
| In-fight potion refill and a better potion grade | town and resource code (not a Barbarian profile row) | NOT done: outside this card's owns; the log evidence above is the case for a card |
| Merc revive and choice | merc code | NOT done |

### 4. Measurement
Method as above (clvl 18, `barbarian_melee_normal30`, hp1,hp1,mp1,mp1 belt, Rogue merc, from town, 45 virtual minutes, runner-judged `boss_killed`, `writes after start: 0` on all 16 runs, M1 lab, registered seeds, never rerun).
| arm | seeds | kills of 8 | chickens (8 runs) |
|---|---|---|---|
| baseline (earlier cell, same code as the A/A) | 7220 to 7227 | 2 | n/a (log not fetched) |
| A/A control, same code | 7320 to 7327 (job 20261205-230531-27d770-768a68) | 0 | 15 |
| stance lever (surround 6 below 50 percent) | 7220 to 7227 (job 20261205-234707-30b867-01e2de) | 0 | 10 |
Reading: the A/A control already differs from the baseline by 2 kills of 8 (same code, different seeds), so a 0 of 8 arm cannot be told from either. The lever shows no kill gain; chickens 10 against 15 is inside the same noise (8 runs each, U). The profile change was therefore reverted: nothing here supports shipping a stance change that also changes every non-boss Barbarian fight. Not measured for lack of lab time (the labs were full for about two hours; the worker host not tried): the shout rows earlier in the table, the potion levers (in-fight belt refill, a stronger grade), merc revive, Whirlwind. The evidence in section 1 points at the potion supply first: the belt is empty at every chicken while the pack holds 8 to 11 potions. No actgates.json row was written.
