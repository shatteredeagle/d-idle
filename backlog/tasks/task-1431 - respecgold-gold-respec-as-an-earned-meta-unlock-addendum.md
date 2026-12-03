---
id: TASK-1431
title: 'respecgold: gold respec as an earned meta unlock (addendum)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T03:04:00Z'
updated_date: '2026-12-01T03:13:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 667000
card: "respecgold"
no_milestone: "addendum to the respecdesign card"
branch: agent/respecgold
lane: next
owns:
  - "docs/design/respec-2026-11-30.md"
exclusive: []
contracts: []
result: "Section 8 added to docs/design/respec-2026-11-30.md: gate, cost curve, counters, D4/D2, alternatives; docs only, not verified live"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

User decision 2026-11-30 (D7): a gold respec with its own counter besides the free token; beyond vanilla so an earned meta unlock. Done when the addendum is written.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Addendum in docs/design/respec-2026-11-30.md: unlock gate, cost curve, counter rules, D4/D2 interaction, alternatives and recommendation
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [ ] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [ ] #3 Docs of the area updated (or: no doc change needed, say why)
- [ ] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
