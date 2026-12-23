---
id: TASK-75498
title: 'gssrcfixbot: leveler fills life from vitality, energy and per-level life and mana; unlisted table errors instead of class default'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T05:48:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-14
dependencies: []
priority: medium
ordinal: 69275000
card: "gssrcfixbot"
branch: agent/board-1223a
partial: true
partial_reason: "card only, work not started; stays open after the board batch merges"
result: 'not started: card only'
lane: next
verified: U
owns:
  - "internal/leveler/gearscore.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
OWNER DECISION 2026-12-23 (popup): derived gear scores must MATCH SoloLeveling first (target ~90% agreement per shipped sololeveling_* build on a fixed item-pair corpus), and may diverge only where earned runs show ours does better. Why: study section 2: the adapter fills life and mana from stats 7 and 9 only (gearscore.go:174) while SoloLeveling's terms add vitality, energy and per-level life and mana (DynamicTiers.js:302-303); and a build table the weights do not list scores as the class default (gearscore.go:71-74, 84-86), a quiet fallback against the build-flexibility rule: it must return an error naming the table. Bot half of the split of study card 2 (hero half: gssrcfix). Size S.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Vitality, energy, per-level life and per-level mana reach the score, tested against two builds of different classes
- [ ] #2 An unlisted build table returns an error naming it and is not scored as a class default; test covers it
<!-- AC:END -->
