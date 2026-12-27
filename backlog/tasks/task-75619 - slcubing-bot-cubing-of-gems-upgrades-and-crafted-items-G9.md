---
id: TASK-75619
title: 'slcubing: bot cubing of gems, upgrades and crafted items (G9)'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-23T16:40:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies: []
priority: low
ordinal: 69340000
card: "slcubing"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/slcubing
lane: parked
lane_note: "owner-approved defer 2026-12-27 (ready-queue re-rank: player-facing work first)"
partial: true
partial_reason: "card only, nothing built yet"
result: "not started: card only"
verified: U
owns:
  - "internal/cubejobs/jobs.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Tier 3. Audit docs/research/sololeveling-alignment-audit-2026-12-23.md, section 2.2 G9.
Owner decision 2026-12-23 item 4: ALIGN. `Cubing.doCubing()` per visit (TownOverrides.js:125, recipes CubingOverrides.js:108-130) instead of player vault recipes only. Low before Nightmare.
Done when: recipe list plus test.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Bot cubing of the SoloLeveling recipe list, test
<!-- AC:END -->
