---
id: TASK-75502
title: 'gsmana: mana pool and recovery in the derived score against the main attack''s mana per second'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T05:50:00Z'
labels:
  - bot
  - feature
  - lane-hero
milestone: m-14
dependencies:
  - TASK-75499
priority: medium
ordinal: 69279000
card: "gsmana"
branch: agent/board-1223a
partial: true
partial_reason: "card only, work not started; stays open after the board batch merges"
result: 'not started: card only'
lane: next
verified: U
owns:
  - "internal/gearscore/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
OWNER DECISION 2026-12-23 (popup): derived gear scores must MATCH SoloLeveling first (target ~90% agreement per shipped sololeveling_* build on a fixed item-pair corpus), and may diverge only where earned runs show ours does better. Why: replace mana 0.5, energy, mana recovery 2.2 and the mana_heavy flag by pool and regen against ManaPerSec of the main attack (internal/power/skilldamage.go:274): a term only while the attack cannot be sustained. Study section 3. Size S.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Mana terms derived from the main attack's mana per second; no mana_heavy flag read
- [ ] #2 Two builds of different classes tested (one mana-hungry, one not); agreement per sololeveling_* build reported
<!-- AC:END -->
