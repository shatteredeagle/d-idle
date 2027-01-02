---
id: TASK-76390
title: 'pairfinaltick2: pair.sh final tick is the last command tick (non-monotone journal clock)'
status: Done
assignee:
  - credit-runner
created_date: '2027-01-02T01:34:00Z'
labels:
  - d2d
  - bug
  - lane-lab
dependencies: []
priority: medium
ordinal: 69606000
card: "pairfinaltick2"
serves: "infra"
no_milestone: "decision-tree review phase 0"
branch: agent/pair-finaltick2
lane: next
epic: epic-decisiontree
verified: U
owns:
  - "tools/d2ddet/pair.sh"
  - "tools/d2ddet/pair_test.sh"
  - "backlog/tasks/task-76268*"
  - "backlog/tasks/task-76381*"
exclusive: []
contracts: []
result: 'merged, not verified live: final tick = tick of the last command record; offline --compare on dsb3 (30000-tick row) IDENTICAL over 61289 commands, 280 vs 282 at tick 2179 ignored; pfx1,pfx2,pft1,pft2 (5000-tick row) IDENTICAL over 10324'
evidence: 'bash tools/d2ddet/pair_test.sh (all ok); tools/d2ddet/pair.sh --compare on dsb3 and pfx/pft A/B journals (offline, exit 0)'
partial: true
partial_reason: 'the lab lane reruns the live pair: 30000-tick row 5x same-binary and the 5000-tick row 5x'
updated_date: '2027-01-02 09:17'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the journal tick column is non-monotone (another clock interleaves), so the max tick of any record is not the run end and the old rule dropped most commands. Done when: the final tick is the last command tick and only commands at it are ignored.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 pair.sh final tick = tick of the last command record (max over the two journals); only commands AT it are ignored
- [x] #2 pair_test.sh: non-monotone tail case IDENTICAL, earlier divergence still DIFFERENT, old short-row cases unchanged
<!-- AC:END -->
