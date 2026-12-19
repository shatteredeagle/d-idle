---
id: TASK-75122
title: 'dxtoolsweep: every tool that opens the socket or builds d2d arguments itself'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-19T18:08:00Z'
labels:
  - ops
  - research
  - lane-ops
milestone: m-8
dependencies: []
priority: medium
ordinal: 69049000
card: "dxtoolsweep"
branch: agent/dxtoolsweep
lane: next
verified: U
owns:
  - "docs/probes/dx-toolsweep.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Plan item 4, NOW, 3 h. Haiku for the list, Sonnet to write the record. Full text: docs/research/devctl-exit-cards-2026-12-19.md (position in docs/research/devctl-exit-plan-2026-12-19.md section 5.1). Records tagged V, S or U.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 a table of every file under tools/, deploy/ and cmd/ (outside internal/d2dctl) that connects to the control socket with its own code or passes d2d flags as literals: path, lane, verbs or flags used, last commit date, in use or dead (how decided)
- [ ] #2 proposed follow-ups as patches in the report: one argument builder, one Python client module
- [ ] #3 no file other than the record is changed
<!-- AC:END -->
