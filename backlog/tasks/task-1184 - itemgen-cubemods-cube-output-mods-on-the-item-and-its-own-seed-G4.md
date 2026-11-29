---
id: TASK-1184
title: 'itemgen-cubemods: cube output mods on the item and its own seed (G4)'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T01:18:00Z'
updated_date: '2026-11-29T16:51:00Z'
labels:
  - d2d
  - feature
  - d2d-items
  - fidelity
milestone: m-7
dependencies: []
priority: high
ordinal: 561000
card: "itemgen-cubemods"
lane: next
ship: on
evidence: "fork test: a cube socket recipe output has sockets in the mod range and two seeds give different counts; safety-row ac% lifts defence"
owns:
  - "docs/research/itemgen-oracle.md"
exclusive:
  - "fork-branch:itemgen-cubemods"
contracts: []
result: "fork branch itemgen-cubemods 03f0839c4 (pushed): output mods on the item; seed split corrected in itemgen-upgrade. Box 4: the cube oracle (drops.py cube, TASK-1193, fork branch itemgen-fix3) equal line for line on the 7 socket rows, 55000 outputs. Not live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S
Gap doc section 2.5 and C5: the fork's cube socket recipes give no sockets and output mods ignore the item.
Done when: the fork branch carries the fix with a test, pushed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 cube_make applies output mods with the item as target (S1 sockets, C5 ac%) in the fork, cube.hpp only
- [x] #2 useitem and mod outputs roll on the item's own seed, not seed 0 (S2, U2)
- [x] #3 a fork test makes a socket recipe output and checks sockets in range and spread over seeds; committed and pushed on fork branch itemgen-cubemods
- [x] #4 equality against the igo oracle on the 7 socket rows at 5000 items each (chi-square, Holm) once G0b exists
<!-- AC:END -->
