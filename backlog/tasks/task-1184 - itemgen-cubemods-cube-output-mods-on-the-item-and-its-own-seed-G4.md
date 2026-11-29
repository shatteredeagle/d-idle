---
id: TASK-1184
title: 'itemgen-cubemods: cube output mods on the item and its own seed (G4)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-11-29T01:18:00Z'
labels:
  - d2d
  - feature
  - d2d-items
  - fidelity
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
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S
Gap doc section 2.5 and C5: the fork's cube socket recipes give no sockets and output mods ignore the item.
Done when: the fork branch carries the fix with a test, pushed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 cube_make applies output mods with the item as target (S1 sockets, C5 ac%) in the fork, cube.hpp only
- [ ] #2 useitem and mod outputs roll on the item's own seed, not seed 0 (S2, U2)
- [ ] #3 a fork test makes a socket recipe output and checks sockets in range and spread over seeds; committed and pushed on fork branch itemgen-cubemods
- [ ] #4 equality against the igo oracle on the 7 socket rows at 5000 items each (chi-square, Holm) once G0b exists
<!-- AC:END -->
