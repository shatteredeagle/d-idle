# beltgrade: best healing grade in the belt (card beltgrade, 2026-12-06)

Author: Claude (agent beltgrade, TASK-2476). Follow-up of docs/probes/potgrade-2026-12-06.md. Setup is CHEATED (level, kit, 2 Light Healing given to the pack by `d2scenario bossarena plan -packhp2 2`, Rogue merc): mechanics only, never evidence of what a played hero survives.

## What was built
- `town.beltUpgradeMax` (8, 0 = off, ships ON): a town visit pulls out of the belt (a) potions of a kind that the best pack potions beat once the free room is used (the fill is already best-grade first) and (b) a weaker potion that sits BELOW a better one in the same column, then the existing fill puts the better grade in and the weak one back on top. Healing and mana, grades capped by the plan band, each potion pulled once (`Town.pulled`), a belt over its plan is left alone. `internal/town/beltrepair.go` (`beltUpgrade`, `upgradeBelt`), wired into `NeedsBeltFill` and `fillBelt`. Class-agnostic. Tests (Paladin and Sorceress, sim): `TestBeltTakesBestHealingGrade`, `TestBeltOrdersWeakerPotionAboveTheBetterOne`, `TestBeltGradeKnobOff`.
- `combat.BeltOf`: a column's tier is now the tier of its FRONT (lowest box) potion, which is the one the hotkey drinks (V: `belt put` logs in the lab). It was the best tier anywhere in the column, so "emergency takes the strongest" could choose a column whose front was Minor. `TestBeltColumnTierIsTheFrontPotion`.
- Reflex drink ordering (checked, no change needed): `drinkMode` takes the best column below `combat.drinkRejuvPct` (35) and the weakest above it; the reflex at 20-28 percent therefore already picks the best FRONT grade, and with the fix above the column choice is truthful.
- `d2scenario bossarena plan -packhp2 N` (SETUP flag, `pre.kit_extra` hp2).

## Findings (V from the M4 lab logs)
1. Layout in the arena: the belt is `hp1 hp1 mp1 mp1` in row 0, so a Light Healing placed by the fill lands ABOVE the Minor in the same column (`belt put id=22 box=4`, `box=8`). The hotkey drinks the bottom box: the Minor goes first. This is the real cause of "Light sits unused": order inside a column, not only the pack.
2. The d2d lab cannot take a potion out of the belt: the item verb refuses it (`place: not in a grid`, and `Move` means pack and stash, so the first build of this card failed on it), and the click path fails too (`belt box 3 did not lift Minor Mana Potion`, same in the old `belt layout` repair). So the swap and order pull are verified in the sim only (U on d2d and on game.exe). beltToPack now clicks only; the failure is logged once per potion (latch) and nothing loops.

## Measurement (V counts, runner-judged `boss_killed`, `writes after start: 0` on all 48 runs from results.json)
M4 lab, one host for every arm, registered seeds `data/seeds/heldout.d/beltgrade.json`. `d2scenario bossarena plan -class Barbarian -axis level -values 22 -build barbarian_melee_normal30 -gear auto -merc on -retreat on -belt hp1,hp1,mp1,mp1 -from-town -budget 45 -packhp2 2`; A arms add `-knob town.beltUpgradeMax=0`.
| arm | tree | seeds | kills of 8 | chicken decisions |
|---|---|---|---|---|
| A (knob 0) | this branch | 2470-2477 | 1 | 5 |
| B1 (first build, verb swap refused, no effect) | earlier commit | 2470-2477 | 0 | 12 |
| B2 (final) | this branch | 2470-2477 | 1 | 9 |
| A/A (knob 0) | this branch | 2478-2485 | 0 | 11 |
Paladin clvl 18 sanity (`-class Paladin -values 18 -gear auto`, same flags, seeds 2486-2493): B 0 of 8, A (knob 0) 1 of 8, 0 and 0 chicken decisions; both arms run out the 45 minute budget, so this cell is not the potgrade 8 of 8 cell and says only "no difference".

## Reading (I)
No effect can be claimed: A, B2 and A/A differ by 1 kill, inside the A/A spread, and B2 never swapped anything in the lab (finding 2), so B2 differs from A only by the front-tier column choice, which does not change a belt whose columns all start with Minor. The lever needs a way to lift a belt potion on d2d (a `belt take` verb or a working click) to be live; until then the reorder is correct and tested in the sim and inert in the lab.

## Not done
A d2d belt-take verb (fork work); live check on game.exe; a pickup-side rule (put a Light Healing into a LOWER free box, or into a fresh column, when the column front is weaker) which needs `belt put` to accept an occupied or chosen box (U).
