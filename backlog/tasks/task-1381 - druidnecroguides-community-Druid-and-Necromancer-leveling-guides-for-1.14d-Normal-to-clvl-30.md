---
id: TASK-1381
title: >-
  druidnecroguides: community Druid and Necromancer leveling guides for 1.14d
  Normal to clvl 30
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T17:45:00Z'
updated_date: '2026-11-30T17:58:00Z'
labels:
  - docs
  - research
milestone: m-24
dependencies: []
priority: medium
ordinal: 652000
card: "druidnecroguides"
branch: agent/guides-dru-nec
lane: next
owns:
  - "docs/research/guides-druid-necromancer-2026-11-30.md"
exclusive: []
contracts: []
result: "docs/research/guides-druid-necromancer-2026-11-30.md: community Druid and Necromancer Normal 1-30 guides, compare tables, ranked data changes; web research only, not verified in game, no data changed"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Research doc with tagged SRC/CONSENSUS/DISAGREE claims, a compare table against our data and at most 5 ranked data changes per class (not applied)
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
