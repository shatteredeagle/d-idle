# Level banded farm schedule (card farmsched, TASK-2230; implements TASK-2041)

> status: research plus a dark implementation, 2026-12-05. No live run. Tags: V verified (how), S secondary, U unverified.

## 1. How the bot picks where to level today (V, read in this worktree)
- `internal/bot/plan.go` `Plan.Pick` walks the steps of the class: the active level plan v3 rows (`levelplan-normal.json`) when the class has an active one, else the rows of `progression-normal.json`.
- Only the Paladin has an active v3 plan. Its farm slices are the bands of the Act 1 fields, the Catacombs to clvl 24 and the Act 2 fields (Dry Hills, Far Oasis, Lost City, Claw Viper Temple, Ancient Tunnels) from clvl 16; Tal Rasha's tombs are held back there because the picker cannot see whether the Canyon is open.
- The default Sorceress (v3 row inactive) uses `progression-normal.json`: from clvl 10 to 18 its rows are Burial Grounds, Cave 2, Crypt, Tamoe, Black Marsh, Forgotten Tower, Catacombs 2 to 4, then Act 2 from clvl 18 to 26 (Lut Gholein, Sewers, Dry Hills, Far Oasis, Lost City, Arcane, Tal Rasha 24 to 26).
- Measured (V, `docs/research/act1-leveling-curve-2026-12-04.md` section 3.2, lab logs): the Sorceress spent 585 of 1,702 game minutes at clvl 15 to 20 in Burial Grounds, Stony Field, Dark Wood, Black Marsh and Cold Plains at 3 to 70 XP per minute; Catacombs 2 and 3 paid about 600. From clvl 14 to 21 she needed 2,459 game minutes against the Paladin's 517 to clvl 20.

## 2. The imported bands
- Koolo fork (MIT, ideas only; `priorart/other-bots-and-tools-2026-12-05.md` 3.2): per difficulty an ordered run list; a run carries `minLevel`, `maxLevel`, `lowGoldRun`. Normal: Tristram and Countess to clvl 9, Andariel to 11, Tal Rasha's tombs to 23, a gold errand at the Cairn Stone to 23 while gold is short, Lower Kurast chests while gold is short, Duriel from 24.
- Community (`priorart/community-knowledge-2026-12-05.md` A5, S): clvl 1 to 4 Den and Act 1 quests, 4 to 15 Tristram runs, 15 to 17 Andariel, 17 to 25 Act 2 quests and Tal Rasha runs. Quest rewards worth doing first: Den (1 skill point), Radament (1 skill point, Act 2), Lam Esen (+5 stat points, Act 3), Blood Raven (a free Rogue).

## 3. Differences, and who wins
| Topic | Imported | Ours (measured) | Verdict |
|---|---|---|---|
| Act 1 field for clvl 13 to 21 | Tristram and Countess to 9 to 11, then the quest chain | Catacombs 3 and 2: about 600 XP/min (V lab logs), table 1,188 to 1,325 at clvl 8 | ours; the schedule uses the Catacombs for clvl 13 to 21 |
| Tristram to clvl 15 (guides) | yes | Tristram 953 XP/min at clvl 5, below Tamoe 1,179 and the Catacombs 1,325 | ours; Tristram stays a quest stop (Cain), not a farm |
| Act 2 start | after Andariel, clvl 17 | table: Lost City 3,147, Far Oasis 2,412 at clvl 12 to 16 | agree on direction; caster entry 18 (gate 18 with the Fire Ball table), no caster run exists in Act 2 (U) |
| Tal Rasha's tombs | to clvl 23 | 2,400 to 3,266 XP/min at clvl 16 to 22 (V, table flat past 16, U beyond); monster levels 19 to 23 | we keep them to 30 behind `summoner_done`; Lost City (level 17) stops paying first |
| Gold errand | `lowGoldRun` | no measured gold rate | kept as a data flag only (U) |

The AREAMON table is flat after clvl 16 (`levelplan/xp.go`), so a rank past 16 is a model, not a measurement.

## 4. The table (`internal/plandata/farmband.json`) and the proposals
Shipped (Act 1, backed by our measured XP), caster family (sorceress, necromancer, druid), Normal, bands min to max clvl: Blood Moor 1 to 4; Cold Plains 5 to 8 (kit 4); Caves 6 to 9; Stony Field 8 to 12; Tamoe, Black Marsh, Dark Wood 9 to 13; Catacombs 3, 2, 1 13 to 21 (V); gold errand 5 to 13 (lowGold, U, not turned into steps). Martial family (paladin, barbarian, amazon, assassin) copies the shipped Paladin v3 rows, which win for any class with an active plan. Quest rewards (data only): Den 2 to 6, Blood Raven 8 to 14, Radament 18 to 30, Lam Esen 24 to 40.

Proposals NOT in the table (entry levels unverified, U; no caster has farmed Act 2): Dry Hills 18 to 24, Far Oasis 18 to 25 (V rate 2,412 XP/min), Lost City 20 to 26 (V rate 3,147), Tal Rasha's tombs 22 to 30 behind `summoner_done` (rate 2,400 to 3,266, V to clvl 22). The shipped Act 2 and later rows of `progression-normal.json` stay in force. Card to measure them: a follow-up needs a caster run through Act 2 (docs/research/act1-leveling-curve-2026-12-04.md section 4).

## 5. What is wired and what changed
- Loader, validator and `FarmBand.Pick(diff, class, clvl, have, lowGold)`: unknown class or difficulty is an error that names it. Tests: `go test -p 1 ./internal/plandata ./internal/bot` (Sorceress and Paladin).
- `Plan.ApplyFarmBand` (`internal/bot/plan_farmband.go`): a class without active v3 steps gets the bands for Act 1 plus its shipped rows of Act 2 and later (and Den of Evil); a class with v3 steps (the Paladin) is never changed (test). Called by `bot.New` when `leveler.farmSchedule` is 1 (default 1, an off switch with no dark-launch row).
- Behaviour change: the default Sorceress and the other classes without a plan no longer fall back to Burial Grounds, Crypt, Stony Field, Black Marsh, Dark Wood and Cold Plains at clvl 13 to 21; they use the Catacombs (about 600 against 3 to 70 XP/min, V lab logs).

## 6. Not run
The Proving Ground has no fresh-to-clvl leveling row (scenarios use banked or played hero profiles), so the off against on comparison (Sorceress to clvl 14 and 18, seeds 1900 to 1907 in `data/seeds/heldout.d/farmsched.json`, registered before any run) was not run. A/A noise is unknown. To run it: build the row, then `tools/labmac.sh run --host m4`, then m1, with `--env`/knob `leveler.farmSchedule` 0 and 1, zero writes after start, compare game minutes and deaths.
