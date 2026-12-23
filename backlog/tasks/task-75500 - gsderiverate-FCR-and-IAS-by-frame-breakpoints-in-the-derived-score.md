---
id: TASK-75500
title: 'gsderiverate: FCR and IAS by frame breakpoints in the derived score'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T05:49:00Z'
labels:
  - bot
  - feature
  - lane-hero
milestone: m-14
dependencies:
  - TASK-75499
priority: medium
ordinal: 69277000
card: "gsderiverate"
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
OWNER DECISION 2026-12-23 (popup): derived gear scores must MATCH SoloLeveling first (target ~90% agreement per shipped sololeveling_* build on a fixed item-pair corpus), and may diverge only where earned runs show ours does better. Why: replace the constants FCR 5, IAS 0.5 and 4 and the Assassin override by CastTicks and AttackTicks before and after (worth zero between breakpoints, a step at one), study section 3. Size S.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 FCR and IAS worth comes from the frame data of the main attack, no per-class constant; two builds of different classes tested
- [ ] #2 Agreement against the gscorpus corpus reported per build; each disagreement filed as ours right, SoloLeveling right or unknown
<!-- AC:END -->
