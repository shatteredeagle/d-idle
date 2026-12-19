---
id: TASK-75136
title: 'dxlabcut: the lab default binary moves to the scenario-runner line'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-19T18:11:00Z'
labels:
  - d2d
  - d2d-measure
  - lane-lab
milestone: m-8
dependencies:
  - TASK-75127
  - TASK-75128
  - TASK-75112
  - TASK-75113
  - TASK-75114
priority: medium
ordinal: 69063000
card: "dxlabcut"
branch: agent/dxlabcut
lane: next
verified: U
controls: TODO
owns:
  - "docs/probes/dx-labcut.md"
exclusive:
  - "d2d-lab-binary"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Plan item 16, GATE D4 (owner decision: lab default at the next paired-batch boundary once dxwirelive is green; product pin only after the earned Andariel gate is re-run). NOT started until the owner confirms D4. 4 h plus a night window. Off-switch: the default link. Bot-repo prerequisites are the Fable review cards lockstepclocks2, runendsave, t6stretch (TASK-75117, on agent/sctail, not yet on main so not a native dependency) and d2ddetfloor (plan item 9). Full text: docs/research/devctl-exit-cards-2026-12-19.md (position in docs/research/devctl-exit-plan-2026-12-19.md section 5.1). Records tagged V, S or U.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 dxwirelive passes on the candidate binary; the fork's own tests passed on it (cited from the fkline record)
- [ ] #2 ten held-out seeds, same-seed pairs old binary against new, 12,000 ticks each: journals compared on the dump columns; every difference classified (expected hash-column change, engine change from upstream, unexplained); unexplained differences block the flip
- [ ] #3 the default link is switched at a paired-batch boundary; the old binary stays beside it; the record gives the one command that switches back
- [ ] #4 nothing earned or gated runs on the new binary under this card; the product pin does not move
<!-- AC:END -->
