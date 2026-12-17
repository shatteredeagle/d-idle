# Upstream design direction for our PRs (psi29a/d2decomped)

> status: current, 2026-12-17 (card upstreamdir). Read of the public file `docs/design/modding.md` on upstream main (16 KB, GET only) and of the maintainer's comment on our PR #855. Tags: V read (file and section named), U not checked. Nothing posted.

## What the maintainer decided on #855
- #855 (lockstep and `--time-scale`, a virtual clock on devctl) is not merged as it stands: the plan answers its open question ("the scenario runner's clock, or a stopgap?") with the scenario runner. The branch also conflicts with main. The maintainer left it open for a few days before closing. Owner decision 2026-12-17: let it close, no reply; our lockstep clock stays in the fork. (V read, comment of 2026-12-05 on #855)

## Where the plan routes things (V read, `docs/design/modding.md`)
| Item | Plan says | Section |
|---|---|---|
| Game-visible time | every read comes from the World's tick; each `SDL_GetTicks` / `steady_clock::now` read in `apps/d2d` and `components` moves to the tick or is noted as presentation only; done when two runs of one scenario give the same event log and state hash at fixed ticks | 1.5 Determinism |
| devctl | development tool only, not an API; new verbs only for d2d's own tests; a CMake option leaves it out of release builds; goes away once replaced | Dev tooling, "devctl until then" |
| Scripted runs, setup operations (spawn, give, set a stat, go to a level, quest state), lab verbs, frame feed | headless scenario runner that owns its GameSession and tick: no socket, no wall clock; setup operations exist only there, never in play | Dev tooling, "Scenario runner"; #849 items 1, 5, 7 |
| JSON dumps, debug reads | read calls in the engine's API and the View | 2.3, 3.3 |
| Combat journal | world events | 1.4 |
| Overlay folder | data mod layer | 1.1, 2.4 |
| Ladder runewords | a data mod (`Runes.txt` `server`, #876) | #849 item 12 |
| Vault | their fork | #849 item 13 |

## Rules for our packs (I, drawn from the above)
1. A fidelity claim is a differential against game.exe; it never adds devctl verbs, wall-clock seams or lab setters. Tooling, lockstep, lab verbs, frame feeds and vault stay in the fork (the fork-*.md drafts are not upstream PR candidates).
2. A claim that needs a time source uses the World's tick; it never reads the wall clock.
3. Setup the proof needs (spawns, stats) belongs to the test or scenario harness, not to play code.
4. Anything touching 1.5 (determinism) waits for the maintainer's own work or a PR that does 1.5 as the plan describes; do not start it on a claim's behalf.
5. U: whether the scenario runner exists on main today; check before any pack that wants scenarios.
