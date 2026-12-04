# Boss behaviour: Andariel by player behaviour, Paladin clvl 14, 2026-12-04 (card bossbehaviour)

> status: current. Every run is CHEATED/IMPOSSIBLE-setup (level, gear tier, potions, gold, waypoints, quest words, merc are ledgered SETUP writes, `writes after start: 0`): direction and mechanics only, never evidence of what a played hero survives or of balance. Tags: V = read from a log, test or command of this card, S = another doc, U = not shown, I = my reading.

## 1. Question

Owner finding 2026-12-04 (after the clvl 14 clip, docs/research/andariel-fight-anatomy-2026-12-04.md): the bot is capable of killing Andariel at clvl 14; what is missing is how a real player behaves around the fight: a town portal before the boss, a retreat through it at low life with a heal in town and a return, and after a death a corpse run. Goal: show the kill at the LOW level by behaviour, not by more levels.

## 2. What was missing (V: logs of the clips cells and of the cells of this card)

1. The clip cells never ran the boss run (0 `boss run` lines): the hero stood in Catacombs 4 from the setup, met her in ordinary combat, and the board's Start tap was queued "waiting for the fight to end" (`internal/bot/questboard.go`, `safeToPause`) until the hero was dead or had won. None of the encounter-row behaviours can fire in ordinary combat. Fix: the arena row starts in town and the board's Start tap runs the boss run (`bossarena plan -from-town`).
2. The arena kit lost its potions: the gear tier's `debug clearinv` ran after the pack potions (V: setup ledger of a clip cell). Fix: with a gear tier the pack potions are given after the tier's clear (`internal/scenario/setup.go`, test `kitorder_test.go`, golden row of one Sorceress arena scenario changed). The worn set is read back from the game's `items` reply before the run start and compared with the tier table; any difference is BLOCKED (existing `readWornAgainst`, test of the naked read added), and the 7 tier slots are in the result (`worn_start`).
3. A gate skip the bot's own walking put on an area (the level planner's first refused walks) banned Catacombs 2, so the owner's Start on the Andariel chunk was parked as "too_weak" (V smoke of this card). Fix: while the owner's try is active a non-danger skip does not stop the chunk (`tryLiftsBan`, test `tryban_test.go`); death bans still hold.
4. Order of the staged steps: the door crowd was cleared BEFORE the staging portal was opened, and while it was cleared the fighter was not in staged mode, so the safety ladder's own escapes (crowd retreat, safety town portal, chicken) cancelled the boss run from outside ("boss run cancelled from outside: bot: safety chicken / town-portal / town trip due", V logs). The retreat line of the row only ran in the fight with her. Fix, data-driven (`encounters.json`, Andariel rows except the caster row): `stageFirst` opens the portal at the arrival point before the crowd, `pullMinPct` (80) takes one top-up trip through it when the walk down hurt, the outer clear runs in staged mode and in slices so the row's retreat line (45 percent, three trips) is read between slices.
5. Potion versus chicken: with the staging portal open the fighter now drinks a ready healing potion before it leaves the game at the row's chicken line (`SafetyInput.Staged`, `decideBase`; test `TestStagedDrinksBeforeChicken`, Normal and Hell). Outside a staged fight the old rule stands (a healing potion does not save a character that low).
6. After a death to her the corpse was written off ("killed by a boss", `death.go retrievalDecision`). Fix: the row carries `corpseRetrieve` (all three Andariel rows) and the recovery goes back for the body; the corpse run already prefers the still-open staging portal (`preferWaypointRun` returns false when the portal leads to the corpse area, `portalLandsBurned`). Test `bosscorpse_test.go`, Paladin and Sorceress. Not done: a kite-away rule when she stands on the corpse (U; the hero then fights her naked, which the data will show).
7. The chicken loop of the clip logs ("relaunch: combat abort without a chicken decision", about 15 lines) is the lab's relaunch request repeated while the hero is still alive; in the lab it does not end the game, so the hero keeps being hit. A real Save and Exit ends the game. I did not change it (the staged line now keeps the hero out of it as long as a potion is ready).

All new behaviour is behind one knob, `boss.behaviour` (default 1, ships on): 0 is the before arm (the old order, no top-up, no staged potion rule, no corpse run for a boss death). Which part is class-specific: nothing in Go; the rows are data (`internal/boss/encounters.json`: the caster row keeps the old order, only `corpseRetrieve`).

## 3. Controls (docs/process/variable-control.md)

