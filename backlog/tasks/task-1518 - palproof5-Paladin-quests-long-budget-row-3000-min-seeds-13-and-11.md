---
id: TASK-1518
title: 'palproof5: Paladin quests long-budget row (3000 min), seeds 13 and 11'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-02T18:54:00Z'
labels:
  - bot
  - probe
milestone: m-26
dependencies: []
priority: medium
ordinal: 707000
card: "palproof5"
branch: agent/palproof5
lane: next
owns:
  - "tools/provingground/"
  - "docs/probes/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Row assert for Blood Raven matches the real log line
- [ ] #2 Row loadout.paladin-quests-long-fresh (3000 virtual min, wall cap 420), T4, golden
- [ ] #3 Seeds 13 and 11 run uncheated, results in docs/probes/paladin-quests-long-2026-12-02.md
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
