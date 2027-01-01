# manatrip3: out-of-mana back-offs and the bought-0 share

> status: card TASK-76271. Offline read of the fabletrack arm, no live run.

Evidence: arm exp-fable-sorcb-2027-01-01, seed 129557 (28.4 vh; pin e7c2c537ca). Read by hand with the fable24 reader (V: counts below are from the log).

## Back-offs (1821 in 28.4 vh = 64/vh)
- Every line is the resource.AttackChoice Retreat verdict "out of mana, not safe to stand" (V: 1821 of 1821), meleeClass false, hasMelee true.
- 1575 of 1821 (86%) at PackDanger 2, a further 150 at danger 1 with more than MeleeMaxPack hostiles; Wait and the melee fallback both need PackDanger < 2 (attack.go), so a danger-2 pack with no mana always retreats (V, code read).
- Step 1 is 1386 of 1821: most back-offs are new episodes, not a long loop. Mana read 2 at the cast_failed before the line (V, sampled).
- 1038 of 1821 happen at clvl 17 to 18, where the hero is poor: 306 of 624 shop visits ended broke, gold at bought-0 trips mostly 0 to 60 (V). Gold went 70k to 705 town portal scrolls, 32k healing, 26k mana over the run (V, spent per visit). The belt holds the recovery floor of 2 mana potions, which a Fire Ball hero empties in a fight.
- Cause (S, no old-pin log on hand to diff): a poor caster sits at the recovery mana floor (2 potions), empties it, and the danger-2 retreat rule repeats at every pack. The rule is in internal/resource and internal/combat (hero paths outside this card): a follow-up card, see the report.

## bought-0 share (145 of 297 trips = 49%)
- 98 of the 145 (68%) were recovery visits whose mana floor (RecoveryManaFloor 2) was already met: the potion plan wanted 0 mana after the floor, but manaWanted was set before the floor shrink, so the visit logged "mana trip: bought 0" (V, belt plus pack >= 2 on the line). 44 were gold under 60 (real), 3 other.
- Fix (shop.go buyPotions): manaWanted is set after the recovery-floor and early-cap shrinks, still before the free-heal shrink (manatrip2 keeps counting that one). Expected share after the fix: 47 of 199 = 24% (computed from the same log, U until a lab re-read).
- Log-only: no purchase or trip decision changes.

## Tests
manatrip3_test.go (Sorceress and Necromancer, floor met vs empty). The Barbarian tests that pinned "no mana" were updated for barbmana2 (manaNeed 1 from clvl 6): a need-0 case is the Barbarian below clvl 6.
