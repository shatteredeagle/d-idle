# palskills: Paladin skill rows, aura conditions, hammer stand spots (TASK-2420), 2026-12-05

Tags: V = checked in this card (offline test or run), S = a source (Kolbot read, docs/research/kolbot-skill-matrix-2026-12-05.md), U = unverified.

## What changed (V: unit tests in internal/combat, two classes each)

| Rule | Data | Ships | Where |
|---|---|---|---|
| Holy Bolt only against undead | `skillRows` `only: undead` on every Paladin profile | ON, inert (no band names Holy Bolt) | skillrows.go `filterRows`, fight.go (order filter) |
| Smite is cast without walking into position | `skillRows` `noWalk` | ON (hammerdin profiles only use Smite) | fight.go `meleeGo` |
| Blessed Hammer holds off exploding dolls (4 subtiles, every difficulty) | `skillRows` `keepFromExploders` | ON (Target.Explodes only for dolls and souls) | fight.go keep-range branch |
| Holy Shield only with a shield worn | `skillRows` `needsWorn: shield` | ON (unreadable gear never refuses) | fighter.go `buffPass`, `wornOK` |
| Buff recast margin per row | `skillRows` `marginSec` | no Paladin row (default = knob) | necro.go `buffLimitFor` |
| Redemption by life or mana under 50 percent and 3 corpses | AuraPref `restManaPct`, `minCorpses` | zealer build only (not selected by any plan table) | aura.go |
| Travel aura (Vigor) between fights | AuraPref `travel` | zealer build only | aura.go |
| Cleansing while poisoned and no target | AuraPref `whenPoisoned` | zealer build only | aura.go |
| Hammer stand spots in the fight | SpotRule `stand` | OFF on all four hammer profiles | hammerspot.go `standSpot`, fight.go |

The aura fields travel through `delivery.When` (HeroManaBelowPct, MinCorpses, Travel, WhenPoisoned) so a loadout slot or preset keeps them.

Why the aura rows are on the zealer only: the existing table goldens (`TestScaffoldRowsLeaveEveryExistingTableUnchanged`) pin every shipped table's rotation, and the default Paladin (gate profile) must not move before the arena pair below; adding a row to the hammerdin or default profile is one JSON line each.

Not done: Vengeance driver (needs a Proving Ground row first, capabilities row stays `none`); Doll avoidance is the existing `rules.go` Stygian Doll keep-range extended to Blessed Hammer on every difficulty, not Kolbot's dodge point; Bone Armor absorb (Necromancer, not a Paladin buff); best armor by level (class has no armor choice); Redemption/Vigor on the shipped hammerdin and default profiles (golden change, needs the arena first).

## Arena no-regression (cells registered before any run: data/seeds/heldout.d/palskills.json, key `palskills_noregression`)

Cells of 8 seeds: pal16_before 4200-4207, pal16_after 4208-4215, pal18_before 4216-4223, pal18_after 4224-4231, pal18_aa 4232-4239 (A/A of main). At clvl 16 and 18 the default Paladin does not know Holy Shield (clvl 24), Holy Bolt is in no band and no doll stands in Andariel's room, so the expected difference is zero; the check proves the loop changes (order filter, keep-range, no-walk, stand-spot call) did not disturb the fight.

Commands (before arm from a worktree at origin/main, after arm from agent/palskills; exit 75 = busy, retry):
`tools/labmac.sh run --host m4 --env ARENA_PARALLEL=2 bossarena -class Paladin -axis level -values 18 -gear auto -merc on -retreat on -from-town -budget 20 -seeds <8 seeds> -tag palskills-pal18-before`
(same with `-values 16`, `-tag ...-after`, and the A/A with the before tree on pal18_aa).

STATE (V): the M4 (4 of 4 slots), the M1 (2 of 1) and the Windows lab (3 of 3) all answered busy, exit 75, on every try over about 40 minutes; the worker host is outside its night window. No arena cell ran: no kills-of-8 number for either arm. Next owner: run the five cells above when a host is free.
