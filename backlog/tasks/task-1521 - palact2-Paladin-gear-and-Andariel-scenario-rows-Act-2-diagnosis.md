---
id: TASK-1521
title: 'palact2: Paladin gear and Andariel scenario rows, Act 2 diagnosis'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-03T00:49:00Z'
labels:
  - bot
  - probe
dependencies: []
priority: medium
ordinal: 708000
card: "palact2"
no_milestone: "follow-up of palproof5"
branch: agent/palact2rows
lane: next
owns:
  - "tools/provingground/scenarios/"
  - "tools/provingground/golden/"
  - "docs/research/paladin-act2-diagnosis-2026-12-02.md"
  - "docs/probes/paladin-quests-long-2026-12-02.md"
  - "backlog/tasks/task-1518 - palproof5-Paladin-quests-long-budget-row-3000-min-seeds-13-and-11.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Rows loadout.paladin-quests-gear-fresh and loadout.paladin-act1-andariel exist, golden regenerated
- [ ] #2 Gear row seed 13 run uncheated, numbers in the result
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Tests run and named in result: (the exact commands)
- [ ] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [ ] #3 Docs of the area updated (or: no doc change needed, say why)
- [ ] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
