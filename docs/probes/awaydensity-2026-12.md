# awaydensity (TASK-2026), 2026-12-05

Tags: V = checked by a test run in this card, S = read in a doc, U = unverified live.

- Idea: Kolbot SoloPlay's deploy takes the least crowded open cell inside the dodge range (S, docs/research/priorart/kolbot-ecosystem-deep-read-2026-12-05.md section 6). Rule and numbers here are ours.
- Change (V, `internal/combat/position.go`): `awayPoint` keeps its candidates (ten angles, three radii) and its reachability filter (`valid`); the score now also subtracts `crowdDensity` times `awayDensityWeight` (0.75), the count of threats within `awayDensityRadius` (8 subtiles) of the cell. A cell is never returned unless `valid` accepts it, and none is returned when no cell improves the distance to the nearest threat.
- Fixtures (V, `position_test.go`): `TestAwayPointPrefersEmptierCell` (a scattered ring found by a search where the angle-only rule picks a cell with two threats nearby and the density rule picks an empty one; it fails with the weight at 0), `TestAwayPointWallBehindEightAdjacent` (eight adjacent monsters, wall behind: none when nothing is reachable, never an unreachable cell).
- Not done (U): the Neo log coordinates are not in the repo, so the replay of that exact pin is not run; the weight and radius are first guesses; no live effect measured. The no-regression arena result is in docs/probes/kolbotlane2-2026-12.md.
