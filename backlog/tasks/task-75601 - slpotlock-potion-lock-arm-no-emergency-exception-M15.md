---
id: TASK-75601
title: 'slpotlock: potion lock arm, no emergency exception (M15)'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-23T16:30:00Z'
labels:
  - ops
  - probe
  - lane-lab
dependencies: []
priority: medium
ordinal: 69322000
card: "slpotlock"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/slpotlock
lane: parked
lane_note: "owner-approved defer 2026-12-27 (ready-queue re-rank: player-facing work first)"
partial: true
partial_reason: "card only, nothing built yet"
result: "not started: card only"
verified: U
controls: TODO
owns:
  - "tools/provingground/scenarios/slpotlock.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Tier 2. Audit docs/research/sololeveling-alignment-audit-2026-12-23.md, section 2.4 S3, M15.
Align as an arm: `potionEmergencyPct` 0 so no second heal while one works (Tools/ToolsThread.js:210-232). The Druid burned a potion a second in a crowd at the 75 line (druidlev 2.5). Arm only, no default change.
Done when: paired arm registered, verdict recorded.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Paired arm registered
- [ ] #2 Verdict recorded
<!-- AC:END -->
