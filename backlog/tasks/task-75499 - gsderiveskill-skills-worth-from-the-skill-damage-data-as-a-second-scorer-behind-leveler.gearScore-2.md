---
id: TASK-75499
title: 'gsderiveskill: +skills worth from the skill damage data, as a second scorer behind leveler.gearScore 2'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T05:48:00Z'
labels:
  - bot
  - feature
  - lane-hero
milestone: m-14
dependencies:
  - TASK-75496
priority: medium
ordinal: 69276000
card: "gsderiveskill"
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
OWNER DECISION 2026-12-23 (popup): derived gear scores must MATCH SoloLeveling first (target ~90% agreement per shipped sololeveling_* build on a fixed item-pair corpus), and may diverge only where earned runs show ours does better. Why: replace the constants 200, 175, 125, 75 and the hand skill lists by re-running the offence estimate with the main attack's level and each synergy's points raised by what the item grants to that skill (study section 3 table, row 1). A new build needs only its catalog row and table; a class or skill the data lacks is an error naming it. Second scorer behind leveler.gearScore 2 (knob default 0, [dark-launch] row if added). Tests against two builds of different classes. Import direction: see card gsmargin question. Size M.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Derived +skills scorer exists behind leveler.gearScore 2; gearScore 1 behaviour unchanged
- [ ] #2 Agreement rate against the gscorpus SoloLeveling arm is reported per sololeveling_* build, with the disagreement list
<!-- AC:END -->
