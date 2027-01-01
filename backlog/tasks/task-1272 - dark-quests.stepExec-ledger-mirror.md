---
id: TASK-1272
title: 'dark-quests.stepExec: dark-launch knob quests.stepExec (ledger mirror)'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-11-29T17:32:46Z'
labels:
  - bot
  - feature
  - lane-ops
  - dark
milestone: m-13
dependencies: []
priority: medium
card: "dark-quests.stepExec"
mirror: darklaunch
knob:
  - "quests.stepExec"
owns:
  - "data/darklaunch/quests.stepExec.json"
exclusive: []
contracts: []
lane: parked
lane_note: "owner-approved defer 2026-12-27 (ready-queue re-rank: player-facing work first)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Mirror of data/darklaunch/quests.stepExec.json, kept by tools/backlog/darkcards.py sync: edit the ledger, not this card. Built by: stepexec1 (TASK-976, branch agent/stepexec1). Why off: Four steps ported to the generic step executor: the Cain scroll (Tree of Inifuss click and pick-up), Akara reading the scroll (talk step, card stepexec2), the Horadric Staff transmute and placing the Staff in the orifice (Act 2 rows); the scenarios cain.scroll.stepexec, cain.read.stepexec, drill.act2.assemble.stepexec and drill.act2.duriel.stepexec have not run on the lab yet. Enable criteria: Scenarios cain.scroll.stepexec, cain.read.stepexec, drill.act2.assemble.stepexec and drill.act2.duriel.stepexec green 2 of 3 runs each on the lab, then flip on one sandbox with a 24 h watch and auto-revert on a hard breach (docs/process/dark-launch.md); the old handler is deleted after the watch. Review by: 2026-12-03.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 the ledger row graduates (default-on, knob deleted) or retires
<!-- AC:END -->
