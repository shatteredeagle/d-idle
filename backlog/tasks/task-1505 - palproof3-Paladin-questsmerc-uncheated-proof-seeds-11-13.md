---
id: TASK-1505
title: 'palproof3: Paladin quests+merc uncheated proof seeds 11-13'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-02T13:26:00Z'
labels:
  - docs
  - research
milestone: m-26
dependencies: []
priority: medium
ordinal: 701000
card: "palproof3"
branch: agent/palproof3
lane: next
owns:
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
- [ ] #1 Seeds 11, 12, 13 of loadout.paladin-quests-fresh run uncheated zero-write
- [ ] #2 docs/probes/paladin-quests-proof-2026-12-02.md compares each seed with the baseline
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
