# barbpurse: Barbarian potions-first purse (2026-12-29)

> status: probe note, card barbpurse. Source: `docs/research/barb-fight-loop-fix-2026-12-29.md` (branch agent/barbloop). No live game. Tags: V verified, J judgement, U unverified.

## What shipped (V: unit tests in internal/town)
- Dark knob `town.potionsFirst` (default 0). `town.PotionsFirstGold` is active when `town.potionsFirst` OR `town.classSupply` is 1; trip thresholds stay behind `town.classSupply`. Both 0 = byte-identical to before (TestPotionsFirstKnobAlone, TestPotionsFirstGoldRows, TestPotionsFirstGoldScrolls).
- Data: `internal/town/supplypolicy.json` Barbarian `potionsFirstGold` 300 -> 700. The Sorceress has no row, tested unchanged.
- Dark row `data/darklaunch/town.potionsFirst.json`, owner hero-lane (not counted against the coordinator cap).
- Moves `config_hash` alone (release/gates.json repinned).

## Claims and their tags
- J: scroll spend drops 25 to 40 percent (about 20k to 30k gold per arm); not measured.
- U: the shop stocks only Minor Healing Potions at 30 gold (read from the shop reader's stock lines, not checked against the town's real stock).
- OPEN ITEM, unexamined: merc revive cost (26 percent of gold in arm 129361, 396 skipped revives).
- J: 700 is a first guess from the median purse at scroll time (about 610 to 655).

## A/B spec for lane-lab
Run AFTER lane-lab's `bot.potionBurstN=7` arm. Row `level.fresh-andariel-bar-b`, one change per night: `town.potionsFirst=1` alone, `bot.potionBurstN` left at 5. 10 seeds, Earned label (`writes after start: 0`). Compare trips, scroll spend, gold at trip, Andariel runs cancelled and kills against the 1-of-4-GREEN baseline (arms 129359 to 129362).
