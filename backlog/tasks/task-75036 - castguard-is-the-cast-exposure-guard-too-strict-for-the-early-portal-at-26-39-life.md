---
id: TASK-75036
title: 'castguard: is the cast-exposure guard too strict for the early portal at 26-39% life'
status: Queued
assignee:
  - credit-runner
created_date: '2026-12-18T08:50:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-21
dependencies: []
priority: high
ordinal: 69007000
card: "castguard"
branch: agent/castguard
lane: next
verified: U
owns:
  - "internal/combat/safety.go"
  - "internal/combat/safety_test.go"
exclusive: []
contracts: []
updated_date: '2026-12-18 09:00'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From portalgate (TASK-75034) live: Paladin 6165 on pin 0ecc4857b: 'combat early portal skipped' 20 times, gate=cast-blocked 18, no-portal-scroll 1, not-in-fight 1; action none 17, crowd-retreat 2, chicken 1. So the early portal (combat.portalEarlyPct 40) is blocked almost always by the exposure guard (CastGuard) when adjacent monsters stand next to the hero, by design of the fixportalmelee/portalguard cards (a portal cast can be interrupted by a hit). Question: at life below 40% is a blocked cast with action 'none' (no potion either) the right outcome? Analyse the 18+ cases and the Sorceress deaths (docs/probes/sorceress-deaths-2026-12-18.md; GK logs): what did the hero do instead, did it die within N s; options: drink/retreat first when the portal is cast-blocked, a lower guard threshold below the early line, or a profile field per build. Data in a profile/table field with today's value as default, test for Sorceress and Paladin. Start as a read-only analysis in the card doc docs/probes/castguard-2026-12-18.md before changing behaviour.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 analysis of cast-blocked cases with counts
- [ ] #2 proposal or change as a profile field, two-build test
<!-- AC:END -->
