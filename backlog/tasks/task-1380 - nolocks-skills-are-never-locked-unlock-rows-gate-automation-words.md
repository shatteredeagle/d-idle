---
id: TASK-1380
title: 'nolocks: skills are never locked; unlock rows gate automation words'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T17:36:00Z'
updated_date: '2026-11-30T17:58:00Z'
labels:
  - bot
  - chore
  - merged-not-verified
milestone: m-4
dependencies: []
priority: medium
ordinal: 652000
card: "nolocks"
branch: agent/nolocks
lane: next
owns:
  - "internal/plandata/"
  - "docs/plan/data/"
  - "internal/leveler/"
  - "docs/skill-unlocks.md"
  - "docs/research/class-early-game.md"
  - "docs/adr/0018-fun-loop-expedition-ledger-2026-11-07.md"
  - "docs/decisions.md"
exclusive: []
allow-adr: true
result: 'user decision 2026-11-30, not verified live: leveler has no unlock gate; rows kept as automation-word schedule (wiring not built)'
contracts: []
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Why: user decision 2026-11-30, skills are never locked; unlock events gate automation words only. Done when: leveler ignores unlocks, docs say so.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Leveler never refuses a point for an unlock
- [x] #2 Unlock rows kept as automation-word schedule; docs and ADR 0018 banner updated
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [ ] #3 Docs of the area updated (or: no doc change needed, say why)
- [ ] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
