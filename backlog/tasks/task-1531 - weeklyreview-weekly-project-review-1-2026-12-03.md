---
id: TASK-1531
title: 'weeklyreview: weekly project review 1 (2026-12-03)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-03T04:15:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 708000
card: "weeklyreview"
no_milestone: "recurring weekly review, not an initiative"
branch: agent/weeklyreview
lane: now
owns:
  - "docs/reviews/weekly/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

First of a weekly series of high-level project reviews; reusable, diffable format. Done when the doc is committed and checks pass.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 docs/reviews/weekly/2026-12-03.md has the seven required sections with every claim tagged CONFIRMED or OPINION
- [ ] #2 Metrics table filled from cited commands, unmeasured rows marked
- [ ] #3 Rerun appendix lists files and commands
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
