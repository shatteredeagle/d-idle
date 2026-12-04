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

(filled with the measurement below)

## 4. Measurement

(filled below)
