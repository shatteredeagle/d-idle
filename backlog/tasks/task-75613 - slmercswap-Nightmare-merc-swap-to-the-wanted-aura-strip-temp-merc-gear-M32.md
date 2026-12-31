---
id: TASK-75613
title: 'slmercswap: Nightmare merc swap to the wanted aura, strip temp merc gear (M32)'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-23T16:36:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: low
ordinal: 69334000
card: "slmercswap"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/slmercswap
lane: parked
lane_note: "owner-approved defer 2026-12-27 (ready-queue re-rank: player-facing work first)"
partial: true
partial_reason: "card only, nothing built yet"
result: "not started: card only"
verified: U
owns:
  - "internal/plandata/act2plan.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Tier 3. Audit docs/research/sololeveling-alignment-audit-2026-12-23.md, section 2.3 T11, M32.
Align (Nightmare only): swap the Normal temporary Defiance merc for the wanted aura at `mercDiff` and strip the temp merc's gear (Mercenary.js:38-56; deep read card 1906). Related open card palmercprayer asks for the Prayer aura.
Done when: plan row plus test.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Nightmare merc swap row, test
<!-- AC:END -->
