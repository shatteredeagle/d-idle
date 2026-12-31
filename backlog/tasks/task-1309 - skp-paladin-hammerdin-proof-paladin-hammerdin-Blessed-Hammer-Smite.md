---
id: TASK-1309
title: 'skp-paladin-hammerdin: proof paladin hammerdin: Blessed Hammer, Smite, ...'
status: Deferred
assignee:
  - live-agent
created_date: '2026-11-29T18:50:00Z'
labels:
  - bot
  - drill
  - lane-hero
milestone: m-26
dependencies:
  - TASK-1292
  - TASK-1291
priority: medium
ordinal: 614000
card: "skp-paladin-hammerdin"
branch: agent/skillmatrix
lane: parked
lane_note: "owner-approved defer 2026-12-27 (ready-queue re-rank: player-facing work first)"
ship: on
evidence: "run: loadout.paladin-hammerdin-guide-cheated seed 11 (CHEATED, 1 seed): Blessed Hammer 827 and Smite 153 kills, Concentration 1 aura line; docs/probes/skill-proof-assassin-paladin-2026-12-01.md section 2"
verify: live
owns:
  - "tools/provingground/scenarios/loadout.json"
  - "data/capabilities/proven.json"
  - "docs/probes/"
exclusive:
  - "d2d-lab-binary"
contracts: []
updated_date: '2026-12-20 23:50'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: user direction 2026-11-29, every skill a build uses is proven in the lab or blocked. docs/skill-proof-matrix.md lists paladin/hammerdin skills with no proven.json row: Blessed Hammer [experimental], Smite [experimental], Holy Shield [experimental], Thorns [experimental], Charge [unsupported]. Our own build (no friend is known to play it). Route: one Proving Ground scenario row per skill group, like loadout.paladin-example-fresh (zero setup writes, EARNED hero); skills above the clvl a fresh hero reaches in a lab window start from a staged earned save with `pre.from_save` (merged, docs/process/proving-ground.md section 11) or a longer zero-write row. Settle first (matrix evidence column): Blessed Hammer (unprovable); Holy Shield (dead); Thorns (dead); Charge (unprovable). Driver none, not provable here (see skb-unsupported): Charge. No promotion rows here; the promote card writes them after GREEN in 2 of 3 runs. Lab window 23:00 to 07:00 EST, hidden slots.

Done when: every castable skill above is GREEN (2 of 3 zero-write seeds) or has a written reason it cannot be proven today, and the matrix is regenerated.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 scenario row(s) for the castable skills of paladin/hammerdin written and `d2scenario validate` passes
- [ ] #2 zero-write runs: writes after start 0 in every counted run, skill line present in 2 of 3 seeds
- [ ] #3 docs/skill-proof-matrix.md regenerated (python3 -I tools/skillmatrix/gen.py --write)
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Tests run and named in result: (the exact commands)
- [ ] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [ ] #3 Docs of the area updated (or: no doc change needed, say why)
- [ ] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
bclean-proposed1 2026-12-20: kept open: valid (Paladin is a worked class) but our own build, after the friends' default build TASK-1291 and TASK-1292 (its dependencies); lane later.
<!-- SECTION:NOTES:END -->
