---
id: TASK-2243
title: 'packfull: loot left on the ground because the pack is full'
status: Done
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
verified: offline
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "docs/probes/packfull-2026-12-05.md"
exclusive: []
contracts: []
result: "Done (offline): docs/probes/packfull-2026-12-05.md lists the 8 left items from the Neo log (values not in the log, U, so AC 1 is not ticked) and the rule was implemented: need-driven pack-full trip town.makeRoomMin (983564222c, TestLeftBehindNeedDrivenTrip on Paladin and Sorceress). Closed by bclean-todo1 2026-12-20."
evidence: "docs/probes/packfull-2026-12-05.md; commit 983564222c"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: loot_left: 8 items on the Neo Paladin run (pack full) and 439 in the old soak; valuable items among them are not known. Done when: the left items are listed by value with the pack contents at the time, and a rule (swap the worst item, go to town sooner) is proposed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Items left listed with value
- [x] #2 Rule proposed
<!-- AC:END -->
