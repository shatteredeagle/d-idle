---
id: TASK-1361
title: 'sorcplateau: why a clvl 16 Sorceress skips the Catacombs walk (diagnosis)'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T13:56:00Z'
updated_date: '2026-11-30T14:08:00Z'
labels:
  - bot
  - research
dependencies: []
priority: medium
ordinal: 643000
card: "sorcplateau"
no_milestone: "docs-only diagnosis of the sorcproof3 run"
branch: agent/sorcplateau
lane: next
owns:
  - "docs/research/sorc-clvl16-plateau.md"
exclusive: []
contracts: []
result: "Diagnosis, docs only, not verified live (log analysis of sorcproof3): the picker chooses Catacombs 4 first; kit gate (0 mana potions), a 600 s Dark Wood route ban that the waypoint-blind route graph applies to every Catacombs target, and Barracks life loss stop the walk. Tome-id is minor."
evidence: "docs/research/sorc-clvl16-plateau.md sections 2 and 3 (farm picker, target skipped, area skipped gate lines, seed 11 and 12)"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Docs-only. Done when the doc traces the farm picker, guards and bans against the sorcproof3 logs.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/research/sorc-clvl16-plateau.md names the root cause or the exact logging needed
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
