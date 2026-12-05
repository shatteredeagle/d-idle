# Nested fight inside a crowd retreat (cards nestfight 1891, pinfirst 1892, stallwatch 1893)

> status: current. Fix and measurement for the Neo incident of 2026-12-05 (docs/probes/neo-incident-2026-12-05.md, on the neoincident branch). Tags: V verified (how), S source-read, U unverified.

## Cause (V from the Neo log, S from the code)
A crowd retreat (`crowdAct` -> `retreatStep` -> `evade` -> `move` -> nav walk) wedged against eight monsters; after 2 s the nav stuck check called the Yield hook (`PackYield` -> `Fighter.Clear`), whose fight picked the crowd retreat again on its first tick. Six deep, 2 s each, no attack for 12 s; each fight is logged only when it returns; the pin counter moved only when `move` returned.

## Fix (S, offline tests V)
| Part | What | Where |
|---|---|---|
| No yield inside the retreat walk | `input.WithNoYield(ctx)` marks the walk; nav skips the Yield hook, the stuck-fight rung and pursuit for it and ends it with `ErrStuck` at the first stuck check (2 s) | `internal/input/noyield.go`, `internal/nav/walk.go`, `pursuit.go` |
| Depth guard | `Clear` and `Kill` return at once (empty result / `ErrTargetGaveUp`, logged `combat: nested fight refused` with depth) while a retreat step walks or when two fights already run; one nested fight stays allowed because the ordinary approach walk of a fight yields into it (arena rows: 1 to 4 per run; a strict limit of 1 refused them and moved kills per seed by -15 to +14 percent), and every nested fight and every fight started during a retreat walk never picks the crowd retreat (`noRetreat`); every fight logs `combat fight start depth=N` | `internal/combat/nest.go`, `fight.go` |
| Pin at once | the retreat step is `evadeBounded`: game-clock deadline `combat.crowdStepSec` (3 s), a step that leaves the hero within 2 subtiles pins on the first no-op (was 2) and sets the failure memory; the abort-fight flee uses the same bounded step and respects the pin | `fight.go` (`evadeN`), `resource.go` |
| Drink first | after a failed retreat no second retreat is offered for `combat.crowdFailSec` (5 s): the existing drink-first lines run, else the hero fights in place | `crowd.go` (`canRetreat`) |
| Stall watch | wall-clock goroutine: `sched: late tick` when a 250 ms tick is over 500 ms late, `invariant: a nested fight was refused` once per episode | `internal/bot/stallwatch.go` |

Knobs (ship ON, defect fix): `combat.crowdStepSec` (3) and `combat.crowdFailSec` (5). The boss-staging potion-first logic (`in.Staged`) is untouched. Class-specific: nothing; the rules read the same data for every build.

## Offline reproduction (V)
`go test -p 1 ./internal/combat -run TestRetreatWalkDoesNotNestAFight -v`: a mover that behaves like nav against a wall (hero never moves, stuck timer 2 s, Yield into `Clear` up to 4 per walk, the 15 s safety context as a sim-clock limit), eight hostiles, hero at 41 percent, no potion, no portal.
- Old code (commit cce0f2922 parent logic): Paladin and Sorceress both `max nested walks 8, yields 7, attacks 0` in 12 s of sim time.
- New code: `max nested walks 1, yields 0, first attack after 2.06s, attacks 9` for both.
Also tested: third-level and in-retreat Clear/Kill refused, one failed retreat pins at once with a deadline of at most `crowdStepSec` and no yield, no second retreat in the window (potion ready: drink; potion cooling: fight), nav bounded walk never yields (`internal/nav/noyield_test.go`), scheduling lines (`internal/bot/stallwatch_test.go`).

## Lab arena rows (Mac lab, one slot, seeds 1600-1603 registered first as `nestfight` in data/seeds/heldout.json)
Rows `nest.crowd.paladin` and `nest.crowd.sorceress` (`nest-fight-2026-12-05.rows.json` here; run with `tools/labmac.sh run --sc DIR run -id ID -class C -parallel 1`): clvl 10, T10 kit, 16 Fallen spawned beside the hero in Blood Moor, no potion, no scroll, `life_pct` 35 requested. Arms: origin/main (5f765e727) and the card tip, same lab d2d. CHEATED/IMPOSSIBLE setup: mechanics only, no balance claim. Writes after start 0 (runner assert).

Results (V, runner output and bot logs of the four seeds per cell, `writes after start: 0` in all 16 runs, all GREEN):

| Class | Arm | Kills in 8 virtual min per seed 1600-1603 | Deaths | Crowd retreats | First attack (s) | First fight (s, attacks) |
|---|---|---|---|---|---|---|
| Paladin | main | 95, 113, 74, 107 | 0 | 0 | 0 | 22/24, 29/26, 27/24, 57/58 |
| Paladin | tip | 95, 113, 74, 107 | 0 | 0 | 0 | same |
| Sorceress | main | 68, 84, 77, 83 | 0 | 0 | 0 | 50/49, 18/18, 17/21, 19/23 |
| Sorceress | tip | 68, 84, 77, 83 | 0 | 0 | 0 | same |

Finding: no difference, and the rows did not exercise the defect. The requested 35 percent life was not applied (the bot read 73 to 75 percent at the start, as in the engage.pack rows), the hero is strong in lockstep and kills the pack within the first poll, so the crowd rule never chose a retreat (0 `stepping away` lines in either arm). The rows therefore show no regression in ordinary pack fights; the defect itself is shown only by the offline repro above. U: a lab row that really pins a hurt hero (the setup would need a working life setter and a wall) is not built; the Neo case needs a live Paladin in a pinned crowd.
An earlier tip build refused every nested Clear (strict depth 1): the Paladin arena runs then logged 4 to 8 refusals per seed (ordinary approach walks that yield into a fight) and kills moved 113 -> 96 and 74 -> 84 on two seeds. That is why one nested fight stays allowed (above); with it the Paladin arm matched main exactly.
