---
id: TASK-2243
title: 'packfull: loot left on the ground because the pack is full'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-05T20:00:00Z'
updated_date: '2026-12-05T20:00:00Z'
labels:
  - bot
  - bug
  - lane-lab
dependencies: []
priority: low
ordinal: 802243
card: "packfull"
no_milestone: "from the trace detector findings (docs/probes/trace-detectors-2026-12-05.md); the coordinator picks the milestone"
branch: agent/packfull
lane: next
verified: U
owns:
  - "docs/probes/packfull-2026-12-05.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: loot_left: 8 items on the Neo Paladin run (pack full) and 439 in the old soak; valuable items among them are not known. Done when: the left items are listed by value with the pack contents at the time, and a rule (swap the worst item, go to town sooner) is proposed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Items left listed with value
- [ ] #2 Rule proposed
<!-- AC:END -->
