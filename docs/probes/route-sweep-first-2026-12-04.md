# Route sweeps: first run (2026-12-04), built, queued, not yet measured

> status: current. Tags: V = seen this run, S = derived/offline, U = not shown. Card sweepnight (TASK-1632). Process: [route-sweeps](../process/route-sweeps.md); matrix: [route-coverage-2026-12-04](../research/route-coverage-2026-12-04.md).

## 1. Result in one paragraph
The sweep tooling is built and tested offline (V: `go test -p 1 ./internal/sweep ./cmd/d2scenario` green, including a fake-runner test of resume, goal stop, trend and ingest). The first live sweep (Act 1, Paladin, regression seeds 700-719, 8 segments x 20 seeds, 2 at once, `tools/sweeps/nightly.sh -act 1 -n 20 -window 0 -date 2026-12-04 -parallel 2`) was STARTED but had NOT got a lab slot after about 90 minutes: slots 0-3 were held by other agents and slots 4-6 need the admission check, which refused all that time (load1 per core 2.4 to 4, the rule is 2.0 or less). The Mac M4 refused too (`labmac status`: NO, load1 28.9 on 10 cores). So: 0 runs measured, no failure catalogue yet (U). The sweep stays queued under the process registry (agent `sweepnight`, ttl 12 h) and resumes by itself when a slot opens; results land in the lab output root (`~/d2d-lab/sweepnight/out/2026-12-04/report.md`, `trend.jsonl`).

## 2. What exists (V, offline)
- Coverage matrix (quest and area, evidence V/S/U): Act 1: 7 quests (5 V, 1 S, 1 U), 39 areas (33 V by an `Entered` line in 536 lab bot logs, 6 U); Act 2: 7 quests (0 V, 5 S, 2 U), 35 areas (11 V, 24 U). Cross-checked against the quest board, questspec, campaign, Act 2 plan, areas and waypoint tables.
- 18 segments (8 Act 1, 10 Act 2); 2 `unsupported` with a reason (a2.assemble: items cannot be given with a gear tier; a2.duriel: no hover-scan verb for the Staff altar).
- Known expected findings before any run (S, from earlier probes): Smith hand-in imbue failure, Cathedral to Inner Cloister `no exit 32 from 33`, Jail 3 cut-off door, Andariel kit-gate park, Act 2 never walked from town (field start in Lut Gholein only), Arcane Sanctuary chain pending.

## 3. Next
Let the queued sweep run; then `d2scenario sweep report`, copy `trend.jsonl` to `data/sweeps/trend.jsonl`, turn each failure class into a card. Act 2: `-act 2` (the segments are CHEATED-position field starts).
