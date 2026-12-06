# Belt refill and belt-first potion counting (card beltrefill 2400), 2026-12-05

> status: PARTIAL. Code and offline tests are done; the three-arm death check is only partly run because the Mac and Windows labs were full of other agents' jobs (every start raced the capacity check). Tags: V = read from run files, U = judgment or unmeasured.

## Finding that shaped the change (V, code read)
The field refill already existed (`beltFillStep`, moves pack potions to free belt slots by shift-click when nothing is within the sweep radius, fixed 90 s back-off). Its gap: the shrunken calm radius applied only when the belt held NO healing, never for mana, and the interval was a constant. The road guard and the kit gate counted pack healing as stock (mana was belt plus pack in the guard).

## Change
- `resource.beltRefillSec` (60) and `resource.beltRefillRadius` (12): the back-off and the calm radius.
- The calm radius now also applies when belt healing is under `resource.kitMinHP` or belt mana under the kit minimum while the pack holds that kind (counts only, no class named).
- `packIsStock`: pack potions count for the road guard and the kit gate only when the belt cannot take them (`NeedsBeltFill` false) or the last fill moved nothing (no stuck road).
- Log line `belt refill: moved N potions from the pack, healing gap .., mana gap ..` per successful refill.

## Lab, row route.manakitfit-sorc, seeds 4000-4007 (registered first in data/seeds/heldout.d/beltrefill.json)
| arm | tree | host | runs | deaths | blocked lines | trips per run |
|---|---|---|---|---|---|---|
| A | origin/main (no buffer, no refill) | M1 | 4 of 8 (4000-4003; job cancelled) | 0 | 14, 23, 17, 10 | n/a |
| B | this branch, casters no buffer | M4 | 8 | 0 | 51, 57, 64, 65, 44, 32, 39, 56 | 21, 25, 24, 16, 24, 20, 11, 23 |
| C | this branch plus caster buffer restored | not run | 0 | n/a | n/a | n/a |

- Deaths: 0 of 8 in B; the earlier off arm had 8 of 24, so 8 runs cannot separate the arms (U). Blocked lines are higher in B: a line is logged per change of the verdict and the belt now flips between 0 and 1 mana potion with every refill and drink, so the count measures chatter, not time closed (U, not checked against minutes closed). Trips per run match the earlier packbuffer off arm (about 21 per run, V from those probes).
- Not run: arm C and seeds 4008-4015. Hosts differ between A and B (M1 and M4), so the comparison is weak.

## Decision
The Sorceress, Necromancer and Druid keep NO pack buffer (classtraits.json unchanged): the pass rule (C deaths not above A) could not be tested. To finish: run arm C from a tree with `git show 9fefdeabe^:internal/d2/classtraits.json` restored, and A and B on the same host for 4000-4015.
