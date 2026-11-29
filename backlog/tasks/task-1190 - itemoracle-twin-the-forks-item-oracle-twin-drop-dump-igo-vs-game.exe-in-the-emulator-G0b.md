---
id: TASK-1190
title: >-
  itemoracle-twin: the fork's item oracle twin, drop-dump igo vs game.exe in the
  emulator (G0b)
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T02:27:00Z'
updated_date: '2026-11-29T16:51:00Z'
labels:
  - d2d
  - oracle
  - d2d-items
  - fidelity
milestone: m-7
dependencies:
  - TASK-1182
priority: high
ordinal: 564000
card: "itemoracle-twin"
lane: next
evidence: drops.py igo prints game.exe's FUN_00557ab0 lines and drop-dump igo the fork's for the same seeds; the diff is line for line
owns:
  - "docs/research/itemgen-oracle.md"
exclusive: []
contracts: []
result: "fork branch itemgen-rare 06d932afd (pushed): drop-dump igo twin and drops.py igo diff; used for every G1 cell and the fix3 regression. Not live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Gap doc 3.1 step 2: a fork test mode that prints the oracle's line format. Done on fork branch itemgen-rare together with G1 (TASK-1185); this card records it. Done when: the twin and the oracle diff line for line.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 drop-dump igo prints the igo line format of the oracle (affix ids as game.exe keeps them)
- [x] #2 drops.py igo CODES QUALITY ILVL FIRST-LAST diffs the two line for line; drops.py items runs the quality step for unique, set and rare asks
- [x] #3 committed and pushed on the fork's private remote the same day (fork branch itemgen-rare, commit 06d932afd)
<!-- AC:END -->
