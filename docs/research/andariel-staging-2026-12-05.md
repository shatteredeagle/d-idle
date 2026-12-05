# Andariel staging: what exists, what the sources add, what is implemented (card andystage, 2026-12-05)

> status: current. Owner priority 2026-12-05: implement what the research found, ship ON, then a no-regression check. Tags: V = read in this tree, S = another doc or a source, U = not measured, I = my reasoning. Sources are ideas only (Kolbot SoloPlay is GPL-3; nothing is copied).

## 1. What exists already (V)

- `internal/boss/act1.go` `andariel()`: stand points west and east (Kolbot's dance), `Kite{Range 10, Every 1.5 s, Away 12}`, `PreAntidoteBelow 75`, poison hazards, `OuterClear` at the lair door.
- `internal/boss/encounters.json` Andariel rows (unscoped, Paladin on by default, Sorceress, Necromancer): `stage.at arrival` (the stairs room, read at run time: `r.st.Arrival`), `portalBeforePull`, `stageAt "arrival"`, `holdRings [14,24,34]`, `pullMinPct 80` top-up trip, `retreat portal`, crowd line. Knobs `boss.behaviour` and `boss.holdRings` are ON (default 1). So the owner's "stage at the stairs room, safety portal there" decision is built, and the community advice (portal before the middle room, clear it from the door side, A9 to A12 of `docs/research/priorart/community-knowledge-2026-12-05.md`) is what the ring clear already does.
- `internal/combat/mercfield.go` `mercPotion`: gives the merc a healing potion through the belt verb below `merc.potionLifePct` (default 50) in a non-trivial fight.
- `internal/combat/nest.go`, `crowd.go`: crowd and nest handling (card nestfight, merged). No class has a "scare before the portal" step.
- `internal/combat/position.go` `awayPoint`: ten angles, picks the point farthest from the nearest threat; it ignores how many monsters stand near the candidate.

## 2. What the sources add (gaps)

| Card | Source idea | Our state | Decision |
|---|---|---|---|
| 2029 stagehold | Rush script stands at a stage tile (22582,9612), holds a clear (radius 40) for 3 s, then pulls (S kolbot deep read section 9) | rings clear and a heal, then straight to `locate`; no short hold at the stage point before the pull | IMPLEMENT: data `pullHoldMs` and `pullHoldRadius` on the row, knob `boss.pullHold` (default 1). The tile itself is not copied: ours is read where the hero arrived (a fixed world tile cannot hold, the layout of Catacombs 4 is random per game, V the Countess note in act1.go for the same reason); the run logs the arrival tile so the distance to 22582,9612 can be read from the first runs (section 5). |
| 2027 mercdrink | SoloPlay gives the merc a potion below 75 percent (S) | knob 50; the merc died in 3 of 8 anatomy cells (S anatomy doc) | IMPLEMENT: default 75 (knob range is 10 to 80, so no range change). Knob stays tunable. |
| 2026 awaydensity | pick the least crowded open cell inside the dodge range (S) | farthest-from-nearest only | IMPLEMENT: a density penalty per candidate (monsters within 6 of it), same valid() check, so an unreachable cell is never returned (it falls through exactly as before). |
| 2030 escapecc | Howl or Terror before the town portal unless a boss is nearest (S) | none | NOT implemented: it needs Barbarian and Necromancer profile rows; neither class is in this card's gate cell and the Necromancer table is separate (owner). Left To Do with this note. |
| community: Iron Maiden plus Clay Golem | Necromancer | separate table | NOT implemented (owner). |
| community: blood-pool kite, door shut | terrain | walker cannot close doors (U) | not implemented. |

## 3. Implementation notes

- No class or boss literal in Go: the hold reads the row (`Encounter.PullHoldMs`, `PullHoldRadius`), rows are scoped by class as the existing ones. Unknown boss or class still errors in `pickEncounter`/`Validate` (new fields validated: non-negative, radius required with a hold).
- The hold runs after the staging portal is open and the crowd is cleared, before `locate`: `ClearAround(stage point, radius, hold)` so anything that walked up during the pull-up is killed at the portal, with the retreat line read before it.
- Necromancer row is untouched (separate table).

## 4. Tests (offline, fail first)

`internal/boss`: hold runs for Paladin and Sorceress rows and is absent with the knob off, with the portal not open, and for a row with no hold; validation rejects a negative hold. `internal/combat`: `awayPoint` prefers the sparse side and still returns not-found when no candidate is valid (Neo shape: wall behind, eight adjacent monsters). `internal/env`: the merc knob default is 75.

## 5. No-regression check

See `docs/probes/andystage-2026-12-05.md` (arms, seeds, A/A, kills of 8 with intervals, how each death happened).

Note 2026-12-05 (merge): the awayPoint density rule was also added by agent kolbotlane2 and is merged; this branch keeps main's version and drops its own.
