# Paladin Andariel gate level: confirmation and level-versus-gear separation (2026-12-05)

> status: current (card palgate, TASK-1800). Arena evidence, CHEATED setup (position, level, gear, potions, merc, the life and mana of a played level-up are SETUP writes): direction and gate-level proposal only; it sets no data number. Follows section 7 of [paladin-damage-experiment-2026-12-04](paladin-damage-experiment-2026-12-04.md).

## 1. Result in plain words
- **Paladin clvl 18, T18 kit, crowd, from town: 7 kills of 10** (95 percent interval 35 to 93). It does NOT meet the 8-of-10 rule. Pooled with the 8 seeds of the earlier sweep (7 of 8, other seeds, same arena and behaviour) it is 14 of 18 (52 to 94 percent), so a true rate near 75 to 80 percent is likely but 8 of 10 is not shown.
- **Level or gear: level, if either (I).** At clvl 18 the T10 kit killed 6 of 8 (35 to 97) against 7 of 10 with T18: no visible tier effect. At the T10 kit, clvl 16 killed 3 of 8 (9 to 76; the earlier sweep had 1 of 8 on other seeds, so 4 of 16 pooled, 7 to 52) against 6 of 8 at clvl 18. Fisher one-sided p = 0.16 for 16 against 18 on this sample: a direction, not a proof.
- The T18 kit could not be tested at clvl 16: the runner refuses a tier above the hero's level (`CheckGearLevel`, a hero below the tier's clvl cannot wear it). No cell of that arm started a game. Arm (a) was amended before any run to clvl 16 with the T10 kit on the same seeds 1410-1417 (registered in `data/seeds/heldout.json`, `arm_a_amendment`).

## 2. Setup (same for all cells)
Card `palgate`. Mac lab (M4, at most 2 of my cells at once), `tools/labmac.sh run bossarena -class Paladin -axis level -values L -gear T -merc on -retreat on -from-town -attempts 1 -seed S`, one cell and one fresh game per seed, each seed counted once. Merc on, staging retreat on (the Paladin row), Normal, 20 virtual minutes, runner judged (V: `assert boss_killed`, `no_writes`). Live readback in every cell: `writes after start: 0`, `worn_start_ok` true (worn set read back and equal to the tier table), max life and mana of a played level-up written and read back (clvl 18: life 257, mana 40; clvl 16: life 229, mana 37). Worn set read back: T18 = gsc, kit, chn, fhl, mgl, mbt, mbl; T10 = scp, pa2, hla, skp, vgl, vbt, vbl (weapon, shield, armor, helm, gloves, boots, belt codes). Bot and d2d hashes are in each cell's runner record (same for all cells of the run). Seeds registered before any run: `paladin_gate_confirm` 1400-1409, `paladin_gate_sep` 1410-1417 and 1420-1427 (all fresh, none used before).

## 3. Table (kills of n, Clopper-Pearson 95 percent)
| arm | clvl | kit | seeds | kills | interval | deaths | retreat trips (sum) |
|---|---|---|---|---|---|---|---|
| confirmation | 18 | T18 | 1400-1409 | 7 of 10 | 35 to 93 | 1 | 7 |
| separation b | 18 | T10 | 1420-1427 | 6 of 8 | 35 to 97 | 0 | 22 |
| separation a (amended) | 16 | T10 | 1410-1417 | 3 of 8 | 9 to 76 | 1 | 18 |
| earlier sweep (reference, other seeds) | 18 | T18 | 670-677 | 7 of 8 | 47 to 100 | 0 | 7 |
| earlier sweep (reference) | 16 | T10 | 660-667 | 1 of 8 | 0 to 53 | 1 | 21 |

Seed 1413 (arm a) is a VOID run twice: the runner says "no boss decision" (the bot never started a boss run before the 20 virtual minutes ended; the d2d channel also dropped once in the first copy). The rerun on the same seed repeated it exactly (a same-seed replay is deterministic), so it adds no sample; it is counted as a non-kill here (3 of 8; 3 of 7 without it).

## 4. Per cell (kill, died, trips, hits taken, Andariel's lowest life percent from the runner, merc alive; V from the runner report and cell logs)
Raw rows kept in the run store of the Mac (7 days) and summarised by a local script; per seed:

