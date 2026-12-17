---
id: TASK-69124
title: 'tidyreplay: loot.rulesEngineLate tidy replay differential'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-12T01:03:00Z'
labels:
  - docs
  - probe
  - lane-lab
dependencies: []
priority: medium
ordinal: 68704000
card: "tidyreplay"
no_milestone: "probe for a dark-launch decision"
branch: agent/tidyreplay
lane: next
verified: U
controls: TODO
owns:
  - "docs/probes/rules-engine-tidy-replay-2026-12-11.md"
exclusive: []
contracts: []
result: "264,600 tidy decisions replayed (7 classes, pack/stash levels, marks, full item table), 0 mismatches vs tidy policy; offline on a lab Mac worker, not verified live; recommend enabling value 1 for the 2 h window, sell stays dark"
evidence: "merged to main, merge commit e354b1784 (board-close sweep 2026-12-17: status from the card and git, no new run)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Replay run and result documented
<!-- AC:END -->
