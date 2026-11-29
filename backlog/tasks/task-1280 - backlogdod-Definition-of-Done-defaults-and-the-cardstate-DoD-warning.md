---
id: TASK-1280
title: 'backlogdod: Definition of Done defaults and the cardstate DoD warning'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T17:46:00Z'
updated_date: '2026-11-29T18:15:00Z'
labels:
  - ops
  - feature
milestone: m-10
dependencies: []
priority: medium
ordinal: 592000
card: "backlogdod"
branch: agent/backlogstates2
lane: next
ship: on
evidence: "cardstate line 'WARN cardstate: TASK-N card: DoD #k unticked'"
owns:
  - "backlog/config.yml"
  - "tools/backlog/"
  - "docs/backlog-howto.md"
result: "backlog/config.yml definition_of_done holds six project items, new cards get the DOD block (this card has it, made by new_task.py), cardstate.py warns per unticked DoD item and never fails on it, docs/backlog-howto.md section Definition of Done. Tests: python3 -I tools/backlog/test_cardstate.py. Offline only, nothing live to verify. Build-specific: none (tooling)."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Why: the same six closing steps were repeated in every brief. Done when: the boxes below hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 backlog/config.yml definition_of_done lists the six project items and new cards get the DOD block
- [x] #2 cardstate.py warns per unticked DoD item and never fails on it
- [x] #3 docs/backlog-howto.md section Definition of Done
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