The ten lines of docs/process/variable-control.md:
1. Claim: "from this CHEATED clvl 14 T10 Paladin state with a Rogue merc, boss.behaviour 1 kills Andariel on k of 8 seeds against j of 8 with it off"; label CHEATED/IMPOSSIBLE, direction only. Never a readiness gate and never a statement about a played hero.
2. Measured event: the boss run starts (a `boss run` line) from the board's Start tap and ends in a kill, a death, a cancel or the 20 virtual minute budget; a cell without a single `boss run` line is VOID (the old clip cells would have been).
3. Hero entry state: Paladin, clvl 14, default build table, fresh hero from town, gold 5000, Rogue merc level 14 (SETUP), quests and waypoints by SETUP words, full life and mana after the points and the gear; source: setup writes, ledgered.
4. Gear and supply: `Paladin/T10` (data/gearTiers/paladin.json, 7 worn slots read back from the game before the start, BLOCKED otherwise), belt 4 healing, pack 8 healing and 6 mana potions given after the tier's pack clear, 4 antidotes, 3 portal scrolls; nothing from drops or shops is needed for the first fight.
5. Seeds: 600 to 607 registered in `data/seeds/heldout.json` key `boss_behaviour` before any measured run; fresh, never used; one attempt per seed per arm; n = 8 independent seeds per arm.
6. Code and engine: one bot binary (the branch tip named below), one lab engine (the Mac lab native build, commit d7e6d7769 of the `rebase-20261130-d7e6d776` line, `~/maclab/engine/ENGINE.txt`); the arms differ only in knob `boss.behaviour` (0 or 1).
7. Clock and host: 20 virtual minutes per cell (`budget.virtual_min`), wall time only a VOID cap, lockstep accelerated lab slots on the Mac lab (the other lab host refused admission at high load all day), 2 cells at a time, nice 19.
8. Judge: the runner (`boss_killed` assert from the bot log's `combat kill ... Andariel` line, `no_writes` assert); the report line comes from `d2scenario bossarena report`; I only counted.
9. Can fail: the same row went RED on the arms that did not kill (before arm and the first smokes), and the old clip cells (potions wiped, ordinary combat) died; the assert reads the real kill line.
10. Decision rule (written before the runs, brief and `heldout.json`): kills reported per seed per arm; the pass is a kill; deaths and potions do not count against it (owner rule); a fix after this measurement makes the next run exploratory.

## 4. Measurement

**PARTIAL: 4 of the 16 registered cells finished when this was written (tip 39fd5540c; the Mac lab refused admission most of the time, load above 2 per core from other jobs, and the other lab host had no free admission-checked slot at high load). The queue is resumable (the HANDOFF file of the lab work dir); the table below is everything measured, none of it is a result about the claim.**

Command per cell (Mac lab, `tools/labmac.sh run bossarena -class Paladin -axis level -values 14 -gear T10 -merc on -retreat off -from-town -behaviour ARM -attempts 1 -seed SEED`, lab tree = this branch plus agent/maclab, merged only in the scratch tree): `writes after start: 0`, status from the runner.

| seed | arm | runner | kill | `boss run` lines | staging portals | retreat trips | deaths | corpse runs | potions drunk |
|---|---|---|---|---|---|---|---|---|---|
| 600 | off | RED | no | 9 | 0 | 0 | 0 | 0 | 35 |
| 601 | off | RED | no | 9 | 3 | 3 | 0 | 0 | 38 |
| 602 | off | RED | no | 6 | 2 | 2 | 0 | 0 | 36 |
| 601 | on | RED | no | 8 | 2 | 2 | 1 (Dark Shaman at the lair door) | 3 tries after a corpse decision `retrieve true` | 25 |

Kills of 8: off 0 of 3 run, on 0 of 1 run; seeds 603 to 607 and on-600, on-602 not run. n is far below the registered 8 per arm: no before/after statement is possible. The cells before the final tip (prelim runs, other code: not counted) showed the same picture.

What the runs do show (V, bot logs of these cells):
- The boss run now runs in every cell (6 to 9 `boss run` lines each; the clip cells had 0), so the encounter row is exercised: staging portal, retreat trips through it, top-up before the pull ("top-up before the pull at 63% life (row line 80%)"), staged outer clear.
- The fight is lost to the door crowd, not to her: the hero (175 life at clvl 14, T10) meets about 20 Dark Ones and Dark Shamans at the Catacombs 4 landing, the merc dies in it (`merc: died` in every cell), life goes 100 to 20 percent in 20 to 40 s, and she is reached with 40 to 60 percent life at best. In the 'off' arm the hero fights the crowd with no portal open and the safety ladder cancels the run ("boss run cancelled from outside: bot: safety chicken / town-portal / town trip due", "chose crowd-retreat first life=29%" with 5 potions in the belt).
- Deaths: one (on, seed 601). The corpse decision came out `retrieve true` (before: "route guard closed (4 healing potions < 6)" or "killed by a boss"), the corpse run started three times; the first try failed (`BackToField called outside town`), the result of the recovery is not read (U).
- Retreats fire late: "retreat 1/5 at 21 percent life ... stage goto: context canceled" (on, 601): the crowd takes 25 points of life between two slices of the outer clear (4 s) and the walk back to the portal is cancelled by the fighter's own chicken at 10 percent. A higher retreat line for the outer clear or a shorter slice is the next lever (U).
- Capability is there when the crowd is out of the picture: a field-start duel (Andariel alone, `debug kill spare`, the corrected kit, seed 600, merc on, ordinary combat, 0 boss run lines) killed her at clvl 14 in about 43 virtual seconds without a death (V, `mac-smoke1`, exploratory, one sample).

## 5. Reading and next steps (I)

1. The owner's reading holds for the duel: the low-level hero can kill her; the clip failure was the kit (no potions) plus ordinary combat. 
2. From town the real obstacle at clvl 14 is the antechamber crowd, which the arena's `clear_spare` hid in all earlier cells. Before any claim about the staged retreat, measure it against that crowd, with the 8 registered seeds (resume the queue).
3. Not done: kite-away for a corpse next to her; a retreat line tuned for the crowd; the before/after numbers.
4. The potion burst rule, the merc-down leave and the crowd retreat were turning staged fights into outside cancels; they are quiet while the staging portal is open (tests in `internal/combat`, `internal/bot`). A silently-off wiring (`Staged()` hidden by the adapter) was caught by `TestProductionTypesSatisfyTheRunnersOptionalInterfaces` and fixed.
