---
id: TASK-81
title: 'fid-transitions: probe: area transitions and arrival position'
status: Done
assignee:
  - live-agent
created_date: '2026-11-07T18:03:00Z'
updated_date: '2026-11-07T21:55:00Z'
labels:
  - d2d
  - probe
  - d2d-levels
  - d2d-movement
  - fidelity
  - parked
milestone: m-2
dependencies: []
priority: low
ordinal: 79000
card: "fid-transitions"
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "docs/probes/fid/fid-transitions.md"
exclusive: []
contracts: []
result: "obsolete: area transitions and arrival position are covered by docs/probes/fid/fid-warp-arrival.md (TASK-350, one proven d2d deviation in the arrival spot search, fix candidate on the private fork). Closed by backlog cleanup 2026-12-20 (bclean-deferred-dark). Earlier: paused by direction review D1/D4/D5, 2026-11-07 (docs/research/direction-review.md section 6)"
evidence: "docs/probes/fid/fid-warp-arrival.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Fidelity matrix rows: PR09. Method/kind: probe. Live game (host time): yes (host time about 30 min, input for walking through a warp). Size: S. Fix: bot shim R05 until a d2d fix; upstream PR only if arrival differs. Dependencies: TASK-55. Source: docs/research/fidelity-matrix.md; map docs/research/fidelity-cards.md.

Done when: Take the Blood Moor to Den cave mouth and Cold Plains border on both sides from a save; expected same...; Arrival lies inside or outside the trigger as on game.exe (shim R05 re-checked); tolerance from... (acceptance criteria below).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Take the Blood Moor to Den cave mouth and Cold Plains border on both sides from a save; expected same arrival subtile within 1 cell (obsolete: area transitions and arrival position are covered by docs/probes/fid/fid-warp-arrival.md (TASK-350, one proven d2d deviation in the arrival spot search, fix candidate on the private fork))
- [x] #2 Arrival lies inside or outside the trigger as on game.exe (shim R05 re-checked); tolerance from internal/fidprobe/rules.json (exact; life/mana/stamina relative 0.5 %), explained differences only via known.json (obsolete: area transitions and arrival position are covered by docs/probes/fid/fid-warp-arrival.md (TASK-350, one proven d2d deviation in the arrival spot search, fix candidate on the private fork))
<!-- AC:END -->
