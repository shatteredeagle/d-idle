---
id: TASK-76100
title: 'portalguard2: portal cast refusal log once per episode, not per tick (TASK-75267 gate)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-28T20:15:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies: []
priority: medium
ordinal: 69489000
card: "portalguard2"
serves: "evidence"
no_milestone: "TASK-75267 gate metric, coordinator 2026-12-28"
branch: agent/portalguard
lane: next
ship: on
evidence: go test -count=1 -p 1 ./internal/combat (TestCastRefusedOncePerEpisode, two builds)
verified: U
result: "merged, not verified live: the portal cast refusal line is logged once per refusal episode (5 s quiet gap) with prevRepeats; the old per-tick count inflated refused per vh; no behaviour or knob change; finding in docs/probes/portal-guard-refusals-2026-12-28.md"
owns:
  - "internal/combat/fighter.go"
  - "internal/combat/refuselog_test.go"
  - "docs/probes/portal-guard-refusals-2026-12-28.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The refused-per-vh count read ticks, not decisions. Done when the line is per episode.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 refusal log line once per episode (5 s quiet gap), no behaviour change, no knob
- [x] #2 finding written to docs/probes/portal-guard-refusals-2026-12-28.md
<!-- AC:END -->