```
confirm kills 7/10  CP95 35-93%  deaths 1 trips 7  no_writes True worn_ok True
  seed 1400 kill 1 died 0 trips 1 hits 2 lowlife 89 merc True ttk 203 end killed life 257 mana 40 clvl 18
  seed 1401 kill 0 died 1 trips 1 hits 6 lowlife 0 merc True ttk -1 end died life 257 mana 40 clvl 18
  seed 1402 kill 1 died 0 trips 0 hits 2 lowlife 95 merc True ttk 65 end killed life 257 mana 40 clvl 18
  seed 1403 kill 0 died 0 trips 0 hits 1 lowlife 82 merc True ttk -1 end other life 257 mana 40 clvl 18
  seed 1404 kill 0 died 0 trips 1 hits 1 lowlife 98 merc True ttk -1 end other life 257 mana 40 clvl 18
  seed 1405 kill 1 died 0 trips 0 hits 4 lowlife 93 merc True ttk 113 end killed life 257 mana 40 clvl 18
  seed 1406 kill 1 died 0 trips 1 hits 44 lowlife 49 merc True ttk 170 end killed life 257 mana 40 clvl 18
  seed 1407 kill 1 died 0 trips 1 hits 93 lowlife 51 merc True ttk 245 end killed life 257 mana 40 clvl 18
  seed 1408 kill 1 died 0 trips 2 hits 30 lowlife 31 merc False ttk 63 end killed life 257 mana 40 clvl 18
  seed 1409 kill 1 died 0 trips 0 hits 25 lowlife 61 merc True ttk 101 end killed life 257 mana 40 clvl 18
sepB kills 6/8  CP95 35-97%  deaths 0 trips 22  no_writes True worn_ok True
  seed 1420 kill 1 died 0 trips 1 hits 31 lowlife 48 merc True ttk 73 end killed life 257 mana 40 clvl 18
  seed 1421 kill 1 died 0 trips 2 hits 165 lowlife 35 merc True ttk 252 end killed life 257 mana 40 clvl 18
  seed 1422 kill 0 died 0 trips 5 hits 44 lowlife 54 merc False ttk -1 end other life 257 mana 40 clvl 18
  seed 1423 kill 0 died 0 trips 5 hits 65 lowlife 16 merc False ttk -1 end other life 257 mana 40 clvl 18
  seed 1424 kill 1 died 0 trips 4 hits 60 lowlife 34 merc True ttk 192 end killed life 257 mana 40 clvl 18
  seed 1425 kill 1 died 0 trips 1 hits 8 lowlife 72 merc True ttk -1 end killed life 257 mana 40 clvl 18
  seed 1426 kill 1 died 0 trips 2 hits 25 lowlife 34 merc False ttk 258 end killed life 257 mana 40 clvl 18
  seed 1427 kill 1 died 0 trips 2 hits 39 lowlife 30 merc True ttk 265 end killed life 257 mana 40 clvl 18
sepA2 kills 3/8  CP95 9-76%  deaths 1 trips 18  no_writes True worn_ok True
  seed 1410 kill 1 died 0 trips 3 hits 164 lowlife 21 merc True ttk 190 end killed life 229 mana 37 clvl 16
  seed 1411 kill 0 died 0 trips 2 hits 125 lowlife 17 merc False ttk -1 end other life 229 mana 37 clvl 16
  seed 1412 kill 0 died 0 trips 4 hits 30 lowlife 34 merc True ttk -1 end other life 229 mana 37 clvl 16
  seed 1413 kill 0 died 0 trips 0 hits 0 lowlife -1 merc False ttk -1 end timeout life 229 mana 37 clvl 16
  seed 1414 kill 0 died 0 trips 2 hits 22 lowlife 40 merc False ttk -1 end other life 229 mana 37 clvl 16
  seed 1415 kill 1 died 0 trips 2 hits 101 lowlife 27 merc True ttk 253 end killed life 229 mana 37 clvl 16
  seed 1416 kill 0 died 1 trips 2 hits 54 lowlife 0 merc False ttk -1 end died life 229 mana 37 clvl 16
  seed 1417 kill 1 died 0 trips 3 hits 81 lowlife 33 merc True ttk 201 end killed life 229 mana 37 clvl 16
```
(`lowlife` is Andariel's lowest seen life percent as the runner records it, a value of -1 or 0 means not seen or the hero died; `ttk` is virtual seconds, -1 when the runner has no value.)

How the 18/T18 failures happened (V from the bot logs):
- 1401: death. The hero pulled into the crowd (21 hostile monsters near, 6 hits taken, one retreat trip) and died; merc alive. Not a boss-damage death.
- 1403: no fight. The bot made no progress (`nav stuck` 17 times, eight boss-run tries cancelled "bot: no progress"), Andariel at 100 percent, 1 hit taken in 20 virtual minutes.
- 1404: no fight. Left the route, `nav stuck` 20 times, 1 hit taken.
So two of the three misses are navigation stalls before the fight, not the hero's damage or life; every cell that reached her and survived the crowd killed her (7 of 7, kills in 63 to 245 s the heaviest at 44 and 93 hits taken).

Arm b (18/T10) misses: 1422 and 1423 (merc died, 5 retreat trips each, 26 and 52 potions, safety decisions, 20 minutes ran out with her at 54 and 16 percent lowest). Arm a (16/T10) misses: 1411 and 1412 and 1414 (20 minutes ran out after 2 to 4 retreat trips, 22 to 125 hits taken, merc dead in two), 1416 (death after 54 hits, merc dead), 1413 void. The lower the level the more the fight is a long losing duel with trips and potions, not a single burst.

## 5. Recommended gate row (a proposal for the owner; actgates.json and encounters.json are not touched)
| class | boss | level | tier | merc | retreat | status |
|---|---|---|---|---|---|---|
| Paladin | Andariel (Normal) | 18 | T18 (the kit of the level; the tier did not matter in this arena) | on | on | NOT met: 7 of 10 (14 of 18 pooled); floor, not a certified gate |
| Paladin | Andariel (Normal) | 20 | T18 | on | on | proposed gate: 8 of 8 on the earlier sweep (63 to 100), needs the 10-seed confirmation (same recipe, fresh seeds) before it is called met |

Reading (I): level 18 is the floor for a reliable Paladin kill (clvl 16 is about 40 percent at best, clvl 14 about 0 to 50 percent), and 18 itself sits near 70 to 80 percent. Taking the gate to 20 is the cheaper route to 8 of 10 than a code fix; the alternative is to fix the navigation stall that cost 2 of the 10 at 18 and rerun on fresh seeds.

## 6. Verification and limits
- V: live on the Mac lab, 26 valid cells plus 8 refused (T18 at clvl 16, no game) and 1 void rerun; runner verdict per cell; `writes after start: 0` in every cell.
- The arena is CHEATED setup, so this is direction and a gate-level proposal for the arena hero, not evidence about play balance. 10 seeds cannot show 80 percent against 70 percent; the intervals say so.
- Each seed counted once. No gate data file was edited.
