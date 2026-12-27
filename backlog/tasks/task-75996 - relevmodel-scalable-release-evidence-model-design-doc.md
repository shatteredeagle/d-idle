---
id: TASK-75996
title: 'relevmodel: scalable release-evidence model (design doc)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-27T20:30:00Z'
labels:
  - docs
  - research
  - lane-lab
dependencies: []
priority: high
ordinal: 69438000
card: "relevmodel"
no_milestone: "owner-approved design doc, one-off"
branch: agent/relevmodel
lane: next
verified: U
evidence: 'wall_sec from results.json of exp-g1-sorc-2026-12-27, table of g1-paladin-current-tip probe'
result: 'design doc docs/process/release-evidence-model-2026-12-27.md written (tiers T0-T4, lab cost V/U, carry risk, recommendation); docs only, not verified live'
owns:
  - "docs/process/release-evidence-model-2026-12-27.md"
exclusive: []
contracts: []
updated_date: '2026-12-27 21:21'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
OWNER GO via coordinator 2026-12-27 (popup). Design doc only, no gate or script changes. Owner framing: evidence that cleared once is assumed to clear again; suspicion marks it STALE and queues a low-priority re-run (G1 STALE state is lane-ops card; Paladin is STALE today). Reason: per-class whole-game testing per release will not scale. Sources for a worker: g1-paladin-current-tip probe (Andariel arm 10-17 wall min), exp-g1-* and exp-mn9* run dirs and g1-notes.md for measured arm minutes, docs/process/lab-lane.md, release/gates.json, slotkeeper max 4 arms. Lab lead supplies measured numbers on request; per the lane file the lab lead does not write the doc, a worker does.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Doc covers: measured lab cost per tier with V/U tags (wall minutes per earned arm, full Act 1/2/3 arm per class or U, slotkeeper max 4 arms, hours per release for G1 as is = 7 classes x 8/10)
- [x] #2 Doc proposes tiers (cheap per-release gate per class, rolling nightly deeper checkpoints, rolling soak, canary smoke on release commit, staleness budget) and maps each to the gates G1-G8 / release/gates.json it replaces or feeds
- [x] #3 Doc states the impact-note regression-carry risk and what limits it, a recommendation with numbers and what NOT to drop
<!-- AC:END -->
