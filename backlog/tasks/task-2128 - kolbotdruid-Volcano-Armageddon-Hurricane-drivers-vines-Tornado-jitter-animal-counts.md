---
id: TASK-2128
title: 'kolbotdruid: Volcano, Armageddon, Hurricane drivers, vines, Tornado jitter, animal counts'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-05T18:00:00Z'
labels:
  - bot
  - feature
  - lane-hero
  - parked
milestone: m-6
dependencies: []
priority: low
ordinal: 752000
card: "kolbotdruid"
branch: agent/kolbotdruid
lane: parked
ship: on
evidence: docs/research/kolbot-skill-matrix-2026-12-05.md
verified: U
owns:
  - "internal/combat/aim.go"
  - "internal/combat/aim_test.go"
exclusive: []
contracts: []
lane_note: "bclean-todo1 2026-12-20: parked. Kolbot skill-matrix card (2026-12-05) for skills of final builds (clvl 24 and up), outside the Normal Act 1 and Act 2 work; Act 3 to 5 are frozen (owner 2026-12-14). The class's Act 1 path is its readiness audit docs/probes/act1-ready-druid-2026-12-20.md. Unpark when a Druid elemental final build is played."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Druid rows from Attacks/Druid.js and SoloPlay DruidAttacks.js: Tornado aimed with a random 2 either side (154-162), Hurricane and Armageddon rebuffs (30-32, 38-40), one vine (Precast.js:572-574), raven count min(level, 5) (SkillData.js:956). druid/elemental already lists Volcano, Armageddon, Hurricane and the vine group. Done when the criteria are ticked.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Aim offset row for Tornado with jitter
- [ ] #2 Drivers for Volcano, Armageddon, Hurricane and the vine names confirmed through skb-unsupported
- [ ] #3 Animal counts changed from U to S or V after one census run
<!-- AC:END -->
